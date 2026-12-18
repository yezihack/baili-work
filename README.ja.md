<h1 align="center">
  <img src="./manual/public/logo.svg" alt="百里ワークベンチ Bailiwork" width="120"><br>
  百里ワークベンチ · Bailiwork
</h1>

<p align="center">
  <a href="https://github.com/yezihack/baili-work/actions/workflows/verify.yml"><img src="https://github.com/yezihack/baili-work/actions/workflows/verify.yml/badge.svg" alt="Verify"></a>
  <a href="./LICENSE"><img src="https://img.shields.io/badge/license-Apache--2.0-blue" alt="License: Apache-2.0"></a>
  <img src="https://img.shields.io/badge/Go-1.26%2B-00ADD8?logo=go" alt="Go 1.26+">
  <img src="https://img.shields.io/badge/Vue-3-4FC08D?logo=vue.js" alt="Vue 3">
  <img src="https://img.shields.io/badge/Wails-v2.16-e5352b" alt="Wails v2.16">
  <img src="https://img.shields.io/badge/Windows-0078D4?logo=windows&logoColor=white" alt="Windows">
  <img src="https://img.shields.io/badge/macOS-000000?logo=apple&logoColor=white" alt="macOS">
  <img src="https://img.shields.io/badge/Linux-FCC624?logo=linux&logoColor=black" alt="Linux">
</p>

<p align="center"><b>ローカルファースト —— データはこの端末にだけ。デジタルな日常のすべてを、ひとつのワークベンチに。</b></p>

<p align="center">
  <img src="./manual/public/images/ja/home-dashboard.webp" alt="百里ワークベンチのホームダッシュボード" width="1100">
</p>

🌐 **言語 / Language / 语言**：[简体中文](./README.md) · [English](./README.en.md) · [日本語](./README.ja.md)

> 著者：**百里（yezihack）** · 個人サイト：[7778880.xyz](https://7778880.xyz) · 連絡先メール：[findhtop@163.com](mailto:findhtop@163.com) · オープンソースライセンス：[Apache-2.0](./LICENSE)（[NOTICE](./NOTICE) を含む） · [免責事項](./DISCLAIMER.md)

**Go + Wails v2 + Vue 3** ベースのローカルファースト・デスクトップワークベンチです。**AIニュース、GitHubランキング、TODO／修練／チェックイン／カウントダウン、健康管理、ノート、投資管理と株式投研、音楽とDLNAキャスト、ローカルシステム監視（プロセス／GPU／ポート／通信量）** を一か所に集約し、`Ctrl+K` グローバルコマンドパレットとワンクリックのホットバックアップ／起動時復元を備えています。すべての個人データはこの端末にのみ保存されます。

📖 **オンライン使用マニュアル（GitHub Pages）**：[https://yezihack.github.io/baili-work/](https://yezihack.github.io/baili-work/)（全モジュールの機能紹介、ショートカット早見表、高解像度の実機スクリーンショットを収録。ワークベンチのステータスバー、`Ctrl+K` コマンドパレット、「このアプリについて」ページからワンクリックでアクセスできます）

---

## 1. コアモジュールと機能

左側ナビゲーションはモジュールごとの独立したオン／オフに対応しています（即時に入口を非表示にし、次回起動時にバックエンドサービスを完全にアンロードします。[ADR-0009](./docs/adr/0009-pluggable-modules.md) を参照）：

| グループ | ページと機能 |
| --- | --- |
| **ホームダッシュボード** | 毎日の詩、今日のタスク、チェックイン進捗、AIニュース速覧、再生中カード、PC全体とワークベンチ自身のリソース使用量（ワークセットメモリ／CPU／GPU） |
| **AIニュース** | 最新のAIニュース、本日のAI日報、注目AIイベントの追跡、モデルとクォータリセットの監視（デスクトップ通知に対応、AIHOT 公開APIへ直接接続しキャッシュを利用） |
| **TODOと修練** | 階層化タスクと集中タイマー、統計レポート、独立した習慣チェックイン（後追記／マイルストーン付与に対応）、修行境界／霊石／修為の台帳、ご褒美の交換とバッジウォール |
| **ノート** | Markdown自由記述ノート、タグ検索、ローカル画像アセットの管理（`notes/assets/`）、ゴミ箱、およびモジュール横断の「ノートに変換」連携 |
| **投資管理** | 保有資産の管理と収益追跡、過去の基準価額スナップショット、AI詳細分析レポート、全市場A株の読み取り専用リストと業界マップ（株式市場／ウォッチリスト） |
| **健康管理** | 座りすぎ／水分補給／目の休憩とカスタムリマインダーの複数タスクスケジュール（間隔ループ／毎日指定時刻）、複数アラームの動的ずらしによる連鎖休憩の防止、複数画面の強制ロックとグローバルキーボード遮断、ロック中のメディア処理、3種類の内蔵通知音とカスタム音声、インテリジェントなアイドル検知リセットと直近7日間の休憩統計 |
| **音楽モジュール** | 音楽の発見、再生ページ（逐語歌詞）、プレイリスト、検索、お気に入りの曲、下部に常駐するプレーヤーバー、再起動をまたぐ再生再開、LAN内のDLNAキャスト |
| **GitHubランキング** | TrendShift 6種類の周期ランキング（今日／週／月／年／リアルタイム言及／GitHubトレンド）＋リポジトリ星図＋リポジトリのお気に入り；内蔵Goコレクター、複数モデルによるAI日本語解説、過去順位のコンテキストを搭載 |
| **システムツール** | プロセス監視（AIによる日本語ソフトウェア名の注記）、ポート使用状況、GPU監視とハードウェア仕様 |
| **システム管理** | 基本設定（複数モデルAIの候補とレート制限時の切り替え、モジュールのオン／オフ、日の出・日の入り自動テーマ切り替え、AIニュース通知、ワークベンチデータのホットバックアップと復元）、このアプリについて |

グローバルな操作の特徴：

- **`Ctrl+K` グローバルコマンドパレット**：ページ間の移動、ノート作成／クイックTODO、ノート／TODO／お気に入り／AIニュースの横断検索。
- **モジュール間連携**：AIニュースとGitHubランキングからワンクリックで「ノートに変換／タスクに変換」でき、自動的に該当箇所へジャンプします。
- **ホットバックアップと安全な復元**：SQLite の `VACUUM INTO` で完全なZIP（データベース＋`config.yaml`＋`notes/assets/`）をホットエクスポートし、復元は起動時のステージング置換方式で安全なロールバック用コピーを保持します。

---

## 2. 技術スタック

デスクトップ側は **Go ＋ Wails v2**（`github.com/wailsapp/wails/v2` v2.16）で、CLI／設定／ログには `spf13/cobra`、`spf13/viper`、`rs/zerolog`、ローカルDBには純Go・CGO不要の `modernc.org/sqlite`（`samber/lo` と併用）を使用します。フロントエンドは **Vue 3**（`<script setup lang="ts">`）＋ Pinia ＋ Vite で、UIと可視化には Element Plus（`src/plugins/element-plus.ts` で必要に応じて登録）、TailwindCSS、ECharts を用います。

---

## 3. クイックスタート

### 前提条件

- **Go 1.26+**（`go.mod` の `go 1.26.0` と一致）
- **Node.js 18+**（CI では Node 22 を使用）
- **Wails CLI v2.16.0**（`go.mod` と厳密に同一バージョンであること）：
  ```bash
  go install github.com/wailsapp/wails/v2/cmd/wails@v2.16.0
  ```
- **プラットフォームごとのシステム依存関係**：
  - **Windows**：WebView2 Runtime（Windows 11 に標準搭載）
  - **macOS**：Xcode Command Line Tools（`xcode-select --install`）、Apple Silicon（`arm64`）と Intel（`amd64`）に対応
  - **Linux**：GTK3 と WebKit2GTK 4.1 の開発ライブラリ（Ubuntu 24.04 / Debian：`sudo apt install pkg-config build-essential libgtk-3-dev libwebkit2gtk-4.1-dev`）、ビルド時に `-tags webkit2_41` を付与

### 開発とビルド

```bash
# 開発モード（ホットリロード；Windows では dev.cmd をダブルクリックでも可）
wails dev

# 本番プログラムをビルド（Windows では build.cmd をダブルクリック可能）
# Windows / macOS:
wails build
# macOS で Apple Silicon / Intel アーキテクチャを指定：
wails build -platform darwin/arm64
CGO_CFLAGS="-arch x86_64" CGO_LDFLAGS="-arch x86_64" wails build -platform darwin/amd64
# Linux（WebKit2GTK 4.1）：
wails build -tags webkit2_41

# ローカル全項目セルフチェック（規約ゲート＋go vet/test＋vue-tsc＋vitest＋vite build）
./scripts/check.ps1
```

### フロントエンドのみのビルドとブラウザプレビュー

```bash
cd frontend
npm install
npm run build      # 成果物は ../internal/web/dist に出力され、Go embed で使用される
npm run dev        # ブラウザのみのプレビューモード（api/preview-*.ts のフォールバックデータを自動有効化）
```

> フロントエンドの Vite `outDir` は `../internal/web/dist` を指します。`go:embed` が `..` パスをサポートしないためです。

### オンライン使用マニュアル

使用マニュアルのソースは `manual/`（VitePress ベース）にあり、`main` へのプッシュ時に [pages.yml](./.github/workflows/pages.yml) により GitHub Pages へ自動デプロイされます。

### パッケージングとリリース

正式なパッケージングは GitHub Actions（[.github/workflows/build.yml](./.github/workflows/build.yml)）が自動実行し、**Windows / macOS / Linux の3大プラットフォーム × 2アーキテクチャ（計6ターゲット、10成果物）** をカバーします：

| プラットフォーム | アーキテクチャ | 成果物 |
| --- | --- | --- |
| **Windows** | `amd64` (x64) / `arm64` | Inno Setup インストーラー `bailiwork-windows-<arch>-Setup.exe` ＋ ポータブル版 `bailiwork-windows-<arch>.zip` |
| **macOS** | `arm64`（Apple Silicon M シリーズ） / `amd64`（Intel） | ディスクイメージ `bailiwork-macos-<arch>.dmg` ＋ アプリバンドル `bailiwork-macos-<arch>.zip` |
| **Linux** | `amd64` (x86_64) / `arm64` (aarch64) | 圧縮パッケージ `bailiwork-linux-<arch>.tar.gz`（実行ファイル、`bailiwork.desktop`、アイコンを含む） |

- **タグ付けリリース**：`git tag v1.1.0 && git push origin v1.1.0` で6ターゲットすべてを自動ビルドし、GitHub Release に10個のアセットをアップロードします。
- **自動更新**：既定で有効。起動約10秒後とその後6時間ごとに GitHub の最新安定版を確認します。ユーザーがダウンロードを確認すると、Release 同梱の `SHA256SUMS.txt` で検証し、プラットフォームに合わせてインストールして再起動します。確認自体は「基本設定 → モジュールとUI」から無効化できます。
- **macOS 初回起動時の注意**：公証署名されていないアプリで Gatekeeper にブロックされた場合、ターミナルで `xattr -cr /Applications/bailiwork.app` を一度実行するか、右クリックから「開く」を選択してください。
- **Linux の実行依存関係**：システムに `libgtk-3` と `libwebkit2gtk-4.1` のインストールが必要です（Ubuntu/Debian：`sudo apt install libwebkit2gtk-4.1-0`）。
- **ローカルで Windows インストーラーを生成**：`dev.cmd build installer`（または `make package`）を実行します。Inno Setup 6（`iscc`）のインストールが必要で、スクリプトは `build/installer.iss` にあります。成果物ディレクトリには `SHA256SUMS.txt` も同時生成されます（アプリは `build/bin/`、インストーラーは `build/Output/`）。
- **データディレクトリ**：3プラットフォームのすべての配布形態で `~/.bailiwork/`（Windows では `%USERPROFILE%\.bailiwork\`）を共通で読み書きし、アンインストール時もユーザーデータは保持されます。

### コマンドライン引数

```bash
bailiwork --help                 # コマンド一覧を表示
bailiwork --config ./my.yaml     # 設定ファイルを指定
bailiwork --debug                # デバッグモード（ログレベルを debug に下げる）
bailiwork version                # バージョン情報を出力
```

---

## 4. 画面構造とショートカット

```text
┌────────────┬──────────────────────────────────────────────┐
│            │ TabBar       複数タブ＋右クリックメニュー＋ドラッグ並べ替え │
│ AppSidebar ├──────────────────────────────────────────────┤
│ ブランド行＋ │ ViewContainer  コンテンツ領域（<KeepAlive :max="6">）  │
│ 2段階ナビ＋ │                                              │
│ 集中タイマー │         [Ctrl+K] CommandPalette オーバーレイ        │
│            ├──────────────────────────────────────────────┤
│            │ PlayerBar    下部常駐プレーヤーバー（非表示にしても再生は続く）│
├────────────┴──────────────────────────────────────────────┤
│ AppStatusBar  現在のビュー／PC全体のリソース／プレーヤー切替／トレイと終了 │
└───────────────────────────────────────────────────────────┘
```

### よく使うショートカットとタブ操作

| 操作／ショートカット | 動作 |
| --- | --- |
| `Ctrl + K` / `⌘K` | グローバルコマンドパレットを開く（ページ移動、ノート／タスク作成、モジュール横断検索） |
| `Ctrl + B` / `⌘B` | 左側ナビゲーションバーを折りたたむ／展開する（折りたたみ時はネイティブ Popover のホバーサブメニューに対応） |
| `Ctrl + W` / `⌘W` / マウス中クリック | 現在または指定のタブを閉じる（ホームは固定で閉じられません） |
| `Ctrl + ,` / `⌘,` | 「システム管理 → 基本設定」をすばやく開く |
| `Ctrl + Tab` / `Ctrl + 1..9` | 前後または指定番号のタブへ切り替える |
| タブの右クリック／ドラッグ | 現在／ほか／すべて／左側／右側を閉じる；ドラッグで並べ替え |
| 状態の保持 | `<KeepAlive :max="6">` で直近6個のビューを LRU キャッシュし、`useTabActive` で離脱時にポーリングを停止、未保存の下書きは `stores/drafts.ts` が保護します |

---

## 5. 拡張ガイド

- **新しいページを追加**：`frontend/src/views/` にコンポーネントを作成 → `frontend/src/views/registry.ts` で `defineAsyncComponent` による遅延ロードとして登録 → Go 側の `internal/navigation/defaults.go` または該当モジュールの `Nodes()` に同じ `viewKey` のページノードを宣言（トップレベルモジュールを追加する場合は `internal/modules` にも登録、[ADR-0009](./docs/adr/0009-pluggable-modules.md) を参照）。未登録の `viewKey` は `PlaceholderView` にフォールバックし白画面にはなりません。使用した Element Plus コンポーネント／アイコンは `frontend/src/plugins/element-plus.ts` に追加してください。
- **新しい Go API を追加**：`internal/app/` で `*App` にエクスポートメソッドを追加 → `wails generate module` で `frontend/wailsjs/` を同期 → `frontend/src/api/` のラッパーからバインディングを呼び出します。**ローカルサービスへ `fetch` で直接接続しないでください**。

---

## 6. ユーザーデータディレクトリと設定

すべての可変データは現在のユーザーのホームディレクトリ `~/.bailiwork/`（Windows では `%USERPROFILE%\.bailiwork\`）に一元化され、インストールディレクトリには書き込みません：

```text
~/.bailiwork/
├── baili-work.db              # ワークベンチDB：設定／鍵／ノート／TODO／修練／チェックイン／投資／お気に入り／ランキング
├── config.yaml                # ローカル設定（設定ページの保存で trendshift セクションと db セクションに書き戻す）
├── process-names.zh.json      # プロセス日本語名のキャッシュ
├── notes/assets/              # ノートが参照するローカル画像アセット
├── backups/                   # エクスポートしたワークベンチのホットバックアップと復元用ステージング
├── logs/                      # baili-work.log / crash.log / startup.log
└── .migration.json            # 旧レイアウト自動移行のマーカー
```

設定の読み込み順序（後者が前者を上書きします）：

1. 内蔵の既定値；
2. 設定ファイル：`--config` で明示指定したもの、なければ `~/.bailiwork/config.yaml` → `./config.yaml` → `./configs/config.yaml` の順に検索；
3. 環境変数（プレフィックス `BAILI_WORK_`、階層は `_` で連結、例：`BAILI_WORK_DB_SQLITEPATH`）。

初回起動時に `~/.bailiwork/config.yaml` が存在しない、または空の場合、プログラムは内蔵テンプレート `internal/config/config.example.yaml` で自動生成します。UI テーマ、モジュールのオン／オフ、AI 候補、暗号化鍵などの実行時設定は、ワークベンチDB の `settings`／`secrets` テーブルに一元保存されます。

---

## 7. GitHubランキング（TrendShift）モジュールの説明

サイドバーの「GitHubランキング」グループには計8ページがあります：

- **6種類の周期ランキング**（共通で `TrendListView.vue` を使用）：今日ランキング（`trend-daily`）、週間ランキング（`trend-weekly`）、月間ランキング（`trend-monthly`）、年間ランキング（`trend-yearly`）、リアルタイム言及（`trend-live-mentions`）、GitHubトレンド（`trend-github-trending`）；
- **リポジトリ星図**（`trend-atlas`）と**お気に入り**（`trend-favorites`）。

データフロー：内蔵Goコレクター `internal/collector` が trendshift.io の6ランキングを取得してワークベンチDB の `snapshots` テーブルに書き込み、AI解説は `repo_profiles` テーブルへ、`internal/trendshift` はワークベンチDB を直接読み出して過去コンテキスト（`is_new`、`times_listed`、`prev_rank`、`rank_change`、`last_seen_date`）を計算します。

---

## 8. 規約と参考ドキュメント

ドメイン用語は [GLOSSARY.md](./GLOSSARY.md)、アーキテクチャ決定記録は [docs/adr/](./docs/adr/)、エンジニアリング規約は [AGENTS.md](./AGENTS.md) を参照してください。

## 9. 参考・データソースとオープンソースライセンス

本プロジェクトの自社開発ソースコードは **[Apache License 2.0](./LICENSE)** でオープンソース化されています（`Copyright 2026 百里 (yezihack)`）。再配布または派生成果物は、同ライセンス第4(d)条に従って **[NOTICE](./NOTICE)** の帰属声明を保持する必要があります。第三者著作権、上流の `NOTICE` 抜粋、およびインターフェース条項の境界については **[THIRD_PARTY_NOTICES.md](./THIRD_PARTY_NOTICES.md)** を参照してください。

### 1. 参考にしたプロジェクト

| プロジェクト | ライセンス | 説明 |
| --- | --- | --- |
| [Health Reminder（健康办公助手）](https://github.com/kaima2022/Health-reminder) | MIT（`Copyright (c) 2025 健康办公助手项目组`） | 本プロジェクトの健康管理モジュールにおける複数タスクスケジュール、全画面強制休憩、strict モード、アイドル検知リセット、メディア処理といった製品思想とインタラクション設計は本プロジェクトを参考にしています。コードは Go + Wails + Vue 3 で独立して書き直しており、元プロジェクトのソースコードや音声アセットはコピーしていません。 |
| [NeteaseCloudMusicApiEnhanced](https://github.com/NeteaseCloudMusicApiEnhanced/api-enhanced) | MIT | [ADR-0003](./docs/adr/0003-go-direct-netease-api.md) における音楽モジュールの技術選定の参考のみに使用し、そのコードや Node.js ランタイムは導入していません。 |

### 2. 外部データソースとサードパーティサービス

以下の外部サービスはいずれもユーザーの端末上で実行時に必要に応じて直接リクエストされるものであり、本リポジトリは第三者生データを一切ホスト、ミラー、再配布しません：

| ソース／サービス | 該当モジュール | ライセンスと利用範囲 |
| --- | --- | --- |
| [AIHOT](https://aihot.news/)（[利用規則](https://aihot.news/terms)） | AIニュース、日報／週報／月報、ホットトピックとクォータリセット | AIHOT Public Usage Rules（オープンソースデータではありません）に準拠：**個人・公益の非商業利用および組織内部利用は無料**；**対外商業製品、有料サービス、公開ミラー、モデル学習には事前の書面による承認が必要**です（出典を明記するだけでは商業利用の許諾になりません）。クライアントは gzip、ETag/304、Cache-Control、レート制限の規則を遵守し、元の情報源と AIHOT の規約リンクを保持します。 |
| [TrendShift](https://trendshift.io/)（[利用規約](https://trendshift.io/tos)） | GitHubランキング（6ランキングのスナップショットとリポジトリ星図） | ランキング、トレンド分析、編纂内容は TrendShift の知的財産です。ローカルでの低頻度更新と個人の閲覧・研究用のローカルDB保存に限定され、**生のランキングデータの公開ミラー、転売、再配布は禁止**です。各オープンソースリポジトリの著作権はそれぞれのメンテナーに帰属します。 |
| [zread.ai](https://zread.ai/) | リポジトリのAI解説速覧と外部リンク | `robots.txt`（`use=reference, ai-train=no`）を遵守し、必要に応じたリアルタイムプレビューのみでDB保存せず、モデル学習にも使用せず、元サイトの全文リンクを保持します。 |
| [诗泉 / chinese-poetry-api](https://github.com/palemoky/chinese-poetry-api)（[poetry.palemoky.com](https://poetry.palemoky.com/)） | ホームの「毎日の詩」カード | オンラインのランダム漢詩APIを低頻度のHTTP GET で呼び出すのみで、GPL-3.0 のサーバーサイドソースコードを埋め込んだりリンクしたりしていません。元の漢詩データは [chinese-poetry](https://github.com/chinese-poetry/chinese-poetry) に由来します。 |
| [GitHub REST API](https://api.github.com/) | 住所による手動リポジトリ保存時のフォールバックメタデータ | GitHub の利用規約と未認証時のレート制限（60回／時）を遵守します。 |
| 東方财富 / 天天基金 / 新浪财经 / 腾讯财经 | 投資管理、A株株式市場と金融速報 | 公開Webの相場・ニュースエンドポイントであり、生データの著作権は各データ提供者および取引所に帰属します。**個人の閲覧と研究のみに限定し、商業的再配布は禁止。データは参考用であり、いかなる投資助言も構成しません**。 |
| 网易云音乐（[chaunsin/netease-cloud-music](https://github.com/chaunsin/netease-cloud-music) 経由） | 音楽のオンライン再生とLAN内DLNAキャスト | 依存ライブラリは MIT ですが、ライブラリ作者は明示的に **「個人の学習目的のみに使用し、商業目的または違法な目的に使用しないでください」** と宣言しています。ユーザー自身のアカウントによるログイン後のオンライン再生のみをサポートし、オフラインダウンロードや著作権／VIP 制限の回避は行いません。 |
| [ipwho.is](https://ipwho.is/) / [ipapi.co](https://ipapi.co/) ＋ NOAA 太陽位置アルゴリズム | 日の出・日の入り自動テーマ切り替え | おおよその緯度・経度のみを照会してローカルにキャッシュし、無料枠の制限を遵守します。NOAA の太陽位置計算式はパブリックドメインです。 |

### 3. オープンソースライセンスとブランドに関する声明

- **ライセンスの範囲**：[Apache License 2.0](./LICENSE) は本プロジェクトのオリジナルソースコードのみをカバーし、上記の第三者オンラインデータ、ウェブサイトコンテンツ、音声ストリーミング、外部サービスには**適用されません**。本プロジェクトのバイナリに組み込まれる Go／フロントエンドのオープンソース依存関係はすべて MIT / Apache-2.0 / BSD の寛容ライセンスです（詳細は [THIRD_PARTY_NOTICES.md](./THIRD_PARTY_NOTICES.md) を参照）。
- **商標と個人IPの保護**：Apache-2.0 第6条に基づき、「百里觅码」「百里觅码工作台」「Bailiwork」の名称およびオリジナルアイコンは作者 **百里（yezihack）** に帰属します。改変版を再配布する場合は [NOTICE](./NOTICE) を保持し、公式名義を冒用して公開・宣伝してはなりません。

---

## 10. 免責事項（Disclaimer）

完全な条項は **[DISCLAIMER.md](./DISCLAIMER.md)** をお読みください（ソフトウェア内の「システム管理 → このアプリについて」ページでもオフラインでいつでも全文を確認できます）。本ソフトウェアを使用することで、以下の核心原則を理解し同意したものとみなされます：

1. **現状のまま提供**：本ソフトウェアは無料でオープンソースであり、「現状のまま（AS IS）」で提供され、明示または黙示のいかなる保証も行いません。本ソフトウェアの使用または使用不能により生じる直接・間接の損失はすべて利用者自身が負担します。
2. **第三者インターフェースと非商業利用の境界**：オープンソースライセンスは第三者データインターフェースの商業利用許諾を意味しません。統合されている AIHOT、TrendShift、金融相場、网易云音乐などのサービスはそれぞれの規約に拘束され、対外商用利用や公衆ネットワークでの再配布が必要な場合は、先に対応するサービス提供者の書面による承認を取得するか、該当モジュールを削除してください。
3. **投資助言・医療助言ではない**：株式／投資信託の相場、テクニカル指標、AI投資調査分析には遅延や誤差があり得るため、**絶対にいかなる投資助言も構成しません**。健康管理の定時リマインダーは日々の補助にすぎず、**いかなる医学的診断または治療の助言も構成しません**。
4. **システム高権限操作のリスク**：健康管理の厳格ロック（グローバルキーボードフック `WH_KEYBOARD_LL`）とシステム監視のプロセス強制終了機能はシステムレベルの操作を伴います。重要な作業を行っていない環境で慎重に使用し、利用者自身で確認してください。
5. **ローカルデータとプライバシー**：すべての個人データ、API Key、ログイン認証情報はこの端末の `~/.bailiwork/` にのみ保存され、本プロジェクトはユーザーデータを収集もアップロードもしません。端末の安全を適切に保護し、定期的にホットバックアップを取得してください。
6. **権利侵害の報告と連絡先**：本プロジェクトの引用やインターフェース呼び出しに不適切な点があると権利者が判断した場合は、**[findhtop@163.com](mailto:findhtop@163.com)** まで連絡するか [GitHub Issue](https://github.com/yezihack/baili-work/issues) を提出してください。確認後、速やかに修正または取り下げます。

