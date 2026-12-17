# 第三方项目、数据来源与开源许可声明（Third-Party Notices）

本项目 **百里觅码工作台（Bailiwork）** 的自研源代码采用 [Apache License 2.0](./LICENSE) 开源（`Copyright 2026 百里觅码 (yezihack)`，归属声明见 [NOTICE](./NOTICE)，免责声明见 [DISCLAIMER.md](./DISCLAIMER.md)）。

> **重要边界声明**：Apache License 2.0 **仅适用于本仓库中由本项目作者原创编写的代码与文档**，**不覆盖**下文列出的任何第三方公开数据、网站内容、音频流媒体、服务接口或开源依赖。使用、二次开发或再分发本项目时，请同时保留 [NOTICE](./NOTICE) 并遵守各第三方项目的开源协议及各在线服务的条款要求。

---

## 一、灵感借鉴与参考项目

| 项目 | 地址 | 协议与版权 | 本项目中的参考方式与合规说明 |
| --- | --- | --- | --- |
| **健康办公助手（Health Reminder）** | https://github.com/kaima2022/Health-reminder | **MIT License**<br>`Copyright (c) 2025 健康办公助手项目组` | 本项目「健康管理」模块（`internal/health/`、`frontend/src/views/Health*`）的产品理念、多任务排程、全屏强制休息与严格模式、空闲检测自动重置、媒体处理、最大推迟次数及多提示音等交互设计深受该项目启发。原项目基于 Rust + Tauri，本项目基于 Go + Wails + Vue 3 完全独立从零实现，内置提示音为纯数学 PCM 合成，未复制原项目源码或二进制资源。在此正式致谢并保留原项目 MIT 版权说明。 |
| **NeteaseCloudMusicApiEnhanced** | https://github.com/NeteaseCloudMusicApiEnhanced/api-enhanced | MIT License | 仅在 [ADR-0003](./docs/adr/0003-go-direct-netease-api.md) 架构选型阶段作为接口能力参考，未引入其源码或 Node.js 运行时。 |

### Health Reminder 原项目许可证声明

```text
MIT License

Copyright (c) 2025 健康办公助手项目组

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.
```

---

## 二、外部数据来源与第三方服务

以下服务均在**用户本机运行时按需直连访问**，本仓库不打包、不托管、不镜像其原始数据，也不提供对外公共转发接口。

### 1. AIHOT（AI 资讯、日报/周报/月报、热点事件与额度重置监控）

- **来源网址**：https://aihot.news/
- **接口规范**：https://aihot.news/openapi-v1.json（AIHOT Public API v2.0.0）
- **使用条款**：https://aihot.news/terms（运营主体：北京虚实空际文化科技有限公司，联系：`agent@virxact.com`）
- **对应模块**：`internal/ainews/`、`frontend/src/views/AINews*`、`DashboardAINewsCard`
- **条款要点与本项目合规措施**：
  - **免费范围**：个人非商业使用、公益非商业使用、组织内部使用免费，匿名只读。
  - **严格禁止未经书面授权的对外商业用途**：任何对外商业产品、付费服务、客户交付、API 代理、数据转售、公开镜像、批量公开再分发，或用于外部模型训练、微调、评测、RAG 与问答产品，**必须提前向 AIHOT 取得书面授权**；**仅标注「数据来源：AIHOT」本身不构成对外商业授权**。
  - **技术与署名义务**：客户端严格携带 `Accept-Encoding: gzip`，遵守 `Cache-Control`（`s-maxage` / `max-age`）与 `ETag` / `If-None-Match` 条件缓存，合并并发请求并尊重 429 / 503 / 566 / 567 限流冷静期；界面保留「数据来源：AIHOT」可点击入口，并在单条资讯中同时保留原始信源链接与 AIHOT 规范链接（`links.original` / `links.aihot`）。
  - **合规边界**：本项目 AI 新闻模块**仅供个人本地非商业或内部阅读使用**；若基于本项目进行对外商业分发或搭建公共服务，须先取得 AIHOT 书面授权，或通过模块开关移除/禁用该模块。

### 2. TrendShift（GitHub 开源趋势多周期榜单）

- **来源网址**：https://trendshift.io/（创建者：Julian Li）
- **使用条款**：https://trendshift.io/tos ｜ 隐私政策：https://trendshift.io/privacy-policy
- **对应模块**：`internal/collector/`、`internal/trendshift/`、`internal/trendstore/`、`frontend/src/views/TrendListView.vue`、`TrendAtlasView.vue`
- **条款要点与本项目合规措施**：
  - 仓库基础信息来自 GitHub 公开数据，但 **TrendShift 的排名算法、趋势分析、榜单编排与呈现属于 TrendShift 的知识产权**；TrendShift 与 GitHub 无隶属关系。
  - 禁止干扰站点正常运行，禁止未经书面许可对外再分发、转售或公开批量复刻原始榜单数据。
  - 本项目仅在用户本机低频访问 `robots.txt` 允许的公开榜单页面（不触及 `/api/`、`/apikeys/`、`/admin/` 等受限路径），相邻请求之间设置节流间隔，快照仅存用户本机 SQLite 供个人检索与历史对比，界面显式标注来源并提供直达原站与原 GitHub 仓库的链接。
  - **合规边界**：本功能**仅供个人本地浏览与研究**，请勿将采集的原始快照对外公开镜像、打包再分发或用于商业数据服务。

### 3. zread.ai（GitHub 仓库 AI 解读速览）

- **来源网址**：https://zread.ai/（智谱 AI / Z.AI）
- **对应模块**：`internal/app/zread.go`、`frontend/src/views/TrendListView.vue`、`TrendAtlasView.vue`
- **条款要点与本项目合规措施**：
  - `zread.ai/robots.txt` 声明 `Content-Signal: search=yes,ai-train=no,use=reference`（允许索引/参考摘录，禁止用于 AI 模型训练）。
  - 本项目仅在用户点击具体仓库详情时按需实时拉取少量概览要点，**不落盘持久化、不用于 AI 训练**，并在界面标注来源与「在 zread.ai 阅读全文」原站跳转链接。

### 4. 诗泉 — 中国古诗词 API（chinese-poetry-api）

- **在线服务**：https://poetry.palemoky.com/
- **开源项目**：https://github.com/palemoky/chinese-poetry-api（服务端代码协议：**GPL-3.0**）
- **底层数据集**：https://github.com/chinese-poetry/chinese-poetry（中国古典诗词公有领域整理项目，仓库 MIT）
- **对应模块**：`internal/poetry/poetry.go`、`frontend/src/components/baili-work/PoemCard.vue`
- **合规说明**：
  - 本项目**未复制、未链接、未嵌入** `chinese-poetry-api` 的任何源代码或数据库文件，仅通过标准 HTTP GET 低频调用公开接口 `https://poetry.palemoky.com/api/poems/random?lang=zh-Hans`（页面挂载取一首、手动「换一首」才再次请求），不构成 GPL-3.0 衍生作品。
  - 界面展开全诗时已标明 `poetry.palemoky.com`，并请遵守服务端内置 IP 限流规则，避免高频并发请求。

### 5. GitHub REST API

- **来源网址**：https://api.github.com/ ｜ 条款：https://docs.github.com/site-policy/github-terms/github-terms-of-service
- **对应模块**：`internal/favorites/fetch.go`
- **合规说明**：仅在用户手动按仓库地址添加收藏且本地无元数据时，按需查询公开仓库元信息，严格遵守未认证速率限制（60 次/小时）与 `X-RateLimit-Remaining` 退避规则。所有上榜及收藏开源仓库的著作权与许可证均归各自维护者所有。

### 6. A 股与基金公开行情及财经资讯（东方财富 / 天天基金 / 新浪财经 / 腾讯财经）

- **涉及数据源**：
  - **东方财富 / 天天基金**：`eastmoney.com`、`1234567.com.cn`
  - **新浪财经**：`sinajs.cn`、`finance.sina.com.cn`、`zhibo.sina.com.cn`
  - **腾讯财经**：`gtimg.cn`
- **对应模块**：`internal/investledger/`、`internal/stockmarket/`
- **合规边界与免责声明**：
  - 上述接口为第三方金融门户公开 Web 行情/公告/快讯端点，原始行情、财报与资讯版权归各数据源方及相应证券交易所所有。
  - 本项目采用本地缓存、交易时段按需低频刷新与错误退避机制，**仅供个人本地查看与学习研究，严禁用于商业行情再分发、付费资讯终端或高频抓取**。
  - **投资免责声明**：行情数据、技术指标及 AI 投研分析内容可能存在延迟、缺失或误差，**仅供参考，不构成任何证券买卖或投资建议**。

### 7. 网易云音乐接口（经 `chaunsin/netease-cloud-music`）

- **来源服务**：https://music.163.com/
- **Go 封装库**：https://github.com/chaunsin/netease-cloud-music（v0.8.1，许可证文件为 **MIT License**，`Copyright (c) 2024 chaunsin`）
- **对应模块**：`internal/music/netease/`、`internal/music/streamproxy/`（设计决策见 [ADR-0003](./docs/adr/0003-go-direct-netease-api.md)）
- **重要合规警示**：
  - 上游库作者在 `README.md` 中明确声明：**「本项目仅供个人学习使用，切勿用于商业用途或非法用途！使用本项目遇到封号等问题概不负责，如有侵权请联系删除」**。
  - 音乐音频、歌词、封面及相关服务接口受网易云音乐服务条款与音乐著作权保护。本项目仅在用户自主扫码登录本人账号后提供本地在线播放与局域网 DLNA 投屏，**不提供音频离线下载、不绕过 VIP/版权限制、不二次分发音频内容**。
  - **合规红线**：音乐模块**严格限于个人学习研究与自用，严禁用于任何商业用途或公开分发付费服务**；如对公开发布存在合规顾虑，可通过模块开关（`internal/modules`）或裁剪构建禁用音乐模块。

### 8. IP 地理位置定位与日出日落计算（自动昼夜主题）

- **IP 定位服务**：
  - **ipwho.is**（https://ipwho.is/ / https://ipwho.org/）：免费额度允许常规使用，遵守合理使用政策。
  - **ipapi.co**（https://ipapi.co/）：备用源；免费额度仅限低频评估/轻量使用（上游含 DB-IP CC BY 4.0 数据），超出额度或商业高频使用需遵守其付费条款。
- **太阳位置算法**：NOAA（美国国家海洋和大气管理局）公开简化太阳位置算法（美国联邦政府公有领域公式），由本项目纯数学实现于 `internal/themeauto/themeauto.go`。
- **隐私说明**：仅请求客户端出口 IP 对应的粗略经纬度并本地缓存，不发送任何用户身份或本地数据；离线自动降级为本地时区估算。

### 9. 用户自配 AI 模型接口

- **对应模块**：`internal/ai/`
- **说明**：本项目仅内置 OpenAI / Anthropic / Gemini 兼容协议客户端与官方默认端点常量，不内嵌、不代理任何第三方 API Key；用户自行配置模型地址与密钥，并自行遵守对应模型服务商的使用条款。

### 10. 构建与打包工具（不进入运行时代码）

- **Inno Setup 6**（https://github.com/jrsoftware/issrc ，Inno Setup License）及其简体中文语言文件 `ChineseSimplified.isl`：仅用于 CI 构建 Windows 安装包（`.github/workflows/build.yml`、`build/installer.iss`）。

---

## 三、开源代码依赖与许可审查

经对 `go.mod` 全部实际编译链接模块及 `frontend/package.json` 全部生产依赖逐一核查：**本项目所有编译打包进最终产物的第三方开源依赖均为宽松许可（MIT / Apache-2.0 / BSD-2-Clause / BSD-3-Clause / Public Domain），不含 GPL / LGPL / AGPL / MPL 传染性协议组件**。

### Go 直接依赖（`go.mod`）

| 模块 | 版本 | 许可证 | 版权归属 / 备注 |
| --- | --- | --- | --- |
| `github.com/wailsapp/wails/v2` | v2.16.0 | MIT | Copyright (c) 2018-Present Lea Anthony |
| `github.com/spf13/cobra` | v1.10.2 | Apache-2.0 | The Cobra Authors |
| `github.com/spf13/viper` | v1.21.0 | MIT | Copyright (c) 2014 Steve Francia |
| `github.com/rs/zerolog` | v1.35.1 | MIT | Copyright (c) 2017 Olivier Poitrey |
| `github.com/samber/lo` | v1.49.1 | MIT | Copyright (c) 2022-2025 Samuel Berthe |
| `github.com/getlantern/systray` | v1.2.2 | Apache-2.0 | Lantern / getlantern contributors |
| `github.com/chaunsin/netease-cloud-music` | v0.8.1 | MIT | Copyright (c) 2024 chaunsin（作者声明仅供个人学习，切勿商用） |
| `modernc.org/sqlite` | v1.61.1 | BSD-3-Clause | Copyright (c) 2017 The Sqlite Authors；底层 SQLite 为 Public Domain |
| `golang.org/x/sys` | v0.49.0 | BSD-3-Clause | Copyright (c) 2009 The Go Authors |
| `golang.org/x/text` | v0.43.0 | BSD-3-Clause | Copyright (c) 2009 The Go Authors |
| `gopkg.in/yaml.v3` | v3.0.1 | MIT & Apache-2.0 | Kirill Simonov (MIT) & Canonical Ltd. (Apache-2.0) |

### 前端生产依赖（`frontend/package.json`）

| 包名 | 版本范围 | 许可证 | 版权归属 |
| --- | --- | --- | --- |
| `vue` | ^3.5.13 | MIT | Copyright (c) 2018-present, Yuxi (Evan) You |
| `pinia` | ^2.3.1 | MIT | Copyright (c) 2019-present Eduardo San Martin Morote |
| `element-plus` | ^2.9.3 | MIT | Copyright (c) 2020-PRESENT Element Plus |
| `@element-plus/icons-vue` | ^2.3.1 | MIT | Copyright (c) 2020-PRESENT Element Plus |
| `echarts` | ^6.1.0 | Apache-2.0 | Copyright 2017-2026 The Apache Software Foundation |
| `markdown-it` | ^15.0.3 | MIT | Copyright (c) 2014 Vitaly Puzrin, Alex Kocharin |
| `lunar-javascript` | ^1.7.8 | MIT | Copyright (c) 2018 6tail |

> 前端开发/构建期工具（Vite、TypeScript、TailwindCSS、PostCSS、Autoprefixer 等）均为 MIT / Apache-2.0 / ISC / BSD / 0BSD / PSF-2.0；其中 `caniuse-lite`（CC-BY-4.0）仅在构建期由 Autoprefixer 查询浏览器前缀，不打包进最终运行时产物。

---

## 四、上游 Apache-2.0 NOTICE 归属摘录

根据 Apache License 2.0 第 4(d) 条，随本项目保留以下上游 `NOTICE` 声明：

### Apache ECharts

```text
Apache ECharts
Copyright 2017-2026 The Apache Software Foundation

This product includes software developed at
The Apache Software Foundation (https://www.apache.org/).
```

### gopkg.in/yaml.v3 · go.yaml.in/yaml/v3 · go.yaml.in/yaml/v4

```text
Copyright 2006-2010 Kirill Simonov (libyaml ported files, MIT License)
Copyright 2011-2019 Canonical Ltd. (Apache License, Version 2.0)
Copyright 2025 The go-yaml Project Contributors (Apache License, Version 2.0)
```

### modernc.org/sqlite

- 底层 SQLite 引擎代码处于公有领域（Public Domain）。
- `modernc.org/sqlite` 及其转译的运行时组件遵循 BSD-3-Clause / BSD-2-Clause / MIT（详见上游仓库 `LICENSE-3RD-PARTY.md`）。

---

## 五、图标、字体与音频资产说明

- **品牌图标**：`build/appicon.png`、`build/windows/icon.ico`、`frontend/src/assets/images/bl-work-mark.svg` 为本项目原创矢量与位图资产；界面常规图标来自 `@element-plus/icons-vue`（MIT）与极少量原创内联 SVG。
- **字体**：前端不加载任何外网字体 CDN，也不嵌入第三方商业字体文件，全部使用操作系统原生本地字体栈（`Segoe UI Variable`、`PingFang SC`、`Microsoft YaHei UI` 等），无字体版权风险。
- **提示音**：健康管理模块内置 3 款提示音（清泉风铃 / 空灵颂钵 / 轻快双音）由 `internal/health/sound.go` 通过纯数学正弦波公式实时合成 PCM WAV，不嵌入任何第三方音频素材。

---

## 六、侵权反馈与处理

本项目尊重所有开源作者与数据服务提供方的合法权益。如任何权利人认为本项目的引用、接口对接或标注存在疏漏或不妥，请通过 [findhtop@163.com](mailto:findhtop@163.com) 或 [GitHub Issues](https://github.com/yezihack/baili-work/issues) 联系项目维护者（个人主页：https://7778880.xyz ），我们将在核实后第一时间更正或下线相关模块。
