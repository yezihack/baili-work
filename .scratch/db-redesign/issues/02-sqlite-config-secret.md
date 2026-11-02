# P1 · SQLite 配置与密钥库（零 CGO，先行）

- **Type:** task
- **Status:** done
- **Blocked by:** 01

## 问题 / 目标

把 AI 设置（非密部分）与加密后的 API Key 从 `config.yaml` 迁到 SQLite；后续日记本也落此库。密钥以 AES-GCM 密文存储，明文不落盘。

## 待办

1. `internal/store`：用 `modernc.org/sqlite` 打开/迁移 DB 文件（置于用户数据目录或项目根，路径由 `trendshift` 同级配置决定，见 spec D4 风格）。
2. 建表：`settings(k,v,updated_at)`、`secrets(name,ciphertext,nonce,updated_at)`、`journal(...)`（预留）。
3. `internal/store/crypto.go`：AES-GCM；`deriveKey()` 返回内置 32 字节静态密钥（D2），定义 `KeyProvider` 接口预留 DPAPI/主密码。
4. App 层 API：
   - `GetAISettings()`：非密字段从 SQLite `settings` 读，apiKey 从 `secrets` 解密后回填。
   - `SaveAISettings(s)`：非密写 `settings`，apiKey 加密写 `secrets`。
   - `GetSettings` / `SaveSettings` 改造：AI 段改走 SQLite；`app/trendshift/log` 仍读 config.yaml。
5. `SettingsView.vue`：调用新 API（接口形态尽量不变）。
6. 单测：AES-GCM 加密往返、迁移幂等、apiKey 落盘为密文（读文件断言非明文）。

## 验收

- API Key 在 SQLite 中存为密文，内存解密后可用。
- `SettingsView` 保存/读取 AI 配置正常。
- 单测全绿；`go build` 无 CGO 依赖此包。

## 实现记录（2026-11-02）

- `internal/store`：纯 Go（modernc.org/sqlite，无 CGO）。`Open(path, kp)` 建表
  settings/secrets/journal；新增 `GetSetting/PutSetting/GetSecret/PutSecret/DeleteSecret`。
- `internal/store/crypto.go`：AES-GCM（HKDF-SHA256 派生 32 字节静态密钥）；`KeyProvider`
  接口 + `StaticKeyProvider`（D2，混淆级）；`Seal`/`decrypt` 未导出。
- `config.go`：`Save()` 不再写 `ai` 段（明文 apiKey 不再落盘）；路径经 `ResolveSQLitePath()`。
- `app.go`：`GetSettings/SaveSettings` 改走 SQLite；`Startup` 先 `migrateAIFromConfig()`
  （首次运行把 config.yaml 的 AI 配置加密迁入 SQLite，无需手动保存）再 `loadAIFromStoreIntoConfig()`。
  store==nil 时降级为只读 config.yaml，且 `SaveSettings` 不再因 store 缺失而阻断
  `AutoRefreshMinutes` 写入 config.yaml（修复 review 发现的 C1 阻断 bug）。
- `cli.go`：`run()` 按 `ResolveSQLitePath()` 打开 store，失败仅告警降级为 nil。
- 单测：`crypto_test.go`（Seal/decrypt 往返、错误密钥/篡改密文失败）、`store_test.go`
  （Open 幂等、apiKey 落盘为密文且不含明文、Secret 增删查、缺失返回 ok=false）。
- 验证：`CGO_ENABLED=0 go build ./internal/... ./cmd/...` + `go vet` + `go test ./internal/store/...` 全绿。
- 路径说明：双击启动时 cwd 是 exe 所在目录，`ResolveSQLitePath()` 默认 `./workbench.db`
  会落在 exe 旁；如需固定位置需在 config.yaml 配 `db.sqlitePath` 绝对路径。
