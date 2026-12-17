# 股票市场重构为独立情报与投研领域包（多源容灾、分层刷新与 AI 投研回溯）

将「投资管理 → 股票市场」从单一的 A 股静态清单升级为集**股市晴雨表、板块轮动与概念题材、7×24 财经快讯与政策解读、全市场清洗选股、页内全宽个股研究台、双模式股票 AI 投研记录与收益回溯**于一体的本地优先投研工作台。新增独立领域包 `internal/stockmarket` 承载全部行情情报、纯 Go 量化计算与个股 AI 投研逻辑，与既有的 `internal/investledger` 共享同一工作台库连接（`~/.bailiwork/baili-work.db`）并受同一 `modules.Invest` 插拔开关控制（见 ADR-0009）。

## Status

accepted

## Context

原有股票市场实现（ADR-0008）落在 `internal/investledger/stockmarket.go`，仅维护 `invest_stock_master` 与 `invest_stock_watchlist` 两张表，提供列表、两层行业 Treemap 与 6 项静态快照字段：

1. **数据源脆弱性**：实测 `push2.eastmoney.com/api/qt/clist/get` 在本地与生产环境频繁断连（`EOF`），无法支撑大盘指数、板块资金流、概念题材、个股 K 线与 F10 财报的实时拉取。
2. **领域边界膨胀风险**：若把晴雨表、快讯流、K 线指标、估值分位与个股 AI 投研全部塞进 `internal/investledger`，会把「用户个人持仓账本」与「公开市场投研情报」混为巨石包，模糊 `invest_reports`（持仓分析报告）与公开标的 AI 研报的语义。
3. **列表噪声与刷新成本**：全量 5900 股底表混杂无行情退市空壳，且缺乏「轻量动态层（秒级）vs 全量底表（按日/手动）」的分层刷新机制。
4. **投研复盘缺口**：一次性 AI 文本输出缺乏结构化决策摘要、分析时刻价格/估值冻结快照与事后收益回溯验证，无法形成可沉淀的投研闭环。

## Decision

### 1. 独立领域包与共享工作台库表结构

- 新增 `internal/stockmarket` 包，保持纯 Go、零 Python/外部运行时依赖；通过 `stockmarket.NewWithDB(st.DB())` 复用工作台库唯一连接，幂等初始化 5 张 `stock_*` 前缀表（与既有表零冲突）：
  - `stock_barometer_history`：按交易日沉淀情绪温度、上证涨跌、两市成交额、涨跌家数与主线板块，支撑近 30 日情绪周期曲线。
  - `stock_policy_digests`：持久化按需 AI「今日盘面与政策复盘」（`daily_policy`）及单条快讯传导链拆解（`single_news`）。
  - `stock_ai_analyses`：持久化个股 AI 深度分析（支持 `quick` / `debate` 模式），冻结分析时刻的股价、涨跌幅、PE、PB 与市场情绪温度，同时保存结构化决策卡 JSON、Markdown 正文与辩论实录。
  - `stock_ai_followups`：持久化针对任意历史个股 AI 研报的多轮追问对话。
  - `stock_kv_cache`：多源行情/估值/财报/快讯分层 TTL 缓存，断网或上游波动时可作为陈旧降级副本返回。
- 既有 `internal/investledger` 仅做轻量增量扩展：`StockRow` 增加实时 SQL 派生的 `InPortfolio` 标记、`StockMarketList` 支持 `hideInactive`（默认过滤 `price <= 0 AND market_cap <= 0` 的无行情退市股），并暴露 `StockMarketBreadthFromCache()` 供 `internal/stockmarket` 毫秒级读取全市场 7 档涨跌分布。
- 装配层（`internal/cli/cli.go` 与 `internal/app/app.go`）在 `mods.Enabled(modules.Invest)` 时初始化并注入 `stockMarket *stockmarket.Service`（通过 `app.WithStockMarket`）；模块禁用或库不可用时保持 `nil`，所有 Wails 方法通过 `requireStockMarket()` 返回明确中文降级提示，遵循 ADR-0009。

### 2. 实测可用的纯 Go 多源直连与主备降级

经当前环境逐一实测 HTTP 200 验证，绕开不稳定的 `push2.eastmoney.com/api/qt/clist/get` 板块接口，所有通道内置有限退避重试、GBK 自动解码、`singleflight` 并发去重与单源失败降级（返回部分数据 + `warnings`，绝不整页报错）：

- **A 股核心指数与全球风向标**：主源腾讯 `qt.gtimg.cn`（上证/深证/创业板/科创50/北证50/沪深300/恒生/恒科/纳指/标普）+ 新浪 `hq.sinajs.cn`（富时 A50/纽约黄金/离岸人民币）；A 股指数备源东财 `push2.eastmoney.com/api/qt/ulist.np/get`。
- **行业与概念板块涨跌及资金流**：新浪 `newSinaHy.php`、`newFLJK.php?param=class` 与 `MoneyFlow.ssl_bkzj_bk`（行业 `fenlei=0`、概念 `fenlei=1`）；成分股下钻行业走本地 `invest_stock_master`，概念走新浪 `Market_Center.getHQNodeData`（短时缓存）。
- **涨跌停 / 炸板 / 跌停池与大盘资金流**：东财 `push2ex.eastmoney.com/getTopic{ZT,ZB,DT}Pool`（盘前/节假日自动按日历最多回溯 7 天寻找最近有效交易日池）+ `push2his.eastmoney.com/api/qt/stock/fflow/daykline/get`。
- **7×24 快讯与个股公告资讯**：新浪 7×24 直播（`zhibo_id=152`）+ 东财 7×24（`np-listapi` 102/103）并发拉取、去重融合，由零 Token 本地规则引擎实时分类（`policy`/`industry`/`company`/`global`/`market`）并关联板块与个股；个股公告与新闻取自东财 `np-anotice-stock` 与 `search-api-web`。
- **个股 K 线、历史估值与 F10 财报**：K 线主源东财 `push2his`（前复权日/周/月），备源腾讯 `web.ifzq.gtimg.cn/appstock/app/fqkline/get`；近 5 年日频估值（`RPT_VALUEANALYSIS_DET`，24h 缓存）、近 8 期 F10 财报（`RPT_F10_FINANCE_MAINFINADATA`，12h 缓存）、概念标签（`RPT_F10_CORETHEME_BOARDTYPE`，24h 缓存）取自东财 `datacenter.eastmoney.com`；个股 20 日主力资金流主源东财 `push2his`、备源新浪 `MoneyFlow.ssl_qsfx_zjlrqs`。
- **本地量化与可解释情绪计算**：MA(5/10/20/60)、MACD(12,26,9)、RSI(14)、BOLL(20,2)、年化波动率、最大回撤、52 周分位、1Y/3Y/5Y PE/PB 历史百分位与同行业中位数对比、相对沪深 300 超额收益与 Beta，以及 5 因子可解释 0–100 情绪温度均在 Go 侧本地确定性计算，不交由大模型估算。

### 3. 智能分层自动刷新

- **轻量动态层**（晴雨表 / 板块 / 7×24 快讯）：进页即时加载并做短周期缓存防抖；提供「盘中自动刷新」开关，仅在交易时段（`Asia/Shanghai` 周一至周五 `09:15–15:05`）、当前标签页激活且未进入个股研究台时按 60 秒轮询，休市与后台标签自动暂停。
- **全量底表层**（约 5900 只 A 股 `invest_stock_master`）：保留 ADR-0008 的东财 + 新浪主备手动刷新，首次进页若底表为空或非当日则在后台异步静默补齐，不阻塞首屏晴雨表与快讯渲染；选股默认启用 `hideInactive=true` 过滤退市无行情标的。

### 4. 双模式个股 AI 投研、政策解读与价格快照回溯

- 复用工作台全局 `internal/ai.Router`（多模型轮询与限速冷却），不另建 AI 配置。
- **双模式研报**：
  - `quick`（单次调用）：汇总实时盘口、本地量化指标、历史估值分位、财报、20 日资金流、大盘晴雨表与近期公告快讯，输出 `decision-json` 结构化决策卡 + 6 段证据分层研报（`[事实]/[推断]/[假设]` + 固定免责声明）；解析器对小模型 JSON 瑕疵宽容降级，不丢弃正文。
  - `debate`（多空辩论深度版）：3 步流水线（多头基本面技术面陈述 → 空头风控反证 → 投委会终审裁决），Wails 绑定层按 `max(aiTimeout*3, 3m)` 设定超时，并通过 `wailsruntime.EventsEmit(ctx, "stock:ai-progress", ...)` 实时推送阶段进度，辩论过程落库 `debate_log` 供折叠查阅。
- **收益回溯验证**：保存分析时冻结 `price_at_analysis`、`change_at_analysis`、`pe_at_analysis`、`pb_at_analysis`、`sentiment_at_time`；查询历史列表或详情时结合最新价动态回算 `currentPrice` 与 `returnSincePct`（分析后至今涨跌幅），让历史研报可客观回溯验证。
- **多轮追问与政策复盘**：支持对任意历史个股研报发起持久化追问（`stock_ai_followups`），以及按需生成当日政策复盘或单条快讯传导链拆解（`stock_policy_digests`）。

## Considered Options

- **继续在 `internal/investledger` 内堆砌全部股票情报代码**：改动文件少，但会把持仓账本与公开行情/快讯/技术指标/个股 AI 研报耦合在单一包内，测试与演进成本急剧上升 → 否决；拆出独立领域包 `internal/stockmarket`，只通过共享 `*sql.DB` 只读联查持仓与底表。
- **引入 Python（akshare / TradingAgents）子进程作为数据与分析引擎**：生态现成，但违背 Baili-work 单二进制、零外部运行时依赖的桌面架构原则（与 ADR-0001、ADR-0008 同理）→ 否决；全部数据源抓取、指标计算与多步 AI 编排均用纯 Go 实现。
- **把个股 AI 研报合并写入 `invest_reports` 表**：可复用旧表，但 `invest_reports` 强绑定 `holding_id`（用户个人持仓）且无价格/估值冻结快照与结构化决策卡字段，混用会污染持仓报告列表 → 否决；新建 `stock_ai_analyses` / `stock_ai_followups`，与持仓分析报告严格分界。
- **依赖 `push2.eastmoney.com/api/qt/clist/get` 作为板块与全市场实时源**：接口字段全，但在当前网络下持续出现 `EOF` 断连 → 否决；板块与资金流改以新浪直连为主，K 线/估值/财报/涨停池使用实测稳定的 `push2his` / `push2ex` / `datacenter` 与腾讯备源。

## Consequences

- `internal/stockmarket` 成为股票市场全景情报与个股 AI 投研的唯一后端真相源；`internal/investledger` 专注持仓账本与全量 A 股底表维护（ADR-0008 的全量底表刷新与新浪降级逻辑继续生效，仍为 `accepted`）。
- 仪表盘新增「股市晴雨表」紧凑只读卡，持仓管理页与股票市场个股研究台实现轻量双向跳转；两者均受 `modules.Invest` 开关统一控制，关闭投资管理模块后入口与后端服务同步停用/卸载。
- 公开免费行情接口仍存在上游限流或字段变更风险：通过多源降级、本地 `stock_kv_cache` 陈旧副本与响应 `warnings` 字段保证可用性，并以 `httptest` 单元测试与本地量化单测锁定解析与计算正确性。
- 新增 `App` 导出方法后需同步更新 `frontend/wailsjs/go/app/App.js`、`App.d.ts` 与 `models.ts`；前端按需注册 ECharts `CandlestickChart` 与 `DataZoomComponent`，维持既有性能门禁。
- 同步更新 `GLOSSARY.md`：扩展「股票市场」「行业」术语定义，新增「概念题材」「股市晴雨表」「个股研究台」「股票 AI 投研记录」，明确区分股票 AI 投研记录（`stock_ai_analyses`）与持仓分析报告（`invest_reports`）。
