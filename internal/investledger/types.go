// Package investledger 实现跨平台基金 / 股票投资管理。
//
// 领域边界：
//   - holding：一笔持仓（平台 + 代码 + 首次买入 + 本金 + 当前余额）；
//   - snapshot：某个自然日的余额 / 净值 / 当日收益，历史唯一真相源；
//   - report：由历史数据或 AI 生成的分析报告。
//
// 本包只依赖 database/sql 与标准库，不感知 Wails / HTTP，便于独立测试。
package investledger

// 资产类型。前端下拉框与此处常量保持一致。
const (
	AssetTypeIndex = "index" // 指数
	AssetTypeBond  = "bond"  // 债券
	AssetTypeMoney = "money" // 货币
	AssetTypeFOF   = "fof"   // FOF
	AssetTypeQDII  = "qdii"  // QDII
	AssetTypeStock = "stock" // 股票
	AssetTypeMixed = "mixed" // 混合
	AssetTypeOther = "other" // 其他
)

// 数据来源标记，写入快照便于区分人工录入与自动抓取。
const (
	SourceManual   = "manual"
	SourceProvider = "provider"
)

// 份额口径：决定刷新行情时份额能否被「本金 / 买入日净值」纠正。
//   - nav：一次性买入，份额锚定买入日净值，误填净值时允许刷新纠正；
//   - cost：定投 / 成本反推，份额锚定平均成本单价，刷新时锁定，不被买入日净值覆盖。
const (
	ShareBasisNav  = "nav"
	ShareBasisCost = "cost"
)

// 报告类型。
const (
	ReportKindData = "data"
	ReportKindAI   = "ai"
)

// AssetTypeLabel 返回资产类型的中文展示名。
func AssetTypeLabel(t string) string {
	switch t {
	case AssetTypeIndex:
		return "指数"
	case AssetTypeBond:
		return "债券"
	case AssetTypeMoney:
		return "货币"
	case AssetTypeFOF:
		return "FOF"
	case AssetTypeQDII:
		return "QDII"
	case AssetTypeStock:
		return "股票"
	case AssetTypeMixed:
		return "混合"
	default:
		return "其他"
	}
}

// Holding 一笔持仓的持久化模型。
// Shares 是持有份额，由本金除以买入日净值得到；余额与收益均由份额和每日净值推导，
// 不能由两次人工录入的余额差反推（那会把数月的累计涨幅算成某一天的收益）。
type Holding struct {
	ID             int64   `json:"id"`
	Platform       string  `json:"platform"`
	Code           string  `json:"code"`
	Name           string  `json:"name"`
	AssetType      string  `json:"assetType"`
	BuyDate        string  `json:"buyDate"`
	Principal      float64 `json:"principal"`
	Shares         float64 `json:"shares"`
	ShareBasis     string  `json:"shareBasis"`
	CurrentBalance float64 `json:"currentBalance"`
	Nav            float64 `json:"nav"`
	NavDate        string  `json:"navDate"`
	Note           string  `json:"note"`
	CreatedAt      int64   `json:"createdAt"`
	UpdatedAt      int64   `json:"updatedAt"`
}

// HoldingInput 新增 / 编辑持仓入参。
type HoldingInput struct {
	Platform       string  `json:"platform"`
	Code           string  `json:"code"`
	Name           string  `json:"name"`
	AssetType      string  `json:"assetType"`
	BuyDate        string  `json:"buyDate"`
	Principal      float64 `json:"principal"`
	Shares         float64 `json:"shares"`
	ShareBasis     string  `json:"shareBasis"`
	CurrentBalance float64 `json:"currentBalance"`
	Nav            float64 `json:"nav"`
	Note           string  `json:"note"`
}

// Snapshot 某日余额快照。
type Snapshot struct {
	ID               int64   `json:"id"`
	HoldingID        int64   `json:"holdingId"`
	Date             string  `json:"date"`
	Balance          float64 `json:"balance"`
	Nav              float64 `json:"nav"`
	DailyProfit      float64 `json:"dailyProfit"`
	CumulativeProfit float64 `json:"cumulativeProfit"`
	Source           string  `json:"source"`
	CreatedAt        int64   `json:"createdAt"`
}

// SnapshotInput 人工补录某日收益的入参。
type SnapshotInput struct {
	Date    string  `json:"date"`
	Balance float64 `json:"balance"`
	Nav     float64 `json:"nav"`
}

// Summary 一笔持仓的实时收益口径。
type Summary struct {
	ID             int64   `json:"id"`
	Platform       string  `json:"platform"`
	Code           string  `json:"code"`
	Name           string  `json:"name"`
	AssetType      string  `json:"assetType"`
	AssetTypeLabel string  `json:"assetTypeLabel"`
	BuyDate        string  `json:"buyDate"`
	Principal      float64 `json:"principal"`
	Shares         float64 `json:"shares"`
	ShareBasis     string  `json:"shareBasis"`
	CurrentBalance float64 `json:"currentBalance"`
	Nav            float64 `json:"nav"`
	NavDate        string  `json:"navDate"`
	DailyProfit    float64 `json:"dailyProfit"`
	TotalProfit    float64 `json:"totalProfit"`
	ProfitRate     float64 `json:"profitRate"`
	AnnualizedRate float64 `json:"annualizedRate"`
	HoldingDays    int     `json:"holdingDays"`
	Note           string  `json:"note"`
	UpdatedAt      int64   `json:"updatedAt"`
}

// Allocation 按资产类型汇总的持仓分布。
type Allocation struct {
	AssetType string  `json:"assetType"`
	Label     string  `json:"label"`
	Balance   float64 `json:"balance"`
	Ratio     float64 `json:"ratio"`
}

// Totals 全部持仓汇总。
type Totals struct {
	Principal      float64 `json:"principal"`
	CurrentBalance float64 `json:"currentBalance"`
	DailyProfit    float64 `json:"dailyProfit"`
	TotalProfit    float64 `json:"totalProfit"`
	ProfitRate     float64 `json:"profitRate"`
}

// DailyProfitPoint 近期每日收益折线数据。
type DailyProfitPoint struct {
	Date   string  `json:"date"`
	Profit float64 `json:"profit"`
}

// Overview 投资管理首页聚合结果。
type Overview struct {
	Holdings   []Summary          `json:"holdings"`
	Totals     Totals             `json:"totals"`
	Allocation []Allocation       `json:"allocation"`
	Daily      []DailyProfitPoint `json:"daily"`
}

// Analysis 从历史快照计算出的结构化指标。
type Analysis struct {
	SampleDays           int      `json:"sampleDays"`
	StartDate            string   `json:"startDate"`
	EndDate              string   `json:"endDate"`
	CumulativeReturn     float64  `json:"cumulativeReturn"`
	AnnualizedVolatility float64  `json:"annualizedVolatility"`
	MaxDrawdown          float64  `json:"maxDrawdown"`
	WinRate              float64  `json:"winRate"`
	BestDayReturn        float64  `json:"bestDayReturn"`
	BestDayDate          string   `json:"bestDayDate"`
	WorstDayReturn       float64  `json:"worstDayReturn"`
	WorstDayDate         string   `json:"worstDayDate"`
	Recent30Return       float64  `json:"recent30Return"`
	CurrentStreak        int      `json:"currentStreak"`
	StreakKind           string   `json:"streakKind"`
	Observations         []string `json:"observations"`
}

// HistoryResult 单笔持仓的历史数据与分析结果。
type HistoryResult struct {
	Holding   Summary    `json:"holding"`
	Snapshots []Snapshot `json:"snapshots"`
	Analysis  Analysis   `json:"analysis"`
}

// RefreshResult 一次自动更新昨日收益的结果。
type RefreshResult struct {
	Updated    int      `json:"updated"`
	Skipped    int      `json:"skipped"`
	LatestDate string   `json:"latestDate"`
	Errors     []string `json:"errors"`
}

// AssetLookup 根据代码查询到的标的基本信息。
type AssetLookup struct {
	Code      string  `json:"code"`
	Name      string  `json:"name"`
	AssetType string  `json:"assetType"`
	Nav       float64 `json:"nav"`
	NavDate   string  `json:"navDate"`
	Source    string  `json:"source"`
}

// Report 一份已持久化的分析报告。
type Report struct {
	ID        int64  `json:"id"`
	HoldingID int64  `json:"holdingId"`
	Kind      string `json:"kind"`
	Title     string `json:"title"`
	Content   string `json:"content"`
	CreatedAt int64  `json:"createdAt"`
}
