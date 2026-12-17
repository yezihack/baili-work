package stockmarket

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
	"sync"
	"time"
)

const schemaSQL = `
CREATE TABLE IF NOT EXISTS stock_barometer_history (
  trade_date     TEXT PRIMARY KEY,
  sentiment      REAL NOT NULL,
  sh_change_pct  REAL NOT NULL DEFAULT 0,
  total_amount   REAL NOT NULL DEFAULT 0,
  up_count       INTEGER NOT NULL DEFAULT 0,
  down_count     INTEGER NOT NULL DEFAULT 0,
  zt_count       INTEGER NOT NULL DEFAULT 0,
  dt_count       INTEGER NOT NULL DEFAULT 0,
  lead_sectors   TEXT NOT NULL DEFAULT '[]',
  updated_at     INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS stock_policy_digests (
  id             INTEGER PRIMARY KEY AUTOINCREMENT,
  kind           TEXT NOT NULL,
  title          TEXT NOT NULL,
  source_ref     TEXT NOT NULL DEFAULT '',
  impacts_json   TEXT NOT NULL DEFAULT '[]',
  content        TEXT NOT NULL,
  model_name     TEXT NOT NULL DEFAULT '',
  created_at     INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_stock_policy_digests_time ON stock_policy_digests(created_at DESC);

CREATE TABLE IF NOT EXISTS stock_ai_analyses (
  id                  INTEGER PRIMARY KEY AUTOINCREMENT,
  code                TEXT NOT NULL,
  name                TEXT NOT NULL,
  mode                TEXT NOT NULL DEFAULT 'quick',
  model_name          TEXT NOT NULL DEFAULT '',
  focus               TEXT NOT NULL DEFAULT '',
  price_at_analysis   REAL NOT NULL DEFAULT 0,
  change_at_analysis  REAL NOT NULL DEFAULT 0,
  pe_at_analysis      REAL NOT NULL DEFAULT 0,
  pb_at_analysis      REAL NOT NULL DEFAULT 0,
  sentiment_at_time   REAL NOT NULL DEFAULT 0,
  decision_json       TEXT NOT NULL DEFAULT '{}',
  content             TEXT NOT NULL,
  debate_log          TEXT NOT NULL DEFAULT '',
  created_at          INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_stock_ai_analyses_code ON stock_ai_analyses(code, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_stock_ai_analyses_time ON stock_ai_analyses(created_at DESC);

CREATE TABLE IF NOT EXISTS stock_ai_followups (
  id           INTEGER PRIMARY KEY AUTOINCREMENT,
  analysis_id  INTEGER NOT NULL,
  role         TEXT NOT NULL,
  content      TEXT NOT NULL,
  model_name   TEXT NOT NULL DEFAULT '',
  created_at   INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_stock_ai_followups_aid ON stock_ai_followups(analysis_id, id ASC);

CREATE TABLE IF NOT EXISTS stock_kv_cache (
  cache_key   TEXT PRIMARY KEY,
  payload     TEXT NOT NULL,
  fetched_at  INTEGER NOT NULL,
  ttl_sec     INTEGER NOT NULL
);
`

const maxKVCacheRows = 400

// Store 封装工作台库中 5 张 stock_* 表读写及对 invest_* 表的只读联查。
type Store struct {
	db  *sql.DB
	now func() time.Time

	mu       sync.RWMutex
	memCache map[string]kvCacheEntry
}

type kvCacheEntry struct {
	Payload   string
	FetchedAt int64
	TTLSec    int64
}

// NewStore 复用共享 *sql.DB 并幂等建表。
func NewStore(db *sql.DB, nowFn func() time.Time) (*Store, error) {
	if db == nil {
		return nil, errors.New("共享数据库连接不能为空")
	}
	if nowFn == nil {
		nowFn = time.Now
	}
	st := &Store{
		db:       db,
		now:      nowFn,
		memCache: make(map[string]kvCacheEntry),
	}
	if err := st.Migrate(); err != nil {
		return nil, err
	}
	return st, nil
}

// Migrate 幂等创建 5 张 stock_* 表及索引。
func (st *Store) Migrate() error {
	if _, err := st.db.Exec(schemaSQL); err != nil {
		return fmt.Errorf("初始化股票投研表失败: %w", err)
	}
	return nil
}

// GetCache 读取 KV 缓存；fresh 表示是否在 TTL 内。即使已过期仍返回陈旧副本用于断网降级。
func (st *Store) GetCache(key string) (payload string, fetchedAt int64, fresh bool, ok bool) {
	nowUnix := st.now().Unix()

	st.mu.RLock()
	if e, exists := st.memCache[key]; exists {
		st.mu.RUnlock()
		return e.Payload, e.FetchedAt, e.TTLSec > 0 && nowUnix-e.FetchedAt <= e.TTLSec, true
	}
	st.mu.RUnlock()

	var p string
	var f, ttl int64
	err := st.db.QueryRow(
		`SELECT payload, fetched_at, ttl_sec FROM stock_kv_cache WHERE cache_key = ?`,
		key,
	).Scan(&p, &f, &ttl)
	if err != nil || p == "" {
		return "", 0, false, false
	}

	st.mu.Lock()
	st.memCache[key] = kvCacheEntry{Payload: p, FetchedAt: f, TTLSec: ttl}
	st.mu.Unlock()
	return p, f, ttl > 0 && nowUnix-f <= ttl, true
}

// PutCache 写入内存与 SQLite 两级 KV 缓存。
func (st *Store) PutCache(key, payload string, ttl time.Duration) {
	if strings.TrimSpace(key) == "" || payload == "" {
		return
	}
	nowUnix := st.now().Unix()
	ttlSec := int64(ttl.Seconds())
	if ttlSec <= 0 {
		ttlSec = 60
	}

	st.mu.Lock()
	st.memCache[key] = kvCacheEntry{Payload: payload, FetchedAt: nowUnix, TTLSec: ttlSec}
	if len(st.memCache) > maxKVCacheRows {
		st.pruneMemLocked()
	}
	st.mu.Unlock()

	_, _ = st.db.Exec(
		`INSERT INTO stock_kv_cache(cache_key, payload, fetched_at, ttl_sec)
		 VALUES(?, ?, ?, ?)
		 ON CONFLICT(cache_key) DO UPDATE SET
		   payload = excluded.payload,
		   fetched_at = excluded.fetched_at,
		   ttl_sec = excluded.ttl_sec`,
		key, payload, nowUnix, ttlSec,
	)
	_, _ = st.db.Exec(
		`DELETE FROM stock_kv_cache
		 WHERE cache_key NOT IN (
		   SELECT cache_key FROM stock_kv_cache ORDER BY fetched_at DESC LIMIT ?
		 )`,
		maxKVCacheRows,
	)
}

func (st *Store) pruneMemLocked() {
	for len(st.memCache) > maxKVCacheRows {
		var oldestKey string
		var oldestAt int64
		first := true
		for k, v := range st.memCache {
			if first || v.FetchedAt < oldestAt {
				oldestKey = k
				oldestAt = v.FetchedAt
				first = false
			}
		}
		if oldestKey == "" {
			break
		}
		delete(st.memCache, oldestKey)
	}
}

// UpsertBarometerHistory 按交易日幂等落库股市晴雨表快照。
func (st *Store) UpsertBarometerHistory(pt BarometerHistoryPoint) error {
	tradeDate := strings.TrimSpace(pt.TradeDate)
	if tradeDate == "" {
		return errors.New("交易日不能为空")
	}
	sectors := pt.LeadSectors
	if sectors == nil {
		sectors = []string{}
	}
	sectorsJSON, err := json.Marshal(sectors)
	if err != nil {
		sectorsJSON = []byte("[]")
	}
	updatedAt := pt.UpdatedAt
	if updatedAt <= 0 {
		updatedAt = st.now().Unix()
	}
	_, err = st.db.Exec(
		`INSERT INTO stock_barometer_history(
		   trade_date, sentiment, sh_change_pct, total_amount,
		   up_count, down_count, zt_count, dt_count, lead_sectors, updated_at
		 ) VALUES(?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		 ON CONFLICT(trade_date) DO UPDATE SET
		   sentiment = excluded.sentiment,
		   sh_change_pct = excluded.sh_change_pct,
		   total_amount = excluded.total_amount,
		   up_count = excluded.up_count,
		   down_count = excluded.down_count,
		   zt_count = excluded.zt_count,
		   dt_count = excluded.dt_count,
		   lead_sectors = excluded.lead_sectors,
		   updated_at = excluded.updated_at`,
		tradeDate, pt.Sentiment, pt.SHChangePct, pt.TotalAmount,
		pt.UpCount, pt.DownCount, pt.LimitUpCount, pt.LimitDownCount,
		string(sectorsJSON), updatedAt,
	)
	if err != nil {
		return fmt.Errorf("保存晴雨表历史失败: %w", err)
	}
	return nil
}

// ListBarometerHistory 返回最近 limit 个交易日的晴雨表历史（按日期升序，便于绘制趋势图）。
func (st *Store) ListBarometerHistory(limit int) ([]BarometerHistoryPoint, error) {
	if limit <= 0 {
		limit = 30
	}
	rows, err := st.db.Query(
		`SELECT trade_date, sentiment, sh_change_pct, total_amount,
		        up_count, down_count, zt_count, dt_count, lead_sectors, updated_at
		 FROM stock_barometer_history
		 ORDER BY trade_date DESC
		 LIMIT ?`,
		limit,
	)
	if err != nil {
		return nil, fmt.Errorf("读取晴雨表历史失败: %w", err)
	}
	defer rows.Close()

	out := make([]BarometerHistoryPoint, 0, limit)
	for rows.Next() {
		var pt BarometerHistoryPoint
		var sectorsRaw string
		if err := rows.Scan(
			&pt.TradeDate, &pt.Sentiment, &pt.SHChangePct, &pt.TotalAmount,
			&pt.UpCount, &pt.DownCount, &pt.LimitUpCount, &pt.LimitDownCount,
			&sectorsRaw, &pt.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("解析晴雨表历史失败: %w", err)
		}
		pt.LeadSectors = []string{}
		_ = json.Unmarshal([]byte(sectorsRaw), &pt.LeadSectors)
		if denom := pt.UpCount + pt.DownCount; denom > 0 {
			pt.UpDownRatio = round1(float64(pt.UpCount) / float64(denom) * 100)
		}
		out = append(out, pt)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	// 反转为日期升序，方便前端时间轴直接渲染。
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	return out, nil
}

// SavePolicyDigest 持久化一条 AI 政策复盘或单条快讯拆解记录。
func (st *Store) SavePolicyDigest(d PolicyDigest) (PolicyDigest, error) {
	if d.Impacts == nil {
		d.Impacts = []PolicyImpactItem{}
	}
	impactsJSON, err := json.Marshal(d.Impacts)
	if err != nil {
		impactsJSON = []byte("[]")
	}
	if d.CreatedAt <= 0 {
		d.CreatedAt = st.now().Unix()
	}
	res, err := st.db.Exec(
		`INSERT INTO stock_policy_digests(kind, title, source_ref, impacts_json, content, model_name, created_at)
		 VALUES(?, ?, ?, ?, ?, ?, ?)`,
		d.Kind, d.Title, d.SourceRef, string(impactsJSON), d.Content, d.ModelName, d.CreatedAt,
	)
	if err != nil {
		return d, fmt.Errorf("保存政策解读失败: %w", err)
	}
	id, err := res.LastInsertId()
	if err == nil {
		d.ID = id
	}
	return d, nil
}

// ListPolicyDigests 按创建时间倒序读取政策/快讯 AI 解读归档。
func (st *Store) ListPolicyDigests(limit int) ([]PolicyDigest, error) {
	if limit <= 0 {
		limit = 20
	}
	rows, err := st.db.Query(
		`SELECT id, kind, title, source_ref, impacts_json, content, model_name, created_at
		 FROM stock_policy_digests
		 ORDER BY created_at DESC, id DESC
		 LIMIT ?`,
		limit,
	)
	if err != nil {
		return nil, fmt.Errorf("读取政策解读历史失败: %w", err)
	}
	defer rows.Close()

	out := make([]PolicyDigest, 0, limit)
	for rows.Next() {
		var d PolicyDigest
		var impactsRaw string
		if err := rows.Scan(&d.ID, &d.Kind, &d.Title, &d.SourceRef, &impactsRaw, &d.Content, &d.ModelName, &d.CreatedAt); err != nil {
			return nil, fmt.Errorf("解析政策解读历史失败: %w", err)
		}
		d.Impacts = []PolicyImpactItem{}
		_ = json.Unmarshal([]byte(impactsRaw), &d.Impacts)
		for i := range d.Impacts {
			if d.Impacts[i].Stocks == nil {
				d.Impacts[i].Stocks = []NewsStockRef{}
			}
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

// DeletePolicyDigest 删除指定政策解读记录。
func (st *Store) DeletePolicyDigest(id int64) error {
	if id <= 0 {
		return errors.New("无效的政策解读 ID")
	}
	if _, err := st.db.Exec(`DELETE FROM stock_policy_digests WHERE id = ?`, id); err != nil {
		return fmt.Errorf("删除政策解读失败: %w", err)
	}
	return nil
}

// SaveAIAnalysis 持久化个股 AI 深度分析及冻结快照。
func (st *Store) SaveAIAnalysis(a StockAIAnalysis) (StockAIAnalysis, error) {
	a.Decision = normalizeDecisionCard(a.Decision)
	decJSON, err := json.Marshal(a.Decision)
	if err != nil {
		decJSON = []byte("{}")
	}
	if a.CreatedAt <= 0 {
		a.CreatedAt = st.now().Unix()
	}
	if a.Mode == "" {
		a.Mode = "quick"
	}
	res, err := st.db.Exec(
		`INSERT INTO stock_ai_analyses(
		   code, name, mode, model_name, focus,
		   price_at_analysis, change_at_analysis, pe_at_analysis, pb_at_analysis, sentiment_at_time,
		   decision_json, content, debate_log, created_at
		 ) VALUES(?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		a.Code, a.Name, a.Mode, a.ModelName, a.Focus,
		a.PriceAtAnalysis, a.ChangeAtAnalysis, a.PEAtAnalysis, a.PBAtAnalysis, a.SentimentAtTime,
		string(decJSON), a.Content, a.DebateLog, a.CreatedAt,
	)
	if err != nil {
		return a, fmt.Errorf("保存 AI 股票分析失败: %w", err)
	}
	if id, err := res.LastInsertId(); err == nil {
		a.ID = id
	}
	st.enrichAnalysisLiveReturn(&a)
	return a, nil
}

// ListAIAnalyses 按股票代码（留空表示全局）倒序返回历史 AI 研报，并回算当前现价与分析后涨跌幅。
func (st *Store) ListAIAnalyses(code string, limit int) ([]StockAIAnalysis, error) {
	if limit <= 0 {
		limit = 50
	}
	code = normalizeStockCode(code)
	var (
		rows *sql.Rows
		err  error
	)
	const baseSQL = `SELECT a.id, a.code, a.name, a.mode, a.model_name, a.focus,
		a.price_at_analysis, a.change_at_analysis, a.pe_at_analysis, a.pb_at_analysis, a.sentiment_at_time,
		a.decision_json, a.content, a.debate_log, a.created_at,
		(SELECT COUNT(*) FROM stock_ai_followups f WHERE f.analysis_id = a.id AND f.role = 'user')
		FROM stock_ai_analyses a`
	if code != "" {
		rows, err = st.db.Query(baseSQL+` WHERE a.code = ? ORDER BY a.created_at DESC, a.id DESC LIMIT ?`, code, limit)
	} else {
		rows, err = st.db.Query(baseSQL+` ORDER BY a.created_at DESC, a.id DESC LIMIT ?`, limit)
	}
	if err != nil {
		return nil, fmt.Errorf("读取 AI 投研历史失败: %w", err)
	}
	defer rows.Close()

	out := make([]StockAIAnalysis, 0, limit)
	for rows.Next() {
		a, err := scanAIAnalysis(rows)
		if err != nil {
			return nil, fmt.Errorf("解析 AI 投研历史失败: %w", err)
		}
		st.enrichAnalysisLiveReturn(&a)
		out = append(out, a)
	}
	return out, rows.Err()
}

// GetAIAnalysis 读取单条研报及全部追问记录。
func (st *Store) GetAIAnalysis(id int64) (StockAIAnalysisDetail, error) {
	var out StockAIAnalysisDetail
	out.Followups = []StockAIFollowup{}
	if id <= 0 {
		return out, errors.New("无效的分析记录 ID")
	}
	const q = `SELECT a.id, a.code, a.name, a.mode, a.model_name, a.focus,
		a.price_at_analysis, a.change_at_analysis, a.pe_at_analysis, a.pb_at_analysis, a.sentiment_at_time,
		a.decision_json, a.content, a.debate_log, a.created_at,
		(SELECT COUNT(*) FROM stock_ai_followups f WHERE f.analysis_id = a.id AND f.role = 'user')
		FROM stock_ai_analyses a WHERE a.id = ?`
	a, err := scanAIAnalysis(st.db.QueryRow(q, id))
	if errors.Is(err, sql.ErrNoRows) {
		return out, fmt.Errorf("未找到 ID 为 %d 的分析记录", id)
	}
	if err != nil {
		return out, fmt.Errorf("读取 AI 投研详情失败: %w", err)
	}
	st.enrichAnalysisLiveReturn(&a)
	followups, err := st.ListAIFollowups(id)
	if err != nil {
		return out, err
	}
	out.Analysis = a
	out.Followups = followups
	return out, nil
}

// DeleteAIAnalysis 删除单条分析记录及其关联追问。
func (st *Store) DeleteAIAnalysis(id int64) error {
	if id <= 0 {
		return errors.New("无效的分析记录 ID")
	}
	tx, err := st.db.Begin()
	if err != nil {
		return fmt.Errorf("开始删除事务失败: %w", err)
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`DELETE FROM stock_ai_followups WHERE analysis_id = ?`, id); err != nil {
		return fmt.Errorf("删除关联追问失败: %w", err)
	}
	if _, err := tx.Exec(`DELETE FROM stock_ai_analyses WHERE id = ?`, id); err != nil {
		return fmt.Errorf("删除分析记录失败: %w", err)
	}
	return tx.Commit()
}

// SaveAIFollowup 保存一条追问消息（user 或 assistant）。
func (st *Store) SaveAIFollowup(f StockAIFollowup) (StockAIFollowup, error) {
	if f.CreatedAt <= 0 {
		f.CreatedAt = st.now().Unix()
	}
	res, err := st.db.Exec(
		`INSERT INTO stock_ai_followups(analysis_id, role, content, model_name, created_at)
		 VALUES(?, ?, ?, ?, ?)`,
		f.AnalysisID, f.Role, f.Content, f.ModelName, f.CreatedAt,
	)
	if err != nil {
		return f, fmt.Errorf("保存追问记录失败: %w", err)
	}
	if id, err := res.LastInsertId(); err == nil {
		f.ID = id
	}
	return f, nil
}

// ListAIFollowups 按顺序读取某条研报的全部追问对话。
func (st *Store) ListAIFollowups(analysisID int64) ([]StockAIFollowup, error) {
	rows, err := st.db.Query(
		`SELECT id, analysis_id, role, content, model_name, created_at
		 FROM stock_ai_followups
		 WHERE analysis_id = ?
		 ORDER BY id ASC`,
		analysisID,
	)
	if err != nil {
		return nil, fmt.Errorf("读取追问记录失败: %w", err)
	}
	defer rows.Close()

	out := []StockAIFollowup{}
	for rows.Next() {
		var f StockAIFollowup
		if err := rows.Scan(&f.ID, &f.AnalysisID, &f.Role, &f.Content, &f.ModelName, &f.CreatedAt); err != nil {
			return nil, fmt.Errorf("解析追问记录失败: %w", err)
		}
		out = append(out, f)
	}
	return out, rows.Err()
}

func scanAIAnalysis(scanner interface{ Scan(...any) error }) (StockAIAnalysis, error) {
	var a StockAIAnalysis
	var decRaw string
	err := scanner.Scan(
		&a.ID, &a.Code, &a.Name, &a.Mode, &a.ModelName, &a.Focus,
		&a.PriceAtAnalysis, &a.ChangeAtAnalysis, &a.PEAtAnalysis, &a.PBAtAnalysis, &a.SentimentAtTime,
		&decRaw, &a.Content, &a.DebateLog, &a.CreatedAt, &a.FollowupCount,
	)
	if err != nil {
		return a, err
	}
	var card AIDecisionCard
	_ = json.Unmarshal([]byte(decRaw), &card)
	a.Decision = normalizeDecisionCard(card)
	return a, nil
}

func normalizeDecisionCard(c AIDecisionCard) AIDecisionCard {
	if c.SupportLevels == nil {
		c.SupportLevels = []float64{}
	}
	if c.ResistanceLevels == nil {
		c.ResistanceLevels = []float64{}
	}
	if c.Catalysts == nil {
		c.Catalysts = []string{}
	}
	if c.Risks == nil {
		c.Risks = []string{}
	}
	return c
}

// enrichAnalysisLiveReturn 结合本地主表最新价计算「分析后至今涨跌幅」。
func (st *Store) enrichAnalysisLiveReturn(a *StockAIAnalysis) {
	cur := st.lookupStockCurrentPrice(a.Code)
	if cur > 0 {
		a.CurrentPrice = cur
		if a.PriceAtAnalysis > 0 {
			a.ReturnSincePct = round2((cur - a.PriceAtAnalysis) / a.PriceAtAnalysis * 100)
			a.HasLiveReturn = true
		}
	}
}

// ---------------------------------------------------------------------------
// 对工作台库现有 invest_* 表的只读联查辅助（若表尚未初始化则优雅降级返回空）
// ---------------------------------------------------------------------------

// stockMasterMeta 从 invest_stock_master 读出的个股元信息。
type stockMasterMeta struct {
	Code      string
	Name      string
	Exchange  string
	Board     string
	SecID     string
	Price     float64
	ChangePct float64
	Industry  string
	MarketCap float64
	PE        float64
	PB        float64
	Amount    float64
	Turnover  float64
}

func (st *Store) lookupStockMaster(code string) (stockMasterMeta, bool) {
	code = normalizeStockCode(code)
	if code == "" {
		return stockMasterMeta{}, false
	}
	var m stockMasterMeta
	err := st.db.QueryRow(
		`SELECT code, name, exchange, board, secid, price, change_pct,
		        COALESCE(industry, ''), market_cap, pe, pb, amount, turnover
		 FROM invest_stock_master WHERE code = ?`,
		code,
	).Scan(&m.Code, &m.Name, &m.Exchange, &m.Board, &m.SecID, &m.Price, &m.ChangePct,
		&m.Industry, &m.MarketCap, &m.PE, &m.PB, &m.Amount, &m.Turnover)
	if err != nil {
		return stockMasterMeta{}, false
	}
	return m, true
}

func (st *Store) lookupStockCurrentPrice(code string) float64 {
	code = normalizeStockCode(code)
	if code == "" {
		return 0
	}
	var price float64
	if err := st.db.QueryRow(`SELECT price FROM invest_stock_master WHERE code = ?`, code).Scan(&price); err != nil {
		return 0
	}
	return price
}

// lookupHoldingStatus 查询单只股票是否在持仓中及活跃持仓 ID。
func (st *Store) lookupHoldingStatus(code string) (inPortfolio bool, holdingID int64) {
	code = normalizeStockCode(code)
	if code == "" {
		return false, 0
	}
	var id int64
	err := st.db.QueryRow(
		`SELECT id FROM invest_holdings WHERE code = ? AND archived_at = 0 ORDER BY id DESC LIMIT 1`,
		code,
	).Scan(&id)
	if err != nil {
		return false, 0
	}
	return true, id
}

// lookupHoldingCodes 返回所有未归档持仓的代码集合。
func (st *Store) lookupHoldingCodes() map[string]int64 {
	out := map[string]int64{}
	rows, err := st.db.Query(`SELECT code, id FROM invest_holdings WHERE archived_at = 0`)
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var code string
		var id int64
		if err := rows.Scan(&code, &id); err == nil {
			out[normalizeStockCode(code)] = id
		}
	}
	return out
}

func (st *Store) lookupWatched(code string) bool {
	code = normalizeStockCode(code)
	if code == "" {
		return false
	}
	var c int
	if err := st.db.QueryRow(`SELECT COUNT(1) FROM invest_stock_watchlist WHERE code = ?`, code).Scan(&c); err != nil {
		return false
	}
	return c > 0
}

func (st *Store) lookupWatchlistCodes() map[string]bool {
	out := map[string]bool{}
	rows, err := st.db.Query(`SELECT code FROM invest_stock_watchlist`)
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var code string
		if err := rows.Scan(&code); err == nil {
			out[normalizeStockCode(code)] = true
		}
	}
	return out
}

// lookupIndustryValuationPeers 计算同行业正值 PE / PB 中位数及有效样本家数。
func (st *Store) lookupIndustryValuationPeers(industry string) (peMedian, pbMedian float64, peerCount int) {
	industry = strings.TrimSpace(industry)
	if industry == "" || industry == "未分类" {
		return 0, 0, 0
	}
	rows, err := st.db.Query(
		`SELECT pe, pb FROM invest_stock_master
		 WHERE industry = ? AND NOT (price <= 0 AND market_cap <= 0)`,
		industry,
	)
	if err != nil {
		return 0, 0, 0
	}
	defer rows.Close()

	pes := make([]float64, 0, 64)
	pbs := make([]float64, 0, 64)
	for rows.Next() {
		var pe, pb float64
		if err := rows.Scan(&pe, &pb); err != nil {
			continue
		}
		peerCount++
		if pe > 0 && pe < 500 {
			pes = append(pes, pe)
		}
		if pb > 0 && pb < 100 {
			pbs = append(pbs, pb)
		}
	}
	return medianFloat(pes), medianFloat(pbs), peerCount
}

// loadStockNameDict 读取本地股票代码/简称字典，供 7x24 快讯本地零消耗实体匹配。
func (st *Store) loadStockNameDict() (nameToCode map[string]string, codeToName map[string]string) {
	nameToCode = map[string]string{}
	codeToName = map[string]string{}
	rows, err := st.db.Query(
		`SELECT code, name FROM invest_stock_master
		 WHERE NOT (price <= 0 AND market_cap <= 0)
		 ORDER BY market_cap DESC`,
	)
	if err != nil {
		return nameToCode, codeToName
	}
	defer rows.Close()
	for rows.Next() {
		var code, name string
		if err := rows.Scan(&code, &name); err != nil {
			continue
		}
		code = normalizeStockCode(code)
		name = strings.TrimSpace(name)
		if code == "" || name == "" {
			continue
		}
		codeToName[code] = name
		if len([]rune(name)) >= 3 {
			if _, exists := nameToCode[name]; !exists {
				nameToCode[name] = code
			}
		}
	}
	return nameToCode, codeToName
}

// lookupLocalIndustrySectors 当外网行业板块接口不可用时，从本地主表聚合行业降级数据。
func (st *Store) lookupLocalIndustrySectors() []SectorItem {
	rows, err := st.db.Query(
		`SELECT industry, COUNT(*), COALESCE(AVG(change_pct), 0), COALESCE(SUM(amount), 0), COALESCE(AVG(turnover), 0)
		 FROM invest_stock_master
		 WHERE industry <> '' AND NOT (price <= 0 AND market_cap <= 0)
		 GROUP BY industry
		 ORDER BY AVG(change_pct) DESC`,
	)
	if err != nil {
		return nil
	}
	defer rows.Close()
	out := make([]SectorItem, 0, 64)
	for rows.Next() {
		var item SectorItem
		if err := rows.Scan(&item.Name, &item.StockCount, &item.ChangePct, &item.Amount, &item.Turnover); err != nil {
			continue
		}
		item.Code = "local_" + item.Name
		item.Type = "industry"
		item.ChangePct = round2(item.ChangePct)
		item.Turnover = round2(item.Turnover)
		out = append(out, item)
	}
	return out
}

func medianFloat(vals []float64) float64 {
	if len(vals) == 0 {
		return 0
	}
	cp := make([]float64, len(vals))
	copy(cp, vals)
	sort.Float64s(cp)
	mid := len(cp) / 2
	if len(cp)%2 == 1 {
		return round2(cp[mid])
	}
	return round2((cp[mid-1] + cp[mid]) / 2)
}

func normalizeStockCode(code string) string {
	s := strings.ToLower(strings.TrimSpace(code))
	for _, p := range []string{"sh", "sz", "bj", "1.", "0."} {
		s = strings.TrimPrefix(s, p)
	}
	return strings.TrimSpace(s)
}

func round1(v float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0
	}
	return math.Round(v*10) / 10
}

func round2(v float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0
	}
	return math.Round(v*100) / 100
}

func round4(v float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0
	}
	return math.Round(v*10000) / 10000
}
