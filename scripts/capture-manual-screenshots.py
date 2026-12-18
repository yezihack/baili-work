#!/usr/bin/env python3
"""
自动化采集百里觅码工作台（Bailiwork）使用手册的全部真实界面截图。

工作原理：
  1. 启动 frontend 的 Vite 开发服务（真实前端源码、样式、ECharts 图表与 Element Plus 组件）；
  2. 通过 Playwright 的 add_init_script 注入完整的 Wails 运行时模拟（window.go.app.App + window.runtime），
     让前端以真实桌面端代码路径运行（无预览降级提示、数据完整丰满）；
  3. 逐页打开工作台所有模块与代表性交互态（亮/暗主题、Ctrl+K 命令面板、折叠侧栏、列表/看板、
     行业图谱、事件脉络抽屉、Markdown 预览、逐字歌词等），等待渲染稳定后截取 1440x900 高清图，
     并压缩为无锯齿 WebP 输出至 manual/public/images/。

用法：
  python scripts/capture-manual-screenshots.py                    # 中文（根目录 images/）
  python scripts/capture-manual-screenshots.py --locale en        # 英文（images/en/）
  python scripts/capture-manual-screenshots.py --locale ja        # 日文（images/ja/）
  python scripts/capture-manual-screenshots.py --locale ja todo   # 仅采集指定模块
"""

from __future__ import annotations

import argparse
import io
import json
import os
import shutil
import subprocess
import sys
import time
import urllib.request
from pathlib import Path
from PIL import Image
from playwright.sync_api import sync_playwright, Page

ROOT = Path(__file__).resolve().parent.parent
FRONTEND_DIR = ROOT / "frontend"
IMAGES_ROOT = ROOT / "manual" / "public" / "images"
OUT_DIR = IMAGES_ROOT
PORT = 4179
BASE_URL = f"http://127.0.0.1:{PORT}"
VIEWPORT = {"width": 1440, "height": 900}

# 当前采集语言；由 main() 解析 --locale 后设置。中文为站点根路径，英/日位于子目录。
LOCALE = "zh-CN"
LOCALE_DIR = {"zh-CN": "", "en": "en", "ja": "ja"}

# 仅翻译「界面文案」定位符；注入的模拟数据（任务标题、股票名、笔记标题、搜索词）保持中文。
# 值取自 frontend/src/i18n/locales/*.ts，键为脚本内使用的中文定位文本。
UI_LABELS: dict[str, tuple[str, str, str]] = {
    # 导航叶子（click_nav_item）
    "任务": ("任务", "Tasks", "タスク"),
    "打卡": ("打卡", "Check-in", "チェックイン"),
    "日历": ("日历", "Calendar", "カレンダー"),
    "统计": ("统计", "Analytics", "統計"),
    "修行": ("修行", "Cultivation", "修行"),
    "全部笔记": ("全部笔记", "All Notes", "すべてのノート"),
    "回收站": ("回收站", "Trash", "ゴミ箱"),
    "最新资讯": ("最新资讯", "Latest Feed", "最新記事"),
    "热点事件": ("热点事件", "Hot Topics", "注目の話題"),
    "周期简报": ("周期简报", "Periodic Briefs", "定期レポート"),
    "额度重置": ("额度重置", "Quota Resets", "クォータリセット"),
    "今日榜": ("今日榜", "Daily", "デイリー"),
    "仓库星图": ("仓库星图", "Repo Atlas", "リポジトリ星図"),
    "收藏": ("收藏", "Favorites", "お気に入り"),
    "持仓管理": ("持仓管理", "Holdings", "保有資産"),
    "股票市场": ("股票市场", "Stock Market", "株式市場"),
    "健康提醒": ("健康提醒", "Reminders", "ヘルス通知"),
    "提醒设置": ("提醒设置", "Health Settings", "通知設定"),
    "发现音乐": ("发现音乐", "Discover", "音楽を発見"),
    "播放": ("播放", "Now Playing", "プレーヤー"),
    "搜索": ("搜索", "Search", "検索"),
    "歌单": ("歌单", "Playlists", "プレイリスト"),
    "我的喜欢": ("我的喜欢", "Liked Music", "お気に入りの曲"),
    "我喜欢的音乐": ("我的喜欢", "Liked Music", "お気に入りの曲"),
    "进程资源": ("进程资源", "Processes", "プロセスリソース"),
    "GPU 监控": ("GPU 监控", "GPU Monitor", "GPUモニター"),
    "端口查看": ("端口查看", "Listening Ports", "ポート一覧"),
    "流量监听": ("流量监听", "Network Traffic", "通信量モニター"),
    "基础设置": ("基础设置", "General Settings", "基本設定"),
    "关于": ("关于", "About", "このアプリについて"),
    # 交互控件 / 页签 / aria-label
    "看板": ("看板", "Board", "ボード"),
    "显示预览": ("显示预览", "Show Preview", "プレビューを表示"),
    "TODO 子菜单": ("TODO 子菜单", "TODO submenu", "TODO サブメニュー"),
    "搜索关键词": ("搜索关键词", "Search keyword", "検索キーワード"),
    "设置分组": ("设置分组", "Settings categories", "設定カテゴリ"),
    "板块轮动": ("板块轮动", "Sectors", "セクター"),
    "快讯与政策": ("快讯与政策", "News & Policy", "速報・政策"),
    "全市场选股": ("全市场选股", "Screener", "銘柄検索"),
    "AI 研报库": ("AI 研报库", "AI Reports", "AIレポート"),
    "模块与界面": ("模块与界面", "Workspace & UI", "モジュールとUI"),
    "榜单与提醒": ("榜单与提醒", "Automation & Alerts", "自動更新と通知"),
    "备份与音乐": ("备份与音乐", "Backup & Music", "バックアップと音楽"),
}

_LOCALE_INDEX = {"zh-CN": 0, "en": 1, "ja": 2}

# 命令面板演示检索词：各语言都能命中导航别名与模拟检索结果。
CMD_QUERY = {"zh-CN": "工作台", "en": "dashboard", "ja": "ダッシュボード"}


def L(zh: str) -> str:
    """将界面文案定位符翻译到当前采集语言；未登记的文本原样返回（模拟数据）。"""
    entry = UI_LABELS.get(zh)
    if not entry:
        return zh
    return entry[_LOCALE_INDEX[LOCALE]]


def build_init_script(locale: str = "zh-CN") -> str:
    """生成注入浏览器的完整 Wails 后端模拟脚本（覆盖全部 32+ 视图数据）。"""
    # 强制界面语言：wb-locale 决定生效语言，wb-locale-system 固定系统语言候选，
    # 避免 auto 模式随容器 navigator.language 漂移。
    locale_preamble = (
        "try {\n"
        f"    localStorage.setItem('wb-locale', '{locale}');\n"
        f"    localStorage.setItem('wb-locale-system', '{locale}');\n"
        "  } catch {}\n"
    )
    script = r"""
(() => {
  const params = new URLSearchParams(window.location.search);
  const initialTheme = params.get('shot_theme') || 'dark';
  const sidebarCollapsed = params.get('shot_collapsed') === '1';
  const expandAI = params.get('shot_expand_ai') === '1';
  const openPlayerBar = params.get('shot_player_bar') !== '0';

  __LOCALE_PREAMBLE__

  const GB = 1024 ** 3;
  const MB = 1024 ** 2;
  const DAY = 86400;
  // 使用当前真实时间戳，确保进行中计时倒计时正常且不触发「任务时间到」弹窗
  const FIXED_NOW_MS = Date.now();
  const nowSec = () => Math.floor(FIXED_NOW_MS / 1000);

  function isoDate(ms) {
    const d = new Date(ms);
    const y = d.getFullYear();
    const m = String(d.getMonth() + 1).padStart(2, '0');
    const day = String(d.getDate()).padStart(2, '0');
    return `${y}-${m}-${day}`;
  }
  function shiftDate(days) {
    return isoDate(FIXED_NOW_MS + days * 86400_000);
  }
  function atDay(offsetDays, hour = 18, minute = 0) {
    const d = new Date(FIXED_NOW_MS + offsetDays * 86400_000);
    d.setHours(hour, minute, 0, 0);
    return Math.floor(d.getTime() / 1000);
  }
  function svgCover(c1, c2, title, sub) {
    const svg = `<svg xmlns="http://www.w3.org/2000/svg" width="320" height="320" viewBox="0 0 320 320">
      <defs>
        <linearGradient id="g" x1="0" y1="0" x2="1" y2="1">
          <stop offset="0%" stop-color="${c1}"/>
          <stop offset="100%" stop-color="${c2}"/>
        </linearGradient>
      </defs>
      <rect width="320" height="320" rx="20" fill="url(#g)"/>
      <circle cx="245" cy="78" r="88" fill="rgba(255,255,255,0.12)"/>
      <circle cx="72" cy="252" r="108" fill="rgba(0,0,0,0.16)"/>
      <circle cx="160" cy="144" r="54" fill="none" stroke="rgba(255,255,255,0.28)" stroke-width="2"/>
      <circle cx="160" cy="144" r="16" fill="rgba(255,255,255,0.22)"/>
      <text x="28" y="256" fill="#ffffff" font-family="Microsoft YaHei, sans-serif" font-size="24" font-weight="700">${title}</text>
      <text x="28" y="286" fill="rgba(255,255,255,0.8)" font-family="Microsoft YaHei, sans-serif" font-size="14">${sub}</text>
    </svg>`;
    return `data:image/svg+xml;charset=utf-8,${encodeURIComponent(svg)}`;
  }

  // 预设主题与本地 UI 状态（在前端读取 localStorage 前写入）
  try {
    localStorage.setItem('wb-theme', initialTheme);
    localStorage.setItem('wb-sidebar-collapsed', sidebarCollapsed ? '1' : '0');
    localStorage.setItem('wb-sidebar-width', '228');
    localStorage.setItem('wb-settings-ai-expanded', expandAI ? '1' : '0');
    localStorage.setItem('bailiwork.music.bar-visible', openPlayerBar ? '1' : '0');
    localStorage.setItem('bailiwork.music.bar-locked', '1');
    localStorage.setItem('bailiwork.music.play-mode', 'repeat-all');
    localStorage.setItem('bailiwork.music.volume', '0.78');
  } catch {}

  const COVER_1 = svgCover('#1e3a8a', '#06b6d4', '夜航星', 'Deep Focus Mix');
  const COVER_2 = svgCover('#7c2d12', '#f59e0b', '山海回响', 'Indie Acoustics');
  const COVER_3 = svgCover('#312e81', '#a855f7', '赛博雨夜', 'Lo-Fi Coding');
  const COVER_4 = svgCover('#064e3b', '#10b981', '青空之下', 'City Pop');
  const COVER_5 = svgCover('#881337', '#fb7185', '微风与诗', 'Acoustic Piano');
  const COVER_6 = svgCover('#1f2937', '#38bdf8', '星际漫游', 'Ambient Synth');

  const DEMO_TRACKS = [
    { id: 't101', title: '夜航星 (Night Voyager)', artist: '不才 / 三体乐团', album: '星尘计划', cover_url: COVER_1, duration_ms: 254000 },
    { id: 't102', title: '山海之间的风', artist: '落日飞车', album: 'Soft Storm', cover_url: COVER_2, duration_ms: 238000 },
    { id: 't103', title: 'Rainy Tokyo Terminal', artist: 'Nujabes Tribute', album: 'Midnight Lo-Fi', cover_url: COVER_3, duration_ms: 196000 },
    { id: 't104', title: '青空信号', artist: '橘子海 Orange Ocean', album: '浪潮上岸', cover_url: COVER_4, duration_ms: 267000 },
    { id: 't105', title: '冬日窗台与热可可', artist: '坂本龙一精选', album: 'Winter Piano', cover_url: COVER_5, duration_ms: 221000 },
    { id: 't106', title: 'Orbital Sunrise', artist: 'Tycho', album: 'Awake', cover_url: COVER_6, duration_ms: 284000 },
  ];

  // 预设播放快照：仪表盘「正在播放卡」、底部播放器条、音乐播放页都会饱满展示
  try {
    localStorage.setItem('bailiwork.music.playback', JSON.stringify({
      queue: DEMO_TRACKS,
      sessionTracks: DEMO_TRACKS,
      currentTrack: DEMO_TRACKS[0],
      currentTime: 64.5,
      duration: 254,
      isPlaying: false,
      shuffleHistory: [],
    }));
  } catch {}

  const MENU = [
    { id: 'page.home', label: '仪表盘', icon: 'Odometer', kind: 'page', viewKey: 'home', description: '系统仪表盘：汇总榜单、端口、GPU、健康与股市状态。' },
    {
      id: 'group.demo', label: 'TODO', icon: 'List', kind: 'group',
      children: [
        { id: 'page.todo', label: '任务', icon: 'Tickets', kind: 'page', viewKey: 'todo', description: '自然语言录入与树形管理，列表 / 看板两种看法自由切换。' },
        { id: 'page.todo.checkin', label: '打卡', icon: 'Timer', kind: 'page', viewKey: 'todo-checkin', description: '独立打卡：为习惯设定时限，按日打卡并查看年度贡献热力图。' },
        { id: 'page.todo.calendar', label: '日历', icon: 'Calendar', kind: 'page', viewKey: 'todo-calendar', description: '月历概览：有截止日期的任务铺在对应日期上。' },
        { id: 'page.todo.stats', label: '统计', icon: 'DataLine', kind: 'page', viewKey: 'todo-stats', description: '完成情况统计：昨日完成、未完成挂起时长分布、近 14 天完成趋势。' },
        { id: 'page.todo.game', label: '修行', icon: 'MagicStick', kind: 'page', viewKey: 'todo-game', description: '修行成长：完成任务攒灵石与修为，提升境界，用灵石兑换奖励。' },
      ],
    },
    {
      id: 'group.invest', label: '投资管理', icon: 'Wallet', kind: 'group',
      children: [
        { id: 'page.invest.ledger', label: '持仓管理', icon: 'TrendCharts', kind: 'page', viewKey: 'invest-ledger', description: '跨平台记录基金 / 股票持仓，自动补昨日收益，生成 AI 深度分析报告。' },
        { id: 'page.invest.market', label: '股票市场', icon: 'DataLine', kind: 'page', viewKey: 'invest-market', description: '股市晴雨表、板块资金流、7×24 快讯、全市场选股与个股 AI 投研。' },
      ],
    },
    {
      id: 'group.music', label: '音乐', icon: 'Headset', kind: 'group',
      children: [
        { id: 'page.music.discover', label: '发现音乐', icon: 'Compass', kind: 'page', viewKey: 'music-discover', description: '热门推荐、个性化推荐、每日推荐与榜单。' },
        { id: 'page.music.player', label: '播放', icon: 'VideoPlay', kind: 'page', viewKey: 'music-player', description: '播放页：封面、信息、播放控制与逐字歌词。' },
        { id: 'page.music.search', label: '搜索', icon: 'Search', kind: 'page', viewKey: 'music-search', description: '按关键词检索曲目、歌单与歌手。' },
        { id: 'page.music.playlists', label: '歌单', icon: 'List', kind: 'page', viewKey: 'music-playlists', description: '浏览我创建的与我收藏的歌单。' },
        { id: 'page.music.liked', label: '我喜欢的音乐', icon: 'Star', kind: 'page', viewKey: 'music-liked', description: '本地红心曲目快照列表。' },
      ],
    },
    {
      id: 'group.notes', label: '笔记', icon: 'Notebook', kind: 'group',
      children: [
        { id: 'page.notes.all', label: '全部笔记', icon: 'Document', kind: 'page', viewKey: 'notes', description: 'Markdown 自由笔记、实时预览、目录跳转与本地图片管理。' },
        { id: 'page.notes.trash', label: '回收站', icon: 'Delete', kind: 'page', viewKey: 'notes-trash', description: '已删除的笔记：可恢复或彻底删除。' },
      ],
    },
    {
      id: 'group.trendshift', label: 'GitHub 榜单', icon: 'DataAnalysis', kind: 'group',
      children: [
        { id: 'page.trend.daily', label: '今日榜', icon: 'TrendCharts', kind: 'page', viewKey: 'trend-daily', description: 'TrendShift 日榜。' },
        { id: 'page.trend.weekly', label: '周榜', icon: 'Histogram', kind: 'page', viewKey: 'trend-weekly', description: 'TrendShift 周榜。' },
        { id: 'page.trend.monthly', label: '月榜', icon: 'DataLine', kind: 'page', viewKey: 'trend-monthly', description: 'TrendShift 月榜。' },
        { id: 'page.trend.yearly', label: '年榜', icon: 'Trophy', kind: 'page', viewKey: 'trend-yearly', description: 'TrendShift 年榜。' },
        { id: 'page.trend.live', label: '实时提及', icon: 'Bell', kind: 'page', viewKey: 'trend-live-mentions', description: '多平台实时提及。' },
        { id: 'page.trend.trending', label: 'GitHub 趋势', icon: 'Star', kind: 'page', viewKey: 'trend-github-trending', description: 'GitHub 趋势历史榜。' },
        { id: 'page.trend.atlas', label: '仓库星图', icon: 'Connection', kind: 'page', viewKey: 'trend-atlas', description: '全库仓库按主题聚成星座。' },
        { id: 'page.trend.favorites', label: '收藏', icon: 'Collection', kind: 'page', viewKey: 'trend-favorites', description: '我收藏的仓库。' },
      ],
    },
    {
      id: 'group.ainews', label: 'AI 新闻', icon: 'Reading', kind: 'group',
      children: [
        { id: 'page.ainews.feed', label: '最新资讯', icon: 'Postcard', kind: 'page', viewKey: 'ainews-feed', description: 'AIHOT 编辑精选与全部公开 AI 动态。' },
        { id: 'page.ainews.hot', label: '热点事件', icon: 'Lightning', kind: 'page', viewKey: 'ainews-hot', description: 'Top 10 多信源 AI 热点事件与脉络。' },
        { id: 'page.ainews.reports', label: '周期简报', icon: 'Memo', kind: 'page', viewKey: 'ainews-reports', description: '日报 / 周报 / 月报中文简报。' },
        { id: 'page.ainews.resets', label: '额度重置', icon: 'Refresh', kind: 'page', viewKey: 'ainews-resets', description: 'Codex / Antigravity / Claude / Grok Bot 额度重置监控。' },
      ],
    },
    {
      id: 'group.health', label: '健康管理', icon: 'Timer', kind: 'group',
      children: [
        { id: 'page.health.overview', label: '健康提醒', icon: 'AlarmClock', kind: 'page', viewKey: 'health-overview', description: '久坐、喝水、护眼与自定义排程倒计时，支持强制锁屏休息。' },
        { id: 'page.health.settings', label: '提醒设置', icon: 'Setting', kind: 'page', viewKey: 'health-settings', description: '配置强制休息模式、媒体处理、最大推迟次数与提示音。' },
      ],
    },
    {
      id: 'group.tools', label: '系统工具', icon: 'Tools', kind: 'group',
      children: [
        { id: 'page.tool.ports', label: '端口查看', icon: 'Connection', kind: 'page', viewKey: 'system-ports', description: '本机监听中 TCP/UDP 端口。' },
        { id: 'page.tool.gpu', label: 'GPU 监控', icon: 'Cpu', kind: 'page', viewKey: 'system-gpu', description: '显卡使用率、显存、功耗温度曲线与进程占用。' },
        { id: 'page.tool.processes', label: '进程资源', icon: 'Monitor', kind: 'page', viewKey: 'system-processes', description: '按软件聚合 CPU / 内存 / 显存占用与硬件规格。' },
        { id: 'page.tool.traffic', label: '流量监听', icon: 'Sort', kind: 'page', viewKey: 'system-traffic', description: '实时监听本机下载/上传速率波形、各网卡明细与活跃 TCP 连接。' },
      ],
    },
    {
      id: 'group.system', label: '系统管理', icon: 'Setting', kind: 'group',
      children: [
        { id: 'page.settings', label: '基础设置', icon: 'Tools', kind: 'page', viewKey: 'settings', description: 'AI 模型、模块插拔、开机自启、通知与热备份恢复。' },
        { id: 'page.about', label: '关于', icon: 'InfoFilled', kind: 'page', viewKey: 'about', description: '应用版本、构建信息、路径定位与使用手册。' },
      ],
    },
  ];

  // -------------------------------------------------------------------------
  // TODO / Checkin / Game 数据
  // -------------------------------------------------------------------------
  function mkTask(id, parentId, title, status, ageDays, doneDaysAgo, dueAt, priority, opts = {}) {
    const createdAt = nowSec() - Math.floor(ageDays * DAY);
    const doneAt = status === 'done' ? nowSec() - Math.floor(doneDaysAgo * DAY) : 0;
    return {
      id, parentId, title,
      done: status === 'done',
      status,
      createdAt,
      doneAt,
      orderNo: createdAt + id,
      note: opts.note || '',
      dueAt,
      priority,
      droppedAt: status === 'dropped' ? nowSec() - 2 * DAY : 0,
      frozenAt: status === 'frozen' ? nowSec() - 3 * DAY : 0,
      failedAt: status === 'failed' ? nowSec() - 1 * DAY : 0,
      startedAt: opts.startedAt || 0,
      focusSec: opts.focusSec || 0,
      focusTotalSec: opts.focusTotalSec || 0,
    };
  }

  const TODOS = [
    mkTask(1, 0, '发布百里觅码工作台 v1.0.0 全平台版本 #发布', 'done', 9, 2, atDay(-1, 18), 3, { focusTotalSec: 3 * 3600 }),
    mkTask(11, 1, '验证 Windows / macOS / Linux 六目标构建产物', 'done', 8, 3, atDay(-2, 18), 3, { focusTotalSec: 5400 }),
    mkTask(12, 1, '编写 Release Notes 与安装排障说明', 'done', 7, 2, atDay(-2, 20), 2, { focusTotalSec: 3600 }),
    mkTask(2, 0, '整理工作台使用手册与功能截图 #文档', 'todo', 1, 0, atDay(0, 19, 0), 3, {
      startedAt: nowSec() - 18 * 60,
      focusSec: 45 * 60,
      focusTotalSec: 4800,
      note: '每个功能模块都需要配上真实高清界面截图，并配置 GitHub Actions 自动部署 Pages。',
    }),
    mkTask(21, 2, '完善 AI 新闻与 GitHub 榜单章节说明', 'done', 1, 0.2, atDay(0, 14, 0), 2),
    mkTask(22, 2, '补充投资管理份额口径与 AI 深度分析指引', 'todo', 0.8, 0, atDay(0, 17, 30), 2),
    mkTask(3, 0, '复盘本月指数基金定投收益与回撤 #投资', 'todo', 3, 0, atDay(1, 20, 0), 2, { focusTotalSec: 1800 }),
    mkTask(4, 0, '评估本地 llama.cpp Qwen3 量化推理显存占用 #AI', 'todo', 4, 0, atDay(2, 18, 0), 3),
    mkTask(5, 0, '精读《数据密集型应用系统设计》第 7 章 #阅读', 'todo', 12, 0, atDay(4, 22, 0), 1),
    mkTask(51, 5, '整理隔离级别与快照读对比笔记', 'todo', 6, 0, atDay(3, 21, 0), 1),
    mkTask(6, 0, '整理本周收集的 6 个 MCP 工具仓库 #开源', 'todo', 2, 0, atDay(-1, 18, 0), 2),
    mkTask(7, 0, '晚间慢跑 5 公里并拉伸 #运动', 'todo', 0.5, 0, atDay(0, 21, 0), 1),
    mkTask(8, 0, '优化进程监控抽屉的曲线降采样算法 #性能', 'done', 5, 1, atDay(-1, 16, 0), 3, { focusTotalSec: 4200 }),
    mkTask(9, 0, '完成 SQLite VACUUM INTO 热备份回归验证 #工程', 'done', 4, 0.5, atDay(0, 12, 0), 3, { focusTotalSec: 2700 }),
    mkTask(10, 0, '给音乐模块增加 DLNA 音量防抖控制', 'done', 6, 4, atDay(-3, 20, 0), 2),
    mkTask(13, 0, '调研自建私有 Git 镜像服务', 'frozen', 15, 0, 0, 1),
    mkTask(14, 0, '尝试把旧版 CSV 台账手动迁移', 'dropped', 11, 0, 0, 1),
  ];

  function computeTodoStats() {
    const dailyCompleted = [];
    const dailyCreated = [];
    const donePattern = [2, 1, 3, 2, 0, 2, 4, 1, 3, 2, 3, 1, 2, 2];
    const createPattern = [2, 2, 1, 3, 1, 2, 2, 2, 1, 3, 2, 2, 1, 2];
    for (let i = 13; i >= 0; i--) {
      const md = shiftDate(-i).slice(5);
      dailyCompleted.push({ date: md, count: donePattern[13 - i] });
      dailyCreated.push({ date: md, count: createPattern[13 - i] });
    }
    const heatmap = [];
    for (let i = 364; i >= 0; i--) {
      const day = shiftDate(-i);
      const v = (i * 13 + 5) % 11;
      const count = v < 4 ? 0 : v < 7 ? 1 : v < 9 ? 2 : v === 9 ? 3 : 4;
      heatmap.push({ date: day, count });
    }
    return {
      total: 15, done: 7, unfinished: 8, dropped: 1, frozen: 1, failed: 0, running: 1,
      completedYesterday: 2, createdYesterday: 1,
      completedLast7Days: 14, completedPrev7Days: 11, createdLast7Days: 12,
      unfinishedByAge: [
        { label: '1天内', count: 3 },
        { label: '1–3天', count: 2 },
        { label: '3–7天', count: 2 },
        { label: '7–30天', count: 1 },
        { label: '30天以上', count: 0 },
      ],
      unfinishedWithin3d: 5, unfinishedWithin7d: 7, unfinishedWithin30d: 8,
      avgAgeDays: 3.4,
      dailyCompleted, dailyCreated,
      heatmap, heatStart: heatmap[0].date, heatEnd: heatmap[heatmap.length - 1].date,
      byPriority: [
        { priority: 1, total: 4, done: 1, todo: 3 },
        { priority: 2, total: 5, done: 2, todo: 3 },
        { priority: 3, total: 6, done: 4, todo: 2 },
      ],
      dueHealth: [
        { key: 'overdue', label: '已逾期', count: 1 },
        { key: 'today', label: '今天', count: 3 },
        { key: 'd3', label: '3天内', count: 3 },
        { key: 'd7', label: '7天内', count: 1 },
        { key: 'later', label: '更远', count: 0 },
        { key: 'none', label: '无期限', count: 0 },
      ],
      overdueUnfinished: 1,
      currentStreak: 8, bestStreak: 19, activeDays30: 24,
      avgCycleHours: 18.6, medianCycleHours: 14.2,
      dueDone: 6, onTimeDone: 5, onTimeRate: 5 / 6,
    };
  }

  function buildCheckinGoals() {
    const makeRecords = (goalId, daysList) => daysList.map((offset, idx) => ({
      id: goalId * 100 + idx + 1,
      goalId,
      day: shiftDate(offset),
      at: atDay(offset, 8, 30),
      backfill: false,
      streak: idx + 1,
      stone: idx === 2 ? 6 : 2,
      cultivation: idx === 2 ? 3 : 1,
      stoneLedgerId: 100 + idx,
      cultivationLedgerId: 200 + idx,
    })).reverse();
    return [
      {
        goal: { id: 1, title: '每天深度阅读技术文章 30 分钟', durationDays: 30, startDay: shiftDate(-17), endDay: shiftDate(12), createdAt: atDay(-17, 8), archivedAt: 0, renewCount: 2 },
        records: makeRecords(1, [-17,-16,-15,-14,-13,-11,-10,-9,-8,-7,-6,-5,-4,-3,-2,-1,0]),
        currentStreak: 12, bestStreak: 12, checkedToday: true,
        nextAward: { streak: 13, stone: 2, cultivation: 1 },
        remainingDays: 13, elapsedDays: 18, progress: 18 / 30,
      },
      {
        goal: { id: 2, title: '晚间无手机拉伸与冥想 15 分钟', durationDays: 7, startDay: shiftDate(-4), endDay: shiftDate(2), createdAt: atDay(-4, 9), archivedAt: 0, renewCount: 1 },
        records: makeRecords(2, [-4,-3,-2,-1]),
        currentStreak: 4, bestStreak: 4, checkedToday: false,
        nextAward: { streak: 5, stone: 2, cultivation: 1 },
        remainingDays: 3, elapsedDays: 5, progress: 5 / 7,
      },
      {
        goal: { id: 3, title: '复盘当日 AI 资讯与开源项目', durationDays: 14, startDay: shiftDate(-8), endDay: shiftDate(5), createdAt: atDay(-8, 10), archivedAt: 0, renewCount: 0 },
        records: makeRecords(3, [-8,-7,-6,-5,-4,-3,-2,-1,0]),
        currentStreak: 9, bestStreak: 9, checkedToday: true,
        nextAward: { streak: 10, stone: 2, cultivation: 1 },
        remainingDays: 6, elapsedDays: 9, progress: 9 / 14,
      },
    ];
  }

  function buildCheckinHeatmap() {
    const heatmap = [];
    let total = 0;
    for (let i = 364; i >= 0; i--) {
      const d = shiftDate(-i);
      const hash = ((i * 2654435761) >>> 0) % 100;
      const count = hash < 34 ? 0 : hash < 62 ? 1 : hash < 85 ? 2 : 3;
      total += count;
      heatmap.push({ date: d, count });
    }
    return { heatmap, heatStart: heatmap[0].date, heatEnd: heatmap[heatmap.length - 1].date, total };
  }

  const GAME_REWARDS = [
    { id: 1, title: '手冲精品咖啡一杯', cost: 40, icon: 'coffee', preset: true, sortOrder: 0, archived: false },
    { id: 2, title: '看一集喜欢的剧 / 纪录片', cost: 80, icon: 'video', preset: true, sortOrder: 1, archived: false },
    { id: 3, title: '吃一顿心仪的大餐', cost: 160, icon: 'food', preset: true, sortOrder: 2, archived: false },
    { id: 4, title: '周末半天完全自由时间', cost: 400, icon: 'sunrise', preset: true, sortOrder: 3, archived: false },
    { id: 5, title: '买一本技术书或独立游戏', cost: 260, icon: 'gift', preset: false, sortOrder: 4, archived: false },
  ];

  const GAME_REDEMPTIONS = [
    { id: 1, rewardId: 1, title: '手冲精品咖啡一杯', cost: 40, status: 'pending', createdAt: nowSec() - 3600 * 5, fulfilledAt: 0 },
    { id: 2, rewardId: 2, title: '看一集喜欢的剧 / 纪录片', cost: 80, status: 'fulfilled', createdAt: nowSec() - DAY * 3, fulfilledAt: nowSec() - DAY * 2 },
  ];

  const GAME_LEDGER = [
    { id: 10, at: nowSec() - 1800, kind: 'earn', currency: 'stone', amount: 72, reason: 'task_done', refType: 'todo', refId: 9, priority: 3, meta: '完成 SQLite VACUUM INTO 热备份回归验证（准时 ×1.2）' },
    { id: 9, at: nowSec() - 1800, kind: 'earn', currency: 'cultivation', amount: 40, reason: 'task_done', refType: 'todo', refId: 9, priority: 3, meta: '完成 SQLite VACUUM INTO 热备份回归验证' },
    { id: 8, at: nowSec() - 3600 * 5, kind: 'spend', currency: 'stone', amount: -40, reason: 'redeem', refType: 'redemption', refId: 1, priority: 0, meta: '兑换：手冲精品咖啡一杯' },
    { id: 7, at: nowSec() - 3600 * 8, kind: 'earn', currency: 'stone', amount: 10, reason: 'checkin', refType: 'checkin', refId: 117, priority: 0, meta: '打卡发放：每天深度阅读技术文章 30 分钟（含阶段发放）' },
    { id: 6, at: nowSec() - 3600 * 8, kind: 'earn', currency: 'cultivation', amount: 5, reason: 'checkin', refType: 'checkin', refId: 117, priority: 0, meta: '打卡发放：每天深度阅读技术文章 30 分钟' },
    { id: 5, at: nowSec() - DAY, kind: 'earn', currency: 'stone', amount: 60, reason: 'task_done', refType: 'todo', refId: 8, priority: 3, meta: '优化进程监控抽屉的曲线降采样算法' },
    { id: 4, at: nowSec() - DAY, kind: 'earn', currency: 'cultivation', amount: 40, reason: 'task_done', refType: 'todo', refId: 8, priority: 3, meta: '优化进程监控抽屉的曲线降采样算法' },
  ];

  const GAME_BADGES = {
    earned: 8,
    total: 12,
    badges: [
      { id: 'todo-first-done', name: '初露锋芒', category: 'todo', icon: '一', description: '完成第一个任务', target: 1, progress: 1, earned: true, earnedAt: nowSec() - 25 * DAY, step: 1, unit: '个任务', metric: 'todos_done' },
      { id: 'todo-important-ten', name: '迎难而上', category: 'todo', icon: '艰', description: '完成 10 个重要任务', target: 10, progress: 10, earned: true, earnedAt: nowSec() - 6 * DAY, step: 1, unit: '个任务', metric: 'important_done' },
      { id: 'todo-on-time-ten', name: '惜时如金', category: 'todo', icon: '时', description: '准时完成 10 个任务', target: 10, progress: 10, earned: true, earnedAt: nowSec() - 4 * DAY, step: 1, unit: '个任务', metric: 'on_time_done' },
      { id: 'todo-streak-seven', name: '连战连捷', category: 'todo', icon: '连', description: '连续完成 7 天', target: 7, progress: 7, earned: true, earnedAt: nowSec() - 2 * DAY, step: 1, unit: '天', metric: 'completion_streak' },
      { id: 'todo-fifty-done', name: '百战之姿', category: 'todo', icon: '百', description: '累计完成 50 个任务', target: 50, progress: 34, earned: false, earnedAt: 0, step: 1, unit: '个任务', metric: 'todos_done' },
      { id: 'todo-focus-day', name: '聚沙成塔', category: 'todo', icon: '专', description: '累计专注 24 小时', target: 24, progress: 14, earned: false, earnedAt: 0, step: 3600, unit: '小时', metric: 'focus_seconds' },
      { id: 'checkin-first', name: '迈出第一步', category: 'checkin', icon: '始', description: '完成首次打卡', target: 1, progress: 1, earned: true, earnedAt: nowSec() - 32 * DAY, step: 1, unit: '次打卡', metric: 'checkins_total' },
      { id: 'checkin-streak-seven', name: '七日不辍', category: 'checkin', icon: '七', description: '单个目标连续打卡 7 天', target: 7, progress: 7, earned: true, earnedAt: nowSec() - 5 * DAY, step: 1, unit: '天', metric: 'checkin_streak' },
      { id: 'checkin-goal-complete', name: '圆满收官', category: 'checkin', icon: '圆', description: '某个目标在时限内打满天数', target: 1, progress: 1, earned: true, earnedAt: nowSec() - 3 * DAY, step: 1, unit: '个目标', metric: 'checkin_completed_goal' },
      { id: 'checkin-renew-one', name: '再启新程', category: 'checkin', icon: '续', description: '累计续期打卡目标 1 次', target: 1, progress: 1, earned: true, earnedAt: nowSec() - 2 * DAY, step: 1, unit: '次续期', metric: 'checkin_renewals' },
      { id: 'checkin-streak-thirty', name: '月度坚守', category: 'checkin', icon: '月', description: '单个目标连续打卡 30 天', target: 30, progress: 12, earned: false, earnedAt: 0, step: 1, unit: '天', metric: 'checkin_streak' },
      { id: 'checkin-renew-five', name: '五轮不倦', category: 'checkin', icon: '轮', description: '累计续期打卡目标 5 次', target: 5, progress: 3, earned: false, earnedAt: 0, step: 1, unit: '次续期', metric: 'checkin_renewals' },
    ],
  };

  // -------------------------------------------------------------------------
  // Notes 数据
  // -------------------------------------------------------------------------
  const NOTES = [
    {
      id: 101,
      title: '百里觅码工作台 · 本地优先架构设计备忘',
      tags: ['架构', 'SQLite', 'Wails'],
      createdAt: nowSec() - 6 * DAY,
      updatedAt: nowSec() - 1800,
      deletedAt: 0,
      body: `# 本地优先架构设计备忘

## 1. 为什么坚持单文件工作台库？
工作台的所有个人数据——包括 **设置与加密密钥、笔记、TODO、修行流水账、独立打卡、仓库收藏、投资持仓与榜单快照**——全部统一落在 \`~/.bailiwork/baili-work.db\`。

- **零云端绑定**：离线状态可完整读写与检索。
- **备份原子化**：利用 SQLite \`VACUUM INTO\` 热导出一致快照，不锁主线程，打包进单个 ZIP。
- **密钥隔离加密**：AI API Key 与音乐凭证使用本机 AES-GCM 加密写入 \`secrets\` 表，明文永不落盘。

## 2. 跨模块联动设计
日常信息流转形成闭环：
1. 在 **AI 新闻** 或 **GitHub 榜单** 发现高价值内容；
2. 点击「转笔记」静默写入 Markdown 文档并自动带入出处链接；
3. 点击「转待办」进入 TODO 列表，开启专注计时并累积 **灵石** 与 **修为**。

## 3. 常用性能门禁检查
\`\`\`powershell
# 全量本地自检（规范门禁 + go vet/test + vue-tsc + vitest + vite build）
./scripts/check.ps1
\`\`\`

> 提示：笔记图片直接粘贴或拖入编辑器即可自动归档至 \`~/.bailiwork/notes/assets/\`，删除笔记不会误删被引用的图片资源。
`,
    },
    {
      id: 102,
      title: 'MCP Server 开发与调试踩坑记录',
      tags: ['AI', 'MCP', 'Go'],
      createdAt: nowSec() - 4 * DAY,
      updatedAt: nowSec() - 7200,
      deletedAt: 0,
      body: `# MCP Server 开发与调试踩坑记录\n\n## Stdio 传输注意\n- 所有调试日志必须输出到 \`stderr\`，禁止污染 \`stdout\` JSON-RPC 流。\n- 工具描述尽量短小明确，减少上下文开销。\n`,
    },
    {
      id: 103,
      title: '2026 Q4 资产配置与再平衡原则',
      tags: ['投资', '复盘'],
      createdAt: nowSec() - 9 * DAY,
      updatedAt: nowSec() - DAY,
      deletedAt: 0,
      body: `# 2026 Q4 资产配置与再平衡原则\n\n- 宽基指数占比控制在 55% 左右，短债与货币作为流动性垫。\n- 定投持仓在投资管理中使用「成本反推」锁定份额，避免净值刷新误覆盖。\n`,
    },
    {
      id: 104,
      title: 'Wails v2 跨平台打包清单（Win / macOS / Linux）',
      tags: ['Wails', 'CI'],
      createdAt: nowSec() - 12 * DAY,
      updatedAt: nowSec() - 3 * DAY,
      deletedAt: 0,
      body: `# Wails v2 跨平台打包清单\n\n- Windows：Inno Setup 6 + WebView2 Runtime\n- macOS：arm64 / amd64 双架构 DMG + ad-hoc codesign\n- Linux：Ubuntu 24.04 WebKit2GTK 4.1 + arm64 sysroot 交叉编译\n`,
    },
  ];

  const TRASH_NOTES = [
    {
      id: 201,
      title: '临时草稿：旧版命令行参数整理（已合并至手册）',
      tags: ['草稿', 'CLI'],
      excerpt: '早期的命令行 flag 草案，现已整合进 README 与在线使用手册的参考章节。',
      createdAt: nowSec() - 20 * DAY,
      updatedAt: nowSec() - 10 * DAY,
      deletedAt: nowSec() - 2 * DAY,
    },
    {
      id: 202,
      title: '测试粘贴图片链接与目录锚点跳转',
      tags: ['测试'],
      excerpt: '用于验证 Markdown 二级/三级标题自动生成右侧目录以及外部链接安全过滤。',
      createdAt: nowSec() - 15 * DAY,
      updatedAt: nowSec() - 8 * DAY,
      deletedAt: nowSec() - 5 * DAY,
    },
  ];

  // -------------------------------------------------------------------------
  // TrendShift 榜单 / 星图 / 收藏 数据
  // -------------------------------------------------------------------------
  const TREND_SEEDS = [
    { repo: 'openai/codex-cli', language: 'Rust', stars: 58420, forks: 4120, gained: 4280, description: 'Lightweight coding agent that runs in your terminal.', description_zh: '在终端里运行的轻量编码代理，直接读写仓库、跑测试并提交补丁，无需频繁切换上下文。', problem: '把「描述需求 → 修改代码 → 验证测试」整条链路收敛进命令行终端，提升工程效率。', tags: ['agent', 'cli', 'rust', 'ai coding assistant'], contributors: 248, license: 'Apache-2.0' },
    { repo: 'modelcontextprotocol/servers', language: 'TypeScript', stars: 46890, forks: 3640, gained: 3190, description: 'Reference servers for the Model Context Protocol.', description_zh: 'MCP 官方参考实现集合，把文件系统、数据库、浏览器与代码库包装成标准模型工具。', problem: '统一大模型接入外部系统的协议层，避免每个 AI 应用各自维护私有插件规范。', tags: ['mcp', 'ai agent', 'tools'], contributors: 215, license: 'MIT' },
    { repo: 'ggml-org/llama.cpp', language: 'C++', stars: 82450, forks: 12180, gained: 2640, description: 'LLM inference in C/C++ with minimal dependencies.', description_zh: '纯 C/C++ 大模型本地推理引擎，支持多级量化与 CPU/GPU 混合卸载，部署零框架依赖。', problem: '打破本地大模型对庞大深度学习框架的绑定，让消费级显卡甚至纯 CPU 也能流畅推理。', tags: ['local llm', 'inference', 'quantization'], contributors: 1520, license: 'MIT' },
    { repo: 'astral-sh/uv', language: 'Rust', stars: 54120, forks: 1680, gained: 2190, description: 'An extremely fast Python package and project manager.', description_zh: 'Rust 编写的极速 Python 包与项目管理器，统一虚拟环境、锁文件与工具运行。', problem: '终结 pip / poetry / pyenv 碎片化与慢速解析问题，将依赖安装速度提升一到两个数量级。', tags: ['python', 'packaging', 'rust'], contributors: 390, license: 'Apache-2.0' },
    { repo: 'langgenius/dify', language: 'TypeScript', stars: 94210, forks: 13840, gained: 1940, description: 'Production-ready platform for agentic workflow development.', description_zh: '面向生产环境的智能体工作流平台，可视化编排 RAG 知识库、工具调用与多模型路由。', problem: '把企业级 AI 应用开发中重复的编排、监控与提示词管理标准化，缩短上线周期。', tags: ['rag', 'ai workflow', 'ai agent'], contributors: 620, license: 'Apache-2.0' },
    { repo: 'zed-industries/zed', language: 'Rust', stars: 61320, forks: 4210, gained: 1680, description: 'High-performance, multiplayer code editor.', description_zh: 'GPU 加速的高性能多人协作代码编辑器，内置原生 AI 辅助编程与低延迟大文件渲染。', problem: '解决传统 Electron 编辑器内存高占用与响应延迟问题，原生集成实时协作体验。', tags: ['editor', 'ai coding assistant', 'gpu'], contributors: 560, license: 'GPL-3.0' },
    { repo: 'n8n-io/n8n', language: 'TypeScript', stars: 124800, forks: 38200, gained: 1520, description: 'Fair-code workflow automation with native AI capabilities.', description_zh: '可自托管的可视化工作流自动化平台，支持 400+ 应用连接器与原生 AI Agent 节点。', problem: '在保障数据私有化前提下，快速串联多个 API、Webhook 与大模型自动化任务。', tags: ['automation', 'ai workflow', 'self-hosted'], contributors: 690, license: 'Sustainable Use' },
    { repo: 'microsoft/markitdown', language: 'Python', stars: 68940, forks: 4510, gained: 1290, description: 'Convert files and Office documents to Markdown for LLM pipelines.', description_zh: '将 PDF、Word、Excel、PPT 与音视频元数据一键转换为结构化 Markdown，适配大模型输入。', problem: '消除 RAG 数据预处理阶段针对各类 Office 文档重复编写解析器的痛点。', tags: ['markdown', 'rag', 'parser'], contributors: 112, license: 'MIT' },
    { repo: 'browser-use/browser-use', language: 'Python', stars: 59310, forks: 6420, gained: 1120, description: 'Make websites accessible for AI agents.', description_zh: '让 AI 智能体直接理解 DOM 并自动化操作真实浏览器的开源框架，支持视觉与结构双驱动。', problem: '打通智能体操作无 API 网页应用的最后一公里，实现端到端表单与信息采集自动化。', tags: ['browser automation', 'ai agent', 'web scraping'], contributors: 184, license: 'MIT' },
    { repo: 'shadcn-ui/ui', language: 'TypeScript', stars: 96400, forks: 6120, gained: 940, description: 'Beautifully designed components that you can copy and paste.', description_zh: '源码直拷式现代 UI 组件库，无黑盒依赖升级风险，支持按需定制无障碍交互组件。', problem: '把组件代码完全交还给业务仓库，避免传统组件库深度魔改样式的维护困境。', tags: ['ui components', 'tailwind', 'web'], contributors: 365, license: 'MIT' },
    { repo: 'comfyanonymous/ComfyUI', language: 'Python', stars: 79820, forks: 8740, gained: 860, description: 'The most powerful and modular diffusion model GUI.', description_zh: '高度模块化的节点式多模态图像与视频生成工作流引擎，全面支持主流开源扩散模型。', problem: '用可视化有向无环图替代固定表单，让复杂文生图/图生视频管线可复用、可分享。', tags: ['ai image generation', 'ai video generation', 'multimodal'], contributors: 420, license: 'GPL-3.0' },
    { repo: 'anthropics/skills', language: 'Markdown', stars: 31240, forks: 2910, gained: 780, description: 'Curated agent skills and workflow templates.', description_zh: '精选编码智能体技能包与可复用工作流模板，覆盖代码审查、测试与文档自动化。', problem: '将团队最佳实践沉淀为可加载的标准化技能文件，提升智能体跨项目一致性。', tags: ['ai skills', 'curated list', 'ai agent'], contributors: 95, license: 'MIT' },
  ];

  function buildTrendItems(source) {
    const scale = { daily: 1, weekly: 3.4, monthly: 8.2, yearly: 26, 'live-mentions': 0.6, 'github-trending': 1.6 }[source] || 1;
    return TREND_SEEDS.map((s, i) => {
      const gained = Math.round(s.gained * scale);
      const prevRank = i === 1 || i === 4 ? 0 : Math.max(1, i + 1 + ((i * 3) % 5) - 2);
      const rank = i + 1;
      return {
        rank,
        repo: s.repo,
        repo_url: `https://github.com/${s.repo}`,
        stars: s.stars,
        forks: s.forks,
        stars_gained: gained,
        score: Math.round(gained * 1.7 + s.forks / 40),
        language: s.language,
        description: s.description,
        description_zh: s.description_zh,
        problem_solved_zh: s.problem,
        tags: s.tags,
        period_label: source === 'daily' ? '24 小时' : '7 天',
        repo_created_at: `202${(i % 5) + 1}-0${(i % 9) + 1}-12`,
        mention_platforms: source === 'live-mentions' ? ['Hacker News', 'Reddit', 'X'] : [],
        like_count: source === 'live-mentions' ? Math.round(gained / 3) : 0,
        bookmark_count: source === 'live-mentions' ? Math.round(gained / 5) : 0,
        best_ranking: source === 'github-trending' ? Math.max(1, (i % 5) + 1) : 0,
        featured_count: source === 'github-trending' ? 16 - i : 0,
        contributors: s.contributors,
        license_name: s.license,
        is_new: prevRank === 0,
        times_listed: prevRank === 0 ? 1 : 4 + ((i * 3) % 14),
        first_seen_date: shiftDate(-12 - i * 3),
        last_seen_date: shiftDate(prevRank === 0 ? 0 : -1),
        prev_rank: prevRank,
        rank_change: prevRank === 0 ? 0 : prevRank - rank,
      };
    });
  }

  const FAVORITES = TREND_SEEDS.slice(0, 6).map((s, i) => ({
    repo: s.repo,
    source: ['daily', 'weekly', 'monthly', 'github-trending', 'weekly', 'yearly'][i],
    repo_url: `https://github.com/${s.repo}`,
    language: s.language,
    description: s.description,
    description_zh: s.description_zh,
    problem_solved_zh: s.problem,
    tags: s.tags,
    stars: s.stars,
    forks: s.forks,
    score: Math.round(s.gained * 1.7),
    note: [
      '重点参考终端 Agent 的沙箱权限与 diff 回滚设计',
      '用于构建工作台本地工具调用与数据源扩展协议',
      '已在本机 RTX 4070 部署 Q4_K_M 量化模型，吞吐 78 tok/s',
      'Python 工具脚本统一迁移到 uv 管理，环境初始化仅 2 秒',
      '可作为知识库 RAG 工作流编排方案的参考对标',
      '研究其 GPUI 渲染管线在多标签页下的帧率优化',
    ][i],
    created_at: nowSec() - (i + 1) * 3 * DAY,
  }));

  function buildTrendAtlas() {
    const topicsDef = [
      { key: 'agent', label: 'AI 智能体', description: 'Agent 框架、MCP、记忆与自动化编排' },
      { key: 'llm', label: '模型与基建', description: '大模型推理、RAG、评测与本地部署' },
      { key: 'coding', label: 'AI 编程', description: '编码助手、代码审查与开发工作流' },
      { key: 'multimodal', label: '多模态创作', description: '图像、视频、语音与视觉生成项目' },
      { key: 'automation', label: '爬虫与自动化', description: '网页抓取、浏览器自动化与代理' },
      { key: 'skills', label: '技能与资源', description: 'Agent Skill、精选清单与学习资料' },
      { key: 'engineering', label: '工程与 Web', description: 'UI 组件、自托管服务与基础设施' },
    ];
    const topicMap = ['coding', 'agent', 'llm', 'engineering', 'agent', 'coding', 'automation', 'llm', 'automation', 'engineering', 'multimodal', 'skills'];
    const repos = TREND_SEEDS.map((s, i) => ({
      repo: s.repo,
      repo_url: `https://github.com/${s.repo}`,
      stars: s.stars,
      language: s.language,
      topic: topicMap[i],
      description: s.description,
      description_zh: s.description_zh,
      tags: s.tags,
      sources: ['daily', 'weekly'],
      best_rank: i + 1,
      times_listed: 5 + i,
      first_seen_at: shiftDate(-28),
      last_seen_at: shiftDate(0),
    }));
    // 追加扩展星座节点让星图视觉更饱满
    const extras = [
      ['vllm-project/vllm', 'Python', 49200, 'llm', '高吞吐大模型推理服务引擎，PagedAttention 显著提升显存利用率'],
      ['ollama/ollama', 'Go', 132000, 'llm', '一行命令在本地运行与管理开源大模型'],
      ['langchain-ai/langgraph', 'Python', 19800, 'agent', '基于有状态图结构的可靠多智能体编排框架'],
      ['crewAIInc/crewAI', 'Python', 34100, 'agent', '面向角色协作的多智能体自动化框架'],
      ['cline/cline', 'TypeScript', 44600, 'coding', 'IDE 内自主规划并执行多文件修改的开源编码智能体'],
      ['Aider-AI/aider', 'Python', 32900, 'coding', '深度集成 Git 提交历史的终端结对编程助手'],
      ['black-forest-labs/flux', 'Python', 25400, 'multimodal', '新一代高保真开源文生图基础模型'],
      ['fishaudio/fish-speech', 'Python', 21600, 'multimodal', '低延迟多语种零样本语音克隆与 TTS 引擎'],
      ['mendableai/firecrawl', 'TypeScript', 38500, 'automation', '将任意网站抓取并清洗为 LLM 就绪的 Markdown 数据'],
      ['microsoft/playwright', 'TypeScript', 74200, 'automation', '跨浏览器端到端自动化测试与网页采集工具'],
      ['punkpeye/awesome-mcp-servers', 'Markdown', 41200, 'skills', '社区维护的精选 MCP Server 目录与接入指南'],
      ['vuejs/core', 'TypeScript', 51400, 'engineering', '渐进式现代前端响应式框架'],
    ];
    extras.forEach(([repo, language, stars, topic, zh], idx) => {
      repos.push({
        repo, repo_url: `https://github.com/${repo}`, stars, language, topic,
        description: zh, description_zh: zh, tags: [topic], sources: ['weekly', 'monthly'],
        best_rank: 3 + (idx % 9), times_listed: 8 + idx, first_seen_at: shiftDate(-40), last_seen_at: shiftDate(-1),
      });
    });
    const topics = topicsDef.map((t) => ({ ...t, count: repos.filter((r) => r.topic === t.key).length }));
    return { generated_at: `${shiftDate(0)} 08:30:00`, latest_date: shiftDate(0), total: repos.length, topics, repos };
  }

  // -------------------------------------------------------------------------
  // AI 新闻 数据
  // -------------------------------------------------------------------------
  const AINEWS_CACHE = {
    fromCache: true, stale: false,
    fetchedAt: new Date(FIXED_NOW_MS - 180_000).toISOString(),
    expiresAt: new Date(FIXED_NOW_MS + 420_000).toISOString(),
    warning: '',
  };

  const AINEWS_ITEMS = [
    {
      id: 'n1', title: 'OpenAI 发布轻量级本地编码 Agent 更新，原生支持多仓库并发验证与沙箱快照',
      originalTitle: 'OpenAI ships lightweight local coding agent with parallel sandbox verification',
      summary: '新版本在终端工作流中引入增量沙箱与并行测试运行器，可在提交补丁前自动校验类型检查、单测与构建产物，大幅缩短长任务迭代周期。',
      source: { name: 'TechCrunch' },
      links: { aihot: 'https://aihot.news', original: 'https://techcrunch.com' },
      publishedAt: new Date(FIXED_NOW_MS - 42 * 60_000).toISOString(),
      discoveredAt: new Date(FIXED_NOW_MS - 35 * 60_000).toISOString(),
      category: 'ai-products', score: 96, selected: true,
      reason: '多信源高度关注，直接影响本地开发工作流与终端编码助手体验。',
    },
    {
      id: 'n2', title: 'Google 公布新一代多模态推理模型技术报告：长上下文延迟降低 42%，端侧量化精度提升',
      originalTitle: 'Google publishes next-gen multimodal reasoning technical report',
      summary: '报告重点拆解了稀疏专家路由与动态视觉令牌压缩方案，在 1M 上下文窗口下仍能保持稳定的代码检索与图表理解准确率。',
      source: { name: 'Google DeepMind Blog' },
      links: { aihot: 'https://aihot.news', original: 'https://deepmind.google' },
      publishedAt: new Date(FIXED_NOW_MS - 2 * 3600_000).toISOString(),
      discoveredAt: new Date(FIXED_NOW_MS - 110 * 60_000).toISOString(),
      category: 'ai-models', score: 94, selected: true,
      reason: '一手官方技术报告，包含完整评测基准与架构细节。',
    },
    {
      id: 'n3', title: 'Anthropic 开放 MCP 远程鉴权与流式传输新规范，简化跨团队企业级工具集成',
      originalTitle: 'Anthropic updates MCP remote authentication and streamable HTTP spec',
      summary: '规范统一了 OAuth 2.1 令牌刷新与断线重连语义，让桌面工作台与云端 Agent 均可通过单一网关安全调用内网数据工具。',
      source: { name: 'Anthropic Engineering' },
      links: { aihot: 'https://aihot.news', original: 'https://anthropic.com' },
      publishedAt: new Date(FIXED_NOW_MS - 4 * 3600_000).toISOString(),
      discoveredAt: new Date(FIXED_NOW_MS - 230 * 60_000).toISOString(),
      category: 'industry', score: 91, selected: true,
      reason: 'MCP 生态核心基础设施升级，客户端与服务端均受益。',
    },
    {
      id: 'n4', title: '论文精读：基于过程奖励模型的自演化代码调试框架，在 SWE-bench 上实现新突破',
      originalTitle: 'Process-Supervised Self-Evolving Debugging Agents on SWE-bench',
      summary: '研究团队提出分步错误定位奖励机制，避免模型在盲目重试中污染上下文，仅用一半推理预算即达到更高修复通过率。',
      source: { name: 'arXiv cs.SE' },
      links: { aihot: 'https://aihot.news', original: 'https://arxiv.org' },
      publishedAt: new Date(FIXED_NOW_MS - 6 * 3600_000).toISOString(),
      discoveredAt: new Date(FIXED_NOW_MS - 340 * 60_000).toISOString(),
      category: 'paper', score: 89, selected: true,
      reason: '工程实用性强，评测方法透明且代码已开源。',
    },
    {
      id: 'n5', title: '实战教程：在消费级 16GB 显存显卡上使用 llama.cpp + 投机采样加速本地模型 2.3 倍',
      originalTitle: 'Speculative decoding on 16GB consumer GPUs with llama.cpp',
      summary: '详细对比不同草稿模型尺寸与 KV Cache 量化档位对中文长文本生成速度的影响，附完整启动参数与显存占用实测表。',
      source: { name: 'Hacker News' },
      links: { aihot: 'https://aihot.news', original: 'https://news.ycombinator.com' },
      publishedAt: new Date(FIXED_NOW_MS - 9 * 3600_000).toISOString(),
      discoveredAt: new Date(FIXED_NOW_MS - 510 * 60_000).toISOString(),
      category: 'tip', score: 87, selected: true,
      reason: '高赞实操教程，适合本机 GPU 推理玩家直接复现。',
    },
  ];

  const AINEWS_HOT = [
    { rank: 1, id: 'h1', storyPublicId: 'story-agent-cli', title: '终端编码智能体进入「原生沙箱 + 并行验证」新阶段', source: { name: 'TechCrunch' }, links: { aihot: 'https://aihot.news/hot', original: 'https://aihot.news/hot', story: 'https://aihot.news/hot' }, sourceCount: 14, signalCount: 62, participantCount: 84, sourceNames: ['TechCrunch', 'The Verge', 'Hacker News', 'IT之家', '机器之心'], latestAt: new Date(FIXED_NOW_MS - 35 * 60_000).toISOString() },
    { rank: 2, id: 'h2', storyPublicId: 'story-mcp-spec', title: 'MCP 远程流式传输规范定稿，主流开发工具宣布跟进支持', source: { name: 'Anthropic Engineering' }, links: { aihot: 'https://aihot.news/hot', original: 'https://aihot.news/hot', story: 'https://aihot.news/hot' }, sourceCount: 11, signalCount: 48, participantCount: 59, sourceNames: ['Anthropic Blog', 'GitHub Changelog', 'InfoQ', '量子位'], latestAt: new Date(FIXED_NOW_MS - 2 * 3600_000).toISOString() },
    { rank: 3, id: 'h3', storyPublicId: 'story-local-llm', title: '开源端侧 30B MoE 推理模型走红：单张 16GB 显卡跑出 75 tok/s', source: { name: 'Hugging Face' }, links: { aihot: 'https://aihot.news/hot', original: 'https://aihot.news/hot', story: 'https://aihot.news/hot' }, sourceCount: 9, signalCount: 41, participantCount: 63, sourceNames: ['Hugging Face', 'Reddit LocalLLaMA', 'Hacker News'], latestAt: new Date(FIXED_NOW_MS - 4 * 3600_000).toISOString() },
    { rank: 4, id: 'h4', storyPublicId: 'story-multimodal', title: '多模态长上下文成本继续下探，视觉文档解析准确率逼近人工', source: { name: 'Google DeepMind' }, links: { aihot: 'https://aihot.news/hot', original: 'https://aihot.news/hot', story: 'https://aihot.news/hot' }, sourceCount: 8, signalCount: 35, participantCount: 47, sourceNames: ['DeepMind Blog', 'VentureBeat', '36氪'], latestAt: new Date(FIXED_NOW_MS - 6 * 3600_000).toISOString() },
    { rank: 5, id: 'h5', storyPublicId: 'story-quota', title: '多家主流 AI 编程订阅服务调整周额度重置策略与峰值补偿机制', source: { name: 'The Information' }, links: { aihot: 'https://aihot.news/hot', original: 'https://aihot.news/hot', story: 'https://aihot.news/hot' }, sourceCount: 7, signalCount: 29, participantCount: 51, sourceNames: ['X / Official', 'The Verge', '少数派'], latestAt: new Date(FIXED_NOW_MS - 8 * 3600_000).toISOString() },
  ];

  const AINEWS_STORY = {
    publicId: 'story-agent-cli',
    title: '终端编码智能体进入「原生沙箱 + 并行验证」新阶段',
    status: 'active',
    sourceCount: 14, reportCount: 6,
    firstReportAt: new Date(FIXED_NOW_MS - 18 * 3600_000).toISOString(),
    latestAt: new Date(FIXED_NOW_MS - 35 * 60_000).toISOString(),
    latest: '开源与商业终端编码代理同步引入轻量级文件快照与并发测试，开发闭环从「单步补全」彻底转向「可回滚的自主验证」。',
    digest: '过去 24 小时内，多家 AI 编程团队密集更新了终端 Agent 运行时能力。核心变化集中在三点：\n\n1. 原生沙箱隔离成为标配：在执行依赖安装与命令测试时自动隔离宿主机环境，显著降低误操作风险。\n\n2. 并行验证替代串行等待：类型检查、静态扫描与单元测试并发执行，失败日志按最小上下文回灌模型。\n\n3. 与本地工作台深度融合：开发者可将调研到的热点事件与仓库直接转存笔记或待办，形成长期知识复利。',
    digestUpdatedAt: new Date(FIXED_NOW_MS - 30 * 60_000).toISOString(),
    links: { aihot: 'https://aihot.news/hot' },
    reports: [
      { id: 'r1', title: '官方发布说明：新增并行验证器与增量文件系统回滚', summary: '详解新版沙箱在 Windows / macOS / Linux 上的权限边界与性能开销测试数据。', source: { name: 'OpenAI Developers', firstParty: true }, publishedAt: new Date(FIXED_NOW_MS - 42 * 60_000).toISOString(), links: { aihot: 'https://aihot.news', original: 'https://openai.com' } },
      { id: 'r2', title: '实测对比：终端编码代理在大型 Go + Vue 单仓中的任务通过率', summary: '在包含 400+ 文件的真实桌面工程中，引入确定性检查脚本后首轮修复成功率提升 28%。', source: { name: 'Hacker News 深度评测', firstParty: false }, publishedAt: new Date(FIXED_NOW_MS - 3 * 3600_000).toISOString(), links: { aihot: 'https://aihot.news', original: 'https://news.ycombinator.com' } },
    ],
    storyline: [
      { publicId: 'story-mcp-spec', title: 'MCP 远程流式传输规范定稿', relation: '关联技术进展', links: { aihot: 'https://aihot.news', api: '' } },
    ],
    related: [],
  };

  const AINEWS_DAILY = {
    date: shiftDate(0),
    generatedAt: new Date(FIXED_NOW_MS - 2 * 3600_000).toISOString(),
    windowStart: new Date(FIXED_NOW_MS - 26 * 3600_000).toISOString(),
    windowEnd: new Date(FIXED_NOW_MS - 2 * 3600_000).toISOString(),
    links: { aihot: 'https://aihot.news/daily' },
    lead: {
      title: '今日头条：终端编码智能体迎来并行沙箱升级，端侧 MoE 推理速度再刷新高',
      leadParagraph: '今日 AI 工程圈聚焦「可执行验证闭环」与「消费级硬件本地推理」。一方面，主流编码代理纷纷补齐沙箱隔离与并行校验；另一方面，30B 级稀疏激活模型在 16GB 显存设备上实现接近云端流式体验。',
    },
    highlights: [
      { id: 'hl1', title: 'MCP Streamable HTTP 与 OAuth 2.1 正式落地', summary: '跨端工具接入进一步标准化，减少自建鉴权代理成本。', source: { name: 'Anthropic Engineering' }, links: { aihot: 'https://aihot.news', original: 'https://anthropic.com' } },
      { id: 'hl2', title: 'llama.cpp 投机采样实测提速 2.3x', summary: '配合 Q4_K_M 量化与轻量草稿模型，长文中文输出吞吐大幅改善。', source: { name: 'Hacker News' }, links: { aihot: 'https://aihot.news', original: 'https://news.ycombinator.com' } },
    ],
    sections: [
      {
        label: '模型与架构',
        items: [
          { id: 's1', title: '新一代多模态长上下文技术报告发布', summary: '动态视觉令牌压缩让百万级上下文延迟下降 42%，表格与代码截图理解更精准。', source: { name: 'Google DeepMind' }, links: { aihot: 'https://aihot.news', original: 'https://deepmind.google' } },
          { id: 's2', title: '过程奖励模型助力自演化代码调试', summary: '通过细粒度定位奖励减少无效上下文堆积，推理成本减半。', source: { name: 'arXiv cs.SE' }, links: { aihot: 'https://aihot.news', original: 'https://arxiv.org' } },
        ],
      },
      {
        label: '开发工具与生态',
        items: [
          { id: 's3', title: '终端编码代理支持并行测试与文件快照回滚', summary: '大幅提升跨文件重构安全性，失败修改可一键回退。', source: { name: 'TechCrunch' }, links: { aihot: 'https://aihot.news', original: 'https://techcrunch.com' } },
        ],
      },
    ],
    flashes: [
      { id: 'f1', title: 'SQLite 发布新版本进一步优化 WAL 并发读取与 VACUUM INTO 内存占用', source: { name: 'SQLite Release' }, links: { aihot: 'https://aihot.news', original: 'https://sqlite.org' }, publishedAt: new Date(FIXED_NOW_MS - 3 * 3600_000).toISOString() },
      { id: 'f2', title: 'VitePress 与 Vue 3.5 工具链生态持续提速，静态文档站构建进入秒级', source: { name: 'Vue Blog' }, links: { aihot: 'https://aihot.news', original: 'https://vuejs.org' }, publishedAt: new Date(FIXED_NOW_MS - 5 * 3600_000).toISOString() },
    ],
  };

  // -------------------------------------------------------------------------
  // 投资管理 & 股票市场 数据
  // -------------------------------------------------------------------------
  const INVEST_HOLDINGS = [
    { id: 1, platform: '天天基金', code: '510300', name: '沪深300ETF联接A', assetType: 'index', assetTypeLabel: '指数', buyDate: '2026-03-18', principal: 50000, shares: 11842.6, shareBasis: 'cost', currentBalance: 56420.8, nav: 4.7642, navDate: shiftDate(-1), dailyProfit: 386.4, totalProfit: 6420.8, profitRate: 0.1284, annualizedRate: 0.1742, holdingDays: 274, note: '每周三定投，采用成本反推锁定份额', updatedAt: FIXED_NOW_MS },
    { id: 2, platform: '券商', code: '300750', name: '宁德时代', assetType: 'stock', assetTypeLabel: '股票', buyDate: '2026-05-12', principal: 36000, shares: 200, shareBasis: 'nav', currentBalance: 41680.0, nav: 208.40, navDate: shiftDate(-1), dailyProfit: 620.0, totalProfit: 5680.0, profitRate: 0.1578, annualizedRate: 0.2785, holdingDays: 219, note: '新能源龙头波段核心仓位', updatedAt: FIXED_NOW_MS },
    { id: 3, platform: '支付宝', code: '004253', name: '国泰黄金ETF联接C', assetType: 'qdii', assetTypeLabel: 'QDII', buyDate: '2026-04-02', principal: 25000, shares: 10912.2, shareBasis: 'nav', currentBalance: 27845.5, nav: 2.5518, navDate: shiftDate(-1), dailyProfit: 142.3, totalProfit: 2845.5, profitRate: 0.1138, annualizedRate: 0.1650, holdingDays: 259, note: '组合对冲底仓，控制整体最大回撤', updatedAt: FIXED_NOW_MS },
    { id: 4, platform: '且慢', code: '000198', name: '天弘余额宝货币', assetType: 'money', assetTypeLabel: '货币', buyDate: '2026-01-10', principal: 30000, shares: 30512.4, shareBasis: 'nav', currentBalance: 30512.4, nav: 1.0000, navDate: shiftDate(-1), dailyProfit: 1.85, totalProfit: 512.4, profitRate: 0.0171, annualizedRate: 0.0182, holdingDays: 341, note: '日常流动资金与补仓现金储备', updatedAt: FIXED_NOW_MS },
    { id: 5, platform: '天天基金', code: '003376', name: '广发中债7-10年国开债A', assetType: 'bond', assetTypeLabel: '债券', buyDate: '2026-02-20', principal: 20000, shares: 14925.4, shareBasis: 'nav', currentBalance: 20968.2, nav: 1.4049, navDate: shiftDate(-1), dailyProfit: -28.6, totalProfit: 968.2, profitRate: 0.0484, annualizedRate: 0.0592, holdingDays: 300, note: '稳健利率债配置', updatedAt: FIXED_NOW_MS },
  ];

  function buildInvestOverview() {
    const daily = [];
    for (let i = 29; i >= 0; i--) {
      const wave = Math.sin(i * 0.55) * 680 + Math.cos(i * 0.25) * 320 + 140;
      daily.push({ date: shiftDate(-i - 1), profit: Math.round(wave) });
    }
    const principal = INVEST_HOLDINGS.reduce((s, h) => s + h.principal, 0);
    const currentBalance = INVEST_HOLDINGS.reduce((s, h) => s + h.currentBalance, 0);
    const dailyProfit = INVEST_HOLDINGS.reduce((s, h) => s + h.dailyProfit, 0);
    const totalProfit = currentBalance - principal;
    return {
      holdings: INVEST_HOLDINGS,
      totals: { principal, currentBalance, dailyProfit, totalProfit, profitRate: totalProfit / principal },
      allocation: [
        { assetType: 'index', label: '指数', balance: 56420.8, ratio: 56420.8 / currentBalance },
        { assetType: 'stock', label: '股票', balance: 41680.0, ratio: 41680.0 / currentBalance },
        { assetType: 'money', label: '货币', balance: 30512.4, ratio: 30512.4 / currentBalance },
        { assetType: 'qdii', label: 'QDII', balance: 27845.5, ratio: 27845.5 / currentBalance },
        { assetType: 'bond', label: '债券', balance: 20968.2, ratio: 20968.2 / currentBalance },
      ],
      daily,
    };
  }

  const STOCK_ROWS = [
    { code: '600519', name: '贵州茅台', exchange: 'sh', board: 'sh-main', secId: '1.600519', price: 1568.50, changePct: 1.42, fetchedAt: nowSec(), industry: '酿酒行业', marketCap: 19700e8, pe: 23.4, pb: 8.6, amount: 52.4e8, turnover: 0.27, listedAt: 20010827, watched: true },
    { code: '300750', name: '宁德时代', exchange: 'sz', board: 'chinext', secId: '0.300750', price: 208.40, changePct: 2.86, fetchedAt: nowSec(), industry: '电池', marketCap: 9160e8, pe: 21.8, pb: 4.5, amount: 84.2e8, turnover: 0.96, listedAt: 20180611, watched: true },
    { code: '688981', name: '中芯国际', exchange: 'sh', board: 'star', secId: '1.688981', price: 96.80, changePct: 3.45, fetchedAt: nowSec(), industry: '半导体', marketCap: 7690e8, pe: 86.2, pb: 5.2, amount: 61.5e8, turnover: 1.48, listedAt: 20200716, watched: true },
    { code: '601398', name: '工商银行', exchange: 'sh', board: 'sh-main', secId: '1.601398', price: 7.42, changePct: 0.54, fetchedAt: nowSec(), industry: '银行', marketCap: 26450e8, pe: 6.2, pb: 0.64, amount: 18.6e8, turnover: 0.14, listedAt: 20061027, watched: false },
    { code: '002594', name: '比亚迪', exchange: 'sz', board: 'sz-main', secId: '0.002594', price: 292.60, changePct: 1.95, fetchedAt: nowSec(), industry: '汽车整车', marketCap: 8510e8, pe: 22.7, pb: 5.4, amount: 46.8e8, turnover: 0.88, listedAt: 20110630, watched: false },
    { code: '300059', name: '东方财富', exchange: 'sz', board: 'chinext', secId: '0.300059', price: 24.35, changePct: -0.62, fetchedAt: nowSec(), industry: '证券', marketCap: 3840e8, pe: 31.2, pb: 4.1, amount: 72.1e8, turnover: 1.85, listedAt: 20100319, watched: false },
    { code: '688041', name: '海光信息', exchange: 'sh', board: 'star', secId: '1.688041', price: 142.30, changePct: 4.18, fetchedAt: nowSec(), industry: '半导体', marketCap: 3310e8, pe: 112.4, pb: 14.8, amount: 54.9e8, turnover: 1.72, listedAt: 20220812, watched: true },
    { code: '000858', name: '五粮液', exchange: 'sz', board: 'sz-main', secId: '0.000858', price: 136.80, changePct: -0.85, fetchedAt: nowSec(), industry: '酿酒行业', marketCap: 5310e8, pe: 16.9, pb: 4.0, amount: 28.4e8, turnover: 0.53, listedAt: 19980427, watched: false },
    { code: '600900', name: '长江电力', exchange: 'sh', board: 'sh-main', secId: '1.600900', price: 29.84, changePct: 0.34, fetchedAt: nowSec(), industry: '电力行业', marketCap: 7300e8, pe: 22.1, pb: 3.4, amount: 15.2e8, turnover: 0.21, listedAt: 20031118, watched: false },
    { code: '600036', name: '招商银行', exchange: 'sh', board: 'sh-main', secId: '1.600036', price: 41.20, changePct: 1.12, fetchedAt: nowSec(), industry: '银行', marketCap: 10390e8, pe: 6.9, pb: 1.02, amount: 31.7e8, turnover: 0.38, listedAt: 20020409, watched: false },
    { code: '002475', name: '立讯精密', exchange: 'sz', board: 'sz-main', secId: '0.002475', price: 42.65, changePct: 2.38, fetchedAt: nowSec(), industry: '消费电子', marketCap: 3080e8, pe: 23.1, pb: 4.7, amount: 38.4e8, turnover: 1.24, listedAt: 20100915, watched: false },
    { code: '300308', name: '中际旭创', exchange: 'sz', board: 'chinext', secId: '0.300308', price: 148.90, changePct: 5.12, fetchedAt: nowSec(), industry: '通信设备', marketCap: 1670e8, pe: 33.4, pb: 9.8, amount: 69.3e8, turnover: 4.12, listedAt: 20120410, watched: true },
    { code: '688256', name: '寒武纪', exchange: 'sh', board: 'star', secId: '1.688256', price: 542.00, changePct: 6.24, fetchedAt: nowSec(), industry: '半导体', marketCap: 2260e8, pe: 0, pb: 38.5, amount: 63.1e8, turnover: 2.86, listedAt: 20200720, watched: false },
    { code: '920002', name: '万达轴承', exchange: 'bj', board: 'bse', secId: '0.920002', price: 68.40, changePct: 3.16, fetchedAt: nowSec(), industry: '通用设备', marketCap: 22e8, pe: 36.2, pb: 3.1, amount: 1.9e8, turnover: 6.84, listedAt: 20240530, watched: false },
    { code: '835185', name: '贝特瑞', exchange: 'bj', board: 'bse', secId: '0.835185', price: 24.85, changePct: 1.64, fetchedAt: nowSec(), industry: '电池', marketCap: 278e8, pe: 18.4, pb: 2.2, amount: 3.6e8, turnover: 1.32, listedAt: 20211115, watched: false },
    { code: '603259', name: '药明康德', exchange: 'sh', board: 'sh-main', secId: '1.603259', price: 58.90, changePct: -1.24, fetchedAt: nowSec(), industry: '医疗服务', marketCap: 1710e8, pe: 17.6, pb: 3.0, amount: 29.5e8, turnover: 1.73, listedAt: 20180508, watched: false },
  ];

  const STOCK_INDUSTRIES = [
    { name: '半导体', count: 162, avgChange: 3.64, marketCap: 46800e8 },
    { name: '银行', count: 42, avgChange: 0.78, marketCap: 118200e8 },
    { name: '电池', count: 78, avgChange: 2.15, marketCap: 21400e8 },
    { name: '通信设备', count: 114, avgChange: 3.12, marketCap: 19600e8 },
    { name: '消费电子', count: 136, avgChange: 1.84, marketCap: 24900e8 },
    { name: '酿酒行业', count: 40, avgChange: -0.46, marketCap: 34200e8 },
    { name: '汽车整车', count: 24, avgChange: 1.52, marketCap: 19800e8 },
    { name: '软件开发', count: 198, avgChange: 2.48, marketCap: 18500e8 },
    { name: '证券', count: 50, avgChange: -0.35, marketCap: 31200e8 },
    { name: '电力行业', count: 84, avgChange: 0.42, marketCap: 28400e8 },
    { name: '医疗服务', count: 64, avgChange: -1.18, marketCap: 12100e8 },
    { name: '通用设备', count: 218, avgChange: 1.24, marketCap: 16300e8 },
  ];

  // -------------------------------------------------------------------------
  // 系统工具（端口 / GPU / 进程 / 硬件规格）
  // -------------------------------------------------------------------------
  const PORT_ENTRIES = [
    { protocol: 'TCP', family: 'IPv4', address: '0.0.0.0', port: 443, local: '0.0.0.0:443', scope: 'all', scopeLabel: '对外暴露', pid: 4120, process: 'caddy.exe', path: 'C:\\Tools\\caddy\\caddy.exe', restricted: false },
    { protocol: 'TCP', family: 'IPv4', address: '127.0.0.1', port: 11434, local: '127.0.0.1:11434', scope: 'loopback', scopeLabel: '仅本机', pid: 8808, process: 'llama.exe', path: 'C:\\Users\\demo\\.local\\bin\\llama.exe', restricted: false },
    { protocol: 'TCP', family: 'IPv4', address: '127.0.0.1', port: 5432, local: '127.0.0.1:5432', scope: 'loopback', scopeLabel: '仅本机', pid: 6320, process: 'postgres.exe', path: 'C:\\Program Files\\PostgreSQL\\16\\bin\\postgres.exe', restricted: false },
    { protocol: 'TCP', family: 'IPv4', address: '127.0.0.1', port: 6379, local: '127.0.0.1:6379', scope: 'loopback', scopeLabel: '仅本机', pid: 7140, process: 'redis-server.exe', path: 'C:\\Tools\\redis\\redis-server.exe', restricted: false },
    { protocol: 'TCP', family: 'IPv4', address: '0.0.0.0', port: 8080, local: '0.0.0.0:8080', scope: 'all', scopeLabel: '对外暴露', pid: 19240, process: 'node.exe', path: 'C:\\Program Files\\nodejs\\node.exe', restricted: false },
    { protocol: 'TCP', family: 'IPv4', address: '192.168.1.24', port: 39481, local: '192.168.1.24:39481', scope: 'interface', scopeLabel: '指定网卡', pid: 23100, process: 'bailiwork.exe', path: 'C:\\Program Files\\百里觅码\\bailiwork\\bailiwork.exe', restricted: false },
    { protocol: 'UDP', family: 'IPv4', address: '0.0.0.0', port: 1900, local: '0.0.0.0:1900', scope: 'all', scopeLabel: '对外暴露', pid: 23100, process: 'bailiwork.exe', path: 'C:\\Program Files\\百里觅码\\bailiwork\\bailiwork.exe', restricted: false },
    { protocol: 'UDP', family: 'IPv4', address: '0.0.0.0', port: 5353, local: '0.0.0.0:5353', scope: 'all', scopeLabel: '对外暴露', pid: 5200, process: 'msedge.exe', path: 'C:\\Program Files (x86)\\Microsoft\\Edge\\Application\\msedge.exe', restricted: false },
    { protocol: 'TCP', family: 'IPv4', address: '127.0.0.1', port: 5173, local: '127.0.0.1:5173', scope: 'loopback', scopeLabel: '仅本机', pid: 22410, process: 'node.exe', path: 'C:\\Program Files\\nodejs\\node.exe', restricted: false },
    { protocol: 'TCP', family: 'IPv6', address: '::1', port: 34115, local: '[::1]:34115', scope: 'loopback', scopeLabel: '仅本机', pid: 14700, process: 'Code.exe', path: 'C:\\Program Files\\Microsoft VS Code\\Code.exe', restricted: false },
    { protocol: 'TCP', family: 'IPv4', address: '0.0.0.0', port: 445, local: '0.0.0.0:445', scope: 'all', scopeLabel: '对外暴露', pid: 4, process: 'System', path: '', restricted: true },
  ];

  function buildGpuSnapshot() {
    const history = [];
    for (let i = 60; i >= 0; i--) {
      const t = FIXED_NOW_MS - i * 1000;
      const g = Number((34 + Math.sin(i * 0.22) * 14 + Math.cos(i * 0.09) * 8).toFixed(1));
      history.push({
        time: t,
        gpuPercent: g,
        dedicatedUsedBytes: Math.round((5.82 + Math.sin(i * 0.14) * 0.24) * GB),
        sharedUsedBytes: Math.round((420 + Math.cos(i * 0.19) * 45) * MB),
        powerW: Number((42 + g * 1.45).toFixed(1)),
        powerLimitW: 200,
        tempC: Math.round(46 + g * 0.22),
        fanPercent: Math.round(35 + g * 0.55),
      });
    }
    return {
      device: { name: 'NVIDIA GeForce RTX 4070', vendor: 'NVIDIA', dedicatedTotalBytes: 12 * GB, sharedTotalBytes: 32 * GB, source: 'PDH + nvidia-smi' },
      current: history[history.length - 1],
      history,
      processes: [
        { pid: 8808, name: 'llama.exe', gpuPercent: 28.4, dedicatedUsedBytes: Math.round(4.65 * GB), sharedUsedBytes: Math.round(128 * MB) },
        { pid: 14708, name: 'Code.exe', gpuPercent: 4.2, dedicatedUsedBytes: Math.round(380 * MB), sharedUsedBytes: Math.round(42 * MB) },
        { pid: 23100, name: 'msedgewebview2.exe', gpuPercent: 2.8, dedicatedUsedBytes: Math.round(210 * MB), sharedUsedBytes: Math.round(24 * MB) },
        { pid: 1760, name: 'dwm.exe', gpuPercent: 1.9, dedicatedUsedBytes: Math.round(460 * MB), sharedUsedBytes: Math.round(18 * MB) },
        { pid: 5200, name: 'msedge.exe', gpuPercent: 1.2, dedicatedUsedBytes: Math.round(310 * MB), sharedUsedBytes: Math.round(36 * MB) },
      ],
      capabilities: { temperature: true, power: true, fan: true },
      windowSec: 60,
      sampledAt: new Date(FIXED_NOW_MS).toISOString(),
      elapsedMs: 42,
      message: '',
    };
  }

  function buildProcessSnapshot() {
    const TOTAL_MEM = 32 * GB;
    const VRAM_TOTAL = 12 * GB;
    const seeds = [
      { name: 'llama.exe', zh: 'llama.cpp 本地推理服务', en: 'llama.cpp Server', count: 1, pid: 8808, cpu: 18.4, memMB: 6240, vramMB: 4760, gpu: 28.4, path: 'C:\\Users\\demo\\.local\\bin\\llama.exe' },
      { name: 'Code.exe', zh: 'VS Code 编辑器', en: 'Visual Studio Code', count: 8, pid: 14700, cpu: 11.2, memMB: 2180, vramMB: 380, gpu: 4.2, path: 'C:\\Program Files\\Microsoft VS Code\\Code.exe' },
      { name: 'msedge.exe', zh: '微软 Edge 浏览器', en: 'Microsoft Edge', count: 11, pid: 5200, cpu: 8.6, memMB: 2640, vramMB: 310, gpu: 1.2, path: 'C:\\Program Files (x86)\\Microsoft\\Edge\\Application\\msedge.exe' },
      { name: 'bailiwork.exe', zh: '百里觅码工作台', en: 'Bailiwork', count: 6, pid: 23100, cpu: 2.4, memMB: 318, vramMB: 210, gpu: 2.8, path: 'C:\\Program Files\\百里觅码\\bailiwork\\bailiwork.exe', guard: '不能结束工作台自身进程' },
      { name: 'WeChat.exe', zh: '微信', en: 'WeChat', count: 4, pid: 9100, cpu: 1.9, memMB: 780, vramMB: 140, gpu: 0.6, path: 'C:\\Program Files\\Tencent\\WeChat\\WeChat.exe' },
      { name: 'postgres.exe', zh: 'PostgreSQL 数据库', en: 'PostgreSQL Server', count: 5, pid: 6320, cpu: 1.5, memMB: 640, vramMB: 0, gpu: 0, path: 'C:\\Program Files\\PostgreSQL\\16\\bin\\postgres.exe' },
      { name: 'dwm.exe', zh: '桌面窗口管理器', en: 'Desktop Window Manager', count: 1, pid: 1760, cpu: 1.4, memMB: 310, vramMB: 460, gpu: 1.9, path: 'C:\\Windows\\System32\\dwm.exe', guard: '系统关键进程，已拒绝结束' },
      { name: 'WindowsTerminal.exe', zh: 'Windows 终端', en: 'Windows Terminal', count: 3, pid: 31780, cpu: 1.1, memMB: 260, vramMB: 92, gpu: 0.4, path: 'C:\\Program Files\\WindowsApps\\WindowsTerminal.exe' },
      { name: 'explorer.exe', zh: 'Windows 资源管理器', en: 'Windows Explorer', count: 1, pid: 4932, cpu: 0.8, memMB: 220, vramMB: 120, gpu: 0.3, path: 'C:\\Windows\\explorer.exe', guard: '系统关键进程，已拒绝结束' },
    ];
    const apps = seeds.map((s, i) => ({
      key: s.name.toLowerCase(),
      name: s.name.replace(/\.exe$/i, ''),
      executable: s.name,
      nameZh: s.zh,
      nameEn: s.en,
      processCount: s.count,
      cpuPercent: s.cpu,
      memoryBytes: s.memMB * MB,
      privateBytes: Math.round(s.memMB * 0.78 * MB),
      memoryPercent: Number(((s.memMB * MB / TOTAL_MEM) * 100).toFixed(1)),
      dedicatedUsedBytes: s.vramMB * MB,
      sharedUsedBytes: Math.round(s.vramMB * 0.05 * MB),
      vramPercent: Number(((s.vramMB * MB / VRAM_TOTAL) * 100).toFixed(1)),
      gpuPercent: s.gpu,
      threadCount: 24 + i * 11,
      processes: Array.from({ length: s.count }, (_, k) => ({
        pid: s.pid + k * 29, name: s.name, executablePath: s.path, parentPid: k === 0 ? 4 : s.pid,
        threadCount: 14 + k * 3, startedAt: '2026/12/17 08:15:10',
        cpuPercent: Number((s.cpu / s.count).toFixed(1)),
        memoryBytes: Math.round((s.memMB * MB) / s.count),
        privateBytes: Math.round((s.memMB * 0.78 * MB) / s.count),
        gpuPercent: k === 0 ? s.gpu : 0,
        dedicatedUsedBytes: k === 0 ? s.vramMB * MB : 0,
        sharedUsedBytes: 0,
        restricted: false,
      })),
      protectedReason: s.guard || '',
    }));
    const memoryBytes = apps.reduce((a, b) => a + b.memoryBytes, 0);
    const dedicatedUsedBytes = Math.round(6.47 * GB);
    return {
      generatedAt: '2026/12/17 10:28:00',
      host: { totalMemoryBytes: TOTAL_MEM, logicalCpus: 16, gpuName: 'NVIDIA GeForce RTX 4070', gpuAvailable: true, dedicatedTotalBytes: VRAM_TOTAL, sharedTotalBytes: 16 * GB },
      totals: {
        processCount: apps.reduce((a, b) => a + b.processCount, 0),
        appCount: apps.length,
        cpuPercent: 47.3,
        memoryBytes,
        memoryPercent: Number(((memoryBytes / TOTAL_MEM) * 100).toFixed(1)),
        dedicatedUsedBytes,
        vramPercent: Number(((dedicatedUsedBytes / VRAM_TOTAL) * 100).toFixed(1)),
      },
      apps,
      available: true,
      message: '',
      warming: false,
      elapsedMs: 18,
    };
  }

  // -------------------------------------------------------------------------
  // 歌词数据（逐字时间戳，让 64.5s 处高亮显示逐字歌词效果）
  // -------------------------------------------------------------------------
  function makeLyricLine(startMs, text) {
    const chars = Array.from(text);
    const dur = Math.max(2400, chars.length * 360);
    const step = Math.floor(dur / Math.max(1, chars.length));
    return {
      start_ms: startMs,
      end_ms: startMs + dur,
      text,
      words: chars.map((ch, idx) => ({
        text: ch,
        start_ms: startMs + idx * step,
        end_ms: startMs + (idx + 1) * step,
      })),
    };
  }

  const DEMO_LYRICS = {
    track_id: 't101',
    reason: 'ok',
    message: '',
    lines: [
      makeLyricLine(12000, '点亮深夜桌面那一盏微光'),
      makeLyricLine(24000, '穿过代码与星海编织的航向'),
      makeLyricLine(38000, '把纷杂的世界收进本地港湾'),
      makeLyricLine(51000, '每一次专注都在为远方蓄满能量'),
      makeLyricLine(61000, '我是夜航星，在静谧的宇宙里静静发光'),
      makeLyricLine(72000, '沿着时间的轨道写下清醒的诗行'),
      makeLyricLine(84000, '风起云涌时仍守着自己的节奏'),
      makeLyricLine(96000, '等待黎明照亮窗前未完的乐章'),
    ],
  };

  // -------------------------------------------------------------------------
  // Dashboard 聚合数据
  // -------------------------------------------------------------------------
  function buildDashboard() {
    const daily = [];
    for (let i = 29; i >= 0; i--) {
      const wave = Math.sin((29 - i) / 4.2) * 28;
      const v = Math.max(60, Math.round(156 + wave + ((29 - i) * 7) % 19));
      daily.push({ name: shiftDate(-i), value: v });
    }
    return {
      generatedAt: '10:28:00',
      warnings: [],
      system: {
        uptimeSec: 3 * 3600 + 24 * 60 + 18,
        startedAt: '2026/12/17 07:03:42',
        version: '1.0.0',
        commit: '470a014',
        buildTime: '2026-12-16T09:15:00Z',
        goVersion: 'go1.26.0',
        platform: 'windows/amd64',
        debug: false,
        goroutines: 36,
        heapAllocMB: 54.8,
        autoRefreshOn: true,
        autoRefreshMinutes: 5,
        groups: 8,
        pages: 29,
        files: [
          { name: '工作台库（业务数据 + 榜单数据）', path: 'C:\\Users\\demo\\.bailiwork\\baili-work.db', bytes: 18.4 * MB, modifiedAt: '2026/12/17 10:26:12', exists: true },
          { name: '运行日志', path: 'C:\\Users\\demo\\.bailiwork\\logs\\baili-work.log', bytes: 612 * 1024, modifiedAt: '2026/12/17 10:28:00', exists: true },
        ],
      },
      trend: {
        available: true, loadError: '',
        totalRepos: 2146, totalRows: 34820, snapshotDays: 162,
        latestDate: shiftDate(0), oldestDate: '2026-07-08',
        generatedAt: '2026-12-17 08:30:12', staleDays: 0, isStale: false,
        profiledZh: 1894, newCount: 28,
        languages: [
          { name: 'TypeScript', value: 68 }, { name: 'Python', value: 54 }, { name: 'Rust', value: 36 },
          { name: 'Go', value: 29 }, { name: 'C++', value: 16 }, { name: 'JavaScript', value: 14 },
        ],
        licenses: [
          { name: 'MIT', value: 92 }, { name: 'Apache-2.0', value: 44 }, { name: 'GPL-3.0', value: 15 }, { name: 'BSD-3-Clause', value: 11 },
        ],
        tags: [
          { name: 'AI Agent', value: 46 }, { name: 'MCP', value: 34 }, { name: 'Local LLM', value: 29 },
          { name: 'CLI', value: 22 }, { name: 'RAG', value: 18 }, { name: 'Workflow', value: 15 },
        ],
        daily,
        topRepos: TREND_SEEDS.slice(0, 8).map((s) => ({ repo: s.repo, stars: s.stars, language: s.language })),
      },
      ports: {
        available: true, message: '', total: PORT_ENTRIES.length, uniquePorts: PORT_ENTRIES.length,
        tcp: 9, udp: 2, exposed: 5, loopbackOnly: 5, restricted: 1, processes: 9,
        scannedAt: '2026/12/17 10:27:55', elapsedMs: 64,
        protocol: [{ name: 'TCP', value: 9 }, { name: 'UDP', value: 2 }],
        ranges: [{ name: '熟知端口 <1024', value: 2 }, { name: '注册端口 1024–49151', value: 8 }, { name: '动态端口 ≥49152', value: 1 }],
        families: [{ name: 'IPv4', value: 10 }, { name: 'IPv6', value: 1 }],
        topProcesses: [{ name: 'bailiwork.exe', value: 2 }, { name: 'node.exe', value: 2 }, { name: 'llama.exe', value: 1 }, { name: 'postgres.exe', value: 1 }],
      },
      gpu: {
        available: true, message: '', deviceName: 'NVIDIA GeForce RTX 4070', vendor: 'NVIDIA', source: 'PDH + nvidia-smi',
        gpuPercent: 38.4, dedicatedUsedMB: 5960, dedicatedTotalMB: 12288, sharedUsedMB: 420, sharedTotalMB: 16384,
        tempC: 54, powerW: 98, powerLimitW: 200, fanPercent: 48,
        hasTemp: true, hasPower: true, hasFan: true, sampledAt: '2026/12/17 10:28:00',
      },
      self: { available: true, message: '', name: 'bailiwork', pid: 23100, processCount: 6, threadCount: 84 },
    };
  }

  // -------------------------------------------------------------------------
  // 注入 Wails Runtime 与全部 Go 绑定方法
  // -------------------------------------------------------------------------
  let currentTheme = initialTheme;
  const listeners = new Map();
  window.runtime = {
    LogPrint() {}, LogTrace() {}, LogDebug() {}, LogInfo() {}, LogWarning() {}, LogError() {}, LogFatal() {},
    EventsOnMultiple(name, cb) {
      if (!listeners.has(name)) listeners.set(name, new Set());
      listeners.get(name).add(cb);
      return () => listeners.get(name)?.delete(cb);
    },
    EventsOff(name) { listeners.delete(name); },
    EventsOffAll() { listeners.clear(); },
    EventsEmit(name, ...args) {
      for (const cb of listeners.get(name) || []) cb(...args);
    },
    ClipboardSetText: async () => true,
    WindowSetSystemDefaultTheme() {}, WindowSetLightTheme() {}, WindowSetDarkTheme() {},
    WindowSetTitle() {}, WindowReload() {}, WindowReloadApp() {},
  };

  const SETTINGS = {
    ai: {
      enabled: true,
      timeoutSec: 60,
      autoCheckEnabled: true,
      autoCheckIntervalMin: 60,
      candidates: [
        { name: 'DeepSeek 主力', protocol: 'openai', baseURL: 'https://api.deepseek.com/v1', apiKey: 'sk-demo-••••••••••••42a9', model: 'deepseek-chat' },
        { name: 'Claude 备用', protocol: 'anthropic', baseURL: 'https://api.anthropic.com', apiKey: 'sk-ant-••••••••••••88f1', model: 'claude-sonnet-4-5' },
        { name: 'Gemini 长文本', protocol: 'gemini', baseURL: 'https://generativelanguage.googleapis.com', apiKey: 'AIzaSy••••••••••••31c0', model: 'gemini-2.5-flash' },
      ],
    },
    autoRefreshMinutes: 5,
    autoInterpretOnFetch: true,
    autoStart: true,
    autoStartSupported: true,
    resourceBar: { showCpu: true, showMemory: true, showVram: true, showTraffic: true, showMinimize: true, confirmOnQuit: true, taskbarMetric: 'vram', trafficBandwidthMbps: 1000 },
    modules: { todo: true, invest: true, music: true, notes: true, trendshift: true, ainews: true, health: true, tools: true },
    aiNewsNotify: { enabled: true, intervalMinutes: 10, providers: ['codex', 'antigravity', 'claude'] },
  };

  // 清洗内置预览生成器中的「浏览器预览样例」提示与占位模型名，确保手册截图贴近真实桌面端体验
  function sanitizePreviewData(val) {
    if (Array.isArray(val)) {
      return val
        .filter((x) => !(typeof x === 'string' && x.includes('浏览器预览')))
        .map(sanitizePreviewData);
    }
    if (val && typeof val === 'object') {
      const out = {};
      for (const [k, v] of Object.entries(val)) {
        if (k === 'degraded') { out[k] = false; continue; }
        if ((k === 'degradedMessage' || k === 'warning' || k === 'message') && typeof v === 'string' && v.includes('浏览器预览')) {
          out[k] = ''; continue;
        }
        if (k === 'source' && v === 'preview') { out[k] = 'eastmoney'; continue; }
        if (k === 'model' && v === 'preview-fast') { out[k] = 'deepseek-chat'; continue; }
        if (k === 'model' && v === 'preview-committee') { out[k] = 'claude-sonnet-4-5'; continue; }
        if (k === 'model' && v === 'preview-analyst') { out[k] = 'deepseek-chat'; continue; }
        out[k] = sanitizePreviewData(v);
      }
      return out;
    }
    return val;
  }

  // 串行桥接前端内置的完整预览生成器（股票投研 / 健康管理 / 流量监听），保证 100% 字段对齐
  let previewChain = Promise.resolve();
  function callViaPreview(modPath, fnName, ...args) {
    const run = async () => {
      const mod = await import(modPath);
      const savedGo = window.go;
      const savedRt = window.runtime;
      window.go = undefined;
      window.runtime = undefined;
      try {
        const res = await mod[fnName](...args);
        return sanitizePreviewData(res);
      } finally {
        window.go = savedGo;
        window.runtime = savedRt;
      }
    };
    const next = previewChain.then(run, run);
    previewChain = next.catch(() => {});
    return next;
  }

  window.go = {
    app: {
      App: {
        GetBootstrap: async () => ({
          runtime: { appName: 'baili-work', appTitle: '百里觅码工作台', version: '1.0.0', commit: 'aed26b7', go: 'go1.26.0', platform: 'windows/amd64', debug: false },
          preferences: { sidebarWidth: 228, sidebarCollapsed, homeViewKey: 'home', theme: currentTheme },
          menu: MENU,
        }),
        GetAppInfo: async () => ({
          appName: 'baili-work',
          appTitle: '百里觅码工作台',
          version: '1.0.0',
          commit: 'aed26b7',
          buildTime: '2026-12-17T03:30:00Z',
          goVersion: 'go1.26.0',
          osVersion: 'Windows 11 专业版 24H2 (26100.2605)',
          arch: 'amd64',
          debug: false,
          executablePath: 'C:\\Program Files\\百里觅码\\bailiwork\\bailiwork.exe',
          databasePath: 'C:\\Users\\demo\\.bailiwork\\baili-work.db',
          logPath: 'C:\\Users\\demo\\.bailiwork\\logs\\baili-work.log',
          configPath: 'C:\\Users\\demo\\.bailiwork\\config.yaml',
        }),
        LogMessage: async () => {},
        OpenExternalLink: async () => {},
        OpenAppPath: async () => {},
        MinimizeToTray: async () => {},
        Quit: async () => {},
        GetTheme: async () => currentTheme,
        SetTheme: async (t) => { currentTheme = t; },
        GetAutoTheme: async () => ({ dark: currentTheme === 'dark', sunrise: '07:22', sunset: '17:04', latitude: 31.23, longitude: 121.47, source: '自动经纬度推算' }),

        // Dashboard & 状态栏
        GetDashboard: async () => buildDashboard(),
        GetDashboardPoem: async () => ({
          available: true, message: '', title: '定风波·莫听穿林打叶声', author: '苏轼', dynasty: '宋', type: '宋词',
          content: [
            '莫听穿林打叶声，何妨吟啸且徐行。',
            '竹杖芒鞋轻胜马，谁怕？一蓑烟雨任平生。',
            '料峭春风吹酒醒，微冷，山头斜照却相迎。',
            '回首向来萧瑟处，归去，也无风雨也无晴。',
          ],
          fetchedAt: '2026/12/17 08:10:00',
        }),
        GetResourceOverview: async () => ({
          resources: {
            available: true, message: '', warming: false, generatedAt: '10:28:00',
            cpuPercent: 18.6, logicalCpus: 16, appCount: 44, processCount: 132,
            memoryBytes: 13.84 * GB, totalMemoryBytes: 32 * GB, memoryPercent: 43.2,
            gpuAvailable: true, dedicatedUsedBytes: 5.82 * GB, dedicatedTotalBytes: 12 * GB, vramPercent: 48.5,
            trafficAvailable: true, trafficWarming: false,
            rxBytesPerSec: 4.8 * MB, txBytesPerSec: 680 * 1024,
            sessionRxBytes: 428 * MB, sessionTxBytes: 64 * MB,
            linkSpeedBps: 1_000_000_000, trafficPercent: 4.4,
            activeAdapters: 1, primaryAdapter: '以太网',
          },
          settings: SETTINGS.resourceBar,
          taskbarAvailable: true,
          trayAvailable: true,
        }),
        GetAutoStart: async () => ({ enabled: true, supported: true }),
        SetAutoStart: async () => {},
        SetConfirmOnQuit: async () => {},

        // 全局检索 & 备份
        WorkbenchSearch: async (q) => ({
          query: q,
          hits: [
            { kind: 'note', id: '101', title: '百里觅码工作台 · 本地优先架构设计备忘', subtitle: '架构 / SQLite / Wails · 更新于 30 分钟前', viewKey: 'notes' },
            { kind: 'todo', id: '2', title: '整理工作台使用手册与功能截图 #文档', subtitle: '重要 · 截止今天 19:00 · 专注进行中', viewKey: 'todo' },
            { kind: 'favorite', id: 'openai/codex-cli', title: 'openai/codex-cli', subtitle: 'Rust · 58.4k ★ · 在终端里运行的轻量编码代理', viewKey: 'trend-favorites' },
            { kind: 'holding', id: '1', title: '沪深300ETF联接A (510300)', subtitle: '天天基金 · 累计收益 +6,420.80 (+12.84%)', viewKey: 'invest-ledger' },
          ],
        }),
        BackupOverview: async () => ({
          userDir: 'C:\\Users\\demo\\.bailiwork',
          databaseBytes: 18.4 * MB,
          notesAssetCount: 24,
          notesAssetBytes: 6.8 * MB,
          hasConfigFile: true,
          pending: null,
          autoBackups: [
            { name: 'bailiwork-backup-20261216-2200.zip', path: 'C:\\Users\\demo\\.bailiwork\\backups\\bailiwork-backup-20261216-2200.zip', bytes: 11.2 * MB, modifiedAt: '2026-12-16T22:00:00+08:00' },
            { name: 'bailiwork-backup-20261210-1830.zip', path: 'C:\\Users\\demo\\.bailiwork\\backups\\bailiwork-backup-20261210-1830.zip', bytes: 10.6 * MB, modifiedAt: '2026-12-10T18:30:00+08:00' },
          ],
        }),
        BackupExport: async () => null,
        BackupSelectAndInspect: async () => null,
        BackupStageRestore: async () => null,
        BackupCancelPending: async () => {},

        // TODO / Checkin / Game
        TodoList: async () => TODOS,
        TodoSearch: async (kw) => TODOS.filter((t) => !kw || t.title.includes(kw)),
        TodoStats: async () => computeTodoStats(),
        TodoAdd: async (title) => mkTask(999, 0, title, 'todo', 0, 0, 0, 2),
        TodoAddWithPriority: async (title, p) => mkTask(999, 0, title, 'todo', 0, 0, 0, p),
        TodoToggleDone: async () => {}, TodoSetStatus: async () => {}, TodoRestore: async () => {},
        TodoDelete: async () => {}, TodoSetTitle: async () => {}, TodoSetDueAt: async () => {},
        TodoSetPriority: async () => {}, TodoSetNote: async () => {}, TodoReorder: async () => {},
        TodoStartFocus: async () => 1500, TodoStopFocus: async () => {}, TodoExtendFocus: async () => {}, TodoFailFocus: async () => {},

        CheckinGoalList: async () => buildCheckinGoals(),
        CheckinHeatmap: async () => buildCheckinHeatmap(),
        CheckinGoalAdd: async () => ({}), CheckinDo: async () => ({}), CheckinUndo: async () => {},
        CheckinGoalRenew: async () => {}, CheckinGoalArchive: async () => {}, CheckinGoalUnarchive: async () => {},

        GameProfile: async () => ({
          stone: 428, cultivation: 685, realm: '结丹', realmIndex: 2,
          realmProgress: (685 - 400) / (3200 - 400), nextRealmAt: 3200,
          currentStreak: 8, bestStreak: 19,
        }),
        GameBadges: async () => GAME_BADGES,
        GameRewardList: async () => GAME_REWARDS,
        GameRedemptionList: async () => GAME_REDEMPTIONS,
        GameLedger: async () => GAME_LEDGER,
        GameRewardAdd: async () => {}, GameRewardUpdate: async () => {}, GameRedeem: async () => ({}),
        GameRedemptionFulfill: async () => {}, GameReset: async () => {},

        // Notes
        NoteList: async (q, tag, includeDeleted) => {
          if (includeDeleted) return TRASH_NOTES;
          return NOTES.filter((n) => (!tag || n.tags.includes(tag)) && (!q || n.title.includes(q) || n.body.includes(q)))
            .map((n) => ({ id: n.id, title: n.title, tags: n.tags, excerpt: n.body.replace(/[#`*>\n]+/g, ' ').slice(0, 90), createdAt: n.createdAt, updatedAt: n.updatedAt, deletedAt: 0 }));
        },
        NoteGet: async (id) => NOTES.find((n) => n.id === id) || NOTES[0],
        NoteCreate: async (title) => ({ id: 999, title: title || '无标题笔记', body: '', tags: [], createdAt: nowSec(), updatedAt: nowSec(), deletedAt: 0 }),
        NoteUpdate: async () => {}, NoteDelete: async () => {}, NoteRestore: async () => {}, NotePurge: async () => {},
        NoteSaveAsset: async () => '', NoteAssetURLPrefix: async () => '/__notes_assets/',

        // AI News
        AINewsListItems: async (opts) => ({
          schemaVersion: 1,
          query: { mode: opts?.mode || 'selected', category: opts?.category || '', window: opts?.window || '7d', q: opts?.query || '', by: opts?.by || 'timeline', ordering: 'timelineDesc' },
          items: AINEWS_ITEMS,
          page: { count: AINEWS_ITEMS.length, hasMore: true, nextCursor: 'next-1' },
          cache: AINEWS_CACHE,
        }),
        AINewsHotTopics: async () => ({ schemaVersion: 1, count: AINEWS_HOT.length, items: AINEWS_HOT, cache: AINEWS_CACHE }),
        AINewsGetStory: async () => ({ schemaVersion: 1, story: AINEWS_STORY, cache: AINEWS_CACHE }),
        AINewsListDailies: async () => ({
          schemaVersion: 1, count: 4, cache: AINEWS_CACHE,
          items: [
            { date: shiftDate(0), generatedAt: new Date(FIXED_NOW_MS - 2 * 3600_000).toISOString(), leadTitle: AINEWS_DAILY.lead.title, leadParagraph: AINEWS_DAILY.lead.leadParagraph, links: { aihot: 'https://aihot.news/daily' } },
            { date: shiftDate(-1), generatedAt: new Date(FIXED_NOW_MS - 26 * 3600_000).toISOString(), leadTitle: '多模态视频生成进入 4K 一致性阶段，开源权重同步发布', leadParagraph: '开源视频模型补齐角色与镜头一致性控制。', links: { aihot: 'https://aihot.news/daily' } },
            { date: shiftDate(-2), generatedAt: new Date(FIXED_NOW_MS - 50 * 3600_000).toISOString(), leadTitle: '企业级 RAG 评测基准更新：混合检索与重排成为必选项', leadParagraph: '多组实测表明稀疏+稠密混合召回在中文技术文档场景表现最佳。', links: { aihot: 'https://aihot.news/daily' } },
            { date: shiftDate(-3), generatedAt: new Date(FIXED_NOW_MS - 74 * 3600_000).toISOString(), leadTitle: 'AI IDE 价格战趋缓，长任务推理稳定性成核心分水岭', leadParagraph: '开发者开始重点关注工具调用准确率与上下文压缩表现。', links: { aihot: 'https://aihot.news/daily' } },
          ],
        }),
        AINewsGetDaily: async () => ({ schemaVersion: 1, report: AINEWS_DAILY, cache: AINEWS_CACHE }),
        AINewsListPeriods: async (kind) => ({ kind, schemaVersion: 1, count: 0, items: [], cache: AINEWS_CACHE }),
        AINewsGetPeriod: async (kind) => ({ kind, schemaVersion: 1, report: { id: 'w1', periodStart: shiftDate(-6), periodEnd: shiftDate(0), generatedAt: new Date(FIXED_NOW_MS).toISOString(), windowStart: '', windowEnd: '', links: { aihot: 'https://aihot.news' }, headline: 'AI 周报', overview: '', sections: [] }, cache: AINEWS_CACHE }),
        AINewsGetResets: async (provider, recentOnly) => ({
          provider: provider || 'codex',
          recentOnly: recentOnly ?? true,
          schemaVersion: 1, timezone: 'Asia/Shanghai', today: shiftDate(0),
          checkedAt: new Date(FIXED_NOW_MS - 120_000).toISOString(),
          historyFrom: new Date(FIXED_NOW_MS - 7 * 86400_000).toISOString(),
          count: 2,
          events: [
            {
              id: 'evt-1', type: 'quota_reset', label: '全量周额度重置', displayLabel: 'Codex 周额度提前重置并补偿峰值窗口',
              status: 'confirmed', title: 'Codex Plus / Pro 周额度提前重置', scope: 'Plus / Pro 全量订阅用户',
              createdAt: new Date(FIXED_NOW_MS - 5 * 3600_000).toISOString(),
              updatedAt: new Date(FIXED_NOW_MS - 3 * 3600_000).toISOString(),
              confirmedAt: new Date(FIXED_NOW_MS - 4 * 3600_000).toISOString(),
              occurredOn: shiftDate(0), confirmationBasis: '官方核心开发者确认',
              presentation: { reportedAt: new Date(FIXED_NOW_MS - 5 * 3600_000).toISOString(), status: 'confirmed', scopeKnown: true, scopeLabel: 'Plus / Pro 订阅用户', kindExplicit: true, timeInferred: false, audienceZh: '全部 Plus / Pro 活跃用户', productsZh: 'Codex CLI & Web' },
              schedule: { precision: 'day', from: shiftDate(0), through: shiftDate(0), label: '今日已生效' },
              posts: [{ id: 'p1', author: '@thsottiaux', publishedAt: new Date(FIXED_NOW_MS - 4 * 3600_000).toISOString(), stage: 'confirmed', text: '我们已为所有 Plus 与 Pro 用户重置本周 Codex 额度，感谢大家反馈高峰期排队问题。', originalText: 'We just reset weekly Codex limits for all Plus and Pro users.', fullText: '', fullOriginalText: '', context: [], url: 'https://x.com' }],
              url: 'https://aihot.news',
            },
            {
              id: 'evt-2', type: 'reset_card', label: '重置卡发放', displayLabel: '开发者高峰期额外赠送 1 次临时额度重置卡',
              status: 'confirmed', title: '高峰期临时额度重置卡', scope: '受限流影响账号',
              createdAt: new Date(FIXED_NOW_MS - 3 * 86400_000).toISOString(),
              updatedAt: new Date(FIXED_NOW_MS - 3 * 86400_000).toISOString(),
              confirmedAt: new Date(FIXED_NOW_MS - 3 * 86400_000).toISOString(),
              occurredOn: shiftDate(-3), confirmationBasis: '官方公告',
              presentation: { reportedAt: new Date(FIXED_NOW_MS - 3 * 86400_000).toISOString(), status: 'confirmed', scopeKnown: true, scopeLabel: '受限流账号', kindExplicit: true, timeInferred: false, audienceZh: '近期触发限流的账号', productsZh: 'Codex' },
              posts: [{ id: 'p2', author: '@andrewmayne', publishedAt: new Date(FIXED_NOW_MS - 3 * 86400_000).toISOString(), stage: 'confirmed', text: '受此前服务波动影响的账号已在控制台收到额外额度重置卡。', originalText: 'Affected accounts have received an extra reset pass in settings.', fullText: '', fullOriginalText: '', context: [], url: 'https://x.com' }],
              url: 'https://aihot.news',
            },
          ],
          activities: [],
          monitor: { status: 'healthy', lastAttemptAt: new Date(FIXED_NOW_MS - 120_000).toISOString(), lastCollectedAt: new Date(FIXED_NOW_MS - 120_000).toISOString(), lastVerifiedAt: new Date(FIXED_NOW_MS - 120_000).toISOString(), heldWindowCount: 0, pendingCount: 0, reviewCount: 0 },
          cache: AINEWS_CACHE,
        }),

        // TrendShift
        GetTrendShiftMeta: async () => ({
          snapshot_path: 'C:\\Users\\demo\\.bailiwork\\baili-work.db',
          generated_at: `${shiftDate(0)} 08:30:12`, latest_date: shiftDate(0), oldest_date: shiftDate(-45),
          snapshot_days: 46, stale_days: 0, is_stale: false, has_history: true,
          total_repos: 2146, total_rows: 34820, profiled_zh: 1894, load_error: '', refresh_at: `${shiftDate(0)} 08:30:12`,
          boards: ['daily', 'weekly', 'monthly', 'yearly', 'live-mentions', 'github-trending'].map((source) => ({
            source, label: source, url: 'https://trendshift.io', count: TREND_SEEDS.length, latest_date: shiftDate(0), snapshot_days: 46, has_history: true,
          })),
        }),
        ListTrendRepos: async (source) => {
          const items = buildTrendItems(source || 'daily');
          return { source: source || 'daily', label: '今日榜', latest_date: shiftDate(0), date: shiftDate(0), is_historical: false, snapshot_days: 46, has_history: true, new_count: items.filter((i) => i.is_new).length, total: items.length, items };
        },
        GetTrendCalendar: async () => Array.from({ length: 30 }, (_, i) => ({ date: shiftDate(-29 + i), count: 14 + (i % 6) })),
        GetTrendAtlas: async () => buildTrendAtlas(),
        GetTrendRepoDetail: async (repo) => ({ repo, repo_url: `https://github.com/${repo}`, stars: 58420, forks: 4120, language: 'Rust', description: 'Lightweight coding agent', description_zh: '轻量终端编码代理', problem_solved_zh: '把研发闭环收敛到终端', tags: ['agent', 'cli'], appearances: [] }),
        GetZreadBrief: async () => ({ available: false, summary: '', highlights: [] }),
        RefreshTrendData: async () => ({}),
        UpdateTrendData: async () => ({ success: true }),
        ListFavorites: async () => FAVORITES,
        AddFavorite: async () => {}, AddFavoriteByRef: async () => ({}), RemoveFavorite: async () => {}, SetFavoriteNote: async () => {},

        // Investment & Stock Market
        LedgerOverview: async () => buildInvestOverview(),
        LedgerLookupAsset: async (code) => ({ code, name: '宁德时代', assetType: 'stock', nav: 208.4, navDate: shiftDate(-1), source: 'eastmoney' }),
        LedgerAddHolding: async () => 99, LedgerUpdateHolding: async () => {}, LedgerArchiveHolding: async () => {},
        LedgerAddSnapshot: async () => {}, LedgerRefreshDaily: async () => ({ updated: 5, skipped: 0, latestDate: shiftDate(-1), errors: [] }),
        LedgerHistory: async (id) => ({ holding: INVEST_HOLDINGS.find((h) => h.id === id) || INVEST_HOLDINGS[0], snapshots: [], analysis: { sampleDays: 180, startDate: '2026-03-18', endDate: shiftDate(-1), cumulativeReturn: 0.1284, annualizedVolatility: 0.142, maxDrawdown: -0.068, winRate: 0.56, bestDayReturn: 0.032, bestDayDate: shiftDate(-14), worstDayReturn: -0.024, worstDayDate: shiftDate(-28), recent30Return: 0.042, currentStreak: 3, streakKind: 'up', observations: ['回撤控制良好，夏普比率优于同期基准。'] } }),
        LedgerListReports: async () => [], LedgerGenerateReport: async () => ({}), LedgerDeleteReport: async () => {},

        StockMarketOverview: async () => callViaPreview('/src/api/stockMarket.ts', 'loadStockMarketOverview'),
        StockMarketList: async (...args) => callViaPreview('/src/api/stockMarket.ts', 'listStocks', ...args),
        StockMarketIndustries: async (...args) => callViaPreview('/src/api/stockMarket.ts', 'loadStockIndustries', ...args),
        StockMarketIndustryStocks: async (...args) => callViaPreview('/src/api/stockMarket.ts', 'loadIndustryStocks', ...args),
        StockMarketDetail: async (code) => callViaPreview('/src/api/stockMarket.ts', 'loadStockDetail', code),
        StockMarketWatchlist: async () => callViaPreview('/src/api/stockMarket.ts', 'loadWatchlist'),
        StockMarketWatchSet: async (code, watched) => callViaPreview('/src/api/stockMarket.ts', 'setWatch', code, watched),
        StockMarketRefresh: async () => callViaPreview('/src/api/stockMarket.ts', 'refreshStocks'),
        StockMarketHoldingPrefill: async (code) => callViaPreview('/src/api/stockMarket.ts', 'prefillForHolding', code),
        StockMarketBarometer: async (force) => callViaPreview('/src/api/stockMarket.ts', 'loadMarketBarometer', force),
        StockMarketSectors: async (force) => callViaPreview('/src/api/stockMarket.ts', 'loadMarketSectors', force),
        StockMarketSectorStocks: async (...args) => callViaPreview('/src/api/stockMarket.ts', 'loadSectorStocks', ...args),
        StockMarketNews: async (...args) => callViaPreview('/src/api/stockMarket.ts', 'loadMarketNews', ...args),
        StockMarketPolicyDigests: async (limit) => callViaPreview('/src/api/stockMarket.ts', 'listPolicyDigests', limit),
        StockMarketAnalyzeDailyPolicy: async () => callViaPreview('/src/api/stockMarket.ts', 'analyzeDailyPolicy'),
        StockMarketAnalyzeNewsItem: async (id) => callViaPreview('/src/api/stockMarket.ts', 'analyzeNewsItem', id),
        StockMarketDeletePolicyDigest: async (id) => callViaPreview('/src/api/stockMarket.ts', 'deletePolicyDigest', id),
        StockMarketDeepProfile: async (...args) => callViaPreview('/src/api/stockMarket.ts', 'loadStockDeepProfile', ...args),
        StockMarketRunAIAnalysis: async (...args) => callViaPreview('/src/api/stockMarket.ts', 'runStockAIAnalysis', ...args),
        StockMarketListAIAnalyses: async (...args) => callViaPreview('/src/api/stockMarket.ts', 'listStockAIAnalyses', ...args),
        StockMarketGetAIAnalysis: async (id) => callViaPreview('/src/api/stockMarket.ts', 'getStockAIAnalysis', id),
        StockMarketFollowupAI: async (...args) => callViaPreview('/src/api/stockMarket.ts', 'followupStockAI', ...args),
        StockMarketDeleteAIAnalysis: async (id) => callViaPreview('/src/api/stockMarket.ts', 'deleteStockAIAnalysis', id),

        // Health Management
        HealthGetSnapshot: async () => callViaPreview('/src/api/health.ts', 'fetchHealthSnapshot'),
        HealthSaveTask: async (t) => callViaPreview('/src/api/health.ts', 'saveHealthTask', t),
        HealthDeleteTask: async (id) => callViaPreview('/src/api/health.ts', 'deleteHealthTask', id),
        HealthUpdateSettings: async (s) => callViaPreview('/src/api/health.ts', 'updateHealthSettings', s),
        HealthSetPaused: async (p) => callViaPreview('/src/api/health.ts', 'setHealthPaused', p),
        HealthPauseTask: async (id) => callViaPreview('/src/api/health.ts', 'pauseHealthTask', id),
        HealthResumeTask: async (id) => callViaPreview('/src/api/health.ts', 'resumeHealthTask', id),
        HealthResetTask: async (id) => callViaPreview('/src/api/health.ts', 'resetHealthTask', id),
        HealthResetAll: async () => callViaPreview('/src/api/health.ts', 'resetAllHealthTasks'),
        HealthTriggerNow: async (...args) => callViaPreview('/src/api/health.ts', 'triggerHealthNow', ...args),
        HealthCompleteActiveLock: async () => callViaPreview('/src/api/health.ts', 'completeHealthLock'),
        HealthSnoozeActiveLock: async () => callViaPreview('/src/api/health.ts', 'snoozeHealthLock'),
        HealthEmergencyUnlock: async () => callViaPreview('/src/api/health.ts', 'emergencyUnlockHealth'),
        HealthPreviewSound: async () => {},
        HealthPickSoundFile: async () => '',
        HealthPickBgImage: async () => '',
        IsHealthLockActive: async () => false,

        // Traffic Monitor
        GetTrafficSnapshot: async (scope, windowSec) => callViaPreview('/src/api/preview-traffic.ts', 'previewTrafficSnapshot', scope || 'physical', windowSec || 60),
        ResetTrafficSession: async () => callViaPreview('/src/api/preview-traffic.ts', 'resetPreviewTraffic'),

        // Music & DLNA
        MusicLoginState: async () => ({ logged_in: true, reason: 'logged_in', message: '已登录曲库账号', nickname: '百里听风', user_id: '8842109' }),
        MusicAudioProxyBase: async () => '',
        MusicLikeState: async () => ({ ids: ['t101', 't102', 't104', 't105'], reason: 'ok', message: '' }),
        MusicLikedList: async () => ({
          reason: 'ok', message: '',
          tracks: [DEMO_TRACKS[0], DEMO_TRACKS[1], DEMO_TRACKS[3], DEMO_TRACKS[4]].map((t, i) => ({
            track_id: t.id, title: t.title, artist: t.artist, album: t.album, cover_url: t.cover_url, duration_ms: t.duration_ms, created_at: nowSec() - (i + 1) * DAY,
          })),
        }),
        MusicLikeSet: async (id, _t, _a, _al, _c, _d, like) => ({ track_id: id, liked: like, cloud_synced: true, reason: 'ok', message: '', cloud_message: '' }),
        MusicDiscover: async () => ({
          reason: 'ok', message: '',
          hot_playlists: [
            { id: 'pl1', name: '深夜敲代码 · 专注电子与 Lo-Fi', cover_url: COVER_3, track_count: 42, play_count: 1280000, update_frequency: '每周更新', description: '低干扰节拍，陪伴高效开发时刻' },
            { id: 'pl2', name: '华语独立摇滚与城市民谣精选', cover_url: COVER_2, track_count: 36, play_count: 865000, update_frequency: '每日更新', description: '温柔而有力量的人声现场' },
            { id: 'pl3', name: 'City Pop 东京晴空驾驶歌单', cover_url: COVER_4, track_count: 28, play_count: 642000, update_frequency: '精选歌单', description: '复古律动与夏日微风' },
            { id: 'pl4', name: '纯粹钢琴与电影原声 · 深度阅读', cover_url: COVER_5, track_count: 31, play_count: 930000, update_frequency: '精选歌单', description: '适合阅读与架构思考的纯音乐' },
            { id: 'pl5', name: '星际合成器 · Ambient Synthwave', cover_url: COVER_6, track_count: 24, play_count: 412000, update_frequency: '每周更新', description: '宽广空间感的氛围电子' },
          ],
          personal_playlists: [
            { id: 'pl6', name: '私人雷达 · 懂你今日工作心境', cover_url: COVER_1, track_count: 30, play_count: 320000, update_frequency: '每日更新', description: '根据你的红心偏好智能推荐' },
            { id: 'pl7', name: '清晨唤醒 · 轻快原声吉他', cover_url: COVER_4, track_count: 25, play_count: 215000, update_frequency: '每日更新', description: '开启元气满满的上午' },
            { id: 'pl8', name: '高能冲刺 · 极客节奏补给站', cover_url: COVER_6, track_count: 29, play_count: 498000, update_frequency: '每周更新', description: '攻克难题时的节奏助力' },
          ],
          daily_tracks: DEMO_TRACKS,
          charts: [
            { id: 'ch1', name: '飙升榜', cover_url: COVER_1, track_count: 100, play_count: 58200000, update_frequency: '每天更新', description: '全网热度飙升最快的曲目' },
            { id: 'ch2', name: '新歌榜', cover_url: COVER_2, track_count: 100, play_count: 41900000, update_frequency: '每天更新', description: '近期新发行精选单曲' },
            { id: 'ch3', name: '原创榜', cover_url: COVER_4, track_count: 100, play_count: 26300000, update_frequency: '每周四更新', description: '独立音乐人原创佳作' },
            { id: 'ch4', name: '热歌榜', cover_url: COVER_5, track_count: 200, play_count: 94100000, update_frequency: '每周四更新', description: '高频循环口碑金曲' },
          ],
        }),
        MusicPlaylists: async (kind) => ({
          reason: 'ok', message: '',
          playlists: kind === 'collected' ? [
            { id: 'pl3', name: 'City Pop 东京晴空驾驶歌单', cover_url: COVER_4, track_count: 28, ownership: 'collected' },
            { id: 'pl4', name: '纯粹钢琴与电影原声 · 深度阅读', cover_url: COVER_5, track_count: 31, ownership: 'collected' },
          ] : [
            { id: 'my1', name: '工作台深度专注 BGM', cover_url: COVER_1, track_count: 48, ownership: 'created' },
            { id: 'my2', name: '深夜写 Go 代码循环清单', cover_url: COVER_3, track_count: 34, ownership: 'created' },
            { id: 'my3', name: '周末咖啡馆与黑胶氛围', cover_url: COVER_2, track_count: 26, ownership: 'created' },
            { id: 'my4', name: '跑步配速 530 节奏歌单', cover_url: COVER_6, track_count: 19, ownership: 'created' },
          ],
        }),
        MusicPlaylistDetail: async (id) => ({
          reason: 'ok', message: '',
          playlist: { id, name: '工作台深度专注 BGM', cover_url: COVER_1, track_count: DEMO_TRACKS.length, ownership: 'created' },
          tracks: DEMO_TRACKS,
        }),
        MusicPlayAll: async (id) => ({ playlist_id: id, tracks: DEMO_TRACKS, first: { track_id: 't101', duration_ms: 254000, reason: 'ok', message: '' }, reason: 'ok', message: '' }),
        MusicPlay: async (id) => ({ track_id: id, duration_ms: 254000, reason: 'ok', message: '' }),
        MusicSearch: async () => ({
          reason: 'ok', message: '',
          tracks: DEMO_TRACKS,
          playlists: [
            { id: 'pl1', name: '深夜敲代码 · 专注电子与 Lo-Fi', cover_url: COVER_3, track_count: 42, ownership: 'collected' },
            { id: 'pl5', name: '星际合成器 · Ambient Synthwave', cover_url: COVER_6, track_count: 24, ownership: 'collected' },
          ],
          artists: [
            { id: 'ar1', name: '落日飞车', cover_url: COVER_2 },
            { id: 'ar2', name: '橘子海 Orange Ocean', cover_url: COVER_4 },
            { id: 'ar3', name: 'Tycho', cover_url: COVER_6 },
          ],
        }),
        MusicLyrics: async () => DEMO_LYRICS,
        MusicDLNADevices: async () => ({ reason: 'ok', message: '', devices: [{ id: 'dlna-1', name: '书房小爱音箱 Pro', host: '192.168.1.58' }, { id: 'dlna-2', name: '客厅 Sonos Era 100', host: '192.168.1.62' }] }),
        MusicDLNAStatus: async () => ({ active: false, device_id: '', device_name: '', track_id: '', volume: 50, transport_state: 'STOPPED', position_sec: 0 }),
        MusicDLNACast: async () => ({ ok: true, reason: 'ok', message: '', device_id: 'dlna-1', device_name: '书房小爱音箱 Pro', track_id: 't101', volume: 50, transport_state: 'PLAYING', position_sec: 64 }),
        MusicDLNAControl: async () => ({ ok: true, reason: 'ok' }),
        MusicDLNASetVolume: async () => ({ ok: true, reason: 'ok' }),
        MusicDLNASeek: async () => ({ ok: true, reason: 'ok' }),
        MusicDLNADisconnect: async () => ({ ok: true, reason: 'ok' }),
        MusicQRStart: async () => ({ key: 'qr-demo', qr_url: '', qr_image: '', expires_in: 180, status: 801, message: '请扫码' }),
        MusicQRCheck: async () => ({ key: 'qr-demo', status: 801, message: '等待扫码', logged_in: false }),
        MusicClearCredential: async () => {},

        // System Tools
        ListListeningPorts: async () => ({
          entries: PORT_ENTRIES,
          summary: { total: PORT_ENTRIES.length, tcp: 9, udp: 2, exposed: 5, loopbackOnly: 5, restricted: 1, scannedAt: new Date(FIXED_NOW_MS).toISOString(), elapsedMs: 58, message: '' },
        }),
        GetGpuSnapshot: async () => buildGpuSnapshot(),
        KillGpuProcess: async () => ({ ok: true }),
        SetGpuMonitor: async () => ({ active: true }), GetGpuMonitor: async () => ({ points: [] }), StopGpuMonitor: async () => ({ active: false }), ResetGpuMonitor: async () => ({ active: true }),
        GetProcessSnapshot: async () => buildProcessSnapshot(),
        GetProcessNameStatus: async () => ({ aiEnabled: true, builtinCount: 68, cachedCount: 24, pendingCount: 0, message: '已启用 AI 中文标注，当前全部运行软件均已识别' }),
        FillProcessNamesZh: async () => ({ aiEnabled: true, builtinCount: 68, cachedCount: 24, pendingCount: 0, message: '已全部补全' }),
        GetHardwareSpec: async () => ({
          available: true, message: '',
          cpu: { model: 'AMD Ryzen 7 7800X3D 8-Core Processor', vendor: 'AMD', physicalCores: 8, logicalCores: 16, nominalMHz: 4200, architecture: 'amd64' },
          memory: {
            totalBytes: 32 * GB, installedBytes: 32 * GB, type: 'DDR5', speedMTs: 6000, slotsUsed: 2, slotsTotal: 4,
            modules: [
              { slot: 'DIMM_A2', bank: 'BANK 0', manufacturer: 'Kingston', partNumber: 'KF560C30-16', capacityBytes: 16 * GB, type: 'DDR5', typeInferred: false, speedMTs: 6000, configuredMTs: 6000 },
              { slot: 'DIMM_B2', bank: 'BANK 0', manufacturer: 'Kingston', partNumber: 'KF560C30-16', capacityBytes: 16 * GB, type: 'DDR5', typeInferred: false, speedMTs: 6000, configuredMTs: 6000 },
            ],
          },
          gpu: { name: 'NVIDIA GeForce RTX 4070', vendor: 'NVIDIA', dedicatedTotalBytes: 12 * GB, sharedTotalBytes: 16 * GB },
          system: { os: 'Windows 11 专业版 24H2 (26100.2605)', boardVendor: 'Micro-Star International', boardModel: 'MAG B650M MORTAR WIFI', biosVendor: 'AMI', biosVersion: '1.M0' },
        }),
        SetProcessMonitor: async () => ({ active: true }), GetProcessMonitor: async () => ({ points: [] }), StopProcessMonitor: async () => ({ active: false }), ResetProcessMonitor: async () => ({ active: true }),
        TerminateProcessApp: async () => ({ ok: true }),

        // Settings & AI
        GetSettings: async () => SETTINGS,
        SaveSettings: async () => {},
        GetAIModelStatus: async () => [
          { index: 0, name: 'DeepSeek 主力', model: 'deepseek-chat', available: true, checked: true, lastCheckedAt: new Date(FIXED_NOW_MS - 120_000).toISOString(), lastLatencyMs: 286, cooldownUntil: '', reason: '' },
          { index: 1, name: 'Claude 备用', model: 'claude-sonnet-4-5', available: true, checked: true, lastCheckedAt: new Date(FIXED_NOW_MS - 120_000).toISOString(), lastLatencyMs: 412, cooldownUntil: '', reason: '' },
          { index: 2, name: 'Gemini 长文本', model: 'gemini-2.5-flash', available: true, checked: true, lastCheckedAt: new Date(FIXED_NOW_MS - 120_000).toISOString(), lastLatencyMs: 318, cooldownUntil: '', reason: '' },
        ],
        ClearAICooldowns: async () => {},
        TestAICandidate: async (i) => ({ index: i, name: 'DeepSeek 主力', model: 'deepseek-chat', ok: true, message: '连接正常 (320ms)' }),
        TestAllAICandidates: async () => [],
        AIInterpretRepo: async () => ({}),
        FillPendingInterpretations: async () => ({ total: 0, succeeded: 0, failed: 0, skipped: 0, errors: {} }),
      },
    },
  };
})();
"""
    return script.replace("__LOCALE_PREAMBLE__", locale_preamble)


def wait_for_server(url: str, timeout: float = 30.0) -> None:
    deadline = time.time() + timeout
    while time.time() < deadline:
        try:
            with urllib.request.urlopen(url, timeout=1.5) as resp:
                if resp.status == 200:
                    return
        except Exception:
            time.sleep(0.3)
    raise RuntimeError(f"Vite dev server did not start within {timeout}s at {url}")


def save_webp(page: Page, filename: str) -> None:
    """截取整页高清 PNG 并转为高品质 WebP，兼顾清晰度与仓库体积。"""
    png_bytes = page.screenshot(type="png")
    img = Image.open(io.BytesIO(png_bytes))
    out_path = OUT_DIR / filename
    img.save(out_path, format="WEBP", quality=92, method=5)
    size_kb = out_path.stat().st_size / 1024
    print(f"  [OK] {filename:32s} ({size_kb:6.1f} KB)")


def click_nav_item(page: Page, label: str, group: str | None = None) -> None:
    """在左侧导航树精准点击指定子页面（定位文本按当前采集语言翻译）。"""
    label = L(label)
    aside = page.locator("aside.wb-sidebar-shell")
    if group:
        # 找到指定分组节点内的叶子按钮，避免不同分组下同名菜单冲突（如「收藏」）
        group_el = aside.locator(f".nav-group:has-text('{L(group)}')").first
        if group_el.count() > 0:
            item = group_el.get_by_text(label, exact=True).first
            item.scroll_into_view_if_needed()
            item.click()
            return
    item = aside.get_by_text(label, exact=True).first
    item.scroll_into_view_if_needed()
    item.click()


def scroll_main_view(page: Page, y: int) -> None:
    """将当前激活视图容器滚动到指定像素高度。"""
    page.evaluate(
        """(scrollY) => {
          const candidates = Array.from(document.querySelectorAll('main div, main section'))
            .filter(el => {
              const st = getComputedStyle(el);
              return (st.overflowY === 'auto' || st.overflowY === 'scroll') && el.scrollHeight > el.clientHeight + 40 && el.offsetParent !== null;
            });
          candidates.sort((a, b) => b.clientHeight - a.clientHeight);
          if (candidates[0]) candidates[0].scrollTop = scrollY;
        }""",
        y,
    )


def open_fresh_page(context, query: str = "") -> Page:
    page = context.new_page()
    url = f"{BASE_URL}/{('?' + query) if query else ''}"
    page.goto(url, wait_until="networkidle")
    page.wait_for_selector("aside.wb-sidebar-shell", timeout=15000)
    # 隐藏重启恢复时的短暂播放器横幅，避免遮挡页面底部内容
    page.add_style_tag(content=".player-message { display: none !important; }")
    page.wait_for_timeout(900)
    return page


def main() -> None:
    global LOCALE, OUT_DIR

    parser = argparse.ArgumentParser(description="采集百里觅码工作台使用手册实机截图")
    parser.add_argument(
        "--locale",
        choices=sorted(LOCALE_DIR),
        default="zh-CN",
        help="界面语言：zh-CN（默认，根目录 images/）/ en（images/en/）/ ja（images/ja/）",
    )
    parser.add_argument("sections", nargs="*", help="仅采集指定模块，可省略以采集全部")
    args = parser.parse_args()

    LOCALE = args.locale
    OUT_DIR = IMAGES_ROOT / LOCALE_DIR[LOCALE]
    only_filters = set(args.sections)

    def want(section: str) -> bool:
        return not only_filters or section in only_filters

    OUT_DIR.mkdir(parents=True, exist_ok=True)
    npm_cmd = shutil.which("npm.cmd") or shutil.which("npm")
    if not npm_cmd:
        raise RuntimeError("npm not found in PATH")

    print(f"==> Starting Vite dev server on port {PORT} ...")
    server = subprocess.Popen(
        [npm_cmd, "run", "dev", "--", "--port", str(PORT), "--strictPort", "--host", "127.0.0.1"],
        cwd=str(FRONTEND_DIR),
        stdout=subprocess.DEVNULL,
        stderr=subprocess.DEVNULL,
    )

    try:
        wait_for_server(BASE_URL)
        print("==> Vite ready. Launching Chromium via Playwright ...")

        with sync_playwright() as p:
            browser = p.chromium.launch(headless=True)
            context = browser.new_context(
                viewport=VIEWPORT,
                device_scale_factor=1.5,
                locale=LOCALE,
            )
            print(f"==> Capturing UI locale: {LOCALE} -> {OUT_DIR}")
            context.add_init_script(build_init_script(LOCALE))

            # 1. 仪表盘（暗色：上半屏 + 下半屏）
            if want("dashboard"):
                print("==> Capturing Dashboard & Global UX ...")
                page = open_fresh_page(context, "shot_theme=dark")
                save_webp(page, "home-dashboard.webp")
                scroll_main_view(page, 940)
                page.wait_for_timeout(700)
                save_webp(page, "home-dashboard-charts.webp")

                # 2. 全局命令面板 Ctrl+K（含跨模块检索）
                scroll_main_view(page, 0)
                page.keyboard.press("Control+k")
                page.wait_for_timeout(350)
                cmd_input = page.locator("dialog input").first
                cmd_input.fill(CMD_QUERY[LOCALE])
                page.wait_for_timeout(500)
                save_webp(page, "command-palette.webp")
                page.close()

                # 3. 亮色主题仪表盘
                page = open_fresh_page(context, "shot_theme=light")
                save_webp(page, "theme-light.webp")
                page.close()

                # 4. 侧边栏折叠图标轨 + 原生 Popover 子菜单
                page = open_fresh_page(context, "shot_theme=dark&shot_collapsed=1")
                rail_btn = page.locator(f"aside button[aria-label='{L('TODO 子菜单')}']").first
                if rail_btn.count() > 0:
                    rail_btn.click()
                    page.wait_for_timeout(300)
                save_webp(page, "sidebar-collapsed.webp")
                page.close()

            # 5. TODO 模块（任务列表 / 看板 / 打卡 / 日历 / 统计 / 修行）
            if want("todo"):
                print("==> Capturing TODO & Cultivation module ...")
                for label, fname, extra in [
                    ("任务", "todo-list.webp", None),
                    ("任务", "todo-board.webp", "board"),
                    ("打卡", "todo-checkin.webp", None),
                    ("日历", "todo-calendar.webp", None),
                    ("统计", "todo-stats.webp", None),
                    ("修行", "todo-game.webp", None),
                ]:
                    page = open_fresh_page(context, "shot_theme=dark&shot_player_bar=0")
                    click_nav_item(page, label)
                    page.wait_for_timeout(1100)
                    if extra == "board":
                        btn = page.locator(f"button:has-text('{L('看板')}')").first
                        if btn.count() > 0:
                            btn.click()
                            page.wait_for_timeout(500)
                    save_webp(page, fname)
                    if fname == "todo-game.webp":
                        scroll_main_view(page, 880)
                        page.wait_for_timeout(500)
                        save_webp(page, "todo-game-rewards.webp")
                    page.close()

            # 6. 笔记模块（编辑+预览+TOC / 回收站）
            if want("notes"):
                print("==> Capturing Notes module ...")
                page = open_fresh_page(context, "shot_theme=dark&shot_player_bar=0")
                click_nav_item(page, "全部笔记")
                page.wait_for_timeout(900)
                first_note = page.locator("text=百里觅码工作台 · 本地优先架构设计备忘").first
                if first_note.count() > 0:
                    first_note.click()
                    page.wait_for_timeout(450)
                preview_btn = page.locator(f"button:has-text('{L('显示预览')}')").first
                if preview_btn.count() > 0:
                    preview_btn.click()
                    page.wait_for_timeout(450)
                save_webp(page, "notes-editor.webp")
                page.close()

                page = open_fresh_page(context, "shot_theme=dark&shot_player_bar=0")
                click_nav_item(page, "回收站")
                page.wait_for_timeout(800)
                save_webp(page, "notes-trash.webp")
                page.close()

            # 7. AI 新闻模块（最新资讯 / 热点事件+脉络抽屉 / 周期简报 / 额度重置）
            if want("ainews"):
                print("==> Capturing AI News module ...")
                for label, fname, open_story in [
                    ("最新资讯", "ainews-feed.webp", False),
                    ("热点事件", "ainews-hot.webp", True),
                    ("周期简报", "ainews-reports.webp", False),
                    ("额度重置", "ainews-resets.webp", False),
                ]:
                    page = open_fresh_page(context, "shot_theme=dark&shot_player_bar=0")
                    click_nav_item(page, label)
                    page.wait_for_timeout(950)
                    if open_story:
                        card = page.locator("text=终端编码智能体进入").first
                        if card.count() > 0:
                            card.click()
                            page.wait_for_timeout(600)
                    save_webp(page, fname)
                    page.close()

            # 8. GitHub 榜单模块（今日榜 / 仓库星图 / 收藏）
            if want("trend"):
                print("==> Capturing GitHub TrendShift module ...")
                for label, fname in [
                    ("今日榜", "trend-daily.webp"),
                    ("仓库星图", "trend-atlas.webp"),
                    ("收藏", "trend-favorites.webp"),
                ]:
                    page = open_fresh_page(context, "shot_theme=dark&shot_player_bar=0")
                    click_nav_item(page, label)
                    page.wait_for_timeout(1200)
                    save_webp(page, fname)
                    page.close()

            # 9. 投资管理与股票投研工作台（持仓管理 + 5 大子视图 + 页内个股研究台）
            if want("invest"):
                print("==> Capturing Investment & Stock Intelligence module ...")
                page = open_fresh_page(context, "shot_theme=dark&shot_player_bar=0")
                click_nav_item(page, "持仓管理")
                page.wait_for_timeout(1200)
                save_webp(page, "invest-ledger.webp")
                page.close()

                page = open_fresh_page(context, "shot_theme=dark&shot_player_bar=0")
                click_nav_item(page, "股票市场")
                page.wait_for_timeout(1400)
                save_webp(page, "stock-barometer.webp")

                for tab_label, fname in [
                    ("板块轮动", "stock-sectors.webp"),
                    ("快讯与政策", "stock-news.webp"),
                    ("全市场选股", "stock-screener.webp"),
                    ("AI 研报库", "stock-ai-history.webp"),
                ]:
                    tab_btn = page.locator(f"button[role='tab']:has-text('{L(tab_label)}')").first
                    if tab_btn.count() > 0:
                        tab_btn.click()
                        page.wait_for_timeout(1200)
                    save_webp(page, fname)

                # 从全市场选股点击宁德时代进入页内全宽个股研究台
                screener_tab = page.locator(f"button[role='tab']:has-text('{L('全市场选股')}')").first
                if screener_tab.count() > 0:
                    screener_tab.click()
                    page.wait_for_timeout(800)
                stock_row = page.locator("tr.el-table__row:has-text('宁德时代')").first
                if stock_row.count() == 0:
                    stock_row = page.locator("tr.el-table__row >> visible=true").first
                if stock_row.count() > 0:
                    stock_row.click()
                    page.wait_for_timeout(1400)
                save_webp(page, "stock-detail.webp")
                page.close()

            # 10. 健康管理模块（健康提醒 / 提醒设置）
            if want("health"):
                print("==> Capturing Health Management module ...")
                for label, fname in [
                    ("健康提醒", "health-overview.webp"),
                    ("提醒设置", "health-settings.webp"),
                ]:
                    page = open_fresh_page(context, "shot_theme=dark&shot_player_bar=0")
                    click_nav_item(page, label)
                    page.wait_for_timeout(1100)
                    save_webp(page, fname)
                    page.close()

            # 11. 音乐模块（发现音乐 / 播放页逐字歌词 / 搜索 / 歌单 / 我喜欢的音乐）
            if want("music"):
                print("==> Capturing Music module ...")
                for label, fname, do_search in [
                    ("发现音乐", "music-discover.webp", False),
                    ("播放", "music-player.webp", False),
                    ("搜索", "music-search.webp", True),
                    ("歌单", "music-playlists.webp", False),
                    ("我喜欢的音乐", "music-liked.webp", False),
                ]:
                    page = open_fresh_page(context, "shot_theme=dark&shot_player_bar=1")
                    click_nav_item(page, label)
                    page.wait_for_timeout(1000)
                    if do_search:
                        sinput = page.locator(f"input[aria-label='{L('搜索关键词')}']").first
                        if sinput.count() > 0:
                            sinput.fill("夜航星")
                            sinput.press("Enter")
                            page.wait_for_timeout(700)
                    save_webp(page, fname)
                    page.close()

            # 12. 系统工具（进程资源 / GPU 监控 / 端口查看 / 流量监听）
            if want("tools"):
                print("==> Capturing System Tools module ...")
                for label, fname in [
                    ("进程资源", "system-processes.webp"),
                    ("GPU 监控", "system-gpu.webp"),
                    ("端口查看", "system-ports.webp"),
                    ("流量监听", "system-traffic.webp"),
                ]:
                    page = open_fresh_page(context, "shot_theme=dark&shot_player_bar=0")
                    click_nav_item(page, label)
                    page.wait_for_timeout(1200)
                    save_webp(page, fname)
                    page.close()

            # 13. 系统管理（基础设置四分组页签 + 关于）
            if want("settings"):
                print("==> Capturing System Management module ...")
                page = open_fresh_page(context, "shot_theme=dark&shot_player_bar=0&shot_expand_ai=1")
                click_nav_item(page, "基础设置")
                page.wait_for_timeout(1000)
                save_webp(page, "settings-ai.webp")

                for tab_label, fname in [
                    ("模块与界面", "settings-workspace.webp"),
                    ("榜单与提醒", "settings-automation.webp"),
                    ("备份与音乐", "settings-backup.webp"),
                ]:
                    tab_btn = page.locator(f"nav[aria-label='{L('设置分组')}'] button[role='tab']:has-text('{L(tab_label)}')").first
                    if tab_btn.count() > 0:
                        tab_btn.click()
                        page.wait_for_timeout(600)
                    save_webp(page, fname)
                page.close()

                page = open_fresh_page(context, "shot_theme=dark&shot_player_bar=0")
                click_nav_item(page, "关于")
                page.wait_for_timeout(900)
                save_webp(page, "about.webp")
                page.close()

            browser.close()
        print(f"==> All screenshots saved to {OUT_DIR}")
    finally:
        server.terminate()
        try:
            server.wait(timeout=5)
        except Exception:
            server.kill()


if __name__ == "__main__":
    main()
