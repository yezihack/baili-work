# 百里觅码工作台 UI / 交互 / 性能重构决策日志（Overnight Contract）

记录过夜契约执行过程中的关键工程假设、权衡与基线数据，供事后抽检。

## 0. 重构前实测基线（2026-12-15）
- `npm run typecheck`: PASS
- `npm test`: 63 / 63 PASS
- `go vet ./... && go test ./...`: ALL PASS
- `node scripts/check-conventions.mjs`: OK (9 ADRs, 4 check-in stages)
- `modern-web-guidance legacy-scan frontend/src`: 22 findings（`customize-scrollbar-color-and-thickness` x6、`dynamic-sibling-animations` x1、`ime-safe-enter-submit` x1、`js/copying-array-methods` x14）
- `npm run build` 产物基线：
  - `index.html`: 2.39 kB（含 3 条 Google Fonts 外链）
  - `assets/index-*.css`: **575.61 kB**（gzip 82.64 kB）
  - `assets/index-*.js`: **2,147.65 kB**（gzip 715.64 kB，触发 >1500 kB 告警）
  - `assets/echarts-*.js`: 708.76 kB（gzip 240.64 kB，首屏同步加载）

## 1. 过夜契约自主推进决策
1. **Step 0 原型放行**：按用户要求以 Poteto Overnight Contract（`/goal`）连续完成 Step 0 → Phase 1~4，未在 Step 0 停顿等待人工回复；先产出可交互单文件原型 [workbench-redesign-prototype.html](workbench-redesign-prototype.html) 锁定视觉令牌与交互模型，再逐阶段实施真代码并走全量自动门禁 + 实机浏览器双主题截图 Proof。
2. **Element Plus 按需引入实现（零新增依赖）**：遵循 `go-wails-stack` 不擅自引入清单外 npm 包；通过集中式按需插件 `frontend/src/plugins/element-plus.ts` 仅注册仓库实际使用的 33 个组件（去掉 `ElTree`）与 78 个图标，并按需导入组件 CSS（`element-plus/es/components/*/style/css` + `base/style/css` + `theme-chalk/dark/css-vars.css`），兼顾包体瘦身与零新依赖。
3. **字体栈策略**：移除 `index.html` 的 Google Fonts CDN 外链，使用系统高清晰字体栈（Windows 11 `Segoe UI Variable` / `Microsoft YaHei UI` + macOS `PingFang SC` + `Cascadia Mono` / `JetBrains Mono` / `Consolas`）配合全站 `font-variant-numeric: tabular-nums`，实现 0 外网字体阻塞。
4. **LRU `<KeepAlive :max="6">` 与草稿保护**：`ViewContainer.vue` 通过单活动视图动态组件 + `<KeepAlive :max="6">` 按 `tab.key`（经命名包装组件或 `tabKey` 隔离同组件多实例，如 6 个 TrendShift 榜单各自独立缓存）管理生命周期，同时提供 `useTabActive()` 供视图在 `onDeactivated` 时暂停轮询/重绘，并由 `useNotesDraftStore` / `useTodoDraftStore` 保护未保存草稿。
5. **浏览器兼容策略固化**：按已确认方案写入 `AGENTS.md`（常青 Windows WebView2 + 现代桌面浏览器，放行 Baseline Newly Available，关键交互保留 ≤20 行原生降级，零外部 polyfill）。
6. **侧栏拖拽调宽持久化**：持久化到 `localStorage`（`wb-sidebar-width`）并实时同步 `appStore.preferences.sidebarWidth`，避免在改动前端外壳时破坏 Go 侧配置表结构或要求重新生成 Wails 绑定。
7. **TodoView 与大型视图减负**：抽离复用组件/工具函数并应用 `content-visibility: auto` + `contain-intrinsic-size`，在不改变 Go 绑定契约与现有全部单测口径的前提下降低响应式重算与首屏体积。

## 2. 终态实测对比与实机 QA 捕获修复（L1–L3 Proof）
- **产物瘦身对比**：
  - 入口 JS (`index-*.js`)：`2,147.65 kB`（gzip `715.64 kB`）→ **`127.16 kB`（gzip `46.66 kB`）**（**-94.1%**），23 个视图全量拆为按需异步 chunk（`3.9 kB ~ 53.9 kB`），`echarts`（`708.8 kB`）、`lunar`（`292.3 kB`）、`markdown`（`99.8 kB`）按访问按需加载。
  - 首屏 CSS：`575.61 kB`（gzip `82.64 kB`）→ **`270.26 kB`**（`index` `85.39 kB` + 按需 `element-plus` `184.87 kB`，gzip `41.46 kB`，**-53.0%**）。
  - 外网字体请求：3 条 Google Fonts 外链 → **0 条**（浏览器实测 0 外网请求）。
- **Modern Web Guidance 静态复检**：`legacy-scan frontend/src` 由 22 项真实遗留收敛至 **0 项真实违规**（唯一匹配项 `TodoView.vue:748` 已通过 `isImeComposing(e)` + 全局快捷键守卫，命中 `dropWhen` 豁免）。
- **L3 实机浏览器 QA 捕获并闭环修复的 4 项运行期缺陷**：
  1. `TodoFocusCard.vue` 多根节点导致侧栏折叠 56px 时 `v-show` 未生效 → 改为显式 `:hidden` prop（同时保留 `<TodoFocusPrompt />` 常驻），并在 `scripts/check-conventions.mjs` 固化永久护栏。
  2. 折叠态 `[popover]` 子菜单 `margin: 0` 覆盖导致贴近侧栏右缘 → 改为 `margin: 0 0 0 14px`，实测落位 `x = 59.67 >= 56` 零重叠。
  3. 懒加载与多标签切换偶发 `ResizeObserver loop completed with undelivered notifications.` → 在 `EChart.vue`、`TabBar.vue`、`GpuMonitorView.vue`、`ProcessMonitorView.vue`、`PortListView.vue` 统一改为 `requestAnimationFrame` 合批调度，复测控制台报错归零。
  4. 浏览器预览模式下打开 `基础设置` 触发 `window.go.app` 未定义提示 → 在 `api/backend.ts` 补齐 `getSettings` / `getAIModelStatus` / `musicLoginState` 预览降级，复测 0 报错。

