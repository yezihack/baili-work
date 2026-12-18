import type { MessageDict } from '../types'

/**
 * 关于页词典：免责声明全文、参考借鉴与数据来源，以及页面操作文案。
 * 仅翻译界面文案；项目名、URL、许可标识与邮箱保持原文。
 */
export const aboutMessages: MessageDict = {
  'about.logoAlt': {
    'zh-CN': '百里觅码工作台',
    en: 'Baili Workbench',
    ja: '百里觅码ワークベンチ',
  },
  'about.authorLabel': { 'zh-CN': '作者：', en: 'Author:', ja: '作者：' },
  'about.copyEmailTip': {
    'zh-CN': '点击复制联系邮箱',
    en: 'Click to copy contact email',
    ja: 'クリックで連絡先メールをコピー',
  },
  'about.emailCopied': {
    'zh-CN': '联系邮箱已复制',
    en: 'Contact email copied',
    ja: '連絡先メールをコピーしました',
  },

  // 免责声明区块
  'about.disclaimer.title': { 'zh-CN': '免责声明', en: 'Disclaimer', ja: '免責事項' },
  'about.disclaimer.sub': {
    'zh-CN': '继续使用本软件即视为您已阅读并同意以下条款',
    en: 'By continuing to use this software, you acknowledge having read and accepted the terms below',
    ja: '本ソフトウェアの利用を継続すると、以下の条項を読んで同意したものとみなされます',
  },
  'about.disclaimer.readFull': {
    'zh-CN': '阅读完整全文',
    en: 'Read Full Text',
    ja: '全文を読む',
  },
  'about.disclaimer.githubOriginal': {
    'zh-CN': 'GitHub 原文',
    en: 'Original on GitHub',
    ja: 'GitHub 原文',
  },
  'about.disclaimer.contactLabel': {
    'zh-CN': '侵权反馈与合规联系：',
    en: 'Infringement & compliance contact:',
    ja: '権利侵害・コンプライアンス連絡先：',
  },
  'about.disclaimer.gotoIssues': {
    'zh-CN': '前往 GitHub Issues',
    en: 'Open GitHub Issues',
    ja: 'GitHub Issues へ',
  },
  'about.disclaimer.dialogTitle': {
    'zh-CN': '百里觅码工作台（Bailiwork）免责声明',
    en: 'Baili Workbench (Bailiwork) Disclaimer',
    ja: '百里觅码ワークベンチ（Bailiwork）免責事項',
  },
  'about.disclaimer.dialogIntroPre': {
    'zh-CN': '欢迎使用 ',
    en: 'Welcome to ',
    ja: '「',
  },
  'about.disclaimer.dialogIntroApp': {
    'zh-CN': '百里觅码工作台（Bailiwork）',
    en: 'Baili Workbench (Bailiwork)',
    ja: '百里觅码ワークベンチ（Bailiwork）',
  },
  'about.disclaimer.dialogIntroPost': {
    'zh-CN':
      '。在下载、安装、编译、运行或基于本软件进行二次开发前，请仔细阅读以下条款；继续使用即视为您理解并同意接受全部内容。',
    en:
      '. Before downloading, installing, building, running, or developing derivatives of this software, please read the following terms carefully. Continued use means you understand and accept all of them.',
    ja:
      '」をご利用いただきありがとうございます。ダウンロード・インストール・ビルド・実行・二次開発の前に、以下の条項をよくお読みください。利用を継続すると、全内容を理解し同意したものとみなされます。',
  },
  'about.disclaimer.dialogAuthor': { 'zh-CN': '作者：', en: 'Author:', ja: '作者：' },
  'about.disclaimer.dialogHomepage': {
    'zh-CN': '主页：',
    en: 'Homepage:',
    ja: 'ホームページ：',
  },
  'about.disclaimer.dialogEmail': {
    'zh-CN': '联系邮箱：',
    en: 'Contact email:',
    ja: '連絡先メール：',
  },
  'about.disclaimer.viewOnGithub': {
    'zh-CN': '在 GitHub 查看 DISCLAIMER.md',
    en: 'View DISCLAIMER.md on GitHub',
    ja: 'GitHub で DISCLAIMER.md を見る',
  },
  'about.disclaimer.understood': { 'zh-CN': '我已了解', en: 'I Understand', ja: '了解しました' },

  // 免责声明九条（与仓库根目录 DISCLAIMER.md 同步）
  'about.disclaimer.as-is.title': {
    'zh-CN': '1. 软件性质与「按现状提供」',
    en: '1. Nature of Software & "AS IS"',
    ja: '1. ソフトウェアの性質と「現状のまま（AS IS）」',
  },
  'about.disclaimer.as-is.summary': {
    'zh-CN': '免费开源软件，按现状（AS IS）提供，不作明示或暗示担保，使用风险由使用者自担。',
    en:
      'Free open-source software provided AS IS, without express or implied warranties; you use it at your own risk.',
    ja:
      '無料のオープンソースソフトウェアを現状のまま（AS IS）提供し、明示または黙示の保証は行いません。利用リスクは利用者が負います。',
  },
  'about.disclaimer.as-is.detail': {
    'zh-CN':
      '本软件由百里觅码（yezihack）个人发起并以 Apache License 2.0 开源提供，按「现状（AS IS）」及「可用（AS AVAILABLE）」状态免费分发。作者不对本软件的完整性、准确性、稳定性、持续可用性、无错误运行或对任何特定用途的适用性作任何明示或暗示的担保。在适用法律允许的最大范围内，因使用或无法使用本软件所导致的任何直接、间接、附带、特殊或后果性损失，作者均不承担任何法律责任。',
    en:
      'This software is initiated by Baili Mima (yezihack) as an individual project and distributed free of charge under the Apache License 2.0 on an "AS IS" and "AS AVAILABLE" basis. The author makes no express or implied warranties regarding completeness, accuracy, stability, continued availability, error-free operation, or fitness for any particular purpose. To the maximum extent permitted by applicable law, the author bears no legal liability for any direct, indirect, incidental, special, or consequential loss arising from use of or inability to use this software.',
    ja:
      '本ソフトウェアは百里觅码（yezihack）個人により開始され、Apache License 2.0 の下で「現状のまま（AS IS）」および「利用可能な状態（AS AVAILABLE）」で無料配布されます。作者は完全性、正確性、安定性、継続的な可用性、エラーがないこと、または特定目的への適合性について、明示または黙示の保証を行いません。適用法律が許容する最大限の範囲で、本ソフトウェアの使用または使用不能に起因する直接的・間接的・付带的・特殊的・結果的な損害について、作者は一切の法的責任を負いません。',
  },
  'about.disclaimer.third-party.title': {
    'zh-CN': '2. 第三方数据来源与接口合规责任',
    en: '2. Third-Party Data Sources & API Compliance',
    ja: '2. サードパーティのデータソースとAPI準拠責任',
  },
  'about.disclaimer.third-party.summary': {
    'zh-CN': '开源协议仅覆盖自研源码，不替代任何第三方接口授权；严禁违反上游条款商用或再分发。',
    en:
      'The open-source license covers only first-party source code and does not replace any third-party API authorization. Commercial use or redistribution in violation of upstream terms is strictly prohibited.',
    ja:
      'オープンソースライセンスは自社開発ソースのみを対象とし、サードパーティAPIの利用許諾を代替しません。上流規約に違反する商用利用や再配布は固く禁じます。',
  },
  'about.disclaimer.third-party.detail': {
    'zh-CN':
      '本软件部分功能在用户本机运行时按需直连公开网络接口或第三方服务（含 AIHOT、TrendShift、zread.ai、诗泉古诗词 API、GitHub REST API、东方财富/天天基金/新浪财经/腾讯财经、网易云音乐及 IP 定位服务等）。本软件不托管、不镜像、不保证任何第三方数据的真实性或持续可用性，相关著作权归原提供方所有。Apache-2.0 仅适用于本仓库自研源码，不代表获得第三方服务商业授权；因违反第三方条款、超出频控或对外商用再分发引发的限流、封号及法律纠纷均由使用者自行承担。',
    en:
      'Some features of this software connect directly, on the user\'s machine and on demand, to public network interfaces or third-party services (including AIHOT, TrendShift, zread.ai, Shiquan classical-poetry API, GitHub REST API, East Money / Tiantian Fund / Sina Finance / Tencent Finance, NetEase Cloud Music, and IP geolocation services). This software does not host, mirror, or guarantee the authenticity or continued availability of any third-party data; copyright belongs to the respective providers. Apache-2.0 applies only to the first-party source code in this repository and does not grant commercial authorization for third-party services. Rate limits, account bans, and legal disputes arising from violations of third-party terms, exceeding rate limits, or commercial redistribution are the sole responsibility of the user.',
    ja:
      '本ソフトウェアの一部機能は、ユーザーの端末で必要に応じて公開ネットワークAPIやサードパーティサービス（AIHOT、TrendShift、zread.ai、詩泉漢詩API、GitHub REST API、東方財富／天天基金／新浪財経／騰訊財経、網易雲音楽、IP位置情報サービス等）に直接接続します。本ソフトウェアはサードパーティデータをホスト・ミラーせず、その真実性や継続的な可用性を保証しません。著作権は各提供者に帰属します。Apache-2.0 は本リポジトリの自社開発ソースにのみ適用され、サードパーティサービスの商用利用許諾を意味しません。上流規約違反、レート制限超過、対外商用再配布に伴う制限・アカウント停止・法的紛争は利用者自身の責任です。',
  },
  'about.disclaimer.finance.title': {
    'zh-CN': '3. 金融行情与 AI 投研非投资建议',
    en: '3. Market Data & AI Research Are Not Investment Advice',
    ja: '3. 相場情報とAI投資分析は投資助言ではありません',
  },
  'about.disclaimer.finance.summary': {
    'zh-CN': '行情、指标及 AI 投研分析可能存在延迟或幻觉，仅供参考，绝不构成任何投资建议。',
    en:
      'Quotes, indicators, and AI research may be delayed or hallucinated; they are for reference only and never constitute investment advice.',
    ja:
      '相場・指標・AI投資分析には遅延やハルシネーションがあり得ます。参考用のみで、投資助言を構成しません。',
  },
  'about.disclaimer.finance.detail': {
    'zh-CN':
      '本软件「投资管理」与「股票市场」模块展示的指数、个股行情、基金净值、资金流向、公告快讯、技术指标及 AI 生成的分析报告与多空辩论内容，可能因网络、接口变动、缓存或大模型局限性存在延迟、偏差、缺失或幻觉，仅供个人学习与信息整理参考，绝对不构成任何证券买卖建议、投资咨询或收益承诺。市场有风险，投资需谨慎，依据本软件信息作出的任何投资决策及盈亏均由使用者自行承担。',
    en:
      'The indices, stock quotes, fund NAVs, capital flows, announcements and news, technical indicators, and AI-generated analysis and long/short debate content shown in the "Investment" and "Stock Market" modules may be delayed, inaccurate, incomplete, or hallucinated due to network issues, API changes, caching, or model limitations. They are intended solely for personal learning and information organization and absolutely do not constitute any securities trading recommendation, investment advisory, or return guarantee. Markets carry risk; invest with caution. Any investment decisions and resulting gains or losses based on information from this software are the sole responsibility of the user.',
    ja:
      '「投資管理」および「股票市場」モジュールに表示される指数、個別株相場、ファンド基準価額、資金フロー、公告・速報、テクニカル指標、およびAI生成の分析レポートや多空議論の内容は、ネットワーク、API変更、キャッシュ、大規模言語モデルの限界により遅延・偏差・欠落・ハルシネーションが生じる可能性があります。これらは個人の学習と情報整理の参考のみを目的とし、証券売買の推奨、投資助言、または収益保証を一切構成しません。投資にはリスクがあります。本ソフトウェアの情報に基づく投資判断およびその損益は、利用者自身の責任です。',
  },
  'about.disclaimer.ai.title': {
    'zh-CN': '4. AI 生成内容与自有密钥责任',
    en: '4. AI-Generated Content & Your Own API Keys',
    ja: '4. AI生成コンテンツと自身のAPIキーの責任',
  },
  'about.disclaimer.ai.summary': {
    'zh-CN': 'AI 响应来自用户自配模型服务，请自行甄别内容准确性并妥善保管 API Key 与额度。',
    en:
      'AI responses come from model services you configure; verify accuracy yourself and safeguard your API keys and quota.',
    ja:
      'AI応答はユーザーが設定したモデルサービスから得られます。内容の正確性を自ら確認し、APIキーと利用枠を適切に管理してください。',
  },
  'about.disclaimer.ai.detail': {
    'zh-CN':
      '本软件内置的 AI 能力仅作为本地协议客户端，实际推理结果由用户自行配置的第三方或本地大模型服务生成。作者不对模型输出内容的准确性、合法性或合规性负责。请妥善保管自行配置的 API Key、账号与调用额度，并遵守对应模型服务商的使用规范与所在地法律法规。',
    en:
      'The built-in AI capability acts only as a local protocol client; actual inference results are produced by third-party or local model services configured by the user. The author is not responsible for the accuracy, legality, or compliance of model output. Please safeguard the API keys, accounts, and quotas you configure, and comply with the usage policies of the respective providers and the laws of your jurisdiction.',
    ja:
      '内蔵AI機能はローカルプロトコルクライアントとして動作するのみで、実際の推論結果はユーザーが設定したサードパーティまたはローカルのモデルサービスが生成します。作者はモデル出力の正確性・合法性・コンプライアンスについて責任を負いません。設定したAPIキー、アカウント、利用枠を適切に保管し、各プロバイダーの利用規約と所在地の法令を遵守してください。',
  },
  'about.disclaimer.system-ops.title': {
    'zh-CN': '5. 系统级高权限功能使用风险',
    en: '5. Risks of System-Level Privileged Features',
    ja: '5. システム権限を伴う機能の使用リスク',
  },
  'about.disclaimer.system-ops.summary': {
    'zh-CN': '健康管理严格锁屏（全局键盘钩子）与结束进程属系统级操作，请在非关键场景谨慎使用。',
    en:
      'Strict health lock (global keyboard hook) and process termination are system-level operations — use them with care outside critical workflows.',
    ja:
      '健康管理の厳格ロック（グローバルキーボードフック）とプロセス終了はシステム操作です。重要な作業中以外で慎重に使用してください。',
  },
  'about.disclaimer.system-ops.detail': {
    'zh-CN':
      '开启健康管理严格模式时，本软件会通过操作系统原生接口（如 Windows 全局低级键盘钩子 WH_KEYBOARD_LL 与全屏遮罩）辅助中断操作以保护健康，请勿在关键生产作业或紧急事务期间开启；如遇异常可通过系统安全快捷键（如 Ctrl + Alt + Del）恢复控制。系统工具中的结束进程功能可能导致目标程序未保存数据丢失或系统不稳定，请在执行前自行核实目标进程。',
    en:
      'When strict health mode is enabled, this software uses native OS interfaces (such as the Windows low-level global keyboard hook WH_KEYBOARD_LL and a full-screen overlay) to help interrupt activity for your health. Do not enable it during critical production work or urgent tasks; if anything goes wrong, regain control with a system security shortcut such as Ctrl + Alt + Del. The process termination feature in System Tools may cause unsaved data loss or system instability; verify the target process before acting.',
    ja:
      '健康管理の厳格モードを有効にすると、本ソフトウェアはOSネイティブ機能（Windows のグローバル低レベルキーボードフック WH_KEYBOARD_LL や全画面オーバーレイなど）を使用して健康のために操作を中断します。重要な業務や緊急対応中は有効にしないでください。異常が発生した場合は Ctrl + Alt + Del などのシステムセキュリティショートカットで制御を回復できます。システムツールのプロセス終了機能は、対象プログラムの未保存データ損失やシステム不安定を招く可能性があります。実行前に対象を必ず確認してください。',
  },
  'about.disclaimer.health.title': {
    'zh-CN': '6. 健康提醒非医疗建议',
    en: '6. Health Reminders Are Not Medical Advice',
    ja: '6. 健康リマインダーは医療助言ではありません',
  },
  'about.disclaimer.health.summary': {
    'zh-CN': '久坐、饮水、护眼提醒仅作日常办公作息辅助，不构成任何医学诊断或治疗指导。',
    en:
      'Sedentary, hydration, and eye-care reminders only support daily work routines and are not medical diagnosis or treatment guidance.',
    ja:
      '座りすぎ・水分補給・目の休憩のリマインダーは日々の作業リズムの補助のみで、医学的診断や治療の指針ではありません。',
  },
  'about.disclaimer.health.detail': {
    'zh-CN':
      '本软件「健康管理」模块提供的久坐、饮水、护眼等定时提醒及统计数据，仅作为日常办公作息辅助工具，不构成任何医学建议、诊断或治疗指导。如有眼部、颈椎或其他健康问题，请及时咨询专业医疗机构。',
    en:
      'The timed reminders and statistics provided by the Health Care module (sedentary, hydration, eye care, etc.) are only tools to support daily office routines and do not constitute any medical advice, diagnosis, or treatment guidance. If you have eye, neck, spinal, or other health concerns, please consult a qualified medical professional.',
    ja:
      '「健康管理」モジュールが提供する座りすぎ・水分補給・目の休憩などの定时リマインダーと統計は、日々のオフィス作業リズムを補助するツールにすぎず、医学的助言・診断・治療の指針を構成しません。目、頸椎、またはその他の健康上の問題がある場合は、専門医療機関にご相談ください。',
  },
  'about.disclaimer.music.title': {
    'zh-CN': '7. 音乐模块与版权声明',
    en: '7. Music Module & Copyright Notice',
    ja: '7. 音楽モジュールと著作権に関する声明',
  },
  'about.disclaimer.music.summary': {
    'zh-CN': '仅供个人学习研究与本人账号在线播放，不提供离线下载、不绕过付费或版权限制。',
    en:
      'For personal study and streaming with your own account only; no offline downloads and no bypassing paywalls or copyright restrictions.',
    ja:
      '個人の学習研究と自身のアカウントによるオンライン再生のみを目的とし、オフラインダウンロードや課金・著作権制限の回避は行いません。',
  },
  'about.disclaimer.music.detail': {
    'zh-CN':
      '本软件「音乐」模块仅作为个人学习研究与技术验证用途，支持用户在自主扫码登录本人账号后进行在线播放与局域网 DLNA 投屏。本软件不提供音频离线下载、不绕过付费/VIP 版权限制、不存储或分发任何受版权保护的音视频内容。所有音乐、歌词与封面版权均归原权利人及对应平台所有，严禁用于任何商业用途或侵权行为。',
    en:
      'The Music module is intended solely for personal study, research, and technical validation, supporting online playback and LAN DLNA casting after you scan to log in to your own account. This software does not offer offline audio downloads, bypass paid/VIP copyright restrictions, or store or distribute any copyrighted audio or video content. All music, lyrics, and cover art copyrights belong to the original rights holders and respective platforms. Commercial use or infringement is strictly prohibited.',
    ja:
      '「音楽」モジュールは個人の学習研究および技術検証のみを目的とし、ユーザーが自身のアカウントでQRコードログインした後のオンライン再生とLAN内DLNAキャストをサポートします。本ソフトウェアは音声のオフラインダウンロード、有料／VIPの著作権制限の回避、著作権保護対象の音声・動画コンテンツの保存・配布を行いません。音楽、歌詞、カバーアートの著作権は原権利者および各プラットフォームに帰属します。商用利用および侵害行為は固く禁じます。',
  },
  'about.disclaimer.privacy.title': {
    'zh-CN': '8. 本地数据安全与隐私责任',
    en: '8. Local Data Security & Privacy Responsibility',
    ja: '8. ローカルデータの安全性とプライバシー責任',
  },
  'about.disclaimer.privacy.summary': {
    'zh-CN': '所有个人数据仅存本机 ~/.bailiwork/，不设云端服务器；请做好设备防护与定期备份。',
    en:
      'All personal data stays locally in ~/.bailiwork/ with no cloud server; protect your device and back up regularly.',
    ja:
      'すべての個人データはローカルの ~/.bailiwork/ にのみ保存され、クラウドサーバーはありません。端末の保護と定期バックアップをお願いします。',
  },
  'about.disclaimer.privacy.detail': {
    'zh-CN':
      '本软件遵循本地优先原则，不设自有云端服务器，不收集、追踪或上传您的个人待办、笔记、投资记录、加密密钥或登录凭证，所有数据仅保存在本机用户目录（~/.bailiwork/）。请妥善保护本机设备安全，定期使用内置热备份功能并安全保管备份文件；因设备遗失、恶意软件、误操作、硬件故障或备份外泄造成的损毁或泄露，作者不承担责任。',
    en:
      'This software follows a local-first principle: it operates no cloud server of its own and does not collect, track, or upload your personal tasks, notes, investment records, encryption keys, or login credentials. All data is stored only in your local user directory (~/.bailiwork/). Please protect your device, use the built-in hot backup feature regularly, and store backups securely. The author is not responsible for damage or leaks caused by device loss, malware, accidental operations, hardware failure, or backup exposure.',
    ja:
      '本ソフトウェアはローカルファーストの原則に従い、独自のクラウドサーバーを持たず、個人のタスク、ノート、投資記録、暗号化キー、ログイン認証情報を収集・追跡・アップロードしません。すべてのデータはローカルユーザーディレクトリ（~/.bailiwork/）にのみ保存されます。端末のセキュリティを保護し、内蔵ホットバックアップ機能を定期的に使用し、バックアップファイルを安全に保管してください。端末の紛失、マルウェア、誤操作、ハードウェア故障、バックアップ漏えいによる損壊や漏えいについて、作者は責任を負いません。',
  },
  'about.disclaimer.ip-takedown.title': {
    'zh-CN': '9. 品牌标识保护与侵权反馈通道',
    en: '9. Brand Protection & Infringement Reporting',
    ja: '9. ブランド保護と権利侵害の報告窓口',
  },
  'about.disclaimer.ip-takedown.summary': {
    'zh-CN': '「百里觅码」「Bailiwork」及原创图标归作者所有；侵权反馈请联系 findhtop@163.com。',
    en:
      '"Baili Mima" and "Bailiwork" and the original icons belong to the author; report infringement to findhtop@163.com.',
    ja:
      '「百里觅码」「Bailiwork」およびオリジナルアイコンは作者に帰属します。権利侵害の報告は findhtop@163.com へ。',
  },
  'about.disclaimer.ip-takedown.detail': {
    'zh-CN':
      '「百里觅码」「百里觅码工作台」「Bailiwork」及本软件原创品牌图标归作者百里觅码（yezihack）所有。基于 Apache-2.0 二次分发须保留 NOTICE 归属声明，且不得冒充官方发布或误导用户。如任何权利人认为本软件的代码、界面、文档或外部接口调用侵犯了您的合法权益，请发送邮件至 findhtop@163.com 或提交 GitHub Issue，作者将在核实后第一时间更正、致谢或下线相关模块。',
    en:
      '"Baili Mima", "Baili Workbench", "Bailiwork", and the original brand icons of this software are owned by the author, Baili Mima (yezihack). Derivative distribution under Apache-2.0 must retain the NOTICE attribution and must not impersonate an official release or mislead users. If any rights holder believes that the code, interface, documentation, or external API usage of this software infringes their legitimate rights, please email findhtop@163.com or open a GitHub Issue; the author will promptly correct, credit, or remove the relevant module after verification.',
    ja:
      '「百里觅码」「百里觅码工作台」「Bailiwork」および本ソフトウェアのオリジナルブランドアイコンは、作者である百里觅码（yezihack）に帰属します。Apache-2.0 に基づく二次配布では NOTICE の帰属表示を保持し、公式リリースを装ったりユーザーを誤導したりしてはなりません。権利者が本ソフトウェアのコード、画面、ドキュメント、外部API呼び出しが自己の正当な権利を侵害していると考える場合は、findhtop@163.com までメールするか GitHub Issue を提出してください。作者は確認後、速やかに修正・謝辞掲載・該当モジュールの削除を行います。',
  },

  // 参考借鉴与数据来源
  'about.attr.title': {
    'zh-CN': '参考借鉴与数据来源',
    en: 'References & Data Sources',
    ja: '参考元とデータソース',
  },
  'about.attr.sub': {
    'zh-CN': '第三方内容与服务受各自条款约束',
    en: 'Third-party content and services are governed by their own terms',
    ja: 'サードパーティのコンテンツとサービスは各規約に従います',
  },
  'about.attr.category.reference': { 'zh-CN': '借鉴参考', en: 'Reference', ja: '参考元' },
  'about.attr.category.data': { 'zh-CN': '数据来源', en: 'Data Source', ja: 'データソース' },

  'about.attr.health-reminder.name': { 'zh-CN': 'Health Reminder', en: 'Health Reminder', ja: 'Health Reminder' },
  'about.attr.health-reminder.module': { 'zh-CN': '健康管理', en: 'Health Care', ja: 'ヘルスケア' },
  'about.attr.health-reminder.note': {
    'zh-CN': 'MIT (© 2025 健康办公助手项目组) · 产品理念与交互设计参考，Go / Vue 独立实现',
    en:
      'MIT (© 2025 Healthy Office Assistant team) · Product concept and interaction design reference; independently implemented in Go / Vue',
    ja:
      'MIT（© 2025 健康オフィスアシスタント開発チーム）· 製品コンセプトとUIデザインを参考にし、Go / Vue で独立実装',
  },
  'about.attr.aihot.name': { 'zh-CN': 'AIHOT', en: 'AIHOT', ja: 'AIHOT' },
  'about.attr.aihot.module': { 'zh-CN': 'AI 新闻', en: 'AI News', ja: 'AIニュース' },
  'about.attr.aihot.note': {
    'zh-CN': '公开只读 API · 个人/公益/内部非商业免费，对外商用须书面授权',
    en:
      'Public read-only API · Free for personal, nonprofit, and internal non-commercial use; commercial use requires written permission',
    ja:
      '公開された読み取り専用API · 個人・公益・社内非商用は無料、対外商用には書面による許諾が必要',
  },
  'about.attr.trendshift.name': { 'zh-CN': 'TrendShift', en: 'TrendShift', ja: 'TrendShift' },
  'about.attr.trendshift.module': { 'zh-CN': 'GitHub 榜单', en: 'GitHub Trends', ja: 'GitHub ランキング' },
  'about.attr.trendshift.note': {
    'zh-CN': '榜单排名与分析归 TrendShift 所有 · 仅限本机浏览，禁止公开再分发',
    en: 'Rankings and analytics belong to TrendShift · Local viewing only; public redistribution prohibited',
    ja: 'ランキングと分析は TrendShift に帰属 · ローカル閲覧のみ、公開再配布は禁止',
  },
  'about.attr.zread.name': { 'zh-CN': 'zread.ai', en: 'zread.ai', ja: 'zread.ai' },
  'about.attr.zread.module': { 'zh-CN': '仓库解读', en: 'Repository Summaries', ja: 'リポジトリ解説' },
  'about.attr.zread.note': {
    'zh-CN': '按需实时速览与原站跳转 · 不落库、不用于模型训练',
    en: 'On-demand live previews and links to the source · Not stored locally or used for model training',
    ja: '必要に応じたライブ概要と元サイトへの移動 · 保存せず、モデル学習にも使用しません',
  },
  'about.attr.poetry.name': {
    'zh-CN': '诗泉 (chinese-poetry-api)',
    en: 'Shiquan (chinese-poetry-api)',
    ja: '詩泉 (chinese-poetry-api)',
  },
  'about.attr.poetry.module': { 'zh-CN': '每日诗词', en: 'Daily Poem', ja: '今日の詩' },
  'about.attr.poetry.note': {
    'zh-CN': '低频调用公开随机诗词接口 (poetry.palemoky.com) · 未嵌入服务端源码',
    en:
      'Low-frequency calls to a public random-poetry API (poetry.palemoky.com) · No server-side source embedded',
    ja:
      '公開ランダム漢詩API (poetry.palemoky.com) を低頻度で呼び出し · サーバー側ソースは埋め込んでいません',
  },
  'about.attr.github-api.name': { 'zh-CN': 'GitHub REST API', en: 'GitHub REST API', ja: 'GitHub REST API' },
  'about.attr.github-api.module': { 'zh-CN': '仓库收藏', en: 'Repository Favorites', ja: 'リポジトリのお気に入り' },
  'about.attr.github-api.note': {
    'zh-CN': '按地址收藏时的公开元数据兜底 · 遵循 GitHub 服务条款',
    en: 'Fetches public metadata as a fallback when bookmarking by URL · Subject to GitHub Terms of Service',
    ja: 'URLからお気に入り登録する際の公開メタデータ補完 · GitHub 利用規約に準拠',
  },
  'about.attr.finance.name': {
    'zh-CN': '东方财富 / 天天基金 / 新浪财经 / 腾讯财经',
    en: 'East Money / Tiantian Fund / Sina Finance / Tencent Finance',
    ja: '東方財富／天天基金／新浪財経／騰訊財経',
  },
  'about.attr.finance.module': { 'zh-CN': '投资与股市', en: 'Investment & Stock Market', ja: '投資と株式市場' },
  'about.attr.finance.note': {
    'zh-CN': '公开行情与财经快讯 · 版权归各数据源方，仅供参考、不构成投资建议',
    en:
      'Public quotes and financial news · Copyright belongs to each provider; for reference only, not investment advice',
    ja: '公開相場と金融速報 · 著作権は各提供者に帰属し、参考用のみで投資助言ではありません',
  },
  'about.attr.netease-music.name': {
    'zh-CN': '网易云音乐 (via chaunsin/netease-cloud-music)',
    en: 'NetEase Cloud Music (via chaunsin/netease-cloud-music)',
    ja: '網易雲音楽 (chaunsin/netease-cloud-music 経由)',
  },
  'about.attr.netease-music.module': { 'zh-CN': '音乐模块', en: 'Music Module', ja: '音楽モジュール' },
  'about.attr.netease-music.note': {
    'zh-CN': '仅本人扫码在线播放 · 上游库声明仅供个人学习，严禁商业用途',
    en:
      'Online playback with your own account only · Upstream library is for personal study; commercial use strictly prohibited',
    ja: '自身のQRログインによるオンライン再生のみ · 上流ライブラリは個人学習用で、商用利用は固く禁じます',
  },
  'about.attr.ip-geo.name': {
    'zh-CN': 'ipwho.is / ipapi.co + NOAA 太阳算法',
    en: 'ipwho.is / ipapi.co + NOAA solar algorithms',
    ja: 'ipwho.is / ipapi.co + NOAA 太陽アルゴリズム',
  },
  'about.attr.ip-geo.module': { 'zh-CN': '自动主题', en: 'Automatic Theme', ja: '自動テーマ' },
  'about.attr.ip-geo.note': {
    'zh-CN': '粗略经纬度定位与公有领域日出日落公式 · 仅本机缓存',
    en: 'Coarse geolocation and public-domain sunrise/sunset formulas · Cached locally only',
    ja: 'おおよその座標特定とパブリックドメインの日の出日の入り式 · ローカルにのみキャッシュ',
  },

  // 开源组件区块补充文案
  'about.oss.notePre': {
    'zh-CN':
      '包含 Apache ECharts（© The Apache Software Foundation）及 yaml.v3（© Canonical Ltd.）等遵循 Apache-2.0 许可的组件；本项目归属声明与完整第三方许可详见仓库根目录',
    en:
      'Includes Apache-2.0 licensed components such as Apache ECharts (© The Apache Software Foundation) and yaml.v3 (© Canonical Ltd.). Attribution and the full third-party license list are in the repository root at',
    ja:
      'Apache ECharts（© The Apache Software Foundation）や yaml.v3（© Canonical Ltd.）など Apache-2.0 ライセンスのコンポーネントを含みます。帰属声明と完全なサードパーティライセンス一覧はリポジトリルートの',
  },
  'about.oss.licensePersonal': {
    'zh-CN': '仅个人学习',
    en: 'Personal study only',
    ja: '個人学習のみ',
  },
  'about.oss.noteJoin': { 'zh-CN': '与', en: 'and', ja: 'および' },
  'about.oss.notePost': { 'zh-CN': '。', en: '.', ja: 'に記載されています。' },
}
