package investledger

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
)

const schemaSQL = `
CREATE TABLE IF NOT EXISTS invest_holdings (
  id             INTEGER PRIMARY KEY AUTOINCREMENT,
  platform       TEXT NOT NULL,
  code           TEXT NOT NULL,
  name           TEXT NOT NULL,
  asset_type     TEXT NOT NULL,
  buy_date       TEXT NOT NULL,
  principal      REAL NOT NULL,
  shares         REAL NOT NULL DEFAULT 0,
  share_basis    TEXT NOT NULL DEFAULT 'nav',
  current_balance REAL NOT NULL,
  nav            REAL NOT NULL DEFAULT 0,
  nav_date       TEXT NOT NULL DEFAULT '',
  note           TEXT NOT NULL DEFAULT '',
  created_at     INTEGER NOT NULL,
  updated_at     INTEGER NOT NULL,
  archived_at    INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX IF NOT EXISTS idx_invest_holdings_active ON invest_holdings(archived_at, updated_at);
CREATE TABLE IF NOT EXISTS invest_snapshots (
  id                INTEGER PRIMARY KEY AUTOINCREMENT,
  holding_id        INTEGER NOT NULL,
  date              TEXT NOT NULL,
  balance           REAL NOT NULL,
  nav               REAL NOT NULL DEFAULT 0,
  daily_profit      REAL NOT NULL DEFAULT 0,
  cumulative_profit REAL NOT NULL DEFAULT 0,
  source            TEXT NOT NULL DEFAULT 'manual',
  created_at        INTEGER NOT NULL,
  UNIQUE(holding_id, date)
);
CREATE INDEX IF NOT EXISTS idx_invest_snapshots_date ON invest_snapshots(date);
CREATE TABLE IF NOT EXISTS invest_reports (
  id         INTEGER PRIMARY KEY AUTOINCREMENT,
  holding_id INTEGER NOT NULL,
  kind       TEXT NOT NULL,
  title      TEXT NOT NULL,
  content    TEXT NOT NULL,
  created_at INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_invest_reports_holding ON invest_reports(holding_id, created_at DESC);
CREATE TABLE IF NOT EXISTS invest_stock_master (
  code       TEXT PRIMARY KEY,
  name       TEXT NOT NULL,
  exchange   TEXT NOT NULL,
  board      TEXT NOT NULL,
  secid      TEXT NOT NULL,
  price      REAL NOT NULL DEFAULT 0,
  change_pct REAL NOT NULL DEFAULT 0,
  fetched_at INTEGER NOT NULL,
  industry   TEXT NOT NULL DEFAULT '',
  market_cap REAL NOT NULL DEFAULT 0,
  pe         REAL NOT NULL DEFAULT 0,
  pb         REAL NOT NULL DEFAULT 0,
  amount     REAL NOT NULL DEFAULT 0,
  turnover   REAL NOT NULL DEFAULT 0,
  listed_at  INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX IF NOT EXISTS idx_invest_stock_board ON invest_stock_master(exchange, board);
CREATE TABLE IF NOT EXISTS invest_stock_watchlist (
  code       TEXT PRIMARY KEY,
  created_at INTEGER NOT NULL
);
`

const dateLayout = "2006-01-02"

// Service 投资管理服务，复用工作台库共享连接。
type Service struct {
	db             *sql.DB
	provider       PriceProvider
	marketProvider StockMarketProvider
	marketFallback StockMarketProvider
	now            func() time.Time
}

// NewWithDB 复用共享连接并幂等建表。
func NewWithDB(db *sql.DB) (*Service, error) {
	if db == nil {
		return nil, errors.New("共享数据库连接不能为空")
	}
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("连接工作台库失败: %w", err)
	}
	s := &Service{db: db, now: time.Now}
	if err := s.Migrate(); err != nil {
		return nil, err
	}
	p := NewEastmoneyProvider(ProviderOptions{})
	s.provider = p
	s.marketProvider = p
	s.marketFallback = NewSinaMarketProvider(nil)
	return s, nil
}

// Migrate 幂等建表。
func (s *Service) Migrate() error {
	if _, err := s.db.Exec(schemaSQL); err != nil {
		return fmt.Errorf("初始化投资管理表失败: %w", err)
	}
	// 旧库升级：补列 shares（份额），兼容份额口径上线前已存在的持仓。
	if _, err := s.db.Exec(`ALTER TABLE invest_holdings ADD COLUMN shares REAL NOT NULL DEFAULT 0`); err != nil {
		if !strings.Contains(err.Error(), "duplicate column") {
			return fmt.Errorf("升级持仓份额字段失败: %w", err)
		}
	}
	// 旧库升级：补列 share_basis（份额口径），默认 nav 维持历史行为。
	if _, err := s.db.Exec(`ALTER TABLE invest_holdings ADD COLUMN share_basis TEXT NOT NULL DEFAULT 'nav'`); err != nil {
		if !strings.Contains(err.Error(), "duplicate column") {
			return fmt.Errorf("升级持仓份额口径字段失败: %w", err)
		}
	}
	// 旧库升级：股票主表补分类字段。缺失行业归入「未分类」，不强制重抓旧缓存。
	for _, col := range []struct{ sql, label string }{
		{`ALTER TABLE invest_stock_master ADD COLUMN industry TEXT NOT NULL DEFAULT ''`, "行业"},
		{`ALTER TABLE invest_stock_master ADD COLUMN market_cap REAL NOT NULL DEFAULT 0`, "总市值"},
		{`ALTER TABLE invest_stock_master ADD COLUMN pe REAL NOT NULL DEFAULT 0`, "市盈率"},
		{`ALTER TABLE invest_stock_master ADD COLUMN pb REAL NOT NULL DEFAULT 0`, "市净率"},
		{`ALTER TABLE invest_stock_master ADD COLUMN amount REAL NOT NULL DEFAULT 0`, "成交额"},
		{`ALTER TABLE invest_stock_master ADD COLUMN turnover REAL NOT NULL DEFAULT 0`, "换手率"},
		{`ALTER TABLE invest_stock_master ADD COLUMN listed_at INTEGER NOT NULL DEFAULT 0`, "上市日期"},
	} {
		if _, err := s.db.Exec(col.sql); err != nil {
			if !strings.Contains(err.Error(), "duplicate column") {
				return fmt.Errorf("升级股票分类字段%s失败: %w", col.label, err)
			}
		}
	}
	// 索引必须在补列之后建，否则旧库在 ALTER 前会因列不存在而建索引失败。
	if _, err := s.db.Exec(`CREATE INDEX IF NOT EXISTS idx_invest_stock_industry ON invest_stock_master(industry)`); err != nil {
		return fmt.Errorf("建立股票行业索引失败: %w", err)
	}
	return nil
}

// SetProvider 替换行情数据源；主要用于测试或后续接入其他数据商。
func (s *Service) SetProvider(p PriceProvider) {
	if p != nil {
		s.provider = p
	}
}

// SetMarketProvider 替换全市场股票清单数据源；主要用于测试。
func (s *Service) SetMarketProvider(p StockMarketProvider) {
	if p != nil {
		s.marketProvider = p
	}
}

func (s *Service) today() string { return s.now().Format(dateLayout) }

func parseDay(v string) (time.Time, error) {
	t, err := time.ParseInLocation(dateLayout, strings.TrimSpace(v), time.Local)
	if err != nil {
		return time.Time{}, fmt.Errorf("日期格式应为 YYYY-MM-DD：%w", err)
	}
	return t, nil
}

func normalizeAssetType(v string) string {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "index", "指数":
		return AssetTypeIndex
	case "bond", "债券":
		return AssetTypeBond
	case "money", "货币":
		return AssetTypeMoney
	case "fof":
		return AssetTypeFOF
	case "qdii":
		return AssetTypeQDII
	case "stock", "股票":
		return AssetTypeStock
	case "mixed", "混合":
		return AssetTypeMixed
	default:
		return AssetTypeOther
	}
}

func normalizeShareBasis(v string) string {
	if strings.EqualFold(strings.TrimSpace(v), ShareBasisCost) {
		return ShareBasisCost
	}
	return ShareBasisNav
}

func validateInput(in HoldingInput) (HoldingInput, error) {
	in.Platform = strings.TrimSpace(in.Platform)
	in.Code = strings.TrimSpace(in.Code)
	in.Name = strings.TrimSpace(in.Name)
	in.Note = strings.TrimSpace(in.Note)
	in.BuyDate = strings.TrimSpace(in.BuyDate)
	in.AssetType = normalizeAssetType(in.AssetType)
	in.ShareBasis = normalizeShareBasis(in.ShareBasis)
	if in.Platform == "" || in.Code == "" || in.Name == "" {
		return in, errors.New("平台、代码与名称不能为空")
	}
	if in.Principal <= 0 {
		return in, errors.New("初始购买金额必须大于 0")
	}
	if in.CurrentBalance <= 0 {
		in.CurrentBalance = in.Principal
	}
	if in.Nav < 0 {
		return in, errors.New("净值不能为负数")
	}
	day, err := parseDay(in.BuyDate)
	if err != nil {
		return in, err
	}
	if day.After(time.Now().AddDate(0, 0, 1)) {
		return in, errors.New("首次购买时间不能晚于明天")
	}
	return in, nil
}

// Create 新增持仓，并写入一条买入日基准快照。
func (s *Service) Create(in HoldingInput) (int64, error) {
	in, err := validateInput(in)
	if err != nil {
		return 0, err
	}
	// 份额是后续所有收益计算的锚点。
	// nav 口径：用户明确填份额则以其为准，否则按录入净值推导（刷新拿到买入日行情净值后会校正）。
	// cost 口径：份额来自持有成本单价反推，等价于「本金 / 平均成本」，刷新时锁定，不允许被买入日净值覆盖。
	shares := in.Shares
	if in.ShareBasis == ShareBasisNav && shares <= 0 && in.Nav > 0 {
		shares = in.Principal / in.Nav
	}
	if shares <= 0 {
		return 0, errors.New("按成本反推必须提供有效份额，请检查反推输入")
	}
	in.Shares = shares
	now := s.now().Unix()
	res, err := s.db.Exec(`
		INSERT INTO invest_holdings(platform, code, name, asset_type, buy_date, principal,
			shares, share_basis, current_balance, nav, nav_date, note, created_at, updated_at, archived_at)
		VALUES(?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 0)`,
		in.Platform, in.Code, in.Name, in.AssetType, in.BuyDate, in.Principal,
		shares, in.ShareBasis, in.CurrentBalance, in.Nav, in.BuyDate, in.Note, now, now)
	if err != nil {
		return 0, fmt.Errorf("新增持仓失败: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("读取新增持仓 ID 失败: %w", err)
	}
	if _, err := s.db.Exec(`
		INSERT OR IGNORE INTO invest_snapshots(holding_id, date, balance, nav, daily_profit, cumulative_profit, source, created_at)
		VALUES(?, ?, ?, ?, 0, 0, ?, ?)`, id, in.BuyDate, in.Principal, in.Nav, SourceManual, now); err != nil {
		return id, fmt.Errorf("写入买入日快照失败: %w", err)
	}
	if in.CurrentBalance != in.Principal {
		if err := s.UpsertSnapshot(id, SnapshotInput{Date: s.today(), Balance: in.CurrentBalance, Nav: in.Nav}); err != nil {
			return id, fmt.Errorf("写入当前余额快照失败: %w", err)
		}
	}
	return id, nil
}

// Update 编辑持仓。若余额变化，写入一条今日人工快照作为新基准。
func (s *Service) Update(id int64, in HoldingInput) error {
	in, err := validateInput(in)
	if err != nil {
		return err
	}
	old, err := s.Get(id)
	if err != nil {
		return err
	}
	// 本金 / 买入日净值变化时重算份额；旧数据份额为 0 时也借本次编辑补齐。
	// cost 口径下份额来自成本反推，编辑时不按净值重算，沿用已锁定份额。
	shares := in.Shares
	if shares <= 0 {
		shares = old.Shares
	}
	if in.ShareBasis == ShareBasisNav && (shares <= 0 || old.Principal != in.Principal || old.BuyDate != in.BuyDate) {
		navForShares := in.Nav
		if navForShares <= 0 {
			navForShares = old.Nav
		}
		if navForShares > 0 {
			shares = in.Principal / navForShares
		}
	}
	if shares <= 0 {
		return errors.New("份额无效，请检查持仓数据")
	}
	in.Shares = shares
	now := s.now().Unix()
	if _, err := s.db.Exec(`
		UPDATE invest_holdings SET platform=?, code=?, name=?, asset_type=?, buy_date=?, principal=?,
			shares=?, share_basis=?, current_balance=?, nav=?, nav_date=?, note=?, updated_at=? WHERE id=? AND archived_at=0`,
		in.Platform, in.Code, in.Name, in.AssetType, in.BuyDate, in.Principal, shares, in.ShareBasis, in.CurrentBalance,
		in.Nav, in.BuyDate, in.Note, now, id); err != nil {
		return fmt.Errorf("更新持仓失败: %w", err)
	}
	if old.CurrentBalance != in.CurrentBalance || old.Principal != in.Principal {
		if err := s.UpsertSnapshot(id, SnapshotInput{Date: s.today(), Balance: in.CurrentBalance, Nav: in.Nav}); err != nil {
			return fmt.Errorf("写入余额变更快照失败: %w", err)
		}
	}
	return nil
}

// Archive 软删除持仓，历史数据与报告保留。
func (s *Service) Archive(id int64) error {
	res, err := s.db.Exec("UPDATE invest_holdings SET archived_at=?, updated_at=? WHERE id=? AND archived_at=0", s.now().Unix(), s.now().Unix(), id)
	if err != nil {
		return fmt.Errorf("归档持仓失败: %w", err)
	}
	if affected, _ := res.RowsAffected(); affected == 0 {
		return errors.New("持仓不存在或已归档")
	}
	return nil
}

// Get 读取单笔持仓。
func (s *Service) Get(id int64) (Holding, error) {
	var h Holding
	var navDate sql.NullString
	err := s.db.QueryRow(`
		SELECT id, platform, code, name, asset_type, buy_date, principal, shares, share_basis, current_balance,
			nav, nav_date, note, created_at, updated_at
		FROM invest_holdings WHERE id=? AND archived_at=0`, id).
		Scan(&h.ID, &h.Platform, &h.Code, &h.Name, &h.AssetType, &h.BuyDate, &h.Principal, &h.Shares, &h.ShareBasis,
			&h.CurrentBalance, &h.Nav, &navDate, &h.Note, &h.CreatedAt, &h.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return h, errors.New("持仓不存在或已归档")
		}
		return h, fmt.Errorf("读取持仓失败: %w", err)
	}
	h.NavDate = navDate.String
	return h, nil
}

func summarize(h Holding, dailyProfit float64, now time.Time) Summary {
	totalProfit := h.CurrentBalance - h.Principal
	profitRate := 0.0
	if h.Principal > 0 {
		profitRate = totalProfit / h.Principal
	}
	days := 0
	if buy, err := parseDay(h.BuyDate); err == nil {
		days = int(now.Sub(buy).Hours() / 24)
		if days < 0 {
			days = 0
		}
	}
	annualized := 0.0
	if days > 0 && h.Principal > 0 && h.CurrentBalance > 0 {
		ratio := h.CurrentBalance / h.Principal
		annualized = pow(ratio, 365.0/float64(days)) - 1
	}
	return Summary{
		ID: h.ID, Platform: h.Platform, Code: h.Code, Name: h.Name,
		AssetType: h.AssetType, AssetTypeLabel: AssetTypeLabel(h.AssetType),
		BuyDate: h.BuyDate, Principal: h.Principal, Shares: h.Shares, ShareBasis: h.ShareBasis,
		CurrentBalance: h.CurrentBalance,
		Nav:            h.Nav, NavDate: h.NavDate, DailyProfit: dailyProfit,
		TotalProfit: totalProfit, ProfitRate: profitRate, AnnualizedRate: annualized,
		HoldingDays: days, Note: h.Note, UpdatedAt: h.UpdatedAt,
	}
}

// Overview 读取投资管理聚合视图。
func (s *Service) Overview() (Overview, error) {
	rows, err := s.db.Query(`
		SELECT id, platform, code, name, asset_type, buy_date, principal, shares, share_basis, current_balance,
			nav, COALESCE(nav_date,''), note, created_at, updated_at
		FROM invest_holdings WHERE archived_at=0 ORDER BY updated_at DESC`)
	if err != nil {
		return Overview{}, fmt.Errorf("读取持仓失败: %w", err)
	}
	defer rows.Close()

	out := Overview{Holdings: []Summary{}, Allocation: []Allocation{}, Daily: []DailyProfitPoint{}}
	byType := map[string]float64{}
	var totalProfit, totalDaily, totalPrincipal, totalBalance float64
	for rows.Next() {
		var h Holding
		if err := rows.Scan(&h.ID, &h.Platform, &h.Code, &h.Name, &h.AssetType, &h.BuyDate, &h.Principal,
			&h.Shares, &h.ShareBasis, &h.CurrentBalance, &h.Nav, &h.NavDate, &h.Note, &h.CreatedAt, &h.UpdatedAt); err != nil {
			return Overview{}, fmt.Errorf("扫描持仓失败: %w", err)
		}
		daily, err := s.latestDailyProfit(h.ID)
		if err != nil {
			return Overview{}, err
		}
		sum := summarize(h, daily, s.now())
		out.Holdings = append(out.Holdings, sum)
		totalPrincipal += h.Principal
		totalBalance += h.CurrentBalance
		totalProfit += sum.TotalProfit
		totalDaily += daily
		byType[h.AssetType] += h.CurrentBalance
	}
	if err := rows.Err(); err != nil {
		return Overview{}, err
	}
	out.Totals = Totals{
		Principal: totalPrincipal, CurrentBalance: totalBalance,
		DailyProfit: totalDaily, TotalProfit: totalProfit,
	}
	if totalPrincipal > 0 {
		out.Totals.ProfitRate = totalProfit / totalPrincipal
	}
	for typ, balance := range byType {
		ratio := 0.0
		if totalBalance > 0 {
			ratio = balance / totalBalance
		}
		out.Allocation = append(out.Allocation, Allocation{
			AssetType: typ, Label: AssetTypeLabel(typ), Balance: balance, Ratio: ratio,
		})
	}
	sort.Slice(out.Allocation, func(i, j int) bool { return out.Allocation[i].Balance > out.Allocation[j].Balance })

	dailyRows, err := s.db.Query(`
		SELECT sn.date, SUM(sn.daily_profit)
		FROM invest_snapshots sn JOIN invest_holdings h ON h.id=sn.holding_id AND h.archived_at=0
		WHERE sn.date <= ? GROUP BY sn.date ORDER BY sn.date DESC LIMIT 30`, s.today())
	if err != nil {
		return Overview{}, fmt.Errorf("读取每日收益失败: %w", err)
	}
	defer dailyRows.Close()
	for dailyRows.Next() {
		var p DailyProfitPoint
		if err := dailyRows.Scan(&p.Date, &p.Profit); err != nil {
			return Overview{}, err
		}
		out.Daily = append(out.Daily, p)
	}
	for i, j := 0, len(out.Daily)-1; i < j; i, j = i+1, j-1 {
		out.Daily[i], out.Daily[j] = out.Daily[j], out.Daily[i]
	}
	return out, nil
}

func (s *Service) latestDailyProfit(holdingID int64) (float64, error) {
	// 优先取最近一条有行情来源的快照收益；人工补录的占位日（行情未出）不应
	// 用 0 掩盖最近交易日的真实涨跌。全为人工快照时退回最新一条。
	var profit float64
	err := s.db.QueryRow(`SELECT daily_profit FROM invest_snapshots
		WHERE holding_id=? AND source=? ORDER BY date DESC, id DESC LIMIT 1`,
		holdingID, SourceProvider).Scan(&profit)
	if errors.Is(err, sql.ErrNoRows) {
		err = s.db.QueryRow(`SELECT daily_profit FROM invest_snapshots
			WHERE holding_id=? ORDER BY date DESC, id DESC LIMIT 1`, holdingID).Scan(&profit)
	}
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, nil
		}
		return 0, fmt.Errorf("读取最近收益失败: %w", err)
	}
	return profit, nil
}

// UpsertSnapshot 人工补录 / 修改某日余额，并重算后续快照的收益口径。
func (s *Service) UpsertSnapshot(holdingID int64, in SnapshotInput) error {
	day, err := parseDay(in.Date)
	if err != nil {
		return err
	}
	if day.Format(dateLayout) > s.today() {
		return errors.New("快照日期不能晚于今天")
	}
	h, err := s.Get(holdingID)
	if err != nil {
		return err
	}
	if in.Balance <= 0 {
		return errors.New("余额必须大于 0")
	}
	if in.Nav < 0 {
		return errors.New("净值不能为负数")
	}
	now := s.now().Unix()
	_, err = s.db.Exec(`
		INSERT INTO invest_snapshots(holding_id, date, balance, nav, daily_profit, cumulative_profit, source, created_at)
		VALUES(?, ?, ?, ?, 0, 0, ?, ?)
		ON CONFLICT(holding_id, date) DO UPDATE SET balance=excluded.balance, nav=excluded.nav,
			source=excluded.source, created_at=excluded.created_at`,
		holdingID, day.Format(dateLayout), in.Balance, in.Nav, SourceManual, now)
	if err != nil {
		return fmt.Errorf("写入快照失败: %w", err)
	}
	// 无论补录的是哪一天，当前余额都以最新快照为准，避免历史数据与汇总卡不一致。
	return s.syncHoldingFromLatest(holdingID, h)
}

// Snapshots 读取历史快照（升序）。
func (s *Service) Snapshots(holdingID int64, limit int) ([]Snapshot, error) {
	query := `
		SELECT id, holding_id, date, balance, nav, daily_profit, cumulative_profit, source, created_at
		FROM invest_snapshots WHERE holding_id=? ORDER BY date ASC, id ASC`
	args := []any{holdingID}
	if limit > 0 {
		query += " LIMIT ?"
		args = append(args, limit)
	}
	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("读取历史快照失败: %w", err)
	}
	defer rows.Close()
	out := []Snapshot{}
	for rows.Next() {
		var sn Snapshot
		if err := rows.Scan(&sn.ID, &sn.HoldingID, &sn.Date, &sn.Balance, &sn.Nav,
			&sn.DailyProfit, &sn.CumulativeProfit, &sn.Source, &sn.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, sn)
	}
	return out, rows.Err()
}

// Lookup 根据代码查询标的基本信息（名称 / 最新净值），用于录入时自动填充。
func (s *Service) Lookup(ctx context.Context, code, assetType string) (AssetLookup, error) {
	p, ok := s.provider.(AssetLookupProvider)
	if !ok {
		return AssetLookup{}, errors.New("当前行情数据源不支持代码查询")
	}
	return p.Lookup(ctx, code, assetType)
}

// History 读取单笔持仓历史并计算分析指标。
func (s *Service) History(holdingID int64, limit int) (HistoryResult, error) {
	h, err := s.Get(holdingID)
	if err != nil {
		return HistoryResult{}, err
	}
	daily, err := s.latestDailyProfit(holdingID)
	if err != nil {
		return HistoryResult{}, err
	}
	snapshots, err := s.Snapshots(holdingID, limit)
	if err != nil {
		return HistoryResult{}, err
	}
	return HistoryResult{
		Holding: summarize(h, daily, s.now()), Snapshots: snapshots,
		Analysis: Analyze(h.Principal, snapshots),
	}, nil
}

// recomputeSnapshots 以「份额 × 每日净值」为唯一口径重算余额与收益。
//
// 关键：每日收益来自相邻两个交易日的净值差（shares × Δnav），
// 而不是「本次录入余额 − 上次录入余额」——后者会把跨越数月的累计涨幅
// 一次性记到某一天。旧数据没有份额时退回余额差，保证升级期不丢历史。
func (s *Service) recomputeSnapshots(holdingID int64, h Holding) error {
	snapshots, err := s.Snapshots(holdingID, 0)
	if err != nil {
		return err
	}
	useNavBasis := h.Shares > 0 && h.AssetType != AssetTypeMoney
	prevBalance := 0.0
	for _, sn := range snapshots {
		balance := sn.Balance
		// 人工补录的余额是用户看到的真实值，不能被份额×净值推导覆盖；
		// 份额口径只用于校正行情来源的快照，保证每日收益按净值涨幅分摊。
		if useNavBasis && sn.Nav > 0 && sn.Source != SourceManual {
			balance = h.Shares * sn.Nav
		}
		daily := 0.0
		if prevBalance > 0 {
			daily = balance - prevBalance
		}
		cumulative := balance - h.Principal
		if _, err := s.db.Exec(`UPDATE invest_snapshots SET balance=?, daily_profit=?, cumulative_profit=? WHERE id=?`,
			balance, daily, cumulative, sn.ID); err != nil {
			return fmt.Errorf("重算快照收益失败: %w", err)
		}
		prevBalance = balance
	}
	return nil
}

// RefreshDaily 从行情数据源补齐昨日至今日之前的快照，并更新当前余额。
func (s *Service) RefreshDaily(ctx context.Context) (RefreshResult, error) {
	res := RefreshResult{Errors: []string{}}
	if s.provider == nil {
		return res, errors.New("行情数据源未配置")
	}
	rows, err := s.db.Query(`SELECT id FROM invest_holdings WHERE archived_at=0 ORDER BY id`)
	if err != nil {
		return res, fmt.Errorf("读取待更新持仓失败: %w", err)
	}
	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return res, err
		}
		ids = append(ids, id)
	}
	rows.Close()

	today := s.today()
	for _, id := range ids {
		h, err := s.Get(id)
		if err != nil {
			res.Errors = append(res.Errors, err.Error())
			continue
		}
		points, err := s.provider.FetchHistory(ctx, h)
		if err != nil {
			res.Errors = append(res.Errors, fmt.Sprintf("%s %s: %v", h.Platform, h.Code, err))
			continue
		}
		// 只保留买入日之后、今天之前的有效行情点，按日期升序。
		valid := make([]PricePoint, 0, len(points))
		for _, p := range points {
			if p.Date == "" || p.Date < h.BuyDate || p.Date >= today {
				continue
			}
			if h.AssetType != AssetTypeMoney && p.Nav <= 0 {
				continue
			}
			valid = append(valid, p)
		}
		if len(valid) == 0 {
			continue
		}

		// 份额是所有收益计算的锚点。nav 口径以「本金 / 买入日真实行情净值」为准，
		// 用户录入时常把「当前净值」误填成买入日净值，导致份额偏差，刷新时据此纠正。
		// cost 口径（定投 / 成本反推）的份额锚定平均成本单价，必须锁定，
		// 否则会被买入日净值改写成完全不同的份额，累计收益随之错乱。
		if h.AssetType != AssetTypeMoney && h.ShareBasis == ShareBasisNav {
			buyNav := 0.0
			for _, p := range valid {
				if p.Date == h.BuyDate {
					buyNav = p.Nav
					break
				}
			}
			if buyNav <= 0 {
				// 买入日无行情（非交易日或数据缺失）时，沿用买入日快照录入的净值。
				_ = s.db.QueryRow(`SELECT nav FROM invest_snapshots WHERE holding_id=? AND date=? ORDER BY id DESC LIMIT 1`,
					id, h.BuyDate).Scan(&buyNav)
			}
			if buyNav <= 0 {
				buyNav = valid[0].Nav
			}
			if buyNav > 0 {
				wantShares := h.Principal / buyNav
				// 仅当份额缺失或明显偏离时才纠正，避免每次刷新都抖动微小浮点差。
				if h.Shares <= 0 || math.Abs(h.Shares-wantShares)/wantShares > 0.001 {
					h.Shares = wantShares
					if _, err := s.db.Exec(`UPDATE invest_holdings SET shares=? WHERE id=?`, h.Shares, id); err != nil {
						res.Errors = append(res.Errors, fmt.Sprintf("%s 写入份额失败: %v", h.Code, err))
						continue
					}
				}
			}
		}

		now := s.now().Unix()
		added, corrected := 0, 0
		for _, p := range valid {
			balance := p.Nav * h.Shares
			if h.AssetType == AssetTypeMoney {
				// 货币基金按万份收益逐日累计：0.6 表示每万元当天赚 0.6 元。
				prev, err := s.snapshotBefore(id, p.Date)
				if err != nil {
					res.Errors = append(res.Errors, err.Error())
					continue
				}
				balance = prev.Balance
				if p.DailyYield > 0 {
					balance += prev.Balance * (p.DailyYield / 10000)
				}
			}
			var existingID int64
			var existingSource string
			err := s.db.QueryRow(`SELECT id, source FROM invest_snapshots WHERE holding_id=? AND date=?`, id, p.Date).Scan(&existingID, &existingSource)
			switch {
			case errors.Is(err, sql.ErrNoRows):
				if _, err := s.db.Exec(`
					INSERT INTO invest_snapshots(holding_id, date, balance, nav, daily_profit, cumulative_profit, source, created_at)
					VALUES(?, ?, ?, ?, 0, 0, ?, ?)`, id, p.Date, balance, p.Nav, SourceProvider, now); err != nil {
					res.Errors = append(res.Errors, fmt.Sprintf("%s %s %s: %v", h.Platform, h.Code, p.Date, err))
					continue
				}
				added++
				if res.LatestDate == "" || p.Date > res.LatestDate {
					res.LatestDate = p.Date
				}
			case err != nil:
				res.Errors = append(res.Errors, err.Error())
				continue
			default:
				// 人工补录的快照代表用户看到的真实余额，刷新不得覆盖。
				if existingSource == SourceManual {
					res.Skipped++
					continue
				}
				// 同日已有行情快照：用真实净值校正，避免错误净值污染收益。
				if _, err := s.db.Exec(`UPDATE invest_snapshots SET balance=?, nav=?, source=? WHERE id=?`,
					balance, p.Nav, SourceProvider, existingID); err != nil {
					res.Errors = append(res.Errors, err.Error())
					continue
				}
				res.Skipped++
				corrected++
			}
		}
		if added > 0 || corrected > 0 {
			res.Updated += added
			if err := s.syncHoldingFromLatest(id, h); err != nil {
				res.Errors = append(res.Errors, err.Error())
			}
		}
	}
	return res, nil
}

type snapshotBase struct {
	Date    string
	Balance float64
	Nav     float64
}

func (s *Service) snapshotBefore(holdingID int64, date string) (snapshotBase, error) {
	var base snapshotBase
	err := s.db.QueryRow(`
		SELECT date, balance, nav FROM invest_snapshots
		WHERE holding_id=? AND date<? ORDER BY date DESC, id DESC LIMIT 1`, holdingID, date).
		Scan(&base.Date, &base.Balance, &base.Nav)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return snapshotBase{Date: "", Balance: 0, Nav: 0}, nil
		}
		return base, fmt.Errorf("读取前一交易日快照失败: %w", err)
	}
	if base.Balance <= 0 {
		h, err := s.Get(holdingID)
		if err != nil {
			return base, err
		}
		base.Balance = h.Principal
	}
	return base, nil
}

func (s *Service) syncHoldingFromLatest(holdingID int64, h Holding) error {
	var balance, nav float64
	var date, source string
	err := s.db.QueryRow(`SELECT balance, nav, date, source FROM invest_snapshots WHERE holding_id=? ORDER BY date DESC, id DESC LIMIT 1`, holdingID).
		Scan(&balance, &nav, &date, &source)
	if err != nil {
		return fmt.Errorf("读取最新快照失败: %w", err)
	}
	// 份额口径只校正行情快照；人工补录的余额是用户看到的真实值，必须原样保留，
	// 否则补录 169.61 会被份额×净值（167.08）覆盖，界面看起来像没保存。
	if h.Shares > 0 && h.AssetType != AssetTypeMoney && nav > 0 && source != SourceManual {
		balance = h.Shares * nav
		if _, err := s.db.Exec(`UPDATE invest_snapshots SET balance=? WHERE holding_id=? AND date=? AND id=(SELECT id FROM invest_snapshots WHERE holding_id=? AND date=? ORDER BY id DESC LIMIT 1)`,
			balance, holdingID, date, holdingID, date); err != nil {
			return fmt.Errorf("校正最新快照余额失败: %w", err)
		}
	}
	if _, err := s.db.Exec(`UPDATE invest_holdings SET current_balance=?, nav=?, nav_date=?, updated_at=? WHERE id=?`,
		balance, nav, date, s.now().Unix(), holdingID); err != nil {
		return fmt.Errorf("同步当前余额失败: %w", err)
	}
	return s.recomputeSnapshots(holdingID, h)
}

// pow 避免年化计算里对负余额取幂，返回 0 表示数据异常时不给出收益结论。
func pow(x, y float64) float64 {
	if x <= 0 {
		return 0
	}
	return math.Pow(x, y)
}

// SaveReport 持久化一份分析报告。
func (s *Service) SaveReport(holdingID int64, kind, title, content string) (Report, error) {
	if _, err := s.Get(holdingID); err != nil {
		return Report{}, err
	}
	if strings.TrimSpace(title) == "" {
		return Report{}, errors.New("报告标题不能为空")
	}
	if kind != ReportKindAI && kind != ReportKindData {
		kind = ReportKindData
	}
	now := s.now().Unix()
	res, err := s.db.Exec(`INSERT INTO invest_reports(holding_id, kind, title, content, created_at) VALUES(?, ?, ?, ?, ?)`,
		holdingID, kind, title, content, now)
	if err != nil {
		return Report{}, fmt.Errorf("保存报告失败: %w", err)
	}
	id, _ := res.LastInsertId()
	return Report{ID: id, HoldingID: holdingID, Kind: kind, Title: title, Content: content, CreatedAt: now}, nil
}

// Reports 读取某笔持仓的报告列表（最新在前）。
func (s *Service) Reports(holdingID int64) ([]Report, error) {
	rows, err := s.db.Query(`
		SELECT id, holding_id, kind, title, content, created_at
		FROM invest_reports WHERE holding_id=? ORDER BY created_at DESC, id DESC`, holdingID)
	if err != nil {
		return nil, fmt.Errorf("读取报告失败: %w", err)
	}
	defer rows.Close()
	out := []Report{}
	for rows.Next() {
		var r Report
		if err := rows.Scan(&r.ID, &r.HoldingID, &r.Kind, &r.Title, &r.Content, &r.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// DeleteReport 删除一份报告。
func (s *Service) DeleteReport(id int64) error {
	if _, err := s.db.Exec(`DELETE FROM invest_reports WHERE id=?`, id); err != nil {
		return fmt.Errorf("删除报告失败: %w", err)
	}
	return nil
}
