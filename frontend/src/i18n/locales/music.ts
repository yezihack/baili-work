import type { MessageDict } from '../types'

/**
 * 音乐模块（发现 / 播放 / 搜索 / 歌单 / 我喜欢的音乐 / 播放器条 / 队列 / 逐字歌词 / 正在播放卡 / 音乐凭证登录）词典。
 */
export const musicMessages: MessageDict = {
  // 通用音乐术语与控件
  'music.common.play': { 'zh-CN': '播放', en: 'Play', ja: '再生' },
  'music.common.pause': { 'zh-CN': '暂停', en: 'Pause', ja: '一時停止' },
  'music.common.prev': { 'zh-CN': '上一首', en: 'Previous', ja: '前の曲' },
  'music.common.next': { 'zh-CN': '下一首', en: 'Next', ja: '次の曲' },
  'music.common.playAll': { 'zh-CN': '播放全部', en: 'Play All', ja: 'すべて再生' },
  'music.common.playingAll': { 'zh-CN': '播放中…', en: 'Starting…', ja: '再生準備中…' },
  'music.common.nowPlaying': { 'zh-CN': '正在播放', en: 'Now Playing', ja: '再生中' },
  'music.common.playing': { 'zh-CN': '播放中', en: 'Playing', ja: '再生中' },
  'music.common.paused': { 'zh-CN': '已暂停', en: 'Paused', ja: '一時停止' },
  'music.common.progress': { 'zh-CN': '播放进度', en: 'Playback progress', ja: '再生位置' },
  'music.common.volume': { 'zh-CN': '音量', en: 'Volume', ja: '音量' },
  'music.common.controls': { 'zh-CN': '播放控制', en: 'Playback controls', ja: '再生コントロール' },
  'music.common.playQueue': { 'zh-CN': '播放队列', en: 'Play Queue', ja: '再生キュー' },
  'music.common.viewQueue': { 'zh-CN': '查看播放队列', en: 'View play queue', ja: '再生キューを表示' },
  'music.common.goLogin': { 'zh-CN': '前往登录', en: 'Sign In', ja: 'ログインへ' },
  'music.common.rescan': { 'zh-CN': '重新扫码', en: 'Scan Again', ja: '再スキャン' },
  'music.common.unknownTrack': { 'zh-CN': '未知曲目', en: 'Unknown Track', ja: '不明な曲' },
  'music.common.untitledTrack': { 'zh-CN': '未命名曲目', en: 'Untitled Track', ja: '無題の曲' },
  'music.common.unknownArtist': { 'zh-CN': '未知歌手', en: 'Unknown Artist', ja: '不明なアーティスト' },
  'music.common.unknownAlbum': { 'zh-CN': '未知专辑', en: 'Unknown Album', ja: '不明なアルバム' },
  'music.common.untitledPlaylist': { 'zh-CN': '未命名歌单', en: 'Untitled Playlist', ja: '無題のプレイリスト' },
  'music.common.currentTrack': { 'zh-CN': '当前曲目', en: 'Current track', ja: '現在の曲' },
  'music.common.albumCoverAlt': {
    'zh-CN': '{title} 专辑封面',
    en: '{title} album cover',
    ja: '{title} のアルバムジャケット',
  },
  'music.common.coverAlt': {
    'zh-CN': '{name} 封面',
    en: '{name} cover',
    ja: '{name} のカバー',
  },
  'music.common.playlistCoverAlt': {
    'zh-CN': '{name} 歌单封面',
    en: '{name} playlist cover',
    ja: '{name} のプレイリストカバー',
  },
  'music.common.artistAvatarAlt': {
    'zh-CN': '{name} 头像',
    en: '{name} avatar',
    ja: '{name} のアイコン',
  },
  'music.common.trackCount': {
    'zh-CN': '{count} 首曲目',
    en: '{count} tracks',
    ja: '{count} 曲',
  },
  'music.common.totalTracks': {
    'zh-CN': '共 {count} 首曲目',
    en: '{count} tracks total',
    ja: '全 {count} 曲',
  },
  'music.common.localQueueHint': {
    'zh-CN': '队列仅在本机会话生效，不影响云端歌单',
    en: 'Queue changes apply locally only and do not modify cloud playlists',
    ja: '再生キューはローカルのみに反映され、クラウドのプレイリストには影響しません',
  },
  'music.common.playTrackAria': {
    'zh-CN': '播放 {title}，歌手 {artist}',
    en: 'Play {title} by {artist}',
    ja: '{title}（{artist}）を再生',
  },
  'music.common.nowPlayingTrackAria': {
    'zh-CN': '正在播放 {title}，歌手 {artist}',
    en: 'Now playing {title} by {artist}',
    ja: '再生中：{title}（{artist}）',
  },
  'music.common.playTitleAria': {
    'zh-CN': '播放 {title}',
    en: 'Play {title}',
    ja: '{title} を再生',
  },
  'music.common.loadingPlaylist': {
    'zh-CN': '正在加载歌单…',
    en: 'Loading playlist…',
    ja: 'プレイリストを読み込み中…',
  },
  'music.common.emptyPlaylist': {
    'zh-CN': '这张歌单还没有曲目',
    en: 'This playlist has no tracks yet',
    ja: 'このプレイリストにはまだ曲がありません',
  },

  // 播放模式（musicPlayMode.ts）
  'music.mode.sequence': { 'zh-CN': '顺序播放', en: 'Sequential', ja: '順次再生' },
  'music.mode.sequenceHint': {
    'zh-CN': '按队列顺序依次播放，播完最后一首停止',
    en: 'Play queue in order and stop after the last track',
    ja: 'キュー順に再生し、最後の曲で停止します',
  },
  'music.mode.repeatAll': { 'zh-CN': '循环播放', en: 'Repeat All', ja: '全曲リピート' },
  'music.mode.repeatAllHint': {
    'zh-CN': '按队列顺序循环，播完最后一首后从第一首重新开始',
    en: 'Loop the queue in order from the beginning after the last track',
    ja: 'キュー順にループ再生し、末尾から先頭へ戻ります',
  },
  'music.mode.shuffle': { 'zh-CN': '随机播放', en: 'Shuffle', ja: 'シャッフル' },
  'music.mode.shuffleHint': {
    'zh-CN': '随机挑选队列中的曲目，「上一首」回到真正听过的曲目',
    en: 'Pick random tracks from the queue; Previous returns to actual listening history',
    ja: 'キュー内からランダムに再生し、「前の曲」で再生履歴を戻ります',
  },
  'music.mode.repeatOne': { 'zh-CN': '单曲循环', en: 'Repeat One', ja: '1曲リピート' },
  'music.mode.repeatOneHint': {
    'zh-CN': '重复播放当前曲目，手动切歌仍然有效',
    en: 'Repeat the current track; manual skip still works',
    ja: '現在の曲を繰り返し再生します（手動スキップ可）',
  },
  'music.mode.ariaSwitch': {
    'zh-CN': '播放模式：{label}，点击切换到下一种',
    en: 'Play Mode: {label}, click to switch',
    ja: '再生モード：{label}（クリックして切替）',
  },
  'music.mode.ariaCurrent': {
    'zh-CN': '播放模式：{label}',
    en: 'Play Mode: {label}',
    ja: '再生モード：{label}',
  },
  'music.mode.tooltipClick': {
    'zh-CN': '播放模式：{label}（点击切换）',
    en: 'Play Mode: {label} (click to switch)',
    ja: '再生モード：{label}（クリックして切替）',
  },
  'music.mode.tooltipDetail': {
    'zh-CN': '{label} · {hint}（点击切换）',
    en: '{label} · {hint} (click to switch)',
    ja: '{label} · {hint}（クリックして切替）',
  },

  // 红心按钮（MusicLikeButton.vue）
  'music.like.like': { 'zh-CN': '喜欢', en: 'Like', ja: 'お気に入りに追加' },
  'music.like.unlike': { 'zh-CN': '取消喜欢', en: 'Unlike', ja: 'お気に入りから削除' },
  'music.like.likeCurrent': { 'zh-CN': '喜欢当前曲目', en: 'Like current track', ja: '現在の曲をお気に入りに追加' },
  'music.like.likeThis': { 'zh-CN': '喜欢这首曲目', en: 'Like this track', ja: 'この曲をお気に入りに追加' },
  'music.like.likeTrackAria': {
    'zh-CN': '喜欢 {title}',
    en: 'Like {title}',
    ja: '{title} をお気に入りに追加',
  },
  'music.like.unlikeTrackAria': {
    'zh-CN': '取消喜欢 {title}',
    en: 'Unlike {title}',
    ja: '{title} をお気に入りから削除',
  },

  // 播放器 store 状态与报错（stores/musicPlayer.ts）
  'music.player.dlnaOpFailed': {
    'zh-CN': '投屏操作失败，请重试',
    en: 'Casting operation failed. Please try again.',
    ja: 'キャスト操作に失敗しました。再試行してください。',
  },
  'music.player.playFailed': {
    'zh-CN': '播放失败，请稍后重试',
    en: 'Playback failed. Please try again later.',
    ja: '再生に失敗しました。しばらくしてから再試行してください。',
  },
  'music.player.playRetry': {
    'zh-CN': '播放失败，请重试',
    en: 'Playback failed. Please try again.',
    ja: '再生に失敗しました。再試行してください。',
  },
  'music.player.proxyNotReady': {
    'zh-CN': '音频转发服务未就绪，请重启工作台后重试',
    en: 'Audio stream proxy is not ready. Please restart Baili Workbench and retry.',
    ja: '音声転送サービスが準備できていません。ワークベンチを再起動してください。',
  },
  'music.player.audioNotReady': {
    'zh-CN': '播放器尚未就绪，请稍后重试',
    en: 'Audio player is not ready yet. Please try again shortly.',
    ja: 'プレーヤーが準備できていません。しばらくしてから再試行してください。',
  },
  'music.player.readyClickPlay': {
    'zh-CN': '播放已就绪，请点击播放按钮开始',
    en: 'Ready to play. Click Play to start.',
    ja: '再生準備が完了しました。再生ボタンをクリックしてください。',
  },
  'music.player.allQueueFailed': {
    'zh-CN': '队列中的曲目暂时都无法播放，请稍后重试',
    en: 'None of the tracks in the queue are currently playable. Please try again later.',
    ja: '再生キュー内の曲がすべて再生できません。しばらくしてから再試行してください。',
  },
  'music.player.restoredQueueReconnect': {
    'zh-CN': '已恢复上次的播放队列，点击播放可重新连接曲库',
    en: 'Previous play queue restored. Click Play to reconnect to the Music Catalog Service.',
    ja: '前回の再生キューを復元しました。再生ボタンで音楽カタログサービスに再接続します。',
  },
  'music.player.restoredPositionResume': {
    'zh-CN': '已恢复到上次的播放位置，点击播放继续',
    en: 'Restored last playback position. Click Play to resume.',
    ja: '前回の再生位置を復元しました。再生ボタンで再開できます。',
  },
  'music.player.dlnaScanFailed': {
    'zh-CN': '搜索设备失败',
    en: 'Failed to scan for devices',
    ja: 'デバイスの検索に失敗しました',
  },
  'music.player.dlnaNoDevices': {
    'zh-CN': '没有搜到设备，请确认音箱已开启 DLNA 音乐播放',
    en: 'No devices found. Make sure DLNA audio playback is enabled on your speaker.',
    ja: 'デバイスが見つかりませんでした。スピーカーで DLNA 再生が有効か確認してください。',
  },
  'music.player.dlnaSelectTrackFirst': {
    'zh-CN': '请先选择一首曲目',
    en: 'Please select a track first',
    ja: '先に曲を選択してください',
  },
  'music.player.dlnaCastFailed': {
    'zh-CN': '投屏失败，请重试',
    en: 'Failed to cast. Please try again.',
    ja: 'キャストに失敗しました。再試行してください。',
  },
  'music.player.dlnaStopFailed': {
    'zh-CN': '结束投屏失败',
    en: 'Failed to stop casting',
    ja: 'キャストの終了に失敗しました',
  },
  'music.player.likeFailed': {
    'zh-CN': '红心操作失败，请稍后重试',
    en: 'Failed to update liked state. Please try again later.',
    ja: 'お気に入りの更新に失敗しました。しばらくしてから再試行してください。',
  },

  // 全局播放器条与 DLNA 投屏（PlayerBar.vue）
  'music.bar.aria': { 'zh-CN': '全局音乐播放器', en: 'Global Music Player Bar', ja: 'グローバルプレーヤーバー' },
  'music.bar.idleTitle': { 'zh-CN': '未在播放', en: 'Not Playing', ja: '再生停止中' },
  'music.bar.idleHint': {
    'zh-CN': '前往音乐模块选择曲目',
    en: 'Select a track in Music',
    ja: '音楽モジュールから曲を選択',
  },
  'music.bar.castingBadge': { 'zh-CN': '· 投屏中', en: '· Casting', ja: '· キャスト中' },
  'music.bar.castTipActive': {
    'zh-CN': '投屏设置（正在投屏）',
    en: 'Cast settings (Casting)',
    ja: 'キャスト設定（キャスト中）',
  },
  'music.bar.castTip': { 'zh-CN': '投屏到音箱', en: 'Cast to speaker', ja: 'スピーカーにキャスト' },
  'music.bar.castDialogTitle': {
    'zh-CN': '投屏到 DLNA 音箱',
    en: 'Cast to DLNA Speaker',
    ja: 'DLNA スピーカーにキャスト',
  },
  'music.bar.castHint': {
    'zh-CN': '请确保音箱已开启「DLNA 音乐播放」，并与电脑连接同一个 Wi-Fi。投屏后本地播放会自动暂停。若搜索不到设备，请检查 Windows 防火墙是否已放行工作台的局域网连接。',
    en: 'Ensure DLNA playback is enabled on your speaker and both devices are on the same Wi-Fi network. Local audio pauses automatically while casting. If no device appears, verify that Windows Firewall allows LAN access for Baili Workbench.',
    ja: 'スピーカーで「DLNA 音楽再生」を有効にし、PCと同じ Wi-Fi に接続してください。キャスト中はローカル再生が自動的に一時停止します。見つからない場合は Windows ファイアウォールで LAN 通信が許可されているか確認してください。',
  },
  'music.bar.castingTo': { 'zh-CN': '正在投屏到', en: 'Casting to', ja: 'キャスト先：' },
  'music.bar.disconnectCast': { 'zh-CN': '断开投屏', en: 'Disconnect', ja: '切断' },
  'music.bar.scanDevices': { 'zh-CN': '搜索设备', en: 'Scan Devices', ja: 'デバイス検索' },
  'music.bar.deviceCount': {
    'zh-CN': '{count} 台设备',
    en: '{count} device(s)',
    ja: '{count} 台のデバイス',
  },
  'music.bar.noDevicesYet': {
    'zh-CN': '还没有发现设备，点击「搜索设备」重试。',
    en: 'No devices discovered yet. Click "Scan Devices" to try again.',
    ja: 'デバイスが見つかりません。「デバイス検索」をクリックして再試行してください。',
  },
  'music.bar.castPlayBtn': { 'zh-CN': '投屏播放', en: 'Cast & Play', ja: 'キャスト再生' },

  // 播放队列面板（MusicQueuePanel.vue）
  'music.queue.summary': {
    'zh-CN': '{count} 首曲目 · 本机会话',
    en: '{count} tracks · Local session',
    ja: '{count} 曲 · ローカルセッション',
  },
  'music.queue.dragHint': {
    'zh-CN': '拖动左侧手柄可改变播放顺序；调整只影响本机队列，不会修改云端歌单。',
    en: 'Drag the left handle to reorder; changes affect only your local Play Queue and never alter cloud playlists.',
    ja: '左側のハンドルをドラッグして並び替えできます。変更はローカルの再生キューのみに適用されます。',
  },
  'music.queue.emptyTitle': { 'zh-CN': '队列还是空的', en: 'Play Queue is Empty', ja: '再生キューは空です' },
  'music.queue.emptyDesc': {
    'zh-CN': '在歌单里点「播放全部」，或在搜索结果里点一首曲目。',
    en: 'Click "Play All" in a playlist or pick a track from Search.',
    ja: 'プレイリストで「すべて再生」を選ぶか、検索結果から曲をクリックしてください。',
  },
  'music.queue.rowAriaPlaying': {
    'zh-CN': '正在播放 {title}，第 {index} 首，可拖拽排序',
    en: 'Now playing {title}, #{index}, drag to reorder',
    ja: '再生中：{title}（{index} 番目、ドラッグで並び替え可能）',
  },
  'music.queue.rowAriaPlay': {
    'zh-CN': '播放 {title}，第 {index} 首，可拖拽排序',
    en: 'Play {title}, #{index}, drag to reorder',
    ja: '{title} を再生（{index} 番目、ドラッグで並び替え可能）',
  },

  // 音乐凭证登录面板（MusicLoginPanel.vue）
  'music.login.sectionAria': { 'zh-CN': '音乐凭证登录', en: 'Music Credential Sign-In', ja: '音楽認証ログイン' },
  'music.login.title': { 'zh-CN': '音乐凭证', en: 'Music Credential', ja: '音楽認証' },
  'music.login.desc': {
    'zh-CN': '扫码登录后即可在本机安全访问曲库服务；凭证加密存储，与 AI 密钥分键，互不影响。',
    en: 'Scan the QR code to securely access the Music Catalog Service locally. Credentials are encrypted and stored separately from AI keys.',
    ja: 'QRコードでログインすると音楽カタログサービスを安全に利用できます。認証情報は暗号化され、AIキーとは分離して保存されます。',
  },
  'music.login.logout': { 'zh-CN': '退出登录', en: 'Sign Out', ja: 'ログアウト' },
  'music.login.scanLogin': { 'zh-CN': '扫码登录', en: 'QR Sign-In', ja: 'QRログイン' },
  'music.login.loggedInAs': {
    'zh-CN': '已登录：{name}',
    en: 'Signed in: {name}',
    ja: 'ログイン済み：{name}',
  },
  'music.login.loggedOutDefault': {
    'zh-CN': '尚未登录曲库服务',
    en: 'Not signed in to Music Catalog Service',
    ja: '音楽カタログサービスに未ログイン',
  },
  'music.login.dialogTitle': {
    'zh-CN': '音乐模块扫码登录',
    en: 'Music QR Sign-In',
    ja: '音楽モジュール QRログイン',
  },
  'music.login.qrAlt': {
    'zh-CN': '音乐模块扫码登录二维码',
    en: 'QR code for Music sign-in',
    ja: '音楽モジュールログイン用QRコード',
  },
  'music.login.countdown': {
    'zh-CN': '二维码有效期剩余 {sec} 秒',
    en: 'QR code expires in {sec}s',
    ja: 'QRコードの有効期限：残り {sec} 秒',
  },
  'music.login.regenerate': {
    'zh-CN': '重新生成二维码',
    en: 'Regenerate QR Code',
    ja: 'QRコードを再生成',
  },
  'music.login.readStateFailed': {
    'zh-CN': '音乐登录状态读取失败：{error}',
    en: 'Failed to read music sign-in status: {error}',
    ja: '音楽ログイン状態の取得に失敗しました：{error}',
  },
  'music.login.startFailed': {
    'zh-CN': '发起扫码登录失败：{error}',
    en: 'Failed to start QR sign-in: {error}',
    ja: 'QRログインの開始に失敗しました：{error}',
  },
  'music.login.success': {
    'zh-CN': '音乐模块登录成功',
    en: 'Signed in to Music successfully',
    ja: '音楽モジュールにログインしました',
  },
  'music.login.qrExpired': {
    'zh-CN': '二维码已过期，请重新生成',
    en: 'QR code expired. Please regenerate.',
    ja: 'QRコードの有効期限が切れました。再生成してください。',
  },
  'music.login.pollFailed': {
    'zh-CN': '查询扫码状态失败，请重新生成：{error}',
    en: 'Failed to check QR status. Please regenerate: {error}',
    ja: 'QR状態の照会に失敗しました。再生成してください：{error}',
  },
  'music.login.logoutSuccess': {
    'zh-CN': '已清除本机音乐凭证',
    en: 'Local Music Credential cleared',
    ja: 'ローカルの音楽認証情報を削除しました',
  },
  'music.login.logoutFailed': {
    'zh-CN': '清除音乐凭证失败：{error}',
    en: 'Failed to clear Music Credential: {error}',
    ja: '音楽認証情報の削除に失敗しました：{error}',
  },

  // 正在播放卡（NowPlayingCard.vue）
  'music.np.openMusicTip': { 'zh-CN': '打开完整音乐模块', en: 'Open Music module', ja: '音楽モジュールを開く' },
  'music.np.openMusic': { 'zh-CN': '打开音乐', en: 'Open Music', ja: '音楽を開く' },
  'music.np.checkingTitle': { 'zh-CN': '正在检查', en: 'Checking', ja: '確認中' },
  'music.np.checkingDesc': {
    'zh-CN': '正在检查音乐登录状态…',
    en: 'Checking music sign-in status…',
    ja: '音楽のログイン状態を確認中…',
  },
  'music.np.invalidTitle': { 'zh-CN': '凭证已失效', en: 'Credential Expired', ja: '認証期限切れ' },
  'music.np.invalidDesc': {
    'zh-CN': '音乐凭证已失效，请重新扫码，其他模块不受影响',
    en: 'Music Credential has expired. Scan again to reconnect; other modules are unaffected.',
    ja: '音楽認証の有効期限が切れました。再スキャンしてください（他のモジュールには影響しません）。',
  },
  'music.np.unavailableTitle': { 'zh-CN': '暂不可用', en: 'Unavailable', ja: '利用不可' },
  'music.np.unavailableDesc': {
    'zh-CN': '音乐登录状态暂不可用，请稍后重试',
    en: 'Music sign-in status is temporarily unavailable. Please try again later.',
    ja: '音楽のログイン状態を確認できません。しばらくしてから再試行してください。',
  },
  'music.np.loggedOutTitle': { 'zh-CN': '登录后开始聆听', en: 'Sign In to Listen', ja: 'ログインして再生開始' },
  'music.np.loggedOutDesc': {
    'zh-CN': '尚未登录曲库服务，扫码后即可在仪表盘快捷控制播放',
    en: 'Sign in to the Music Catalog Service to control playback directly from the dashboard.',
    ja: '音楽カタログサービスにログインすると、ダッシュボードから再生を操作できます。',
  },
  'music.np.noTrackTitle': { 'zh-CN': '还没有播放', en: 'Nothing Playing', ja: '再生中の曲はありません' },
  'music.np.noTrackDesc': {
    'zh-CN': '当前没有播放曲目，去音乐模块搜索一首开始聆听',
    en: 'No track is playing yet. Search for a track in Music to start listening.',
    ja: '現在再生中の曲はありません。音楽モジュールで曲を探して再生しましょう。',
  },
  'music.np.goLogin': { 'zh-CN': '去登录', en: 'Sign In', ja: 'ログイン' },
  'music.np.goPlayer': { 'zh-CN': '去播放页', en: 'Open Player', ja: 'プレーヤーへ' },

  // 逐字歌词面板（WordLyrics.vue）
  'music.lyrics.aria': { 'zh-CN': '逐字歌词', en: 'Word Lyrics', ja: '単語同期歌詞' },
  'music.lyrics.title': { 'zh-CN': '歌词', en: 'Lyrics', ja: '歌詞' },
  'music.lyrics.modeGroupAria': { 'zh-CN': '歌词显示方式', en: 'Lyrics display mode', ja: '歌詞の表示モード' },
  'music.lyrics.modeWord': { 'zh-CN': '逐字', en: 'Word', ja: '単語同期' },
  'music.lyrics.modePlain': { 'zh-CN': '普通', en: 'Plain', ja: '通常' },
  'music.lyrics.noTrack': {
    'zh-CN': '播放一首曲目即可查看歌词',
    en: 'Play a track to view lyrics',
    ja: '曲を再生すると歌詞が表示されます',
  },
  'music.lyrics.empty': {
    'zh-CN': '该曲目暂无歌词',
    en: 'No lyrics available for this track',
    ja: 'この曲の歌詞はありません',
  },
  'music.lyrics.emptyRelax': {
    'zh-CN': '该曲目暂无歌词，先安心听歌吧',
    en: 'No lyrics available for this track. Sit back and enjoy the music.',
    ja: 'この曲の歌詞はありません。音楽をお楽しみください。',
  },
  'music.lyrics.loadFailed': {
    'zh-CN': '逐字歌词加载失败，播放不受影响',
    en: 'Failed to load Word Lyrics; playback is unaffected',
    ja: '単語同期歌詞の読み込みに失敗しました（再生は継続します）',
  },
  'music.lyrics.unavailableHint': {
    'zh-CN': '歌词不可用不影响当前播放',
    en: 'Unavailable lyrics do not affect playback',
    ja: '歌詞が表示できなくても再生には影響しません',
  },
  'music.lyrics.listAria': {
    'zh-CN': '歌词列表，点击行可跳转播放位置',
    en: 'Lyrics list; click a line to seek',
    ja: '歌詞一覧（行をクリックして再生位置を移動）',
  },
  'music.lyrics.jumpAria': {
    'zh-CN': '跳转到 {sec} 秒：{text}',
    en: 'Jump to {sec}s: {text}',
    ja: '{sec} 秒に移動：{text}',
  },
  'music.lyrics.footerTip': {
    'zh-CN': '点击歌词行可跳转到对应播放位置',
    en: 'Click any lyric line to jump to that timestamp',
    ja: '歌詞の行をクリックするとその位置にジャンプします',
  },

  // 音乐播放页（MusicPlayerView.vue）
  'music.playerView.pageAria': { 'zh-CN': '音乐播放页', en: 'Music Player View', ja: '音楽プレーヤー画面' },
  'music.playerView.stageAria': { 'zh-CN': '当前曲目', en: 'Current Track', ja: '現在の曲' },
  'music.playerView.subtitle': {
    'zh-CN': '封面、曲目信息与逐字歌词随播放同步更新。',
    en: 'Cover art, track info, and Word Lyrics stay synced during playback.',
    ja: 'ジャケット・曲情報・単語同期歌詞が再生に合わせて同期更新されます。',
  },
  'music.playerView.emptyTitle': {
    'zh-CN': '还没有播放的曲目',
    en: 'No Track Playing Yet',
    ja: '再生中の曲はありません',
  },
  'music.playerView.emptyDesc': {
    'zh-CN': '先去搜索页找一首，点击后即可在这里看封面与逐字歌词。',
    en: 'Find a track in Search and click to enjoy cover art and Word Lyrics here.',
    ja: '検索画面で曲を選んで再生すると、ここにジャケットと単語同期歌詞が表示されます。',
  },
  'music.playerView.goSearch': { 'zh-CN': '去搜索', en: 'Go to Search', ja: '検索へ' },
  'music.playerView.lyricsPaneAria': { 'zh-CN': '逐字歌词面板', en: 'Word Lyrics panel', ja: '単語同期歌詞パネル' },

  // 发现音乐页（MusicDiscoverView.vue）
  'music.discover.title': { 'zh-CN': '发现音乐', en: 'Discover Music', ja: '音楽を発見' },
  'music.discover.subtitle': {
    'zh-CN': '热门推荐、个性化推荐与榜单一次看完；点击卡片查看曲目，点击播放直接加入本地队列。',
    en: 'Trending playlists, personalized picks, and charts at a glance. Click a card to browse tracks or Play to queue locally.',
    ja: '人気プレイリスト・おすすめ・ランキングを一覧表示。カードで曲を確認し、再生ボタンでローカルキューに追加します。',
  },
  'music.discover.refreshAria': { 'zh-CN': '刷新发现音乐', en: 'Refresh Discover', ja: '音楽を発見を更新' },
  'music.discover.loadFailed': {
    'zh-CN': '发现音乐加载失败，请稍后重试',
    en: 'Failed to load Discover Music. Please try again later.',
    ja: 'おすすめ音楽の読み込みに失敗しました。しばらくしてから再試行してください。',
  },
  'music.discover.networkFailed': {
    'zh-CN': '发现音乐加载失败，请检查网络后重试',
    en: 'Failed to load Discover Music. Check your network and try again.',
    ja: 'おすすめ音楽の読み込みに失敗しました。ネットワークを確認して再試行してください。',
  },
  'music.discover.detailLoadFailed': {
    'zh-CN': '歌单详情读取失败',
    en: 'Failed to load playlist details',
    ja: 'プレイリスト詳細の読み込みに失敗しました',
  },
  'music.discover.detailNetworkFailed': {
    'zh-CN': '歌单详情读取失败，请检查网络后重试',
    en: 'Failed to load playlist details. Check your network and try again.',
    ja: 'プレイリスト詳細の読み込みに失敗しました。ネットワークを確認して再試行してください。',
  },
  'music.discover.back': { 'zh-CN': '返回发现音乐', en: 'Back to Discover', ja: '発見ページへ戻る' },
  'music.discover.catalogPlaylist': { 'zh-CN': '曲库歌单', en: 'Catalog Playlist', ja: 'カタログプレイリスト' },
  'music.discover.hotTitle': { 'zh-CN': '热门推荐', en: 'Trending Playlists', ja: '人気のおすすめ' },
  'music.discover.hotSub': {
    'zh-CN': '曲库服务当前热门歌单',
    en: 'Popular playlists from the Music Catalog Service',
    ja: '音楽カタログサービスの人気プレイリスト',
  },
  'music.discover.hotUnavailable': {
    'zh-CN': '热门推荐暂不可用',
    en: 'Trending playlists unavailable',
    ja: '人気のおすすめは現在利用できません',
  },
  'music.discover.openPlaylistAria': {
    'zh-CN': '打开歌单 {name}',
    en: 'Open playlist {name}',
    ja: 'プレイリスト「{name}」を開く',
  },
  'music.discover.playPlaylistAria': {
    'zh-CN': '播放歌单 {name}',
    en: 'Play playlist {name}',
    ja: 'プレイリスト「{name}」を再生',
  },
  'music.discover.cardMeta': {
    'zh-CN': '{plays} 次播放 · {count} 首',
    en: '{plays} plays · {count} tracks',
    ja: '{plays}回再生 · {count} 曲',
  },
  'music.discover.personalTitle': { 'zh-CN': '个性化推荐', en: 'For You', ja: 'パーソナライズおすすめ' },
  'music.discover.personalSub': {
    'zh-CN': '根据账号收听口味生成',
    en: 'Curated from your listening taste',
    ja: 'アカウントの再生傾向から自動生成',
  },
  'music.discover.dailyTitle': { 'zh-CN': '每日歌曲推荐', en: 'Daily Picks', ja: 'デイリーおすすめ曲' },
  'music.discover.dailyDesc': {
    'zh-CN': '根据你的口味生成，每天更新',
    en: 'Tailored to your taste, refreshed daily',
    ja: '好みに合わせて毎日更新',
  },
  'music.discover.dailyUnavailable': {
    'zh-CN': '每日推荐暂不可用',
    en: 'Daily picks unavailable',
    ja: 'デイリーおすすめは現在利用できません',
  },
  'music.discover.personalUnavailable': {
    'zh-CN': '个性化歌单暂不可用',
    en: 'Personalized playlists unavailable',
    ja: 'おすすめプレイリストは現在利用できません',
  },
  'music.discover.chartsTitle': { 'zh-CN': '榜单', en: 'Charts', ja: 'ランキング' },
  'music.discover.chartsSub': {
    'zh-CN': '热门榜单随时查看与播放',
    en: 'Browse and play top charts anytime',
    ja: '人気チャートをいつでも閲覧・再生',
  },
  'music.discover.openChartAria': {
    'zh-CN': '打开榜单 {name}',
    en: 'Open chart {name}',
    ja: 'ランキング「{name}」を開く',
  },
  'music.discover.playChartAria': {
    'zh-CN': '播放榜单 {name}',
    en: 'Play chart {name}',
    ja: 'ランキング「{name}」を再生',
  },
  'music.discover.chartsUnavailable': {
    'zh-CN': '榜单暂不可用',
    en: 'Charts unavailable',
    ja: 'ランキングは現在利用できません',
  },
  'music.weekday.0': { 'zh-CN': '星期日', en: 'Sun', ja: '日曜日' },
  'music.weekday.1': { 'zh-CN': '星期一', en: 'Mon', ja: '月曜日' },
  'music.weekday.2': { 'zh-CN': '星期二', en: 'Tue', ja: '火曜日' },
  'music.weekday.3': { 'zh-CN': '星期三', en: 'Wed', ja: '水曜日' },
  'music.weekday.4': { 'zh-CN': '星期四', en: 'Thu', ja: '木曜日' },
  'music.weekday.5': { 'zh-CN': '星期五', en: 'Fri', ja: '金曜日' },
  'music.weekday.6': { 'zh-CN': '星期六', en: 'Sat', ja: '土曜日' },

  // 音乐搜索页（MusicSearchView.vue）
  'music.search.aria': { 'zh-CN': '音乐搜索', en: 'Music Search', ja: '音楽検索' },
  'music.search.title': { 'zh-CN': '搜索音乐', en: 'Search Music', ja: '音楽を検索' },
  'music.search.subtitle': {
    'zh-CN': '按关键词查找曲目、歌单与歌手；点击曲目即开始播放。',
    en: 'Find tracks, playlists, and artists by keyword; click any track to start playing.',
    ja: 'キーワードで曲・プレイリスト・アーティストを検索。曲をクリックするとすぐ再生されます。',
  },
  'music.search.placeholder': {
    'zh-CN': '搜索曲名、歌手、专辑或歌单',
    en: 'Search tracks, artists, albums, or playlists',
    ja: '曲名・アーティスト・アルバム・プレイリストを検索',
  },
  'music.search.inputAria': { 'zh-CN': '搜索关键词', en: 'Search keyword', ja: '検索キーワード' },
  'music.search.submitAria': {
    'zh-CN': '搜索 {query}',
    en: 'Search {query}',
    ja: '{query} を検索',
  },
  'music.search.defaultKeyword': { 'zh-CN': '关键词', en: 'keywords', ja: 'キーワード' },
  'music.search.hotLabel': { 'zh-CN': '热门搜索', en: 'Popular', ja: '人気の検索' },
  'music.search.hot1': { 'zh-CN': '周杰伦', en: 'Jay Chou', ja: '周杰倫' },
  'music.search.hot2': { 'zh-CN': '林俊杰', en: 'JJ Lin', ja: 'YOASOBI' },
  'music.search.hot3': { 'zh-CN': '陈奕迅', en: 'Eason Chan', ja: '米津玄師' },
  'music.search.hot4': { 'zh-CN': '五月天', en: 'Mayday', ja: 'Ado' },
  'music.search.hot5': { 'zh-CN': '毛不易', en: 'Mao Buyi', ja: 'Official髭男dism' },
  'music.search.failed': {
    'zh-CN': '搜索失败，请稍后重试',
    en: 'Search failed. Please try again later.',
    ja: '検索に失敗しました。しばらくしてから再試行してください。',
  },
  'music.search.networkFailed': {
    'zh-CN': '搜索失败，请检查网络后重试',
    en: 'Search failed. Check your network and try again.',
    ja: '検索に失敗しました。ネットワークを確認して再試行してください。',
  },
  'music.search.emptyTitle': { 'zh-CN': '未找到相关结果', en: 'No Matching Results', ja: '一致する結果が見つかりません' },
  'music.search.emptyDesc': {
    'zh-CN': '换个关键词，或从热门搜索里挑一个试试。',
    en: 'Try another keyword or pick one from Popular searches.',
    ja: '別のキーワードを試すか、人気の検索から選んでみてください。',
  },
  'music.search.groupTracks': { 'zh-CN': '曲目', en: 'Tracks', ja: '曲' },
  'music.search.groupPlaylists': { 'zh-CN': '歌单', en: 'Playlists', ja: 'プレイリスト' },
  'music.search.groupArtists': { 'zh-CN': '歌手', en: 'Artists', ja: 'アーティスト' },
  'music.search.promptTitle': {
    'zh-CN': '输入关键词开始找歌',
    en: 'Enter a keyword to search',
    ja: 'キーワードを入力して曲を探す',
  },
  'music.search.promptDesc': {
    'zh-CN': '找到后点击曲目即可立即播放，切换页面也不会中断。',
    en: 'Click a track to play immediately; playback continues uninterrupted across tabs.',
    ja: '曲をクリックするとすぐ再生され、タブを切り替えても途切れません。',
  },

  // 音乐歌单页（MusicPlaylistsView.vue）
  'music.playlists.aria': { 'zh-CN': '音乐歌单', en: 'Music Playlists', ja: '音楽プレイリスト' },
  'music.playlists.title': { 'zh-CN': '歌单', en: 'Playlists', ja: 'プレイリスト' },
  'music.playlists.subtitle': {
    'zh-CN': '浏览账号歌单，按云端顺序播放全部曲目；队列调整只在本机生效。',
    en: 'Browse account playlists and play all tracks in cloud order; queue reordering stays local.',
    ja: 'アカウントのプレイリストを閲覧しクラウド順で全曲再生。キュー調整はローカルのみに反映されます。',
  },
  'music.playlists.kindAria': { 'zh-CN': '歌单归属', en: 'Playlist ownership', ja: 'プレイリスト種別' },
  'music.playlists.created': { 'zh-CN': '我创建的', en: 'Created', ja: '作成済み' },
  'music.playlists.collected': { 'zh-CN': '我收藏的', en: 'Subscribed', ja: 'お気に入り' },
  'music.playlists.createdFull': { 'zh-CN': '我创建的歌单', en: 'Created Playlist', ja: '作成したプレイリスト' },
  'music.playlists.collectedFull': { 'zh-CN': '我收藏的歌单', en: 'Subscribed Playlist', ja: 'お気に入りプレイリスト' },
  'music.playlists.back': { 'zh-CN': '返回歌单列表', en: 'Back to Playlists', ja: 'プレイリスト一覧へ戻る' },
  'music.playlists.loadFailed': {
    'zh-CN': '歌单读取失败，请稍后重试',
    en: 'Failed to load playlists. Please try again later.',
    ja: 'プレイリストの読み込みに失敗しました。しばらくしてから再試行してください。',
  },
  'music.playlists.networkFailed': {
    'zh-CN': '歌单读取失败，请检查网络后重试',
    en: 'Failed to load playlists. Check your network and try again.',
    ja: 'プレイリストの読み込みに失敗しました。ネットワークを確認して再試行してください。',
  },
  'music.playlists.openAria': {
    'zh-CN': '打开歌单 {name}，共 {count} 首',
    en: 'Open playlist {name}, {count} tracks',
    ja: 'プレイリスト「{name}」（全 {count} 曲）を開く',
  },
  'music.playlists.cardMeta': {
    'zh-CN': '{count} 首 · {kind}',
    en: '{count} tracks · {kind}',
    ja: '{count} 曲 · {kind}',
  },
  'music.playlists.emptyTitle': { 'zh-CN': '这里还没有歌单', en: 'No Playlists Yet', ja: 'プレイリストがまだありません' },
  'music.playlists.emptyDesc': {
    'zh-CN': '去曲库服务里创建或收藏一张，再回来看看。',
    en: 'Create or subscribe to a playlist in the Music Catalog Service, then check back here.',
    ja: '音楽カタログサービスでプレイリストを作成または追加してからご確認ください。',
  },

  // 我喜欢的音乐页（MusicLikedView.vue）
  'music.liked.title': { 'zh-CN': '我喜欢的音乐', en: 'Liked Music', ja: 'お気に入りの曲' },
  'music.liked.subtitle': {
    'zh-CN': '红心曲目保存在本机，离线也能查看；登录曲库服务账号后会尽力同步到云端「我喜欢的音乐」。',
    en: 'Liked tracks are saved locally for offline access and synced to your Music Catalog Service account when signed in.',
    ja: 'お気に入りの曲はローカルに保存されオフラインでも閲覧可能。ログイン時はクラウドにも同期を試みます。',
  },
  'music.liked.heroLabel': { 'zh-CN': '红心收藏', en: 'Favorites', ja: 'お気に入りコレクション' },
  'music.liked.countSaved': {
    'zh-CN': '共 {count} 首曲目 · 本地保存',
    en: '{count} tracks · Saved locally',
    ja: '全 {count} 曲 · ローカル保存',
  },
  'music.liked.emptyCount': { 'zh-CN': '还没有红心曲目', en: 'No liked tracks yet', ja: 'お気に入りの曲はまだありません' },
  'music.liked.loading': {
    'zh-CN': '正在加载我喜欢的音乐…',
    en: 'Loading liked music…',
    ja: 'お気に入りの曲を読み込み中…',
  },
  'music.liked.loadFailed': {
    'zh-CN': '读取我喜欢的音乐失败，请稍后重试',
    en: 'Failed to load liked music. Please try again later.',
    ja: 'お気に入りの曲の読み込みに失敗しました。しばらくしてから再試行してください。',
  },
  'music.liked.emptyDesc': {
    'zh-CN': '在搜索、歌单或发现页点曲目旁的星标，喜欢的音乐会集中到这里。',
    en: 'Click the star next to any track in Search, Playlists, or Discover to collect it here.',
    ja: '検索・プレイリスト・発見ページで曲の横の星印をクリックするとここに集まります。',
  },
}
