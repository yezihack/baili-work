// Package stockmarket 提供 A 股晴雨表、板块轮动与资金流、7x24 快讯与政策解读、
// 全宽个股研究台（K 线技术指标 + 历史估值分位 + F10 财报）以及双模式 AI 投研能力。
// 复用工作台库共享 *sql.DB，零 Python / 外部运行时依赖。
package stockmarket

// IndexQuote 单个国内外核心指数或风向标报价。
type IndexQuote struct {
	Code      string  `json:"code"`
	Symbol    string  `json:"symbol"`
	Name      string  `json:"name"`
	Region    string  `json:"region"` // cn | global
	Price     float64 `json:"price"`
	PrevClose float64 `json:"prevClose"`
	Change    float64 `json:"change"`
	ChangePct float64 `json:"changePct"`
	Amount    float64 `json:"amount"`
	Amplitude float64 `json:"amplitude"`
	UpdatedAt string  `json:"updatedAt"`
}

// DistributionBucket 7 档涨跌分布直方图的单个区间桶，Key 与选股 moveTier 一一对应。
type DistributionBucket struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	Count int    `json:"count"`
}

// MarketBreadth 市场宽度、涨跌停/炸板、成交额与大盘主力资金流汇总。
type MarketBreadth struct {
	ActiveCount      int                  `json:"activeCount"`
	UpCount          int                  `json:"upCount"`
	DownCount        int                  `json:"downCount"`
	FlatCount        int                  `json:"flatCount"`
	LimitUpCount     int                  `json:"ztCount"`
	LimitDownCount   int                  `json:"dtCount"`
	BrokenBoardCount int                  `json:"zbCount"`
	BrokenBoardRate  float64              `json:"zbRate"` // 0-100 百分比
	PoolDate         string               `json:"poolDate"`
	Distribution     []DistributionBucket `json:"distribution"`
	TotalAmount      float64              `json:"totalAmount"`      // 人民币元
	PrevTotalAmount  float64              `json:"prevTotalAmount"`  // 上一交易日成交额
	AmountDeltaRatio float64              `json:"amountDeltaRatio"` // 较前日放缩量百分比
	MainNetInflow    float64              `json:"mainNetInflow"`    // 沪深两市当日主力净流入（元）
	MarketFlows      []CapitalFlowDay     `json:"marketFlows"`
}

// SentimentFactor 情绪温度计的单项加权因子。
type SentimentFactor struct {
	Key    string  `json:"key"`
	Label  string  `json:"label"`
	Score  float64 `json:"score"`  // 0-100
	Weight float64 `json:"weight"` // 0-1
	Detail string  `json:"detail"`
}

// SentimentScore 0-100 可解释股市情绪温度。
type SentimentScore struct {
	Score    float64           `json:"score"`
	Level    string            `json:"level"`    // 冰点 | 谨慎 | 震荡 | 偏暖 | 过热
	LevelKey string            `json:"levelKey"` // freezing | cautious | neutral | warm | overheated
	Summary  string            `json:"summary"`
	Factors  []SentimentFactor `json:"factors"`
}

// LimitUpStock 涨停连板天梯条目。
type LimitUpStock struct {
	Code           string  `json:"code"`
	Name           string  `json:"name"`
	Industry       string  `json:"industry"`
	Price          float64 `json:"price"`
	ChangePct      float64 `json:"changePct"`
	ContinuousDays int     `json:"continuousDays"`
	OpenCount      int     `json:"openCount"`
	FirstSealTime  string  `json:"firstSealTime"`
	SealAmount     float64 `json:"sealAmount"`
	Turnover       float64 `json:"turnover"`
	Amount         float64 `json:"amount"`
}

// BarometerHistoryPoint 落库的每日股市晴雨表历史点（近 30 日情绪周期）。
type BarometerHistoryPoint struct {
	TradeDate      string   `json:"tradeDate"`
	Sentiment      float64  `json:"sentiment"`
	SHChangePct    float64  `json:"shChangePct"`
	TotalAmount    float64  `json:"totalAmount"`
	UpCount        int      `json:"upCount"`
	DownCount      int      `json:"downCount"`
	UpDownRatio    float64  `json:"upDownRatio"` // 0-100 百分比
	LimitUpCount   int      `json:"ztCount"`
	LimitDownCount int      `json:"dtCount"`
	LeadSectors    []string `json:"leadSectors"`
	UpdatedAt      int64    `json:"updatedAt"`
}

// MarketBarometer 股市晴雨表全量快照。
type MarketBarometer struct {
	TradeDate        string                  `json:"tradeDate"`
	Indices          []IndexQuote            `json:"indices"`
	GlobalIndices    []IndexQuote            `json:"globalIndices"`
	Breadth          MarketBreadth           `json:"breadth"`
	Sentiment        SentimentScore          `json:"sentiment"`
	LimitUpLadder    []LimitUpStock          `json:"limitUpLadder"`
	LeadIndustries   []SectorItem            `json:"leadIndustries"`
	LagIndustries    []SectorItem            `json:"lagIndustries"`
	LeadConcepts     []SectorItem            `json:"leadConcepts"`
	TopInflowSectors []SectorItem            `json:"topInflowSectors"`
	History          []BarometerHistoryPoint `json:"history"`
	IsTradingSession bool                    `json:"isTradingSession"`
	FetchedAt        int64                   `json:"fetchedAt"`
	Sources          []string                `json:"sources"`
	Warnings         []string                `json:"warnings"`
}

// SectorItem 行业板块或概念题材条目（涨跌 + 主力资金流 + 领涨股）。
type SectorItem struct {
	Code           string  `json:"code"`
	Name           string  `json:"name"`
	Type           string  `json:"type"` // industry | concept
	StockCount     int     `json:"stockCount"`
	ChangePct      float64 `json:"changePct"`
	Amount         float64 `json:"amount"`
	Turnover       float64 `json:"turnover"`
	NetInflow      float64 `json:"netInflow"`
	NetInflowRatio float64 `json:"netInflowRatio"`
	LeadCode       string  `json:"leadCode"`
	LeadName       string  `json:"leadName"`
	LeadChangePct  float64 `json:"leadChangePct"`
}

// SectorOverview 行业与概念板块聚合视图。
type SectorOverview struct {
	Industries []SectorItem `json:"industries"`
	Concepts   []SectorItem `json:"concepts"`
	FetchedAt  int64        `json:"fetchedAt"`
	Sources    []string     `json:"sources"`
	Warnings   []string     `json:"warnings"`
}

// NewsStockRef 快讯或政策解读关联的股票简称与代码。
type NewsStockRef struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

// NewsItem 7x24 财经快讯条目（含本地零消耗规则分类与板块/个股关联）。
type NewsItem struct {
	ID             string         `json:"id"`
	Source         string         `json:"source"` // sina | eastmoney
	PublishedAt    int64          `json:"publishedAt"`
	TimeText       string         `json:"timeText"`
	Title          string         `json:"title"`
	Summary        string         `json:"summary"`
	Importance     string         `json:"importance"` // normal | highlight
	Category       string         `json:"category"`   // policy | industry | company | global | market
	RelatedSectors []string       `json:"relatedSectors"`
	RelatedStocks  []NewsStockRef `json:"relatedStocks"`
	URL            string         `json:"url"`
}

// NewsFeedResult 7x24 快讯流结果。
type NewsFeedResult struct {
	Items     []NewsItem `json:"items"`
	Total     int        `json:"total"`
	FetchedAt int64      `json:"fetchedAt"`
	Sources   []string   `json:"sources"`
	Warnings  []string   `json:"warnings"`
}

// PolicyImpactItem AI 拆解的单条政策/新闻行业传导影响。
type PolicyImpactItem struct {
	Event          string         `json:"event"`
	Direction      string         `json:"direction"` // bullish | bearish | neutral
	Sector         string         `json:"sector"`
	Logic          string         `json:"logic"`
	Stocks         []NewsStockRef `json:"stocks"`
	Sustainability string         `json:"sustainability"` // 短线事件 | 中期催化 | 长期主线
}

// PolicyDigest 持久化的 AI 每日政策复盘或单条快讯传导拆解记录。
type PolicyDigest struct {
	ID        int64              `json:"id"`
	Kind      string             `json:"kind"` // daily_policy | single_news
	Title     string             `json:"title"`
	SourceRef string             `json:"sourceRef"`
	Impacts   []PolicyImpactItem `json:"impacts"`
	Content   string             `json:"content"`
	ModelName string             `json:"modelName"`
	CreatedAt int64              `json:"createdAt"`
}

// StockRealtimeQuote 单只 A 股实时盘口快照。
type StockRealtimeQuote struct {
	Code        string  `json:"code"`
	Name        string  `json:"name"`
	Exchange    string  `json:"exchange"`
	Board       string  `json:"board"`
	SecID       string  `json:"secId"`
	Industry    string  `json:"industry"`
	Price       float64 `json:"price"`
	PrevClose   float64 `json:"prevClose"`
	Open        float64 `json:"open"`
	High        float64 `json:"high"`
	Low         float64 `json:"low"`
	Change      float64 `json:"change"`
	ChangePct   float64 `json:"changePct"`
	Volume      float64 `json:"volume"`
	Amount      float64 `json:"amount"`
	Turnover    float64 `json:"turnover"`
	VolumeRatio float64 `json:"volumeRatio"`
	Amplitude   float64 `json:"amplitude"`
	PE          float64 `json:"pe"`
	PB          float64 `json:"pb"`
	MarketCap   float64 `json:"marketCap"`
	FloatCap    float64 `json:"floatCap"`
	LimitUp     float64 `json:"limitUp"`
	LimitDown   float64 `json:"limitDown"`
	High52W     float64 `json:"high52w"`
	Low52W      float64 `json:"low52w"`
	UpdatedAt   string  `json:"updatedAt"`
}

// KLineBar 单根前复权 K 线柱。
type KLineBar struct {
	Date      string  `json:"date"`
	Open      float64 `json:"open"`
	Close     float64 `json:"close"`
	High      float64 `json:"high"`
	Low       float64 `json:"low"`
	Volume    float64 `json:"volume"`
	Amount    float64 `json:"amount"`
	Amplitude float64 `json:"amplitude"`
	ChangePct float64 `json:"changePct"`
	Turnover  float64 `json:"turnover"`
}

// KLineIndicatorSeries 与 KLineBar 等长的技术指标序列，前序预热段为 null 避免折线跌零。
type KLineIndicatorSeries struct {
	MA5       []*float64 `json:"ma5"`
	MA10      []*float64 `json:"ma10"`
	MA20      []*float64 `json:"ma20"`
	MA60      []*float64 `json:"ma60"`
	DIF       []*float64 `json:"dif"`
	DEA       []*float64 `json:"dea"`
	MACDHist  []*float64 `json:"macdHist"`
	RSI14     []*float64 `json:"rsi14"`
	BollUpper []*float64 `json:"bollUpper"`
	BollMid   []*float64 `json:"bollMid"`
	BollLower []*float64 `json:"bollLower"`
}

// TechnicalSnapshot 本地纯 Go 计算的技术面与风险相对收益快照。
type TechnicalSnapshot struct {
	MA5              float64              `json:"ma5"`
	MA10             float64              `json:"ma10"`
	MA20             float64              `json:"ma20"`
	MA60             float64              `json:"ma60"`
	MAAlignment      string               `json:"maAlignment"`
	MACDDif          float64              `json:"macdDif"`
	MACDDea          float64              `json:"macdDea"`
	MACDHist         float64              `json:"macdHist"`
	MACDSignal       string               `json:"macdSignal"`
	RSI14            float64              `json:"rsi14"`
	RSIState         string               `json:"rsiState"`
	BollUpper        float64              `json:"bollUpper"`
	BollMid          float64              `json:"bollMid"`
	BollLower        float64              `json:"bollLower"`
	BollPosition     float64              `json:"bollPosition"`
	VolumeRatio      float64              `json:"volumeRatio"`
	Volatility20D    float64              `json:"volatility20d"`
	Volatility60D    float64              `json:"volatility60d"`
	MaxDrawdown1Y    float64              `json:"maxDrawdown1Y"`
	MaxDrawdownStart string               `json:"maxDrawdownStart"`
	MaxDrawdownEnd   string               `json:"maxDrawdownEnd"`
	High52W          float64              `json:"high52w"`
	Low52W           float64              `json:"low52w"`
	Price52WPct      float64              `json:"price52wPct"`
	Return1M         float64              `json:"return1M"`
	Return3M         float64              `json:"return3M"`
	Return6M         float64              `json:"return6M"`
	Return1Y         float64              `json:"return1Y"`
	Excess1M         float64              `json:"excess1M"`
	Excess3M         float64              `json:"excess3M"`
	Excess6M         float64              `json:"excess6M"`
	Excess1Y         float64              `json:"excess1Y"`
	Beta             float64              `json:"beta"`
	Signals          []string             `json:"signals"`
	Series           KLineIndicatorSeries `json:"series"`
}

// ValuationPoint 历史估值曲线采样点。
type ValuationPoint struct {
	Date string  `json:"date"`
	PE   float64 `json:"pe"`
	PB   float64 `json:"pb"`
}

// ValuationLevel 个股 1Y/3Y/5Y PE_TTM 与 PB_MRQ 历史分位及同行业中位数对比。
// 百分位为 -1 表示有效正值样本不足，前端据此显示「样本不足」。
type ValuationLevel struct {
	PETTM             float64          `json:"peTtm"`
	PBMRQ             float64          `json:"pbMrq"`
	PEPct1Y           float64          `json:"pePct1Y"`
	PEPct3Y           float64          `json:"pePct3Y"`
	PEPct5Y           float64          `json:"pePct5Y"`
	PBPct1Y           float64          `json:"pbPct1Y"`
	PBPct3Y           float64          `json:"pbPct3Y"`
	PBPct5Y           float64          `json:"pbPct5Y"`
	PEMedian          float64          `json:"peMedian"`
	PEMin             float64          `json:"peMin"`
	PEMax             float64          `json:"peMax"`
	PBMedian          float64          `json:"pbMedian"`
	PBMin             float64          `json:"pbMin"`
	PBMax             float64          `json:"pbMax"`
	PELevel           string           `json:"peLevel"`
	PBLevel           string           `json:"pbLevel"`
	Level             string           `json:"level"` // 综合水位：低估 | 适中 | 偏高 | 极高 | 数据不足
	IndustryName      string           `json:"industryName"`
	IndustryPEMedian  float64          `json:"industryPeMedian"`
	IndustryPBMedian  float64          `json:"industryPbMedian"`
	IndustryPeerCount int              `json:"industryPeerCount"`
	SampleDays        int              `json:"sampleDays"`
	History           []ValuationPoint `json:"history"`
}

// FinancialPeriod 单期 F10 核心财务指标。
type FinancialPeriod struct {
	ReportDate         string  `json:"reportDate"`
	ReportName         string  `json:"reportName"`
	ReportType         string  `json:"reportType"`
	Revenue            float64 `json:"revenue"`
	RevenueYoY         float64 `json:"revenueYoY"`
	NetProfit          float64 `json:"netProfit"`
	NetProfitYoY       float64 `json:"netProfitYoY"`
	DeductNetProfit    float64 `json:"deductNetProfit"`
	DeductNetProfitYoY float64 `json:"deductNetProfitYoY"`
	ROE                float64 `json:"roe"`
	ROIC               float64 `json:"roic"`
	GrossMargin        float64 `json:"grossMargin"`
	NetMargin          float64 `json:"netMargin"`
	DebtRatio          float64 `json:"debtRatio"`
	CurrentRatio       float64 `json:"currentRatio"`
	EPS                float64 `json:"eps"`
	BPS                float64 `json:"bps"`
	OCFPerShare        float64 `json:"ocfPerShare"`
	CashProfitRatio    float64 `json:"cashProfitRatio"`
}

// CapitalFlowDay 单日主力/超大单/大单/中单/小单资金流。
type CapitalFlowDay struct {
	Date          string  `json:"date"`
	MainNet       float64 `json:"mainNet"`
	SuperLargeNet float64 `json:"superLargeNet"`
	LargeNet      float64 `json:"largeNet"`
	MediumNet     float64 `json:"mediumNet"`
	SmallNet      float64 `json:"smallNet"`
	MainRatio     float64 `json:"mainRatio"`
}

// StockNoticeItem 个股公告。
type StockNoticeItem struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Date     string `json:"date"`
	Category string `json:"category"`
	URL      string `json:"url"`
}

// StockNewsItem 个股关联新闻。
type StockNewsItem struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Summary string `json:"summary"`
	Date    string `json:"date"`
	Source  string `json:"source"`
	URL     string `json:"url"`
}

// StockDeepProfile 全宽个股研究台聚合数据。
type StockDeepProfile struct {
	Code        string             `json:"code"`
	Name        string             `json:"name"`
	Industry    string             `json:"industry"`
	Period      string             `json:"period"` // day | week | month
	Quote       StockRealtimeQuote `json:"quote"`
	Concepts    []string           `json:"concepts"`
	InPortfolio bool               `json:"inPortfolio"`
	HoldingID   int64              `json:"holdingId"`
	Watched     bool               `json:"watched"`
	KLine       []KLineBar         `json:"kline"`
	Technical   TechnicalSnapshot  `json:"technical"`
	Valuation   ValuationLevel     `json:"valuation"`
	Financials  []FinancialPeriod  `json:"financials"`
	CapitalFlow []CapitalFlowDay   `json:"capitalFlow"`
	Notices     []StockNoticeItem  `json:"notices"`
	News        []StockNewsItem    `json:"news"`
	FetchedAt   int64              `json:"fetchedAt"`
	Warnings    []string           `json:"warnings"`
}

// AIDecisionCard 顶部结构化投研决策仪摘要卡。
type AIDecisionCard struct {
	Score            int       `json:"score"`
	Rating           string    `json:"rating"` // 偏多观察 | 中性震荡 | 谨慎防守 | 风险预警
	Trend            string    `json:"trend"`
	ValuationLevel   string    `json:"valuationLevel"`
	RiskLevel        string    `json:"riskLevel"` // 低 | 中 | 高
	SupportLevels    []float64 `json:"supportLevels"`
	ResistanceLevels []float64 `json:"resistanceLevels"`
	OneLineThesis    string    `json:"oneLineThesis"`
	Catalysts        []string  `json:"catalysts"`
	Risks            []string  `json:"risks"`
}

// StockAIAnalysis 持久化的个股 AI 深度分析记录，带分析时快照与动态收益回溯。
type StockAIAnalysis struct {
	ID               int64          `json:"id"`
	Code             string         `json:"code"`
	Name             string         `json:"name"`
	Mode             string         `json:"mode"` // quick | debate
	ModelName        string         `json:"modelName"`
	Focus            string         `json:"focus"`
	PriceAtAnalysis  float64        `json:"priceAtAnalysis"`
	ChangeAtAnalysis float64        `json:"changeAtAnalysis"`
	PEAtAnalysis     float64        `json:"peAtAnalysis"`
	PBAtAnalysis     float64        `json:"pbAtAnalysis"`
	SentimentAtTime  float64        `json:"sentimentAtTime"`
	Decision         AIDecisionCard `json:"decision"`
	Content          string         `json:"content"`
	DebateLog        string         `json:"debateLog"`
	CreatedAt        int64          `json:"createdAt"`
	CurrentPrice     float64        `json:"currentPrice"`
	ReturnSincePct   float64        `json:"returnSincePct"`
	HasLiveReturn    bool           `json:"hasLiveReturn"`
	FollowupCount    int            `json:"followupCount"`
}

// StockAIFollowup 针对历史个股研报的多轮追问记录。
type StockAIFollowup struct {
	ID         int64  `json:"id"`
	AnalysisID int64  `json:"analysisId"`
	Role       string `json:"role"` // user | assistant
	Content    string `json:"content"`
	ModelName  string `json:"modelName"`
	CreatedAt  int64  `json:"createdAt"`
}

// StockAIAnalysisDetail 单条个股 AI 研报及其全部追问对话。
type StockAIAnalysisDetail struct {
	Analysis  StockAIAnalysis   `json:"analysis"`
	Followups []StockAIFollowup `json:"followups"`
}

// AIProgressEvent AI 分析（尤其多空辩论模式）阶段进度回调载体。
type AIProgressEvent struct {
	Code    string `json:"code"`
	Mode    string `json:"mode"`
	Stage   string `json:"stage"`
	Message string `json:"message"`
	Percent int    `json:"percent"`
}

// ProgressFunc AI 阶段进度回调函数。
type ProgressFunc func(stage, message string, percent int)
