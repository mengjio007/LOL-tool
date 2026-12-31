import { useEffect, useState, useRef } from 'react';
import {
  WailsBridge,
  defaultAlgorithmConfig,
  defaultDeathVideoConfig,
  defaultAramBenchConfig,
  defaultTiltGuardConfig,
  defaultSoundPackConfig,
  defaultWellnessConfig,
  defaultFriendChatConfig,
  defaultGamesHubConfig,
  defaultScreenshotConfig,
  defaultLiveTranslateConfig,
} from './services/wailsBridge';
import type {
  Config,
  ServiceStatus,
  LogEntry,
  MatchAnalysisResult,
  PlayerAnalysis,
  UpdateInfo,
  TodayStats,
  ChampionOption,
  SystemHealth,
  FriendInfo,
  GameWorkspaceId,
  RunningGameInfo,
  CS2LiveState,
  GamesHubConfig,
  ScreenshotConfig,
  ScreenshotCaptureResult,
  ScreenshotHotkeyStatus,
  LiveTranslateConfig,
} from './services/wailsBridge';
import {
  Zap,
  Users,
  RotateCcw,
  Pin,
  Minus,
  X,
  Trash2,
  Sliders,
  CheckCircle2,
  Clock,
  AlertCircle,
  Play,
  Square,
  Swords,
  RefreshCw,
  Info,
  MessageSquare,
  Send,
  Copy,
  Check,
  Globe,
  Loader2,
  Search,
  Settings,
  Tv,
  FolderOpen,
  Film,
  Volume2,
  Palette,
  Tag,
  Heart,
  Wifi,
  Cpu,
  Moon,
  Power,
  Mic,
  GripVertical,
  ArrowUpToLine,
  ChevronDown,
  Gamepad2,
  Crosshair,
  Shield,
  Package,
  Radio,
  Activity,
  Archive,
  FileText,
  Home,
  Camera,
  Wrench,
  BookOpen,
  Languages,
} from 'lucide-react';
import { translations, translateLog, translateStatusMessage, type Language } from './i18n/translations';
import { PlayerSearchView } from './components/PlayerSearchView';
import { SettingsModal, type SettingsTab } from './components/SettingsModal';
import { InGameMiniBar } from './components/InGameMiniBar';
import { DeathVideoOverlay } from './components/DeathVideoOverlay';
import { FriendsChatView } from './components/FriendsChatView';
import { VoiceChangerView } from './components/VoiceChangerView';
import { LiveTranslateView } from './components/LiveTranslateView';
import { ErrorBoundary } from './components/ErrorBoundary';
import { HubOverviewView } from './components/games/HubOverviewView';
import { SingleplayerHubView } from './components/games/SingleplayerHubView';
import { PubgView } from './components/games/PubgView';
import { Cs2View } from './components/games/Cs2View';
import { Ow2View } from './components/games/Ow2View';
import { ScreenshotOverlay } from './components/ScreenshotOverlay';
import { ScreenshotToolView } from './components/games/ScreenshotToolView';
import { ToolboxView } from './components/ToolboxView';
import { NovelReaderView } from './components/NovelReaderView';
import type { DeathInfo, VideoPlatform, PlayerNote } from './services/wailsBridge';
import { generateAndCopyShareCard } from './utils/shareCardCanvas';
import { playGameEventSound, playChatNotificationSound } from './utils/soundEngine';
import appLogo from './assets/appicon.png';

export default function App() {
  const [lang, setLang] = useState<Language>(() => {
    const saved = localStorage.getItem('lol_helper_lang');
    return saved === 'en' ? 'en' : 'zh';
  });

  const t = translations[lang];

  const toggleLang = () => {
    const nextLang: Language = lang === 'zh' ? 'en' : 'zh';
    setLang(nextLang);
    localStorage.setItem('lol_helper_lang', nextLang);
  };

  type AppTab =
    | 'hub_overview'
    | 'automation'
    | 'video'
    | 'analysis'
    | 'search'
    | 'friends'
    | 'pubg_stats'
    | 'pubg_profiles'
    | 'cs2_gsi'
    | 'cs2_crosshairs'
    | 'ow2_career'
    | 'ow2_counters'
    | 'sp_mods'
    | 'sp_saves'
    | 'sp_notes'
    | 'screenshot'
    | 'toolbox'
    | 'novel'
    | 'companion'
    | 'voice'
    | 'translate';

  const [activeWorkspace, setActiveWorkspace] = useState<GameWorkspaceId>('lol');
  const [showWorkspaceMenu, setShowWorkspaceMenu] = useState(false);
  const workspaceMenuRef = useRef<HTMLDivElement>(null);
  const [runningGames, setRunningGames] = useState<RunningGameInfo[]>([]);
  const [cs2LiveState, setCs2LiveState] = useState<CS2LiveState>({
    connected: false,
    mapName: '',
    mode: '',
    mapPhase: '',
    roundPhase: '',
    roundNum: 0,
    scoreCT: 0,
    scoreT: 0,
    playerName: '',
    team: '',
    health: 0,
    armor: 0,
    money: 0,
    kills: 0,
    deaths: 0,
    assists: 0,
    mvps: 0,
    activeWeapon: '',
    updatedAt: '',
  });
  const [activeTab, setActiveTab] = useState<AppTab>('automation');
  const [screenshotCapture, setScreenshotCapture] = useState<ScreenshotCaptureResult | null>(null);
  const [screenshotHotkeyStatus, setScreenshotHotkeyStatus] = useState<ScreenshotHotkeyStatus>({
    enabled: true,
    hotkey: 'Alt+A',
    registered: false,
    conflict: false,
    message: '',
  });
  const [isVoiceLive, setIsVoiceLive] = useState(false);
  const [isTranslateLive, setIsTranslateLive] = useState(false);
  const [teamFilter, setTeamFilter] = useState<'all' | 'blue' | 'red'>('all');
  const [isRefreshingAnalysis, setIsRefreshingAnalysis] = useState(false);
  const [isMaximized, setIsMaximized] = useState(false);

  useEffect(() => {
    const checkMax = async () => {
      const max = await WailsBridge.isMaximized();
      setIsMaximized(max);
    };
    checkMax();
    window.addEventListener('resize', checkMax);
    return () => window.removeEventListener('resize', checkMax);
  }, []);

  const handleToggleMaximize = async () => {
    await WailsBridge.toggleMaximize();
    const max = await WailsBridge.isMaximized();
    setIsMaximized(max);
  };

  const [config, setConfig] = useState<Config>({
    autoAccept: true,
    acceptDelayMs: 800,
    autoQueue: true,
    targetMembers: 1,
    autoPlayAgain: true,
    autoHonor: true,
    startWithOS: false,
    minimizeToTray: true,
    alwaysOnTop: false,
    theme: 'titanium',
    algorithm: defaultAlgorithmConfig,
    deathVideo: defaultDeathVideoConfig,
    aramBench: defaultAramBenchConfig,
    tiltGuard: defaultTiltGuardConfig,
    soundPack: defaultSoundPackConfig,
    wellness: defaultWellnessConfig,
    gamesHub: defaultGamesHubConfig,
    screenshot: defaultScreenshotConfig,
    liveTranslate: defaultLiveTranslateConfig,
  });

  const [status, setStatus] = useState<ServiceStatus>({
    connected: false,
    port: 0,
    phase: 'None',
    summoner: null,
  });

  const [logs, setLogs] = useState<LogEntry[]>([]);
  const [analysis, setAnalysis] = useState<MatchAnalysisResult | null>(null);
  const [reportText, setReportText] = useState('');
  const [reportMode, setReportMode] = useState<'teammates' | 'summary' | 'streaks'>('teammates');
  const [appVersion, setAppVersion] = useState('v2.3.2');
  const [playerNotes, setPlayerNotes] = useState<PlayerNote[]>([]);
  const [editingNote, setEditingNote] = useState<{ puuid: string; summonerName: string; tag: string; note: string } | null>(null);
  const [todayStats, setTodayStats] = useState<TodayStats | null>(null);
  const [championOptions, setChampionOptions] = useState<ChampionOption[]>(() => {
    try {
      const raw = localStorage.getItem('lol_helper_champ_cache_v1');
      if (raw) {
        const parsed = JSON.parse(raw);
        if (Array.isArray(parsed) && parsed.length > 0) return parsed;
      }
    } catch {
      // ignore
    }
    return [];
  });
  const [aramSearch, setAramSearch] = useState('');
  const [dragAramIdx, setDragAramIdx] = useState<number | null>(null);
  const [aramAddTarget, setAramAddTarget] = useState<string>('tier:0');
  const [newAramTierName, setNewAramTierName] = useState('');
  const [dragOverAramIdx, setDragOverAramIdx] = useState<number | null>(null);
  const [isExportingCard, setIsExportingCard] = useState(false);
  const [sysHealth, setSysHealth] = useState<SystemHealth | null>(null);
  const [isCheckingHealth, setIsCheckingHealth] = useState(false);
  const [selfSearchToken, setSelfSearchToken] = useState(0);
  const [lastBreakAt, setLastBreakAt] = useState<number>(() => Date.now());
  const [elapsedBreakMins, setElapsedBreakMins] = useState<number>(0);
  const [showBreakBanner, setShowBreakBanner] = useState(false);
  const [shutdownCountdown, setShutdownCountdown] = useState<number>(0);
  const [friends, setFriends] = useState<FriendInfo[]>([]);
  const [selectedFriendPid, setSelectedFriendPid] = useState<string | null>(null);
  const [unreadByPid, setUnreadByPid] = useState<Record<string, number>>({});
  const totalUnreadChat = Object.values(unreadByPid).reduce((sum, n) => sum + n, 0);
  const [isSendingChat, setIsSendingChat] = useState(false);
  const [copiedReport, setCopiedReport] = useState(false);
  const [chatFeedback, setChatFeedback] = useState<{ type: 'success' | 'error'; msg: string } | null>(null);
  const logsContainerRef = useRef<HTMLDivElement>(null);
  const mainContentRef = useRef<HTMLDivElement>(null);

  // Update & Settings State
  const [updateInfo, setUpdateInfo] = useState<UpdateInfo | null>(null);
  const [isCheckingUpdate, setIsCheckingUpdate] = useState(false);
  const [isUpdating, setIsUpdating] = useState(false);
  const [updateProgress, setUpdateProgress] = useState(0);
  const [showSettingsModal, setShowSettingsModal] = useState(false);
  const [settingsTab, setSettingsTab] = useState<SettingsTab>('updates');
  const [updateToast, setUpdateToast] = useState<{ type: 'info' | 'success' | 'warn'; msg: string } | null>(null);
  const [deathInfo, setDeathInfo] = useState<DeathInfo | null>(null);
  const [isMiniMode, setIsMiniMode] = useState(false);
  const [platforms, setPlatforms] = useState<VideoPlatform[]>([]);
  const [activePlatformKey, setActivePlatformKey] = useState<string>('douyin');
  const [showThemeMenu, setShowThemeMenu] = useState(false);
  const themeMenuRef = useRef<HTMLDivElement>(null);

  const THEMES = [
    {
      id: 'titanium' as const,
      name: t.themeTitaniumName,
      sub: 'Titanium Studio',
      desc: lang === 'en' ? 'Refined matte mid-gray with crisp blue accent' : 'macOS / Linear 级哑光太空深灰，久看不累',
      tag: lang === 'en' ? 'Default' : '默认推荐',
      dots: ['#3b82f6', '#64748b', '#16181d'],
    },
    {
      id: 'slate-white' as const,
      name: t.themeSlateWhiteName,
      sub: 'Slate White',
      desc: lang === 'en' ? 'Clean daylight white & slate surface' : '纯净白灰卡片架构，日间清爽通透',
      tag: lang === 'en' ? 'Light' : '日间浅色',
      dots: ['#1e293b', '#64748b', '#f8fafc'],
    },
    {
      id: 'hextech' as const,
      name: t.themeHextechName,
      sub: 'Hextech Gold',
      desc: lang === 'en' ? 'Classic Hextech navy & rune gold highlights' : '海克斯深蓝与符文纯金高光，经典电竞气质',
      tag: lang === 'en' ? 'Classic' : '经典黑金',
      dots: ['#c89b3c', '#0ac8b9', '#061022'],
    },
  ];

  const normalizeThemeId = (raw?: string): 'titanium' | 'slate-white' | 'hextech' => {
    if (raw === 'slate-white' || raw === 'azure' || raw === 'iris') return 'slate-white';
    if (raw === 'hextech') return 'hextech';
    return 'titanium';
  };

  const resolvedThemeId = normalizeThemeId(config.theme);
  const currentTheme = THEMES.find((t) => t.id === resolvedThemeId) || THEMES[0];

  // Sync active theme, font-scale, and window maximized state to html data attributes
  useEffect(() => {
    document.documentElement.setAttribute('data-theme', resolvedThemeId);
    const activeFontScale = config.fontScale || 'auto';
    document.documentElement.setAttribute('data-font-scale', activeFontScale);
    document.documentElement.setAttribute('data-maximized', isMaximized ? 'true' : 'false');
  }, [resolvedThemeId, config.fontScale, isMaximized]);

  // Dynamic Proportional UI Zoom Engine (整体等比自适应放大引擎)
  useEffect(() => {
    const updateDynamicScale = () => {
      const activeFontScale = config.fontScale || 'auto';
      if (activeFontScale !== 'auto') {
        document.documentElement.style.removeProperty('--dynamic-auto-scale');
        return;
      }

      const w = window.innerWidth;
      const h = window.innerHeight;

      // 智能计算自适应放大系数 (窗口模式严格保持 1.0 标准无错位，最大化大屏适度放大 1.15 ~ 1.25)
      let targetScale = 1.0;
      if (isMaximized) {
        const vwFactor = Math.max(0, (w - 1200) * 0.00016);
        const vhFactor = Math.max(0, (h - 760) * 0.00014);
        targetScale = Math.min(1.16, Math.max(1.06, 1.0 + vwFactor + vhFactor));
      } else if (w >= 1680) {
        targetScale = 1.08;
      } else {
        targetScale = 1.0;
      }

      document.documentElement.style.setProperty('--dynamic-auto-scale', targetScale.toFixed(3));
    };

    updateDynamicScale();
    window.addEventListener('resize', updateDynamicScale);
    return () => window.removeEventListener('resize', updateDynamicScale);
  }, [isMaximized, config.fontScale]);

  // Click outside to close theme / workspace menus
  useEffect(() => {
    const handleClickOutside = (e: MouseEvent) => {
      if (themeMenuRef.current && !themeMenuRef.current.contains(e.target as Node)) {
        setShowThemeMenu(false);
      }
      if (workspaceMenuRef.current && !workspaceMenuRef.current.contains(e.target as Node)) {
        setShowWorkspaceMenu(false);
      }
    };
    if (showThemeMenu || showWorkspaceMenu) {
      document.addEventListener('mousedown', handleClickOutside);
    }
    return () => {
      document.removeEventListener('mousedown', handleClickOutside);
    };
  }, [showThemeMenu, showWorkspaceMenu]);

  // Multi-game hub: process watcher & CS2 GSI live events
  useEffect(() => {
    WailsBridge.getRunningGames().then(setRunningGames);
    WailsBridge.getCS2LiveState().then(setCs2LiveState);
    const unsubRun = WailsBridge.onRunningGamesChange(setRunningGames);
    const unsubCs2 = WailsBridge.onCS2GsiUpdate(setCs2LiveState);
    const unsubLaunch = WailsBridge.onGameLaunched((info) => {
      if (config.gamesHub?.autoSwitchOnLaunch && info?.moduleId) {
        handleSelectWorkspace(info.moduleId as GameWorkspaceId);
      }
    });
    return () => {
      unsubRun();
      unsubCs2();
      unsubLaunch();
    };
  }, [config.gamesHub?.autoSwitchOnLaunch]);

  const defaultTabForWorkspace = (ws: GameWorkspaceId): AppTab => {
    switch (ws) {
      case 'home':
        return 'hub_overview';
      case 'lol':
        return 'automation';
      case 'pubg':
        return 'pubg_stats';
      case 'cs2':
        return 'cs2_gsi';
      case 'ow2':
        return 'ow2_career';
      case 'singleplayer':
        return 'sp_mods';
    }
  };

  const handleSelectWorkspace = (ws: GameWorkspaceId) => {
    setActiveWorkspace(ws);
    setActiveTab(defaultTabForWorkspace(ws));
    setShowWorkspaceMenu(false);
  };

  const handleUpdateGamesHubConfig = (patch: Partial<GamesHubConfig>) => {
    const cur = config.gamesHub || defaultGamesHubConfig;
    updateConfig({ gamesHub: { ...cur, ...patch } });
  };

  const handleUpdateScreenshotConfig = (patch: Partial<ScreenshotConfig>) => {
    const cur = config.screenshot || defaultScreenshotConfig;
    updateConfig({ screenshot: { ...cur, ...patch } });
  };

  // Global screenshot hotkey & capture listener
  useEffect(() => {
    WailsBridge.getScreenshotHotkeyStatus().then(setScreenshotHotkeyStatus);
    const unsubCap = WailsBridge.onScreenshotCaptured((res) => {
      setScreenshotCapture(res);
    });
    const unsubStatus = WailsBridge.onScreenshotHotkeyStatus((st) => {
      setScreenshotHotkeyStatus(st);
    });
    return () => {
      unsubCap();
      unsubStatus();
    };
  }, []);

  // Load platforms from SQLite on video tab visit
  useEffect(() => {
    if (activeTab === 'video') {
      WailsBridge.getVideoPlatforms().then((list) => {
        if (list && list.length > 0) {
          setPlatforms(list);
          const act = list.find((p) => p.isActive);
          if (act) setActivePlatformKey(act.key);
        }
      });
    }
  }, [activeTab]);

  const handleSelectWebPlatform = async (key: string) => {
    setActivePlatformKey(key);
    await WailsBridge.setActiveVideoPlatform(key);
    const updated = await WailsBridge.getVideoPlatforms();
    setPlatforms(updated);
  };

  // 2.0 Live game death & respawn listeners
  useEffect(() => {
    const unsubDeath = WailsBridge.onPlayerDied((info) => {
      if (info.isTest || config.deathVideo?.enabled) {
        setDeathInfo(info);
      }
    });

    const unsubRespawn = WailsBridge.onPlayerRespawned(() => {
      setDeathInfo(null);
      if (config.deathVideo?.autoCloseOnRespawn) {
        WailsBridge.closeWebVideoWindow();
      }
    });

    const unsubTick = WailsBridge.onLiveTick((info) => {
      setDeathInfo((prev) => (prev ? { ...prev, respawnTimer: info.respawnTimer } : info));
    });

    const unsubGameEvent = WailsBridge.onGameEvent((ev) => {
      playGameEventSound(ev.type, config.soundPack?.volume ?? 70);
      const labelMap: Record<string, { zh: string; en: string }> = {
        first_blood: { zh: '🩸 拿下一血！势不可挡', en: '🩸 First Blood!' },
        triple_kill: { zh: '🔥 三杀收割！状态拉满', en: '🔥 Triple Kill!' },
        quadra_kill: { zh: '⚡ 四杀超神！还差一个五杀', en: '⚡ Quadra Kill!' },
        penta_kill: { zh: '👑 五杀弑神！！全场沸腾', en: '👑 PENTA KILL!!' },
        objective_steal: { zh: '🐉 抢龙成功！！关键翻盘', en: '🐉 Objective Stolen!!' },
        death_streak: { zh: `🧊 连续阵亡 ${ev.count} 次，深呼吸稳住别上头！`, en: `🧊 ${ev.count} deaths in a row — breathe & reset!` },
      };
      const text = labelMap[ev.type]?.[lang] || ev.type;
      setUpdateToast({ type: ev.type === 'death_streak' ? 'warn' : 'success', msg: text });
      setTimeout(() => setUpdateToast(null), 3500);
    });

    // ARAM bench swap now renders a compact click-through native HUD pill directly above the LOL champ-select window
    const unsubAramSwap = WailsBridge.onAramBenchSwapped(() => {});

    const unsubShutdown = WailsBridge.onShutdownScheduled((p) => {
      setShutdownCountdown(p.seconds || 60);
      setConfig((prev) => ({
        ...prev,
        wellness: { ...(prev.wellness || defaultWellnessConfig), autoShutdownAfterMatch: false },
      }));
    });

    const unsubBedtime = WailsBridge.onBedtimeReached((p) => {
      setUpdateToast({
        type: 'warn',
        msg:
          p.reason === 'games'
            ? (lang === 'en' ? `🌙 Reached tonight's match goal (${p.games}). Time to rest!` : `🌙 今晚已完成 ${p.games} 局目标，已暂停自动排队，早点休息！`)
            : (lang === 'en' ? '🌙 Bedtime reached! Smart Queue paused.' : '🌙 已到预定休息时间，已自动暂停智能排队，早点休息！'),
      });
      setTimeout(() => setUpdateToast(null), 5000);
    });

    return () => {
      unsubDeath();
      unsubRespawn();
      unsubTick();
      unsubGameEvent();
      unsubAramSwap();
      unsubShutdown();
      unsubBedtime();
    };
  }, [config.deathVideo?.enabled, config.deathVideo?.autoCloseOnRespawn, config.soundPack?.volume, lang]);

  // Game-aware Break / Eye-Care Reminder ticker (silent during InProgress!)
  useEffect(() => {
    const timer = setInterval(() => {
      const mins = Math.floor((Date.now() - lastBreakAt) / 60000);
      setElapsedBreakMins(mins);
      const w = config.wellness;
      if (w?.breakReminderEnabled && mins >= (w.breakIntervalMinutes || 60)) {
        if (status.phase !== 'InProgress') {
          setShowBreakBanner(true);
        }
      }
    }, 15000);
    return () => clearInterval(timer);
  }, [lastBreakAt, config.wellness, status.phase]);

  // Deliver queued break reminder right after match ends
  useEffect(() => {
    const w = config.wellness;
    if (w?.breakReminderEnabled && status.phase !== 'InProgress') {
      const mins = Math.floor((Date.now() - lastBreakAt) / 60000);
      if (mins >= (w.breakIntervalMinutes || 60)) {
        setShowBreakBanner(true);
      }
    }
  }, [status.phase, lastBreakAt, config.wellness]);

  // Shutdown countdown ticker
  useEffect(() => {
    if (shutdownCountdown <= 0) return;
    const tmr = setInterval(() => {
      setShutdownCountdown((prev) => (prev <= 1 ? 0 : prev - 1));
    }, 1000);
    return () => clearInterval(tmr);
  }, [shutdownCountdown]);

  const handleRefreshSystemHealth = async () => {
    setIsCheckingHealth(true);
    try {
      const h = await WailsBridge.getSystemHealth();
      if (h) setSysHealth(h);
    } finally {
      setIsCheckingHealth(false);
    }
  };

  useEffect(() => {
    if (activeTab === 'companion' && !sysHealth) {
      handleRefreshSystemHealth();
    }
    if (activeTab === 'friends' && config.friendChat?.enabled && status.connected && friends.length === 0) {
      WailsBridge.getFriends().then(setFriends);
    }
  }, [activeTab, config.friendChat?.enabled, status.connected]);

  // Global Friend Chat real-time unread tracker, sound chime & friend list refresh (only when enabled!)
  useEffect(() => {
    if (!config.friendChat?.enabled) {
      return;
    }
    const bare = (s: string) => (s || '').split('/')[0].toLowerCase();
    const localPart = (s: string) => {
      const b = bare(s);
      const i = b.indexOf('@');
      return i > 0 ? b.slice(0, i) : b;
    };
    const seenMsgIds = new Set<string>();

    const unsubMsg = WailsBridge.onFriendChatMessage((msg) => {
      if (msg.isSelf) return;
      if (msg.id) {
        if (seenMsgIds.has(msg.id)) return;
        seenMsgIds.add(msg.id);
        if (seenMsgIds.size > 200) seenMsgIds.clear();
      }
      if (config.friendChat?.soundEnabled !== false) {
        playChatNotificationSound(config.friendChat?.volume ?? 75);
      }
      const fromKey = msg.fromPid || msg.conversationId;
      const fromLocal = localPart(fromKey);
      const matched = friends.find(
        (f) =>
          bare(f.pid) === bare(fromKey) ||
          localPart(f.pid) === fromLocal ||
          (msg.fromSummonerId && f.summonerId === msg.fromSummonerId) ||
          (f.puuid && bare(fromKey).includes(f.puuid.toLowerCase()))
      );
      const resolvedPid = matched ? matched.pid : fromKey;
      const isViewingThis =
        activeTab === 'friends' &&
        selectedFriendPid &&
        (bare(selectedFriendPid) === bare(resolvedPid) || localPart(selectedFriendPid) === localPart(resolvedPid));
      if (!isViewingThis) {
        setUnreadByPid((prev) => ({ ...prev, [resolvedPid]: (prev[resolvedPid] || 0) + 1 }));
      }
    });

    const unsubFriends = WailsBridge.onFriendsChanged(() => {
      WailsBridge.getFriends().then(setFriends);
    });

    return () => {
      unsubMsg();
      unsubFriends();
    };
  }, [activeTab, selectedFriendPid, friends, config.friendChat?.enabled, config.friendChat?.soundEnabled, config.friendChat?.volume]);

  const handleSelectFriend = (pid: string) => {
    setSelectedFriendPid(pid);
    setUnreadByPid((prev) => {
      if (!prev[pid]) return prev;
      const next = { ...prev };
      delete next[pid];
      return next;
    });
  };

  const handleSimulateDeath = () => {
    const testInfo: DeathInfo = {
      isDead: true,
      respawnTimer: 20,
      championName: 'Aatrox',
      summonerName: lang === 'en' ? 'Test Player' : '测试玩家',
      isTest: true,
    };
    setDeathInfo(testInfo);
    WailsBridge.triggerTestDeath(20);
  };

  const handleToggleMiniMode = async (enable: boolean) => {
    setIsMiniMode(enable);
    await WailsBridge.setMiniMode(enable);
  };

  const openSettings = (tab: SettingsTab = 'updates') => {
    setSettingsTab(tab);
    setShowSettingsModal(true);
  };

  // Background check on mount (delay 2s) - Silent check only, never auto-popup
  useEffect(() => {
    const timer = setTimeout(() => {
      WailsBridge.checkForUpdate()
        .then((info) => {
          if (info) {
            setUpdateInfo(info);
          }
        })
        .catch(() => {});
    }, 2000);
    return () => clearTimeout(timer);
  }, []);

  // Update progress listener
  useEffect(() => {
    const unsub = WailsBridge.onUpdateProgress((p) => {
      setUpdateProgress(p.percent);
    });
    return () => unsub();
  }, []);

  const lastCheckTimeRef = useRef<number>(0);

  const handleCheckUpdate = async (isManual = true) => {
    if (isCheckingUpdate) return;

    // 节流保护：4秒内重复手动点击直接使用本地缓存状态，避免被 GitHub/GitCode 频控封禁
    if (isManual && Date.now() - lastCheckTimeRef.current < 4000 && updateInfo) {
      setUpdateToast({
        type: 'success',
        msg: t.alreadyLatest.replace('{version}', updateInfo.currentVersion || t.version),
      });
      setTimeout(() => setUpdateToast(null), 3000);
      return;
    }

    setIsCheckingUpdate(true);
    lastCheckTimeRef.current = Date.now();
    if (isManual) {
      setUpdateToast({ type: 'info', msg: t.checkingUpdate });
    }
    try {
      const info = await WailsBridge.checkForUpdate();
      if (info) {
        setUpdateInfo(info);
        if (info.hasUpdate) {
          openSettings('updates');
          if (isManual) setUpdateToast(null);
        } else {
          if (isManual) {
            setUpdateToast({
              type: 'success',
              msg: t.alreadyLatest.replace('{version}', info.currentVersion || t.version),
            });
            setTimeout(() => setUpdateToast(null), 3000);
          }
        }
      } else {
        if (isManual) {
          setUpdateToast({ type: 'warn', msg: t.checkUpdateFailed });
          setTimeout(() => setUpdateToast(null), 3500);
        }
      }
    } catch {
      if (isManual) {
        setUpdateToast({ type: 'warn', msg: t.checkUpdateFailed });
        setTimeout(() => setUpdateToast(null), 3500);
      }
    } finally {
      setIsCheckingUpdate(false);
    }
  };

  const handleStartUpdate = async () => {
    if (!updateInfo || !updateInfo.downloadUrl) return;
    setIsUpdating(true);
    setUpdateProgress(0);
    try {
      await WailsBridge.downloadAndApplyUpdate(updateInfo.downloadUrl);
    } catch (err: any) {
      setIsUpdating(false);
      setUpdateToast({ type: 'warn', msg: t.updateFailedFallback });
      setTimeout(() => setUpdateToast(null), 5000);
      if (updateInfo.gitCodeUrl) {
        await WailsBridge.openBrowser(updateInfo.gitCodeUrl);
      } else if (updateInfo.releaseUrl) {
        await WailsBridge.openBrowser(updateInfo.releaseUrl);
      }
    }
  };

  // Update report text when analysis or reportMode changes
  useEffect(() => {
    if (analysis && analysis.hasData) {
      WailsBridge.generateHorseReportWithMode(reportMode).then((txt) => {
        if (txt) setReportText(txt);
      });
    }
  }, [analysis, reportMode]);

  const handleSavePlayerNote = async () => {
    if (!editingNote || !editingNote.puuid) return;
    await WailsBridge.upsertPlayerNote(editingNote.puuid, editingNote.summonerName, editingNote.tag, editingNote.note.trim());
    const notes = await WailsBridge.getPlayerNotes();
    setPlayerNotes(notes);
    setAnalysis((prev) => {
      if (!prev) return prev;
      const apply = (list: PlayerAnalysis[]) =>
        list.map((p) =>
          p.puuid === editingNote.puuid
            ? { ...p, userTag: editingNote.tag, userNote: editingNote.note.trim() }
            : p
        );
      return { ...prev, blueTeam: apply(prev.blueTeam), redTeam: apply(prev.redTeam) };
    });
    setEditingNote(null);
  };

  const handleDeletePlayerNote = async (puuid: string) => {
    await WailsBridge.deletePlayerNote(puuid);
    const notes = await WailsBridge.getPlayerNotes();
    setPlayerNotes(notes);
    setAnalysis((prev) => {
      if (!prev) return prev;
      const clear = (list: PlayerAnalysis[]) =>
        list.map((p) => (p.puuid === puuid ? { ...p, userTag: '', userNote: '' } : p));
      return { ...prev, blueTeam: clear(prev.blueTeam), redTeam: clear(prev.redTeam) };
    });
    if (editingNote?.puuid === puuid) {
      setEditingNote(null);
    }
  };

  const handleCopyReport = async () => {
    if (!reportText) return;
    try {
      await navigator.clipboard.writeText(reportText);
      setCopiedReport(true);
      setTimeout(() => setCopiedReport(false), 2000);
      setChatFeedback({ type: 'success', msg: t.copySuccess });
      setTimeout(() => setChatFeedback(null), 4000);
    } catch {
      setChatFeedback({ type: 'error', msg: t.copyFailed });
      setTimeout(() => setChatFeedback(null), 3000);
    }
  };

  const handleSendChat = async () => {
    if (!reportText) return;
    setIsSendingChat(true);
    setChatFeedback(null);
    try {
      await WailsBridge.sendChatMessage(reportText);
      setChatFeedback({ type: 'success', msg: t.sendSuccess });
      setTimeout(() => setChatFeedback(null), 4000);
    } catch (err: any) {
      setChatFeedback({ type: 'error', msg: err?.message || t.sendFailed });
      setTimeout(() => setChatFeedback(null), 5000);
    } finally {
      setIsSendingChat(false);
    }
  };

  // Initialize data and listeners
  useEffect(() => {
    // 1. Initial load
    WailsBridge.getConfig().then(setConfig);
    WailsBridge.getStatus().then(setStatus);
    WailsBridge.getLogs().then(setLogs);
    WailsBridge.getAppVersion().then((v) => {
      if (v) setAppVersion(v);
    });
    WailsBridge.getPlayerNotes().then(setPlayerNotes);
    WailsBridge.getTodayStats().then((st) => {
      if (st) setTodayStats(st);
    });
    const mergeChampionOptions = (opts: ChampionOption[]) => {
      if (!opts || opts.length === 0) return;
      setChampionOptions((prev) => {
        // Keep the richer list (full LCU 170+ list beats offline ~30 curated fallback)
        if (opts.length < prev.length) return prev;
        try {
          localStorage.setItem('lol_helper_champ_cache_v1', JSON.stringify(opts));
        } catch {
          // ignore
        }
        return opts;
      });
    };

    WailsBridge.getChampionOptions().then(mergeChampionOptions);
    WailsBridge.getFriends().then(setFriends);
    WailsBridge.getMatchAnalysis().then((res) => {
      if (res && res.hasData) {
        setAnalysis(res);
      }
    });

    // 2. Listeners
    const unsubStatus = WailsBridge.onStatusChange((newStatus) => {
      setStatus(newStatus);
      if (newStatus.connected) {
        WailsBridge.getChampionOptions().then(mergeChampionOptions);
      }
      if (newStatus.connected && (newStatus.phase === 'Lobby' || newStatus.phase === 'EndOfGame' || newStatus.phase === 'None')) {
        WailsBridge.getTodayStats().then((st) => {
          if (st) setTodayStats(st);
        });
        WailsBridge.getFriends().then(setFriends);
      }
    });

    const unsubAnalysis = WailsBridge.onAnalysisUpdate((res) => {
      setAnalysis(res);
    });

    const unsubLog = WailsBridge.onNewLog((newLog) => {
      setLogs((prev) => [...prev.slice(-199), newLog]);
    });

    const unsubClear = WailsBridge.onClearLogs(() => {
      setLogs([]);
    });

    return () => {
      unsubStatus();
      unsubAnalysis();
      unsubLog();
      unsubClear();
    };
  }, []);

  // Auto-scroll logs INSIDE the terminal container ONLY (never affects outer page/header)
  useEffect(() => {
    if (logsContainerRef.current) {
      logsContainerRef.current.scrollTop = logsContainerRef.current.scrollHeight;
    }
  }, [logs]);

  // Always reset scroll to top on tab switch so user is never stuck in the middle
  useEffect(() => {
    if (mainContentRef.current) {
      mainContentRef.current.scrollTop = 0;
    }
  }, [activeTab]);

  // Update Config Helper
  const updateConfig = async (patch: Partial<Config>) => {
    const updated = { ...config, ...patch };
    setConfig(updated);
    await WailsBridge.saveConfig(updated);
  };

  const toggleAlwaysOnTop = async () => {
    const nextVal = !config.alwaysOnTop;
    await updateConfig({ alwaysOnTop: nextVal });
    await WailsBridge.setAlwaysOnTop(nextVal);
  };

  const handleRefreshAnalysis = async () => {
    setIsRefreshingAnalysis(true);
    try {
      const res = await WailsBridge.getMatchAnalysis();
      if (res) {
        setAnalysis(res);
      }
    } finally {
      setIsRefreshingAnalysis(false);
    }
  };

  // Phase translation & badge color
  const getPhaseDisplay = (phase: string) => {
    switch (phase) {
      case 'Lobby':
        return { text: t.phaseLobby, color: 'border-amber-500/40 text-amber-300 bg-amber-500/10' };
      case 'Matchmaking':
        return { text: t.phaseMatchmaking, color: 'border-blue-500/40 text-blue-300 bg-blue-500/10 animate-pulse' };
      case 'ReadyCheck':
        return { text: t.phaseReadyCheck, color: 'border-emerald-500/50 text-emerald-300 bg-emerald-500/20 animate-pulse' };
      case 'ChampSelect':
        return { text: t.phaseChampSelect, color: 'border-cyan-500/40 text-cyan-300 bg-cyan-500/10' };
      case 'InProgress':
        return { text: t.phaseInProgress, color: 'border-purple-500/40 text-purple-300 bg-purple-500/10' };
      case 'WaitingForStats':
      case 'PreEndOfGame':
      case 'EndOfGame':
        return { text: t.phasePostGame, color: 'border-indigo-500/40 text-indigo-300 bg-indigo-500/10' };
      default:
        return { text: t.phaseIdle, color: 'border-slate-500/40 text-slate-300 bg-slate-500/10' };
    }
  };

  const phaseInfo = getPhaseDisplay(status.phase);

  // Fullscreen Screenshot & Annotation Mode
  if (screenshotCapture) {
    return (
      <ScreenshotOverlay
        capture={screenshotCapture}
        lang={lang}
        onClose={() => setScreenshotCapture(null)}
        onActionFeedback={(msg) => {
          setUpdateToast({ type: 'success', msg });
          setTimeout(() => setUpdateToast(null), 3000);
        }}
      />
    );
  }

  // 2.0 In-Game Mini Overlay Bar Mode
  if (isMiniMode) {
    return (
      <div className="w-screen h-screen overflow-hidden bg-transparent">
        <InGameMiniBar
          players={analysis?.blueTeam || []}
          lang={lang}
          onRestore={() => handleToggleMiniMode(false)}
          onMinimize={() => WailsBridge.minimize()}
          onClose={() => WailsBridge.close()}
        />
        {deathInfo && (config.deathVideo?.enabled || deathInfo.isTest) && (
          <DeathVideoOverlay
            deathInfo={deathInfo}
            config={config.deathVideo}
            activePlatformKey={activePlatformKey}
            lang={lang}
            onClose={() => setDeathInfo(null)}
            onUpdateFolder={(folder) =>
              updateConfig({ deathVideo: { ...config.deathVideo, localFolder: folder } })
            }
          />
        )}
      </div>
    );
  }

  const activeTabTitle =
    activeTab === 'hub_overview'
      ? (lang === 'en' ? 'Game Hub Overview' : '多游戏助手总览')
      : activeTab === 'automation'
      ? t.tabAutomation
      : activeTab === 'analysis'
      ? t.tabAnalysis
      : activeTab === 'friends'
      ? (lang === 'en' ? 'Friend Chat' : '好友聊天')
      : activeTab === 'search'
      ? t.tabSearch
      : activeTab === 'video'
      ? t.tabVideo
      : activeTab === 'pubg_stats'
      ? (lang === 'en' ? 'PUBG Career Stats' : 'PUBG 生涯战绩')
      : activeTab === 'pubg_profiles'
      ? (lang === 'en' ? 'PUBG Config Profiles' : 'PUBG 灵敏度与画质备份')
      : activeTab === 'cs2_gsi'
      ? (lang === 'en' ? 'CS2 Live GSI' : 'CS2 实时战况 (GSI)')
      : activeTab === 'cs2_crosshairs'
      ? (lang === 'en' ? 'CS2 Crosshair Library' : 'CS2 准星代码库')
      : activeTab === 'ow2_career'
      ? (lang === 'en' ? 'OW2 Career Lookup' : 'OW2 生涯战绩查询')
      : activeTab === 'ow2_counters'
      ? (lang === 'en' ? 'OW2 Hero Counters' : 'OW2 英雄克制速查')
      : activeTab === 'sp_mods'
      ? (lang === 'en' ? 'Singleplayer Mod Ledger' : '单机 Mod 账本与启停')
      : activeTab === 'sp_saves'
      ? (lang === 'en' ? 'Save Snapshots' : '单机存档快照管理')
      : activeTab === 'sp_notes'
      ? (lang === 'en' ? 'Notes & Paths' : '单机笔记与路径')
      : activeTab === 'screenshot'
      ? (lang === 'en' ? 'Screenshot & Pin' : '快捷截图与贴图')
      : activeTab === 'toolbox'
      ? (lang === 'en' ? 'Dev & Utility Toolbox' : '常用小工具箱')
      : activeTab === 'novel'
      ? (lang === 'en' ? 'Novel Reader' : '小说阅读器')
      : activeTab === 'companion'
      ? (lang === 'en' ? 'Desktop Companion' : '桌面伴侣')
      : activeTab === 'translate'
      ? (lang === 'en' ? 'Live Subtitle Translator' : '实时翻译字幕')
      : (lang === 'en' ? 'Voice Changer' : '实时变声器');

  const enabledModules = config.gamesHub?.enabledModules || defaultGamesHubConfig.enabledModules;
  const allWorkspaces: Array<{
    id: GameWorkspaceId;
    name: string;
    shortTag: string;
    icon: React.ComponentType<{ className?: string }>;
    running: boolean;
  }> = [
    { id: 'home', name: lang === 'en' ? 'Hub Overview' : '游戏总览', shortTag: 'HUB', icon: Home, running: false },
    { id: 'lol', name: lang === 'en' ? 'League of Legends' : '英雄联盟', shortTag: 'LOL', icon: Swords, running: status.connected || runningGames.some((g) => g.moduleId === 'lol') },
    { id: 'pubg', name: 'PUBG', shortTag: 'PUBG', icon: Radio, running: runningGames.some((g) => g.moduleId === 'pubg') },
    { id: 'cs2', name: 'CS2', shortTag: 'CS2', icon: Crosshair, running: cs2LiveState.connected || runningGames.some((g) => g.moduleId === 'cs2') },
    { id: 'ow2', name: lang === 'en' ? 'Overwatch 2' : '守望先锋 2', shortTag: 'OW2', icon: Shield, running: runningGames.some((g) => g.moduleId === 'ow2') },
    { id: 'singleplayer', name: lang === 'en' ? 'Singleplayer & Mods' : '单机 & Mod 空间', shortTag: 'MOD', icon: Package, running: runningGames.some((g) => g.moduleId === 'singleplayer') },
  ];
  const visibleWorkspaces = allWorkspaces.filter((w) => w.id === 'home' || enabledModules.includes(w.id));
  const currentWorkspaceMeta = allWorkspaces.find((w) => w.id === activeWorkspace) || allWorkspaces[1];
  const CurrentWsIcon = currentWorkspaceMeta.icon;

  const workspaceNavItems: Array<{
    id: AppTab;
    label: string;
    icon: React.ComponentType<{ className?: string }>;
    badge?: boolean;
    count?: number;
  }> =
    activeWorkspace === 'home'
      ? [{ id: 'hub_overview', label: lang === 'en' ? 'Overview' : '总览面板', icon: Gamepad2 }]
      : activeWorkspace === 'lol'
      ? [
          { id: 'automation', label: t.tabAutomation, icon: Zap },
          { id: 'analysis', label: t.tabAnalysis, icon: Swords, badge: Boolean(analysis && analysis.hasData) },
          { id: 'friends', label: lang === 'en' ? 'Messages' : '好友聊天', icon: MessageSquare, count: totalUnreadChat },
          { id: 'search', label: t.tabSearch, icon: Search },
          { id: 'video', label: t.tabVideo, icon: Film, badge: Boolean(config.deathVideo?.enabled) },
        ]
      : activeWorkspace === 'pubg'
      ? [
          { id: 'pubg_stats', label: lang === 'en' ? 'Career Stats' : '生涯战绩', icon: Search },
          { id: 'pubg_profiles', label: lang === 'en' ? 'INI Profiles' : '配置与灵敏度', icon: Sliders },
        ]
      : activeWorkspace === 'cs2'
      ? [
          { id: 'cs2_gsi', label: lang === 'en' ? 'Live GSI' : '实时战况 GSI', icon: Activity, badge: cs2LiveState.connected },
          { id: 'cs2_crosshairs', label: lang === 'en' ? 'Crosshairs' : '准星代码库', icon: Crosshair },
        ]
      : activeWorkspace === 'ow2'
      ? [
          { id: 'ow2_career', label: lang === 'en' ? 'Career Stats' : '生涯查询', icon: Search },
          { id: 'ow2_counters', label: lang === 'en' ? 'Hero Counters' : '克制速查', icon: Shield },
        ]
      : [
          { id: 'sp_mods', label: lang === 'en' ? 'Mod Ledger' : 'Mod 账本', icon: Sliders },
          { id: 'sp_saves', label: lang === 'en' ? 'Save Snapshots' : '存档快照', icon: Archive },
          { id: 'sp_notes', label: lang === 'en' ? 'Notes & Paths' : '笔记与目录', icon: FileText },
        ];

  const globalToolNavItems: Array<{
    id: AppTab;
    label: string;
    icon: React.ComponentType<{ className?: string }>;
    badge?: boolean;
  }> = [
    {
      id: 'screenshot',
      label: lang === 'en' ? 'Screenshot & Pin' : '截图与贴图',
      icon: Camera,
      badge: screenshotHotkeyStatus.registered,
    },
    {
      id: 'toolbox',
      label: lang === 'en' ? 'Utility Toolbox' : '常用小工具',
      icon: Wrench,
    },
    {
      id: 'novel',
      label: lang === 'en' ? 'Novel Reader' : '小说阅读',
      icon: BookOpen,
    },
    { id: 'voice', label: lang === 'en' ? 'Voice Changer' : '实时变声器', icon: Mic, badge: isVoiceLive },
    { id: 'translate', label: lang === 'en' ? 'Live Translate' : '实时翻译', icon: Languages, badge: isTranslateLive },
    {
      id: 'companion',
      label: lang === 'en' ? 'Companion' : '桌面伴侣',
      icon: Heart,
      badge: Boolean(config.wellness?.breakReminderEnabled || config.wellness?.bedtimeEnabled || config.wellness?.autoShutdownAfterMatch),
    },
  ];

  return (
    <div className="relative flex w-full h-full select-none bg-[var(--theme-bg)] text-[var(--theme-text,#e6edf3)] border border-[var(--theme-border)] rounded-2xl overflow-hidden shadow-2xl transition-colors duration-200">
      {/* Left macOS Sidebar */}
      <aside className="w-[198px] shrink-0 apple-sidebar flex flex-col justify-between z-20 min-h-0">
        <div className="flex flex-col flex-1 min-h-0 overflow-hidden">
          {/* Draggable Workspace Switcher Header (Plan B: Workspace Dropdown) */}
          <div className="draggable px-3 pt-3.5 pb-2.5 relative" ref={workspaceMenuRef}>
            <button
              onClick={() => setShowWorkspaceMenu((prev) => !prev)}
              className="non-draggable w-full px-2.5 py-2 rounded-xl bg-white/[0.05] hover:bg-white/[0.09] border border-[var(--theme-border)] flex items-center justify-between gap-2 transition-colors cursor-pointer"
              title={lang === 'en' ? 'Switch Game Workspace' : '切换游戏工作空间'}
            >
              <div className="flex items-center gap-2.5 min-w-0">
                <div className="w-7 h-7 rounded-[9px] border border-[var(--theme-border)] bg-[var(--theme-primary)]/15 flex items-center justify-center shrink-0 relative overflow-hidden">
                  {activeWorkspace === 'lol' ? (
                    <img src={appLogo} alt="Logo" className="w-full h-full object-cover" />
                  ) : (
                    <CurrentWsIcon className="w-4 h-4 text-[var(--theme-primary)]" />
                  )}
                  {currentWorkspaceMeta.running && (
                    <span className="w-2 h-2 rounded-full bg-[#30d158] border border-black absolute -right-0.5 -bottom-0.5" />
                  )}
                </div>
                <div className="min-w-0 text-left">
                  <div className="text-[12px] font-semibold tracking-tight text-white truncate">
                    {currentWorkspaceMeta.name}
                  </div>
                  <div className="flex items-center gap-1 text-[10px] text-slate-400 font-mono">
                    <span>GameHub {appVersion}</span>
                    {updateInfo?.hasUpdate && <span className="w-1.5 h-1.5 rounded-full bg-emerald-400" />}
                  </div>
                </div>
              </div>
              <ChevronDown
                className={`w-3.5 h-3.5 text-slate-400 shrink-0 transition-transform ${
                  showWorkspaceMenu ? 'rotate-180' : ''
                }`}
              />
            </button>

            {showWorkspaceMenu && (
              <div className="non-draggable absolute left-3 right-3 top-full mt-1.5 rounded-xl bg-[var(--theme-dropdown-bg)]/95 backdrop-blur-xl p-1.5 shadow-[0_14px_38px_rgba(0,0,0,0.45)] z-50 border border-[var(--theme-border-highlight)] space-y-0.5 apple-fade-in">
                <div className="px-2.5 py-1 text-[10px] font-medium text-slate-400 flex items-center justify-between">
                  <span>{lang === 'en' ? 'Workspaces' : '游戏工作空间'}</span>
                  {runningGames.length > 0 && (
                    <span className="text-[10px] font-mono text-emerald-400">{runningGames.length} live</span>
                  )}
                </div>
                {visibleWorkspaces.map((ws) => {
                  const WsIcon = ws.icon;
                  const selected = ws.id === activeWorkspace;
                  return (
                    <button
                      key={ws.id}
                      onClick={() => handleSelectWorkspace(ws.id)}
                      className={`w-full text-left px-2.5 py-2 rounded-lg transition-colors flex items-center justify-between gap-2 cursor-pointer ${
                        selected
                          ? 'bg-white/[0.1] text-white'
                          : 'hover:bg-white/[0.05] text-slate-300'
                      }`}
                    >
                      <span className="flex items-center gap-2 min-w-0">
                        <WsIcon className={`w-3.5 h-3.5 shrink-0 ${selected ? 'text-[var(--theme-primary)]' : 'opacity-75'}`} />
                        <span className="text-xs font-medium truncate">{ws.name}</span>
                      </span>
                      <span className="flex items-center gap-1.5 shrink-0">
                        {ws.running && <span className="w-1.5 h-1.5 rounded-full bg-[#30d158] animate-pulse" />}
                        {selected ? (
                          <Check className="w-3.5 h-3.5 text-[var(--theme-primary)]" />
                        ) : (
                          <span className="text-[10px] font-mono text-slate-500">{ws.shortTag}</span>
                        )}
                      </span>
                    </button>
                  );
                })}
              </div>
            )}
          </div>

          {/* Context-Aware Status Card */}
          <div className="px-3 pb-3">
            {activeWorkspace === 'lol' ? (
              <div
                onClick={() => {
                  if (status.connected) {
                    setActiveTab('search');
                    setSelfSearchToken((n) => n + 1);
                  }
                }}
                title={status.connected ? (lang === 'en' ? 'Click to view my match history & builds' : '点击一键查看我的近期战绩与出装') : undefined}
                className={`rounded-xl p-2.5 surface-inset space-y-1.5 transition-all ${
                  status.connected ? 'cursor-pointer hover:border-[var(--theme-primary)]/50' : ''
                }`}
              >
                <div className="flex items-center justify-between gap-2">
                  <div className="flex items-center gap-2 min-w-0">
                    <span
                      className={`w-2 h-2 rounded-full shrink-0 ${
                        status.connected ? 'bg-[#30d158]' : 'bg-[#ff453a]'
                      }`}
                    />
                    <span className="text-[11px] font-semibold text-white truncate">
                      {status.connected
                        ? status.summoner?.displayName || status.summoner?.gameName || t.clientReady
                        : t.waitingClient}
                    </span>
                  </div>
                  {status.connected && status.summoner && (
                    <span className="text-[10px] font-mono text-slate-400 shrink-0">
                      {t.level}{status.summoner.summonerLevel}
                    </span>
                  )}
                </div>

                {status.connected ? (
                  <div className="flex items-center justify-between text-[10px] text-slate-400">
                    <span className="truncate">{phaseInfo.text}</span>
                    <span className="font-mono opacity-75">:{status.port}</span>
                  </div>
                ) : (
                  status.statusMessage && (
                    <div className="text-[10px] text-slate-400 leading-snug line-clamp-2">
                      {translateStatusMessage(status.statusMessage, lang)}
                    </div>
                  )
                )}
              </div>
            ) : (
              <div className="rounded-xl p-2.5 surface-inset space-y-1">
                <div className="flex items-center justify-between gap-2">
                  <div className="flex items-center gap-2 min-w-0">
                    <span
                      className={`w-2 h-2 rounded-full shrink-0 ${
                        currentWorkspaceMeta.running || runningGames.length > 0 ? 'bg-[#30d158]' : 'bg-slate-500'
                      }`}
                    />
                    <span className="text-[11px] font-semibold text-white truncate">
                      {activeWorkspace === 'home'
                        ? lang === 'en'
                          ? `${runningGames.length} Games Running`
                          : `${runningGames.length} 个游戏运行中`
                        : currentWorkspaceMeta.running
                        ? lang === 'en'
                          ? 'Process Detected'
                          : '游戏运行中'
                        : lang === 'en'
                        ? 'Standby'
                        : '待命中'}
                    </span>
                  </div>
                  <span className="text-[10px] font-mono text-slate-400">{currentWorkspaceMeta.shortTag}</span>
                </div>
                <div className="text-[10px] text-slate-400 truncate">
                  {activeWorkspace === 'cs2' && cs2LiveState.connected
                    ? `${cs2LiveState.mapName} · CT ${cs2LiveState.scoreCT}:${cs2LiveState.scoreT} T`
                    : activeWorkspace === 'singleplayer'
                    ? lang === 'en'
                      ? 'Local Mod & Save Manager'
                      : '本地 Mod 与存档管理'
                    : lang === 'en'
                    ? 'Background watcher active'
                    : '后台进程监听已开启'}
                </div>
              </div>
            )}
          </div>

          {/* Sidebar Navigation List (Workspace Features + Fixed Global Tools) */}
          <nav className="px-2.5 space-y-1 text-[13px] overflow-y-auto">
            <div className="px-2.5 pt-0.5 pb-1 text-[10px] font-semibold uppercase tracking-wider text-slate-500">
              {activeWorkspace === 'home'
                ? lang === 'en'
                  ? 'Dashboard'
                  : '控制中心'
                : lang === 'en'
                ? 'Game Features'
                : '当前空间功能'}
            </div>
            {workspaceNavItems.map((item) => {
              const Icon = item.icon;
              const isActive = activeTab === item.id;
              return (
                <button
                  key={item.id}
                  onClick={() => setActiveTab(item.id)}
                  className={`w-full flex items-center justify-between px-3 py-2 rounded-[10px] font-medium cursor-pointer apple-sidebar-item ${
                    isActive
                      ? 'apple-sidebar-item-active'
                      : 'text-slate-400 hover:text-white hover:bg-white/[0.06]'
                  }`}
                >
                  <span className="flex items-center gap-2.5 truncate">
                    <Icon className="w-4 h-4 shrink-0 opacity-90" />
                    <span className="truncate">{item.label}</span>
                  </span>
                  {item.count && item.count > 0 ? (
                    <span
                      className={`px-1.5 py-0.2 rounded-full text-[10px] font-bold shrink-0 ${
                        isActive ? 'bg-white/25 text-white' : 'bg-[#0a84ff] text-white'
                      }`}
                    >
                      {item.count}
                    </span>
                  ) : item.badge ? (
                    <span
                      className={`w-1.5 h-1.5 rounded-full shrink-0 ${
                        isActive ? 'bg-white' : item.id === 'video' || item.id === 'cs2_gsi' ? 'bg-[#30d158]' : 'bg-amber-400'
                      }`}
                    />
                  ) : null}
                </button>
              );
            })}

            <div className="pt-3 pb-1 px-2.5 text-[10px] font-semibold uppercase tracking-wider text-slate-500 border-t border-white/[0.06] mt-2">
              {lang === 'en' ? 'Global Tools' : '全局通用工具'}
            </div>
            {globalToolNavItems.map((item) => {
              const Icon = item.icon;
              const isActive = activeTab === item.id;
              return (
                <button
                  key={item.id}
                  onClick={() => setActiveTab(item.id)}
                  className={`w-full flex items-center justify-between px-3 py-2 rounded-[10px] font-medium cursor-pointer apple-sidebar-item ${
                    isActive
                      ? 'apple-sidebar-item-active'
                      : 'text-slate-400 hover:text-white hover:bg-white/[0.06]'
                  }`}
                >
                  <span className="flex items-center gap-2.5 truncate">
                    <Icon className="w-4 h-4 shrink-0 opacity-90" />
                    <span className="truncate">{item.label}</span>
                  </span>
                  {item.badge ? (
                    <span
                      className={`w-1.5 h-1.5 rounded-full shrink-0 ${
                        isActive ? 'bg-white' : item.id === 'voice' || item.id === 'translate' ? 'bg-[#30d158]' : 'bg-amber-400'
                      }`}
                    />
                  ) : null}
                </button>
              );
            })}
          </nav>
        </div>

        {/* Sidebar Bottom Utility Dock */}
        <div className="p-2.5 border-t border-[var(--theme-border)] space-y-2">
          {/* Theme Switcher Popover (Opens Upwards) */}
          <div className="relative" ref={themeMenuRef}>
            <button
              onClick={() => setShowThemeMenu((prev) => !prev)}
              title={t.themeSwitcherTitle}
              className="w-full px-2.5 py-1.5 rounded-lg bg-white/[0.04] hover:bg-white/[0.08] border border-[var(--theme-border)] flex items-center justify-between text-[11px] text-slate-300 transition-colors cursor-pointer"
            >
              <span className="flex items-center gap-2 truncate">
                <Palette className="w-3.5 h-3.5 text-[var(--theme-primary)] shrink-0" />
                <span className="truncate font-medium">{currentTheme.name}</span>
              </span>
              <div className="flex items-center -space-x-1 shrink-0">
                {currentTheme.dots.slice(0, 2).map((c, i) => (
                  <span
                    key={i}
                    className="w-2.5 h-2.5 rounded-full border border-black/40"
                    style={{ backgroundColor: c }}
                  />
                ))}
              </div>
            </button>

            {showThemeMenu && (
              <div className="absolute left-0 bottom-full mb-2 w-60 rounded-xl bg-[var(--theme-dropdown-bg)] p-1.5 shadow-2xl z-50 border border-[var(--theme-border)] space-y-0.5 apple-fade-in">
                <div className="px-2 py-1 text-[10px] font-semibold text-slate-400 flex items-center justify-between">
                  <span>{t.selectThemeLabel}</span>
                  <span className="text-[9px] text-[var(--theme-primary)]">{t.instantApplyBadge}</span>
                </div>
                {THEMES.map((th) => {
                  const isSelected = currentTheme.id === th.id;
                  return (
                    <button
                      key={th.id}
                      onClick={() => {
                        updateConfig({ theme: th.id });
                        setShowThemeMenu(false);
                      }}
                      className={`w-full text-left px-2.5 py-2 rounded-lg transition-colors flex items-center justify-between gap-2 cursor-pointer ${
                        isSelected
                          ? 'bg-[var(--theme-primary)]/15 text-white'
                          : 'hover:bg-white/[0.06] text-slate-300'
                      }`}
                    >
                      <div className="flex items-center gap-2 min-w-0">
                        <div className="flex items-center -space-x-1 shrink-0">
                          {th.dots.map((c, i) => (
                            <span
                              key={i}
                              className="w-2.5 h-2.5 rounded-full border border-black/40"
                              style={{ backgroundColor: c }}
                            />
                          ))}
                        </div>
                        <span className="text-xs font-medium truncate">{th.name}</span>
                      </div>
                      {isSelected && <Check className="w-3.5 h-3.5 text-[var(--theme-primary)] shrink-0" />}
                    </button>
                  );
                })}
              </div>
            )}
          </div>

          <div className="grid grid-cols-3 gap-1.5">
            <button
              onClick={toggleLang}
              title={t.langToggleTitle}
              className="py-1.5 rounded-lg bg-white/[0.04] hover:bg-white/[0.08] border border-[var(--theme-border)] text-[11px] font-medium text-slate-300 hover:text-white flex items-center justify-center gap-1 transition-colors cursor-pointer"
            >
              <Globe className="w-3 h-3" />
              <span>{t.langToggle}</span>
            </button>
            <button
              onClick={() => handleToggleMiniMode(true)}
              title={t.miniModeTitle}
              className="py-1.5 rounded-lg bg-white/[0.04] hover:bg-white/[0.08] border border-[var(--theme-border)] text-[11px] font-medium text-slate-300 hover:text-white flex items-center justify-center transition-colors cursor-pointer"
            >
              <Tv className="w-3.5 h-3.5" />
            </button>
            <button
              onClick={() => openSettings('algoConfig')}
              title={t.settingsCenterTitle}
              className="py-1.5 rounded-lg bg-white/[0.04] hover:bg-white/[0.08] border border-[var(--theme-border)] text-[11px] font-medium text-slate-300 hover:text-white flex items-center justify-center transition-colors cursor-pointer"
            >
              <Settings className="w-3.5 h-3.5" />
            </button>
          </div>
        </div>
      </aside>

      {/* Right Workspace Column */}
      <div className="flex-1 min-w-0 flex flex-col bg-[var(--theme-bg)]">
        {/* Minimal Draggable Titlebar */}
        <header className="draggable shrink-0 h-11 px-5 border-b border-[var(--theme-border)] flex items-center justify-between">
          <div className="flex items-center gap-3 min-w-0">
            <div className="flex items-center gap-2 min-w-0">
              <span className="text-[12px] text-slate-500 font-medium truncate hidden sm:inline">
                {currentWorkspaceMeta.name}
              </span>
              <span className="text-slate-600 text-xs hidden sm:inline">/</span>
              <h1 className="text-[14px] font-semibold tracking-[-0.015em] text-white truncate">
                {activeTabTitle}
              </h1>
            </div>

            {status.connected && status.phase === 'Lobby' && (status.lobbyMembers ?? 0) > 0 && (
              <span className="text-[11px] font-mono px-2 py-0.5 rounded-md bg-white/[0.06] border border-[var(--theme-border)] text-slate-300">
                {t.lobbyProgressLabel}: {status.lobbyMembers}/{status.targetMembers && status.targetMembers > 0 ? status.targetMembers : '∞'} · {status.lobbyReady ? t.lobbyReadyNow : t.lobbyWaitingMore}
              </span>
            )}
          </div>

          <div className="non-draggable flex items-center gap-1.5">
            {status.connected && status.phase === 'Lobby' && (
              <button
                onClick={() => WailsBridge.startMatchmaking()}
                className="px-3 py-1 text-[11px] font-semibold rounded-lg bg-[var(--theme-primary)] hover:brightness-110 text-white flex items-center gap-1.5 transition-all cursor-pointer mr-1"
              >
                <Play className="w-3 h-3 fill-current" />
                <span>{t.findMatch}</span>
              </button>
            )}
            {status.connected && status.phase === 'Matchmaking' && (
              <button
                onClick={() => WailsBridge.stopMatchmaking()}
                className="px-3 py-1 text-[11px] font-semibold rounded-lg bg-rose-500/20 hover:bg-rose-500/30 text-rose-300 border border-rose-500/30 flex items-center gap-1.5 transition-colors cursor-pointer mr-1"
              >
                <Square className="w-3 h-3 fill-current" />
                <span>{t.cancelMatch}</span>
              </button>
            )}
            {status.connected && status.phase === 'ReadyCheck' && (
              <button
                onClick={() => WailsBridge.acceptMatch()}
                className="px-3 py-1 text-[11px] font-semibold rounded-lg bg-[#30d158] hover:brightness-110 text-black flex items-center gap-1.5 transition-all cursor-pointer mr-1"
              >
                <CheckCircle2 className="w-3 h-3" />
                <span>{t.acceptNow}</span>
              </button>
            )}

            <button
              onClick={() => WailsBridge.startScreenshotCapture()}
              title={
                lang === 'en'
                  ? `Screenshot (${screenshotHotkeyStatus.hotkey || 'Alt+A'})`
                  : `快捷截图 (${screenshotHotkeyStatus.hotkey || 'Alt+A'})`
              }
              className="w-7 h-7 rounded-lg text-slate-400 hover:text-white hover:bg-white/[0.06] flex items-center justify-center transition-colors cursor-pointer"
            >
              <Camera className="w-3.5 h-3.5" />
            </button>
            <button
              onClick={toggleAlwaysOnTop}
              title={config.alwaysOnTop ? t.unpin : t.alwaysOnTop}
              className={`w-7 h-7 rounded-lg flex items-center justify-center transition-colors cursor-pointer ${
                config.alwaysOnTop ? 'bg-[var(--theme-primary)]/20 text-[var(--theme-primary)]' : 'text-slate-400 hover:text-white hover:bg-white/[0.06]'
              }`}
            >
              <Pin className="w-3.5 h-3.5" />
            </button>
            <button
              onClick={() => WailsBridge.minimize()}
              title={t.minimize}
              className="w-7 h-7 rounded-lg text-slate-400 hover:text-white hover:bg-white/[0.06] flex items-center justify-center transition-colors cursor-pointer"
            >
              <Minus className="w-3.5 h-3.5" />
            </button>
            <button
              onClick={handleToggleMaximize}
              title={isMaximized ? t.restore : t.maximize}
              className="w-7 h-7 rounded-lg text-slate-400 hover:text-white hover:bg-white/[0.06] flex items-center justify-center transition-colors cursor-pointer"
            >
              {isMaximized ? (
                <svg className="w-3.5 h-3.5" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
                  <rect x="8" y="4" width="12" height="12" rx="1.5" />
                  <path d="M4 8v10a2 2 0 0 0 2 2h10" />
                </svg>
              ) : (
                <Square className="w-3.5 h-3.5" />
              )}
            </button>
            <button
              onClick={() => WailsBridge.close()}
              title={t.close}
              className="w-7 h-7 rounded-lg text-slate-400 hover:text-white hover:bg-rose-500/80 flex items-center justify-center transition-colors cursor-pointer"
            >
              <X className="w-3.5 h-3.5" />
            </button>
          </div>
        </header>

        {/* Main Scrollable Content Area */}
        <div ref={mainContentRef} className="flex-1 min-h-0 overflow-y-auto px-6 py-5">
          {/* Persistent Real-Time Voice Changer (mounted outside key={activeTab} so live voice & settings NEVER reset on tab switches!) */}
          <div className={activeTab === 'voice' ? 'w-full max-w-4xl mx-auto space-y-5 apple-fade-in' : 'hidden'}>
            <ErrorBoundary fallbackTitle="实时变声器模块异常">
              <VoiceChangerView lang={lang} onActiveChange={setIsVoiceLive} />
            </ErrorBoundary>
          </div>

          {/* Persistent Real-Time Video Subtitle Translator */}
          <div className={activeTab === 'translate' ? 'w-full max-w-4xl mx-auto space-y-5 apple-fade-in' : 'hidden'}>
            <ErrorBoundary fallbackTitle="实时翻译模块异常">
              <LiveTranslateView
                lang={lang}
                config={config.liveTranslate || defaultLiveTranslateConfig}
                onChangeConfig={(next: LiveTranslateConfig) => updateConfig({ liveTranslate: next })}
                onActiveChange={setIsTranslateLive}
              />
            </ErrorBoundary>
          </div>

          <div key={activeTab} className={activeTab === 'voice' || activeTab === 'translate' ? 'hidden' : 'w-full max-w-4xl mx-auto space-y-5 apple-fade-in'}>

        {/* Cancellable Shutdown Alert Banner */}
        {shutdownCountdown > 0 && (
          <div className="rounded-xl bg-rose-500/18 border border-rose-400/45 px-4 py-3 flex items-center justify-between gap-3">
            <div className="flex items-center gap-2.5 text-xs text-rose-100">
              <Power className="w-4 h-4 text-rose-300 shrink-0" />
              <span>
                {lang === 'en'
                  ? `Post-match shutdown scheduled in ${shutdownCountdown}s.`
                  : `赛后自动关机已启动，系统将在 ${shutdownCountdown} 秒后关机。`}
              </span>
            </div>
            <button
              onClick={async () => {
                await WailsBridge.cancelScheduledShutdown();
                setShutdownCountdown(0);
                setUpdateToast({ type: 'success', msg: lang === 'en' ? 'Scheduled shutdown cancelled' : '已取消自动关机' });
                setTimeout(() => setUpdateToast(null), 2500);
              }}
              className="px-3 py-1 rounded-lg bg-rose-500 hover:bg-rose-400 text-white text-xs font-semibold cursor-pointer shrink-0"
            >
              {lang === 'en' ? 'Cancel Shutdown' : '立即取消关机'}
            </button>
          </div>
        )}

        {/* Game-Aware Break / Eye-Care Reminder Banner */}
        {showBreakBanner && (
          <div className="rounded-xl bg-[var(--theme-primary)]/15 border border-[var(--theme-primary)]/35 px-4 py-3 flex flex-wrap items-center justify-between gap-3">
            <div className="flex items-center gap-2.5 text-xs text-slate-100">
              <Heart className="w-4 h-4 text-[#30d158] shrink-0" />
              <span>
                {lang === 'en'
                  ? `You've been active for ${elapsedBreakMins} mins. Stand up, hydrate, and rest your eyes!`
                  : `你已连续使用 ${elapsedBreakMins} 分钟，趁现在不在对局中，起来喝口水、活动一下颈椎吧！`}
              </span>
            </div>
            <div className="flex items-center gap-1.5 shrink-0">
              <button
                onClick={() => {
                  setLastBreakAt(Date.now() - Math.max(0, ((config.wellness?.breakIntervalMinutes || 60) - 15) * 60000));
                  setShowBreakBanner(false);
                }}
                className="px-2.5 py-1 rounded-lg bg-white/[0.08] hover:bg-white/[0.14] text-slate-200 text-[11px] font-medium cursor-pointer"
              >
                {lang === 'en' ? 'Snooze 15m' : '延后 15 分钟'}
              </button>
              <button
                onClick={() => {
                  setLastBreakAt(Date.now());
                  setElapsedBreakMins(0);
                  setShowBreakBanner(false);
                }}
                className="px-3 py-1 rounded-lg bg-[#30d158] hover:brightness-110 text-black text-[11px] font-semibold cursor-pointer"
              >
                {lang === 'en' ? 'Reset Timer' : '已休息 · 重置计时'}
              </button>
            </div>
          </div>
        )}

        {/* TAB 1: Automation & Capabilities Controls */}
        {/* Multi-Game Workspace Views */}
        {activeTab === 'hub_overview' && (
          <HubOverviewView
            lang={lang}
            runningGames={runningGames}
            lolStatus={status}
            cs2State={cs2LiveState}
            hubConfig={config.gamesHub || defaultGamesHubConfig}
            isVoiceLive={isVoiceLive}
            onSelectWorkspace={handleSelectWorkspace}
            onOpenGlobalTool={(tool) => setActiveTab(tool)}
            onUpdateHubConfig={handleUpdateGamesHubConfig}
          />
        )}

        {(activeTab === 'pubg_stats' || activeTab === 'pubg_profiles') && (
          <PubgView
            lang={lang}
            subTab={activeTab === 'pubg_stats' ? 'stats' : 'profiles'}
            hubConfig={config.gamesHub || defaultGamesHubConfig}
            onUpdateHubConfig={handleUpdateGamesHubConfig}
          />
        )}

        {(activeTab === 'cs2_gsi' || activeTab === 'cs2_crosshairs') && (
          <Cs2View
            lang={lang}
            subTab={activeTab === 'cs2_gsi' ? 'gsi' : 'crosshairs'}
            cs2State={cs2LiveState}
            hubConfig={config.gamesHub || defaultGamesHubConfig}
            onUpdateHubConfig={handleUpdateGamesHubConfig}
          />
        )}

        {(activeTab === 'ow2_career' || activeTab === 'ow2_counters') && (
          <Ow2View
            lang={lang}
            subTab={activeTab === 'ow2_career' ? 'career' : 'counters'}
          />
        )}

        {(activeTab === 'sp_mods' || activeTab === 'sp_saves' || activeTab === 'sp_notes') && (
          <SingleplayerHubView
            lang={lang}
            subTab={activeTab === 'sp_mods' ? 'mods' : activeTab === 'sp_saves' ? 'saves' : 'notes'}
            onChangeSubTab={(sub) => setActiveTab(sub === 'mods' ? 'sp_mods' : sub === 'saves' ? 'sp_saves' : 'sp_notes')}
          />
        )}

        {activeTab === 'screenshot' && (
          <ScreenshotToolView
            lang={lang}
            config={config.screenshot || defaultScreenshotConfig}
            hotkeyStatus={screenshotHotkeyStatus}
            onStartCapture={() => WailsBridge.startScreenshotCapture()}
            onUpdateConfig={handleUpdateScreenshotConfig}
            onHotkeyStatusChange={setScreenshotHotkeyStatus}
          />
        )}

        {activeTab === 'toolbox' && <ToolboxView lang={lang} />}
        {activeTab === 'novel' && (
          <ErrorBoundary>
            <NovelReaderView lang={lang} />
          </ErrorBoundary>
        )}

        {activeTab === 'automation' && (
          <>
            {/* Today Session Dashboard & Anti-Tilt Guard */}
            <section className="apple-group">
              <div className="apple-group-row flex flex-wrap items-center justify-between gap-3">
                <div className="space-y-0.5">
                  <div className="text-[11px] font-semibold uppercase tracking-wider text-slate-400">
                    {lang === 'en' ? "Today's Session & Tilt Guard" : '今日战绩与防红温冷静锁'}
                  </div>
                  <div className="flex flex-wrap items-center gap-2.5 text-[13px] font-semibold text-white">
                    {todayStats && todayStats.games > 0 ? (
                      <>
                        <span>
                          {lang === 'en'
                            ? `${todayStats.wins}W ${todayStats.losses}L (${todayStats.winRate.toFixed(0)}%)`
                            : `${todayStats.wins}胜 ${todayStats.losses}负 (${todayStats.winRate.toFixed(0)}%)`}
                        </span>
                        <span className="text-[11px] font-mono text-slate-400">
                          KDA {todayStats.avgKda.toFixed(1)}
                        </span>
                        {todayStats.currentStreak >= 2 && (
                          <span className="text-[11px] px-2 py-0.5 rounded-md bg-emerald-500/15 text-emerald-300 border border-emerald-500/25">
                            {lang === 'en' ? `🔥 ${todayStats.currentStreak}W Streak` : `🔥 ${todayStats.currentStreak}连胜手感正热`}
                          </span>
                        )}
                        {todayStats.currentStreak <= -2 && (
                          <span className={`text-[11px] px-2 py-0.5 rounded-md border ${
                            todayStats.tiltWarning
                              ? 'bg-rose-500/20 text-rose-200 border-rose-500/35'
                              : 'bg-amber-500/15 text-amber-200 border-amber-500/30'
                          }`}>
                            {lang === 'en'
                              ? `🧊 ${-todayStats.currentStreak}L Streak${todayStats.tiltWarning ? ' · Take a break' : ''}`
                              : `🧊 ${-todayStats.currentStreak}连败${todayStats.tiltWarning ? ' · 建议歇会儿再开' : ''}`}
                          </span>
                        )}
                      </>
                    ) : (
                      <span className="text-xs font-normal text-slate-400">
                        {status.connected
                          ? (lang === 'en' ? 'No matches played today yet.' : '今日暂无对局记录，祝首战告捷！')
                          : (lang === 'en' ? 'Connect League client to track today’s record.' : '连接客户端后自动统计今日胜负与连败状态')}
                      </span>
                    )}
                  </div>
                </div>

                <div className="flex items-center gap-2">
                  <button
                    onClick={() => WailsBridge.getTodayStats().then((st) => st && setTodayStats(st))}
                    className="p-1.5 rounded-lg bg-white/[0.05] hover:bg-white/[0.1] border border-[var(--theme-border)] text-slate-400 hover:text-white transition-colors cursor-pointer"
                    title={lang === 'en' ? 'Refresh' : '刷新今日战绩'}
                  >
                    <RefreshCw className="w-3.5 h-3.5" />
                  </button>
                </div>
              </div>

              <div className="apple-group-row flex flex-wrap items-center justify-between gap-3">
                <div className="min-w-0">
                  <div className="text-[12px] font-medium text-white">
                    {lang === 'en' ? 'Auto-Pause Smart Queue on Loss Streak' : '防红温冷静锁（连败自动暂停智能排队）'}
                  </div>
                  <div className="text-[11px] text-slate-400 mt-0.5">
                    {lang === 'en'
                      ? 'Automatically pauses Smart Queue when today’s loss streak hits your threshold.'
                      : '当天连败达到设定场次时自动暂停房间开排，避免上头掉分'}
                  </div>
                </div>
                <div className="flex items-center gap-2.5 shrink-0">
                  <div className="flex items-center gap-1 apple-segmented text-[10px]">
                    {[2, 3, 4, 5].map((n) => (
                      <button
                        key={n}
                        onClick={() =>
                          updateConfig({
                            tiltGuard: {
                              ...(config.tiltGuard || defaultTiltGuardConfig),
                              lossStreakLimit: n,
                            },
                          })
                        }
                        className={`px-2 py-0.5 rounded-md font-mono font-semibold cursor-pointer transition-all ${
                          (config.tiltGuard?.lossStreakLimit ?? 3) === n
                            ? 'bg-[var(--theme-primary)] text-white'
                            : 'text-slate-400 hover:text-white'
                        }`}
                      >
                        {n}{lang === 'en' ? 'L' : '连败'}
                      </button>
                    ))}
                  </div>
                  <button
                    onClick={() =>
                      updateConfig({
                        tiltGuard: {
                          ...(config.tiltGuard || defaultTiltGuardConfig),
                          pauseAutoQueueOnTilt: !config.tiltGuard?.pauseAutoQueueOnTilt,
                        },
                      })
                    }
                    className={`relative inline-flex h-[24px] w-[42px] shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors duration-200 ease-out focus:outline-none ${
                      config.tiltGuard?.pauseAutoQueueOnTilt ? 'bg-[#30d158]' : 'bg-white/15'
                    }`}
                  >
                    <span
                      className={`pointer-events-none inline-block h-[20px] w-[20px] transform rounded-full bg-white shadow-sm transition-transform duration-200 ease-[cubic-bezier(0.22,1,0.36,1)] ${
                        config.tiltGuard?.pauseAutoQueueOnTilt ? 'translate-x-[18px]' : 'translate-x-0'
                      }`}
                    />
                  </button>
                </div>
              </div>
            </section>

            <section className="space-y-2.5">
              <div className="flex items-center justify-between px-1">
                <span className="text-[11px] font-semibold uppercase tracking-wider text-slate-400">
                  {t.coreAutomation}
                </span>
                <button
                  onClick={() => openSettings('algoConfig')}
                  className="text-[11px] text-slate-400 hover:text-[var(--theme-primary)] transition-colors cursor-pointer"
                >
                  {t.algoWeightsLabel}: {config.algorithm?.customWeightsEnabled ? t.algoCustom : t.algoOfficial}
                </button>
              </div>

              {/* Apple Inset Grouped Settings Card */}
              <div className="apple-group">
                {/* Row 1: Auto Accept */}
                <div className="apple-group-row">
                  <div className="flex items-center justify-between gap-4">
                    <div className="flex items-center gap-3 min-w-0">
                      <div className="w-8 h-8 rounded-lg bg-[var(--theme-primary)]/12 text-[var(--theme-primary)] flex items-center justify-center shrink-0">
                        <CheckCircle2 className="w-4 h-4" />
                      </div>
                      <div className="min-w-0">
                        <div className="text-[13px] font-medium text-white">{t.autoAcceptTitle}</div>
                        <div className="text-[11px] text-slate-400 mt-0.5">{t.autoAcceptDesc}</div>
                      </div>
                    </div>

                    <button
                      onClick={() => updateConfig({ autoAccept: !config.autoAccept })}
                      className={`relative inline-flex h-[24px] w-[42px] shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors duration-200 ease-out focus:outline-none ${
                        config.autoAccept ? 'bg-[#30d158]' : 'bg-white/15'
                      }`}
                    >
                      <span
                        className={`pointer-events-none inline-block h-[20px] w-[20px] transform rounded-full bg-white shadow-sm transition-transform duration-200 ease-[cubic-bezier(0.22,1,0.36,1)] ${
                          config.autoAccept ? 'translate-x-[18px]' : 'translate-x-0'
                        }`}
                      />
                    </button>
                  </div>

                  {config.autoAccept && (
                    <div className="mt-3.5 pt-3 border-t border-[var(--theme-border)] pl-11">
                      <div className="flex items-center justify-between text-[11px] mb-2">
                        <span className="text-slate-400 flex items-center gap-1.5">
                          <Clock className="w-3.5 h-3.5 opacity-75" />
                          {t.humanDelay}
                        </span>
                        <span className="font-mono font-semibold text-slate-200">
                          {config.acceptDelayMs} ms
                        </span>
                      </div>
                      <input
                        type="range"
                        min="0"
                        max="3000"
                        step="50"
                        value={config.acceptDelayMs}
                        onChange={(e) => updateConfig({ acceptDelayMs: Number(e.target.value) })}
                        className="w-full h-1.5 bg-white/10 rounded-lg appearance-none cursor-pointer accent-[var(--theme-primary)]"
                      />
                      <div className="flex justify-between text-[10px] text-slate-400 mt-1.5">
                        <button onClick={() => updateConfig({ acceptDelayMs: 0 })} className="hover:text-white transition-colors cursor-pointer">
                          {t.delayInstant}
                        </button>
                        <button onClick={() => updateConfig({ acceptDelayMs: 800 })} className="hover:text-white transition-colors cursor-pointer">
                          {t.delayRecommended}
                        </button>
                        <button onClick={() => updateConfig({ acceptDelayMs: 1800 })} className="hover:text-white transition-colors cursor-pointer">
                          {t.delaySafe}
                        </button>
                      </div>
                    </div>
                  )}
                </div>

                {/* Row 2: Auto Matchmaking */}
                <div className="apple-group-row">
                  <div className="flex items-center justify-between gap-4">
                    <div className="flex items-center gap-3 min-w-0">
                      <div className="w-8 h-8 rounded-lg bg-amber-500/12 text-amber-400 flex items-center justify-center shrink-0">
                        <Users className="w-4 h-4" />
                      </div>
                      <div className="min-w-0">
                        <div className="text-[13px] font-medium text-white">{t.autoQueueTitle}</div>
                        <div className="text-[11px] text-slate-400 mt-0.5">{t.autoQueueDesc}</div>
                      </div>
                    </div>

                    <button
                      onClick={() => updateConfig({ autoQueue: !config.autoQueue })}
                      className={`relative inline-flex h-[24px] w-[42px] shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors duration-200 ease-out focus:outline-none ${
                        config.autoQueue ? 'bg-[#30d158]' : 'bg-white/15'
                      }`}
                    >
                      <span
                        className={`pointer-events-none inline-block h-[20px] w-[20px] transform rounded-full bg-white shadow-sm transition-transform duration-200 ease-[cubic-bezier(0.22,1,0.36,1)] ${
                          config.autoQueue ? 'translate-x-[18px]' : 'translate-x-0'
                        }`}
                      />
                    </button>
                  </div>

                  {config.autoQueue && (
                    <div className="mt-3.5 pt-3 border-t border-[var(--theme-border)] pl-11">
                      <div className="flex items-center justify-between text-[11px] mb-2">
                        <span className="text-slate-400">{t.targetMembers}</span>
                        <span className="font-mono font-medium text-slate-200">
                          {config.targetMembers === 0
                            ? t.targetMembersAny
                            : t.targetMembersWait.replace('{count}', String(config.targetMembers))}
                        </span>
                      </div>
                      <div className="grid grid-cols-6 gap-1 apple-segmented text-[11px]">
                        {[
                          { label: t.memberAny, val: 0 },
                          { label: t.memberSolo, val: 1 },
                          { label: t.memberDuo, val: 2 },
                          { label: t.memberTrio, val: 3 },
                          { label: t.memberQuad, val: 4 },
                          { label: t.memberFull, val: 5 },
                        ].map((item) => (
                          <button
                            key={item.val}
                            onClick={() => updateConfig({ targetMembers: item.val })}
                            className={`py-1.5 rounded-lg text-center transition-all cursor-pointer font-medium ${
                              config.targetMembers === item.val
                                ? 'bg-[var(--theme-primary)] text-white shadow-sm'
                                : 'text-slate-400 hover:text-slate-200'
                            }`}
                          >
                            {item.label}
                          </button>
                        ))}
                      </div>
                    </div>
                  )}
                </div>

                {/* Row 3: Auto Play Again */}
                <div className="apple-group-row flex items-center justify-between gap-4">
                  <div className="flex items-center gap-3 min-w-0">
                    <div className="w-8 h-8 rounded-lg bg-indigo-500/12 text-indigo-400 flex items-center justify-center shrink-0">
                      <RotateCcw className="w-4 h-4" />
                    </div>
                    <div className="min-w-0">
                      <div className="text-[13px] font-medium text-white">{t.autoPlayAgainTitle}</div>
                      <div className="text-[11px] text-slate-400 mt-0.5">{t.autoPlayAgainDesc}</div>
                    </div>
                  </div>

                  <button
                    onClick={() => updateConfig({ autoPlayAgain: !config.autoPlayAgain })}
                    className={`relative inline-flex h-[24px] w-[42px] shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors duration-200 ease-out focus:outline-none ${
                      config.autoPlayAgain ? 'bg-[#30d158]' : 'bg-white/15'
                    }`}
                  >
                    <span
                      className={`pointer-events-none inline-block h-[20px] w-[20px] transform rounded-full bg-white shadow-sm transition-transform duration-200 ease-[cubic-bezier(0.22,1,0.36,1)] ${
                        config.autoPlayAgain ? 'translate-x-[18px]' : 'translate-x-0'
                      }`}
                    />
                  </button>
                </div>

                {/* Row 4: Mini Bar Quick Launch */}
                <div className="apple-group-row flex items-center justify-between gap-4">
                  <div className="flex items-center gap-3 min-w-0">
                    <div className="w-8 h-8 rounded-lg bg-slate-500/15 text-slate-300 flex items-center justify-center shrink-0">
                      <Tv className="w-4 h-4" />
                    </div>
                    <div className="min-w-0">
                      <div className="text-[13px] font-medium text-white">{t.miniModeToggleTitle}</div>
                      <div className="text-[11px] text-slate-400 mt-0.5">{t.miniModeToggleDesc}</div>
                    </div>
                  </div>

                  <button
                    onClick={() => handleToggleMiniMode(true)}
                    className="py-1.5 px-3 rounded-lg bg-white/[0.06] hover:bg-white/[0.12] border border-[var(--theme-border)] text-slate-200 text-xs font-medium flex items-center gap-1.5 transition-colors cursor-pointer shrink-0"
                  >
                    <Tv className="w-3.5 h-3.5" />
                    <span>{t.enterMiniModeBtn}</span>
                  </button>
                </div>
              </div>
            </section>

            {/* ARAM Bench Favorite Auto-Swap */}
            <section className="space-y-2.5">
              <div className="px-1 flex items-center justify-between gap-2">
                <span className="text-[11px] font-semibold uppercase tracking-wider text-slate-400">
                  {lang === 'en' ? 'ARAM / ARURF Auto-Swap' : '大乱斗 / 无限乱斗 秒抢英雄'}
                </span>
                <button
                  onClick={() => WailsBridge.previewAramHUDToast()}
                  className="text-[11px] text-slate-400 hover:text-[var(--theme-primary)] transition-colors cursor-pointer"
                  title={lang === 'en' ? 'Preview floating HUD pill above LOL window' : '预览选人窗口顶部悬浮提示胶囊'}
                >
                  {lang === 'en' ? 'Preview HUD Pill' : '预览顶部浮窗提示'}
                </button>
              </div>
              <div className="apple-group">
                <div className="apple-group-row flex items-center justify-between gap-4">
                  <div className="min-w-0">
                    <div className="text-[13px] font-medium text-white">
                      {lang === 'en' ? 'Bench Pool Auto-Swap' : '备选池出现本命自动秒换'}
                    </div>
                    <div className="text-[11px] text-slate-400 mt-0.5">
                      {lang === 'en'
                        ? 'Priority-ordered favorites. Auto-swaps in ARAM & ARURF.'
                        : '按列表顺序排优先级，大乱斗与无限乱斗均自动生效'}
                    </div>
                  </div>
                  <div className="flex items-center gap-2.5 shrink-0">
                    <div className="apple-segmented inline-flex items-center text-[11px]">
                      <button
                        onClick={() =>
                          updateConfig({
                            aramBench: {
                              ...(config.aramBench || defaultAramBenchConfig),
                              autoSwap: true,
                            },
                          })
                        }
                        className={`px-2.5 py-1 rounded-lg font-medium cursor-pointer transition-all ${
                          (config.aramBench?.autoSwap ?? true)
                            ? 'bg-emerald-500 text-slate-950 font-semibold shadow-sm'
                            : 'text-slate-400 hover:text-slate-200'
                        }`}
                      >
                        {lang === 'en' ? 'Auto-Swap' : '自动秒换'}
                      </button>
                      <button
                        onClick={() =>
                          updateConfig({
                            aramBench: {
                              ...(config.aramBench || defaultAramBenchConfig),
                              autoSwap: false,
                            },
                          })
                        }
                        className={`px-2.5 py-1 rounded-lg font-medium cursor-pointer transition-all ${
                          !(config.aramBench?.autoSwap ?? true)
                            ? 'bg-amber-400 text-slate-950 font-semibold shadow-sm'
                            : 'text-slate-400 hover:text-slate-200'
                        }`}
                      >
                        {lang === 'en' ? 'Alert Only' : '仅提示'}
                      </button>
                    </div>
                    <button
                      onClick={() =>
                        updateConfig({
                          aramBench: {
                            ...(config.aramBench || defaultAramBenchConfig),
                            enabled: !config.aramBench?.enabled,
                          },
                        })
                      }
                      className={`relative inline-flex h-[24px] w-[42px] shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors duration-200 ease-out focus:outline-none ${
                        config.aramBench?.enabled ? 'bg-[#30d158]' : 'bg-white/15'
                      }`}
                    >
                      <span
                        className={`pointer-events-none inline-block h-[20px] w-[20px] transform rounded-full bg-white shadow-sm transition-transform duration-200 ease-[cubic-bezier(0.22,1,0.36,1)] ${
                          config.aramBench?.enabled ? 'translate-x-[18px]' : 'translate-x-0'
                        }`}
                      />
                    </button>
                  </div>
                </div>

                {config.aramBench?.enabled && (() => {
                  const ab = config.aramBench || defaultAramBenchConfig;
                  const pMode = ab.priorityMode || 'hybrid';
                  const tiers = ab.priorityTiers && ab.priorityTiers.length > 0
                    ? ab.priorityTiers
                    : [
                        { name: 'A', championIds: [] },
                        { name: 'B', championIds: [] },
                        { name: 'C', championIds: [] },
                      ];
                  const favs = ab.favoriteChampions || [];
                  const showTiers = pMode === 'tiers' || pMode === 'hybrid';
                  const showOrdered = pMode === 'ordered' || pMode === 'hybrid';
                  const effectiveTarget =
                    pMode === 'ordered'
                      ? 'ordered'
                      : pMode === 'tiers' && !aramAddTarget.startsWith('tier:')
                        ? 'tier:0'
                        : aramAddTarget;
                  const usedIds = new Set<number>([
                    ...(showTiers ? tiers.flatMap((t) => t.championIds || []) : []),
                    ...(showOrdered ? favs : []),
                  ]);

                  const saveBench = (patch: Partial<typeof ab>) => {
                    updateConfig({
                      aramBench: {
                        ...defaultAramBenchConfig,
                        ...ab,
                        ...patch,
                      },
                    });
                  };

                  return (
                  <div className="apple-group-row space-y-2.5">
                    {/* Priority mode selector */}
                    <div className="flex flex-wrap items-center justify-between gap-2">
                      <span className="text-[11px] text-slate-400">
                        {lang === 'en' ? 'Priority Mode:' : '抢人优先级模式：'}
                      </span>
                      <div className="flex items-center gap-1 p-0.5 rounded-lg surface-inset">
                        {[
                          { key: 'hybrid' as const, label: lang === 'en' ? 'Hybrid (Tiers + Order)' : '结合模式' },
                          { key: 'tiers' as const, label: lang === 'en' ? 'Tiers (Random in Tier)' : '分层随机' },
                          { key: 'ordered' as const, label: lang === 'en' ? 'Drag Order Only' : '拖拽排序' },
                        ].map((opt) => (
                          <button
                            key={opt.key}
                            type="button"
                            onClick={() => saveBench({ priorityMode: opt.key, priorityTiers: tiers })}
                            className={`px-2.5 py-1 rounded-md text-[11px] font-medium transition-all cursor-pointer ${
                              pMode === opt.key
                                ? 'bg-[var(--theme-primary)] text-white shadow-sm'
                                : 'text-slate-400 hover:text-slate-200'
                            }`}
                          >
                            {opt.label}
                          </button>
                        ))}
                      </div>
                    </div>

                    {/* Priority tiers (A / B / C + customizable) */}
                    {showTiers && (
                      <div className="space-y-1.5">
                        {tiers.map((tier, tIdx) => {
                          const isTarget = effectiveTarget === `tier:${tIdx}`;
                          return (
                            <div
                              key={`${tier.name}-${tIdx}`}
                              onClick={() => setAramAddTarget(`tier:${tIdx}`)}
                              className={`p-2 rounded-lg border transition-all cursor-pointer space-y-1.5 ${
                                isTarget
                                  ? 'bg-[var(--theme-primary)]/10 border-[var(--theme-primary)]/60'
                                  : 'bg-white/[0.02] border-white/[0.07] hover:border-white/15'
                              }`}
                            >
                              <div className="flex items-center justify-between gap-2">
                                <div className="flex items-center gap-1.5">
                                  <span className="px-1.5 py-0.5 rounded bg-amber-400/20 text-amber-300 text-[10px] font-bold">
                                    {tier.name} 级
                                  </span>
                                  <span className="text-[10px] text-slate-400">
                                    {isTarget
                                      ? lang === 'en' ? 'Adding here' : '当前添加目标'
                                      : lang === 'en' ? 'Click to add here' : '点击选为添加目标'}
                                  </span>
                                </div>
                                {tiers.length > 1 && (
                                  <button
                                    type="button"
                                    onClick={(e) => {
                                      e.stopPropagation();
                                      const next = tiers.filter((_, idx) => idx !== tIdx);
                                      saveBench({ priorityTiers: next });
                                      if (aramAddTarget === `tier:${tIdx}`) setAramAddTarget('tier:0');
                                    }}
                                    title={lang === 'en' ? 'Delete tier' : '删除此层级'}
                                    className="p-0.5 rounded hover:bg-rose-500/25 text-slate-400 hover:text-rose-300 cursor-pointer"
                                  >
                                    <X className="w-3 h-3" />
                                  </button>
                                )}
                              </div>
                              <div className="flex flex-wrap gap-1">
                                {(tier.championIds || []).length === 0 ? (
                                  <span className="text-[10px] text-slate-500">
                                    {lang === 'en' ? 'Empty — select a hero below to add' : '暂无英雄，点击下方英雄加入此层级'}
                                  </span>
                                ) : (
                                  tier.championIds.map((cid) => {
                                    const found = championOptions.find((c) => c.id === cid);
                                    return (
                                      <span
                                        key={cid}
                                        className="px-2 py-0.5 rounded-md bg-white/[0.08] border border-white/10 text-[11px] text-white flex items-center gap-1"
                                      >
                                        <span>{found ? found.name : `#${cid}`}</span>
                                        <button
                                          type="button"
                                          onClick={(e) => {
                                            e.stopPropagation();
                                            const next = tiers.map((tr, idx) =>
                                              idx === tIdx
                                                ? { ...tr, championIds: (tr.championIds || []).filter((id) => id !== cid) }
                                                : tr
                                            );
                                            saveBench({ priorityTiers: next });
                                          }}
                                          className="text-slate-400 hover:text-rose-300 cursor-pointer"
                                        >
                                          <X className="w-2.5 h-2.5" />
                                        </button>
                                      </span>
                                    );
                                  })
                                )}
                              </div>
                            </div>
                          );
                        })}
                        <div className="flex items-center gap-1.5">
                          <input
                            type="text"
                            value={newAramTierName}
                            onChange={(e) => setNewAramTierName(e.target.value)}
                            placeholder={lang === 'en' ? 'New tier name (e.g. D)' : '自定义层级名（如 D / S）'}
                            className="flex-1 px-2.5 py-1 rounded-lg surface-inset text-[11px] text-slate-200 placeholder:text-slate-500 focus:outline-none"
                          />
                          <button
                            type="button"
                            onClick={() => {
                              const name = newAramTierName.trim() || String.fromCharCode(65 + tiers.length);
                              const next = [...tiers, { name, championIds: [] }];
                              saveBench({ priorityTiers: next });
                              setAramAddTarget(`tier:${next.length - 1}`);
                              setNewAramTierName('');
                            }}
                            className="px-2.5 py-1 rounded-lg bg-white/[0.06] hover:bg-white/[0.12] border border-white/10 text-[11px] text-slate-200 cursor-pointer"
                          >
                            + {lang === 'en' ? 'Add Tier' : '添加层级'}
                          </button>
                        </div>
                        <div className="text-[10px] text-slate-500">
                          {lang === 'en'
                            ? 'Same-tier heroes share equal priority and are picked randomly when multiple appear.'
                            : '同层级内英雄等优先级，备选池同时出现多个时随机秒抢；已拿到同级英雄不会互换。'}
                        </div>
                      </div>
                    )}

                    {/* Ordered drag-and-drop fallback list */}
                    {showOrdered && (
                      <div
                        onClick={() => setAramAddTarget('ordered')}
                        className={`p-2 rounded-lg border transition-all space-y-1.5 ${
                          effectiveTarget === 'ordered'
                            ? 'bg-[var(--theme-primary)]/10 border-[var(--theme-primary)]/60'
                            : 'bg-white/[0.02] border-white/[0.07]'
                        }`}
                      >
                        <div className="flex items-center justify-between gap-2">
                          <span className="text-[10px] text-slate-300 font-medium">
                            {pMode === 'hybrid'
                              ? lang === 'en'
                                ? 'Fallback Drag Order (after tiers)'
                                : '层级之后的拖拽排序池'
                              : lang === 'en'
                                ? 'Drag Order Priority List'
                                : '拖拽排序优先级列表'}
                          </span>
                          <span className="text-[10px] text-slate-400">
                            {effectiveTarget === 'ordered'
                              ? lang === 'en' ? 'Adding here' : '当前添加目标'
                              : lang === 'en' ? 'Click to add here' : '点击选为添加目标'}
                          </span>
                        </div>
                        {favs.length > 0 && (
                          <div className="space-y-1.5">
                            <div className="flex flex-wrap gap-1.5">
                              {favs.map((cid, idx) => {
                                const found = championOptions.find((c) => c.id === cid);
                                const isDragging = dragAramIdx === idx;
                                const isDropTarget = dragOverAramIdx === idx && dragAramIdx !== null && dragAramIdx !== idx;
                                return (
                                  <div
                                    key={cid}
                                    draggable
                                    onDragStart={(e) => {
                                      setDragAramIdx(idx);
                                      e.dataTransfer.effectAllowed = 'move';
                                      e.dataTransfer.setData('text/plain', String(idx));
                                    }}
                                    onDragOver={(e) => {
                                      e.preventDefault();
                                      e.dataTransfer.dropEffect = 'move';
                                      if (dragOverAramIdx !== idx) setDragOverAramIdx(idx);
                                    }}
                                    onDragLeave={() => {
                                      if (dragOverAramIdx === idx) setDragOverAramIdx(null);
                                    }}
                                    onDrop={(e) => {
                                      e.preventDefault();
                                      if (dragAramIdx !== null && dragAramIdx !== idx) {
                                        const next = [...favs];
                                        const [moved] = next.splice(dragAramIdx, 1);
                                        next.splice(idx, 0, moved);
                                        saveBench({ favoriteChampions: next });
                                      }
                                      setDragAramIdx(null);
                                      setDragOverAramIdx(null);
                                    }}
                                    onDragEnd={() => {
                                      setDragAramIdx(null);
                                      setDragOverAramIdx(null);
                                    }}
                                    className={`px-2 py-1 rounded-lg bg-[var(--theme-primary)]/18 border text-[11px] font-medium text-white flex items-center gap-1 cursor-grab active:cursor-grabbing select-none transition-all ${
                                      isDragging
                                        ? 'opacity-45 scale-95 border-[var(--theme-primary)]'
                                        : isDropTarget
                                        ? 'border-amber-400 ring-2 ring-amber-400/50 scale-[1.03]'
                                        : 'border-[var(--theme-primary)]/40 hover:border-[var(--theme-primary)]/70'
                                    }`}
                                    title={lang === 'en' ? 'Drag to reorder priority' : '按住拖动可调整优先级顺序'}
                                  >
                                    <GripVertical className="w-3 h-3 opacity-50 shrink-0" />
                                    <span className={`text-[10px] font-mono ${idx === 0 ? 'text-amber-300 font-bold' : 'opacity-75'}`}>
                                      #{idx + 1}
                                    </span>
                                    <span>{found ? found.name : `#${cid}`}</span>
                                    {idx > 0 && (
                                      <button
                                        type="button"
                                        onClick={(e) => {
                                          e.stopPropagation();
                                          const next = [...favs];
                                          const [moved] = next.splice(idx, 1);
                                          next.unshift(moved);
                                          saveBench({ favoriteChampions: next });
                                        }}
                                        title={lang === 'en' ? 'Move to #1 (Highest Priority)' : '一键置顶到 #1 最高优先级'}
                                        className="p-0.5 rounded hover:bg-amber-400/20 text-slate-300 hover:text-amber-300 transition-colors cursor-pointer"
                                      >
                                        <ArrowUpToLine className="w-3 h-3" />
                                      </button>
                                    )}
                                    <button
                                      type="button"
                                      onClick={(e) => {
                                        e.stopPropagation();
                                        saveBench({ favoriteChampions: favs.filter((id) => id !== cid) });
                                      }}
                                      title={lang === 'en' ? 'Remove' : '移除'}
                                      className="p-0.5 rounded hover:bg-rose-500/25 text-slate-300 hover:text-rose-300 transition-colors cursor-pointer"
                                    >
                                      <X className="w-3 h-3" />
                                    </button>
                                  </div>
                                );
                              })}
                            </div>
                            <div className="text-[10px] text-slate-500">
                              {lang === 'en'
                                ? 'Tip: Drag chips to reorder priority, or click ↑ to move any hero straight to #1.'
                                : '提示：按住英雄胶囊可左右拖动排序，点 ↑ 按钮可直接一键置顶到 #1。'}
                            </div>
                          </div>
                        )}
                      </div>
                    )}

                    <input
                      type="text"
                      value={aramSearch}
                      onChange={(e) => setAramSearch(e.target.value)}
                      placeholder={lang === 'en' ? 'Search champion name to add...' : '搜索英雄名称添加到当前选中分组（如 泽拉斯 / Ezreal / 烬）...'}
                      className="w-full px-3 py-1.5 rounded-lg surface-inset text-xs text-slate-200 placeholder:text-slate-500 focus:outline-none focus:border-[var(--theme-border-highlight)]"
                    />
                    <div className="flex flex-wrap gap-1.5 max-h-28 overflow-y-auto pr-1">
                      {championOptions
                        .filter((c) => {
                          if (usedIds.has(c.id)) return false;
                          if (!aramSearch.trim()) return true;
                          return c.name.toLowerCase().includes(aramSearch.trim().toLowerCase());
                        })
                        .slice(0, 18)
                        .map((c) => (
                          <button
                            key={c.id}
                            onClick={() => {
                              if (effectiveTarget.startsWith('tier:')) {
                                const tIdx = Number(effectiveTarget.slice(5));
                                const next = tiers.map((tr, idx) =>
                                  idx === tIdx
                                    ? { ...tr, championIds: [...(tr.championIds || []), c.id] }
                                    : tr
                                );
                                saveBench({ priorityTiers: next });
                              } else {
                                saveBench({ favoriteChampions: [...favs, c.id] });
                              }
                            }}
                            className="px-2 py-1 rounded-lg bg-white/[0.04] hover:bg-white/[0.1] border border-[var(--theme-border)] text-[11px] text-slate-300 hover:text-white transition-colors cursor-pointer"
                          >
                            + {c.name}
                          </button>
                        ))}
                    </div>
                  </div>
                  );
                })()}
              </div>
            </section>

            {/* Real-time Activity Terminal / Logs */}
            <section className="space-y-2 pt-1">
              <div className="flex items-center justify-between px-0.5">
                <div className="text-[11px] font-bold uppercase tracking-wider text-slate-400 flex items-center gap-1.5">
                  <Sliders className="w-3.5 h-3.5 text-cyan-400" />
                  <span>{t.activityLogs}</span>
                  <span className="text-[10px] text-slate-500 font-mono">({logs.length})</span>
                </div>
                <button
                  onClick={() => WailsBridge.clearLogs()}
                  className="text-[10px] text-slate-400 hover:text-rose-400 flex items-center gap-1 transition-colors px-2 py-0.5 rounded-full glass-pill cursor-pointer"
                >
                  <Trash2 className="w-3 h-3" />
                  {t.clearLogs}
                </button>
              </div>

              <div ref={logsContainerRef} className="h-44 xl:h-64 2xl:h-72 rounded-2xl glass-panel p-3 overflow-y-auto font-mono text-[11px] leading-relaxed space-y-1.5 shadow-inner">
                {logs.length === 0 ? (
                  <div className="h-full flex items-center justify-center text-slate-500 text-xs italic">
                    {t.noLogs}
                  </div>
                ) : (
                  logs.map((log, index) => {
                    let color = 'text-slate-300';
                    let badgeColor = 'bg-slate-500/10 text-slate-400 border-slate-500/20';
                    if (log.level === 'success') {
                      color = 'text-emerald-300';
                      badgeColor = 'bg-emerald-500/15 text-emerald-400 border-emerald-500/30';
                    }
                    if (log.level === 'warn') {
                      color = 'text-amber-300';
                      badgeColor = 'bg-amber-500/15 text-amber-400 border-amber-500/30';
                    }
                    if (log.level === 'error') {
                      color = 'text-rose-300';
                      badgeColor = 'bg-rose-500/15 text-rose-400 border-rose-500/30';
                    }
                    if (log.level === 'info') {
                      color = 'text-cyan-300';
                      badgeColor = 'bg-cyan-500/15 text-cyan-400 border-cyan-500/30';
                    }

                    return (
                      <div key={index} className="flex items-start gap-2 break-all">
                        <span className="text-slate-500 shrink-0 font-normal">{log.time}</span>
                        <span className={`text-[9px] uppercase px-1 py-0.2 rounded border font-bold shrink-0 ${badgeColor}`}>
                          {log.level}
                        </span>
                        <span className={`${color} flex-1`}>{translateLog(log.message, lang)}</span>
                      </div>
                    );
                  })
                )}
              </div>
            </section>
          </>
        )}

        {/* TAB 2: Death Video Entertainment Capability (Dedicated View) */}
        {activeTab === 'video' && (
          <div className="space-y-3.5">
            {/* 1. Hero Master Card */}
            <div className="glass-card rounded-2xl p-4 transition-all">
              <div className="flex items-center justify-between">
                <div className="flex items-center gap-3">
                  <div className="w-10 h-10 rounded-2xl bg-gradient-to-br from-rose-500/25 to-purple-500/25 border border-rose-400/40 text-rose-300 flex items-center justify-center shrink-0 shadow-[0_0_14px_rgba(244,63,94,0.3)]">
                    <Film className="w-5 h-5 text-rose-300" />
                  </div>
                  <div>
                    <div className="text-sm font-bold text-white flex items-center gap-2">
                      <span>{t.deathVideoCardTitle}</span>
                      {config.deathVideo?.enabled ? (
                        <span className="text-[10px] px-2.5 py-0.5 rounded-full bg-rose-500/20 text-rose-300 border border-rose-500/30 font-bold shadow-sm flex items-center gap-1.5">
                          <span className="w-1.5 h-1.5 rounded-full bg-rose-400 animate-pulse" />
                          <span>{t.enabledBadge} · {config.deathVideo.source === 'local' ? t.deathSourceLocal : t.deathSourceDouyin}</span>
                        </span>
                      ) : (
                        <span className="text-[10px] px-2 py-0.5 rounded-full bg-white/5 text-slate-400 border border-white/10 font-medium">
                          {t.disabledBadge}
                        </span>
                      )}
                    </div>
                    <div className="text-xs text-slate-400 mt-1 leading-relaxed">
                      {t.deathVideoCardDesc}
                    </div>
                  </div>
                </div>

                <button
                  onClick={() =>
                    updateConfig({
                      deathVideo: { ...config.deathVideo, enabled: !config.deathVideo?.enabled },
                    })
                  }
                  className={`relative inline-flex h-6 w-11 shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors duration-200 ease-in-out focus:outline-none ${
                    config.deathVideo?.enabled ? 'bg-gradient-to-r from-rose-500 to-purple-600 shadow-[0_0_12px_rgba(244,63,94,0.4)]' : 'bg-slate-700/60'
                  }`}
                >
                  <span
                    className={`pointer-events-none inline-block h-5 w-5 transform rounded-full bg-white shadow-lg ring-0 transition duration-200 ease-in-out ${
                      config.deathVideo?.enabled ? 'translate-x-5' : 'translate-x-0'
                    }`}
                  />
                </button>
              </div>
            </div>

            {/* 2. Playback Source Configuration */}
            <div className="glass-card rounded-2xl p-4 space-y-3">
              <div className="text-xs font-bold text-slate-200 flex items-center justify-between">
                <span className="flex items-center gap-1.5">
                  <Tv className="w-4 h-4 text-cyan-400" />
                  <span>{t.deathSourceLabel}</span>
                </span>
                <span className="text-[11px] text-slate-400 font-normal">
                  {t.videoSourceTip}
                </span>
              </div>

              <div className="grid grid-cols-1 sm:grid-cols-2 gap-2.5">
                <button
                  onClick={() =>
                    updateConfig({ deathVideo: { ...config.deathVideo, source: 'local' } })
                  }
                  className={`p-3 rounded-xl border text-left transition-all cursor-pointer flex flex-col justify-between ${
                    config.deathVideo?.source === 'local'
                      ? 'border-amber-400/60 bg-amber-500/20 shadow-[0_0_12px_rgba(245,158,11,0.25)]'
                      : 'border-white/10 bg-black/30 hover:border-white/20'
                  }`}
                >
                  <div className="flex items-center gap-2 font-bold text-amber-300 text-xs">
                    <FolderOpen className="w-4 h-4" />
                    <span>{t.deathSourceLocal}</span>
                  </div>
                  <p className="text-[11px] text-slate-400 mt-1.5 leading-relaxed">
                    {lang === 'en'
                      ? '0ms instant local playback with zero ads — randomly plays a clip from your chosen folder on death.'
                      : '0ms 秒开无任何卡顿与广告，阵亡时随机抽取本地文件夹的一段视频切片播放。'}
                  </p>
                </button>

                <button
                  onClick={() =>
                    updateConfig({ deathVideo: { ...config.deathVideo, source: 'douyin' } })
                  }
                  className={`p-3 rounded-xl border text-left transition-all cursor-pointer flex flex-col justify-between ${
                    config.deathVideo?.source === 'douyin'
                      ? 'border-cyan-400/60 bg-cyan-500/20 shadow-[0_0_12px_rgba(34,211,238,0.25)]'
                      : 'border-white/10 bg-black/30 hover:border-white/20'
                  }`}
                >
                  <div className="flex items-center gap-2 font-bold text-cyan-300 text-xs">
                    <Globe className="w-4 h-4" />
                    <span>{lang === 'en' ? 'Online Video Platforms' : '在线短视频 / 剧集'}</span>
                  </div>
                  <p className="text-[11px] text-slate-400 mt-1.5 leading-relaxed">
                    {lang === 'en'
                      ? 'Supports Douyin, Bilibili, iQIYI & custom URLs with auto-saved logins.'
                      : '支持抖音、B站、爱奇艺及自定义网页，各平台登录状态自动记住。'}
                  </p>
                </button>
              </div>

              {/* Local Folder Selector */}
              {config.deathVideo?.source === 'local' && (
                <div className="space-y-1.5 pt-1">
                  <div className="text-[11px] text-slate-300">
                    {lang === 'en' ? 'Local Video Folder:' : '本地视频文件夹路径:'}
                  </div>
                  <div className="flex items-center gap-2 bg-black/40 p-2 rounded-xl border border-white/10">
                    <input
                      type="text"
                      readOnly
                      value={config.deathVideo.localFolder || ''}
                      placeholder={t.deathFolderPlaceholder}
                      className="flex-1 bg-transparent border-0 text-xs text-slate-200 px-1 font-mono truncate focus:outline-none"
                    />
                    <button
                      onClick={async () => {
                        const folder = await WailsBridge.selectDirectory();
                        if (folder) {
                          updateConfig({ deathVideo: { ...config.deathVideo, localFolder: folder } });
                        }
                      }}
                      className="px-3.5 py-1.5 text-xs font-bold rounded-lg bg-amber-500/20 hover:bg-amber-500/30 text-amber-300 border border-amber-400/40 flex items-center gap-1.5 cursor-pointer transition-colors active:scale-95"
                    >
                      <FolderOpen className="w-3.5 h-3.5" />
                      <span>{t.deathSelectFolder}</span>
                    </button>
                  </div>
                  <p className="text-[10px] text-slate-400">
                    💡 {lang === 'en' ? 'Supports any folder containing .mp4 or .webm clips.' : '提示: 支持放有 .mp4 或 .webm 格式的任意文件夹（如搞笑切片、鬼畜短片等）。'}
                  </p>
                  {config.deathVideo?.enabled && !config.deathVideo?.localFolder && (
                    <div className="flex items-center justify-between gap-2 p-2.5 rounded-xl bg-amber-500/10 border border-amber-400/30 text-[11px] text-amber-200">
                      <span className="flex items-center gap-1.5">
                        <AlertCircle className="w-3.5 h-3.5 text-amber-400 shrink-0" />
                        <span>{t.localFolderEmptyWarn}</span>
                      </span>
                      <button
                        onClick={() => updateConfig({ deathVideo: { ...config.deathVideo, source: 'douyin' } })}
                        className="px-2.5 py-1 rounded-lg bg-amber-500/20 hover:bg-amber-500/30 text-amber-100 font-bold text-[10px] shrink-0 cursor-pointer"
                      >
                        {t.switchToWebVideo}
                      </button>
                    </div>
                  )}
                </div>
              )}

              {/* SQLite Multi-Platform Web Video Capsule Preview */}
              {config.deathVideo?.source === 'douyin' && (
                <div className="space-y-3 pt-1">
                  {/* Platform Pills */}
                  <div className="space-y-1.5">
                    <div className="text-[11px] font-bold text-slate-300 flex items-center justify-between">
                      <span>{lang === 'en' ? 'Select Platform:' : '选择播放平台:'}</span>
                      <span className="text-[10px] text-cyan-300/80 bg-cyan-950/40 px-2 py-0.5 rounded border border-cyan-400/20">
                        {lang === 'en' ? 'Auto-saved Sessions' : '登录状态自动保存'}
                      </span>
                    </div>
                    <div className="flex flex-wrap items-center gap-2">
                      {platforms.map((p) => {
                        const isSelected = activePlatformKey === p.key;
                        return (
                          <button
                            key={p.key}
                            onClick={() => handleSelectWebPlatform(p.key)}
                            className={`py-1.5 px-3 rounded-xl text-xs font-bold transition-all cursor-pointer flex items-center gap-1.5 ${
                              isSelected
                                ? 'bg-gradient-to-r from-cyan-500/30 to-indigo-500/30 text-cyan-200 border border-cyan-400/50 shadow-[0_0_12px_rgba(34,211,238,0.25)]'
                                : 'bg-black/30 text-slate-400 border border-white/10 hover:text-white hover:border-white/20'
                            }`}
                          >
                            <span>{p.name}</span>
                            {isSelected && <span className="w-1.5 h-1.5 rounded-full bg-cyan-400 animate-pulse" />}
                          </button>
                        );
                      })}
                    </div>
                  </div>

                  {/* Active Platform Detail Card */}
                  {(() => {
                    const currentPlatform = platforms.find((p) => p.key === activePlatformKey) || {
                      name: '抖音推荐流',
                      url: 'https://www.douyin.com/?recommend=1',
                      windowWidth: 1080,
                      windowHeight: 820,
                      profileDir: 'douyin_profile',
                    };

                    return (
                      <div className="bg-black/30 p-4 rounded-xl border border-cyan-400/20 space-y-3">
                        <div className="flex items-center justify-between">
                          <div className="flex items-center gap-2">
                            <Globe className="w-4 h-4 text-cyan-400" />
                            <span className="text-xs font-bold text-white">{currentPlatform.name} · 悬浮小窗</span>
                          </div>
                          <span className="text-[10px] text-cyan-300 font-mono bg-cyan-950/60 border border-cyan-400/30 px-2 py-0.5 rounded-full">
                            {currentPlatform.windowWidth} × {currentPlatform.windowHeight} 置顶
                          </span>
                        </div>

                        <p className="text-xs text-slate-300 leading-relaxed">
                          阵亡时自动在游戏上方弹出小窗继续刷，复活后自动隐藏；登录一次长期有效，无需重复扫码。
                        </p>

                        <div className="flex items-center gap-2 pt-1">
                          <button
                            onClick={() => WailsBridge.openWebVideoWindow(activePlatformKey)}
                            className="py-2 px-4 rounded-xl bg-gradient-to-r from-cyan-500/20 to-indigo-500/20 hover:from-cyan-500/30 hover:to-indigo-500/30 border border-cyan-400/40 text-cyan-200 font-bold text-xs flex items-center gap-2 transition-all cursor-pointer active:scale-95 shadow-sm"
                          >
                            <Globe className="w-3.5 h-3.5 text-cyan-400" />
                            <span>弹出 {currentPlatform.name} 试看</span>
                          </button>
                          <button
                            onClick={() => WailsBridge.closeWebVideoWindow()}
                            className="py-2 px-3.5 rounded-xl bg-white/5 hover:bg-white/10 border border-white/10 text-slate-300 font-medium text-xs transition-colors cursor-pointer"
                          >
                            关闭小窗
                          </button>
                        </div>
                      </div>
                    );
                  })()}
                </div>
              )}
            </div>

            {/* 3. Audio & Auto-Close Options */}
            <div className="glass-card rounded-2xl p-4 space-y-3">
              <div className="text-xs font-bold text-slate-200 flex items-center gap-1.5">
                <Volume2 className="w-4 h-4 text-rose-400" />
                <span>{lang === 'en' ? 'Audio & Respawn Policy' : '声音输出与复活策略'}</span>
              </div>

              <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
                <div className="flex items-center justify-between gap-3 bg-black/30 p-2.5 rounded-xl border border-white/5">
                  <span className="text-xs text-slate-300 flex items-center gap-1.5 shrink-0">
                    <span>{t.deathVolumeLabel}:</span>
                  </span>
                  <input
                    type="range"
                    min="0"
                    max="100"
                    value={config.deathVideo?.volume ?? 40}
                    onChange={(e) =>
                      updateConfig({ deathVideo: { ...config.deathVideo, volume: Number(e.target.value) } })
                    }
                    className="flex-1 h-1.5 bg-slate-800 rounded-lg appearance-none cursor-pointer accent-rose-400"
                  />
                  <span className="font-mono text-xs font-bold text-rose-300 w-9 text-right">
                    {config.deathVideo?.volume ?? 40}%
                  </span>
                </div>

                <div className="flex items-center justify-between bg-black/30 p-2.5 rounded-xl border border-white/5">
                  <span className="text-xs text-slate-300 flex items-center gap-1.5">
                    <CheckCircle2 className="w-4 h-4 text-emerald-400" />
                    <span>{t.deathAutoCloseLabel}</span>
                  </span>
                  <input
                    type="checkbox"
                    checked={config.deathVideo?.autoCloseOnRespawn ?? true}
                    onChange={(e) =>
                      updateConfig({ deathVideo: { ...config.deathVideo, autoCloseOnRespawn: e.target.checked } })
                    }
                    className="w-4 h-4 rounded accent-rose-500 cursor-pointer"
                  />
                </div>
              </div>

              {/* Min Respawn Threshold */}
              <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-2.5 bg-black/30 p-2.5 rounded-xl border border-white/5">
                <div>
                  <div className="text-xs font-semibold text-slate-200 flex items-center gap-1.5">
                    <Clock className="w-3.5 h-3.5 text-cyan-400" />
                    <span>{t.minRespawnLabel}</span>
                  </div>
                  <div className="text-[10px] text-slate-400 mt-0.5">{t.minRespawnDesc}</div>
                </div>
                <div className="flex items-center gap-1.5 shrink-0">
                  {[5, 10, 15, 20, 30].map((sec) => {
                    const active = (config.deathVideo?.minRespawnSeconds ?? 15) === sec;
                    return (
                      <button
                        key={sec}
                        onClick={() =>
                          updateConfig({ deathVideo: { ...config.deathVideo, minRespawnSeconds: sec } })
                        }
                        className={`px-2.5 py-1 rounded-lg text-[11px] font-mono font-bold transition-all cursor-pointer ${
                          active
                            ? 'bg-cyan-500/25 text-cyan-200 border border-cyan-400/50'
                            : 'bg-white/5 text-slate-400 border border-white/10 hover:text-white'
                        }`}
                      >
                        {sec}{t.minRespawnUnit}
                      </button>
                    );
                  })}
                </div>
              </div>
            </div>

            {/* 4. Instant Action Simulation Testing */}
            <div className="glass-card rounded-2xl p-4 space-y-2.5">
              <div className="text-xs font-bold text-slate-200 flex items-center justify-between">
                <span className="flex items-center gap-1.5">
                  <Play className="w-4 h-4 text-emerald-400" />
                  <span>{lang === 'en' ? 'Live Simulation Test (No Match Needed)' : '实时模拟测试 (无需开一把游戏)'}</span>
                </span>
                <span className="text-[11px] text-slate-400 font-normal">
                  {lang === 'en' ? 'Preview popup, audio & auto-close on respawn' : '验证画中画弹窗、音频与复活自动销毁'}
                </span>
              </div>

              <div className="flex items-center gap-2.5">
                <button
                  onClick={handleSimulateDeath}
                  className="flex-1 py-2 px-4 rounded-xl bg-gradient-to-r from-rose-500/20 to-purple-500/20 hover:from-rose-500/30 hover:to-purple-500/30 border border-rose-500/40 text-rose-200 font-bold text-xs flex items-center justify-center gap-2 transition-all cursor-pointer active:scale-95 shadow-sm"
                >
                  <Play className="w-4 h-4" />
                  <span>{t.deathTestSimulateDeath}</span>
                </button>
                <button
                  onClick={() => {
                    WailsBridge.triggerTestRespawn();
                    WailsBridge.closeWebVideoWindow();
                  }}
                  className="flex-1 py-2 px-4 rounded-xl bg-gradient-to-r from-emerald-500/20 to-teal-500/20 hover:from-emerald-500/30 hover:to-teal-500/30 border border-emerald-500/40 text-emerald-200 font-bold text-xs flex items-center justify-center gap-2 transition-all cursor-pointer active:scale-95 shadow-sm"
                >
                  <RotateCcw className="w-4 h-4" />
                  <span>{t.deathTestSimulateRespawn}</span>
                </button>
              </div>
            </div>

            {/* 5. In-Game Live Event Soundboard (Port 2999) */}
            <div className="apple-group">
              <div className="apple-group-row flex items-center justify-between gap-4">
                <div className="flex items-center gap-3 min-w-0">
                  <div className="w-8 h-8 rounded-lg bg-amber-500/15 text-amber-400 flex items-center justify-center shrink-0">
                    <Volume2 className="w-4 h-4" />
                  </div>
                  <div className="min-w-0">
                    <div className="text-[13px] font-medium text-white">
                      {lang === 'en' ? 'In-Game Highlight & Tilt Soundpack (2999)' : '局内高光 / 搞怪音效彩蛋包 (2999 实时联动)'}
                    </div>
                    <div className="text-[11px] text-slate-400 mt-0.5">
                      {lang === 'en'
                        ? 'Built-in synthesized chimes on First Blood, Multi-Kill, Objective Steal, or 3x Death Streak.'
                        : '拿一血、三杀/五杀、抢龙或连死 3 次时自动触发内置合成音效与提示'}
                    </div>
                  </div>
                </div>
                <button
                  onClick={() =>
                    updateConfig({
                      soundPack: {
                        ...(config.soundPack || defaultSoundPackConfig),
                        enabled: !config.soundPack?.enabled,
                      },
                    })
                  }
                  className={`relative inline-flex h-[24px] w-[42px] shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors duration-200 ease-out focus:outline-none ${
                    config.soundPack?.enabled ? 'bg-[#30d158]' : 'bg-white/15'
                  }`}
                >
                  <span
                    className={`pointer-events-none inline-block h-[20px] w-[20px] transform rounded-full bg-white shadow-sm transition-transform duration-200 ease-[cubic-bezier(0.22,1,0.36,1)] ${
                      config.soundPack?.enabled ? 'translate-x-[18px]' : 'translate-x-0'
                    }`}
                  />
                </button>
              </div>

              <div className="apple-group-row space-y-3">
                <div className="flex flex-wrap gap-2">
                  {([
                    { key: 'firstBlood', label: lang === 'en' ? 'First Blood' : '一血' },
                    { key: 'multiKill', label: lang === 'en' ? 'Triple / Penta Kill' : '三杀 / 四杀 / 五杀' },
                    { key: 'objectiveSteal', label: lang === 'en' ? 'Baron / Dragon Steal' : '抢大龙 / 小龙' },
                    { key: 'deathStreak', label: lang === 'en' ? '3x Death Reminder' : '连死 3 次搞怪提醒' },
                  ] as const).map((ev) => {
                    const checked = config.soundPack?.[ev.key] ?? true;
                    return (
                      <button
                        key={ev.key}
                        onClick={() =>
                          updateConfig({
                            soundPack: {
                              ...(config.soundPack || defaultSoundPackConfig),
                              [ev.key]: !checked,
                            },
                          })
                        }
                        className={`px-2.5 py-1 rounded-lg text-[11px] font-medium border transition-colors cursor-pointer ${
                          checked
                            ? 'bg-[var(--theme-primary)]/18 border-[var(--theme-primary)]/40 text-white'
                            : 'bg-white/[0.04] border-[var(--theme-border)] text-slate-400'
                        }`}
                      >
                        {checked ? '✓ ' : ''}{ev.label}
                      </button>
                    );
                  })}
                </div>

                <div className="flex flex-wrap items-center justify-between gap-3">
                  <div className="flex items-center gap-2 flex-1 min-w-[180px]">
                    <span className="text-[11px] text-slate-400 shrink-0">{lang === 'en' ? 'Volume' : '音量'}</span>
                    <input
                      type="range"
                      min="10"
                      max="100"
                      value={config.soundPack?.volume ?? 70}
                      onChange={(e) =>
                        updateConfig({
                          soundPack: {
                            ...(config.soundPack || defaultSoundPackConfig),
                            volume: Number(e.target.value),
                          },
                        })
                      }
                      className="flex-1 h-1.5 bg-white/10 rounded-lg appearance-none cursor-pointer accent-[var(--theme-primary)]"
                    />
                    <span className="text-[11px] font-mono text-slate-300 w-8 text-right">
                      {config.soundPack?.volume ?? 70}%
                    </span>
                  </div>
                  <div className="flex items-center gap-1.5">
                    <button
                      onClick={() => WailsBridge.triggerTestGameEvent('penta_kill')}
                      className="px-2.5 py-1 rounded-lg bg-white/[0.06] hover:bg-white/[0.12] border border-[var(--theme-border)] text-[11px] text-slate-200 cursor-pointer"
                    >
                      {lang === 'en' ? 'Test Penta' : '试听五杀'}
                    </button>
                    <button
                      onClick={() => WailsBridge.triggerTestGameEvent('death_streak')}
                      className="px-2.5 py-1 rounded-lg bg-white/[0.06] hover:bg-white/[0.12] border border-[var(--theme-border)] text-[11px] text-slate-200 cursor-pointer"
                    >
                      {lang === 'en' ? 'Test 3x Death' : '试听连死提醒'}
                    </button>
                  </div>
                </div>
              </div>
            </div>
          </div>
        )}

        {/* TAB 3: Match & Horse Analysis */}
        {activeTab === 'analysis' && (
          <div className="space-y-3">
            {/* Header with info notice */}
            <div className="flex items-center justify-between px-0.5">
              <div className="flex items-center gap-2">
                <span className="text-xs font-bold text-slate-100">{t.horseRadarTitle}</span>
                <span className="text-[10px] text-emerald-300 flex items-center gap-1 bg-emerald-500/15 px-2 py-0.5 rounded-full border border-emerald-500/30 font-medium">
                  <Info className="w-3 h-3" />
                  {t.localOnlyBadge}
                </span>
              </div>
              <div className="flex items-center gap-2">
                <button
                  onClick={handleRefreshAnalysis}
                  disabled={isRefreshingAnalysis}
                  className="text-xs text-slate-200 hover:text-white flex items-center gap-1.5 transition-all px-3 py-1 rounded-lg bg-white/[0.06] hover:bg-white/[0.12] border border-[var(--theme-border)] cursor-pointer font-medium"
                >
                  <RefreshCw className={`w-3 h-3 ${isRefreshingAnalysis ? 'animate-spin' : ''}`} />
                  <span>{t.reAnalyze}</span>
                </button>
                {analysis && analysis.hasData && (
                  <button
                    disabled={isExportingCard}
                    onClick={async () => {
                      if (!analysis) return;
                      setIsExportingCard(true);
                      try {
                        const mode = await generateAndCopyShareCard(analysis, lang, appVersion);
                        setUpdateToast({
                          type: 'success',
                          msg:
                            mode === 'copied'
                              ? (lang === 'en' ? 'Share card copied to clipboard!' : '已生成苹果风战绩长图并复制到剪贴板，可直接发群！')
                              : (lang === 'en' ? 'Share card PNG downloaded!' : '已生成并下载战绩分享长图 PNG！'),
                        });
                        setTimeout(() => setUpdateToast(null), 3500);
                      } catch {
                        setUpdateToast({
                          type: 'warn',
                          msg: lang === 'en' ? 'Failed to export share card' : '生成分享图失败，请重试',
                        });
                        setTimeout(() => setUpdateToast(null), 3000);
                      } finally {
                        setIsExportingCard(false);
                      }
                    }}
                    className="text-xs bg-[var(--theme-primary)] hover:brightness-110 text-white flex items-center gap-1.5 transition-all px-3 py-1 rounded-lg cursor-pointer font-medium disabled:opacity-50"
                  >
                    <Copy className="w-3 h-3" />
                    <span>{lang === 'en' ? 'Share Card PNG' : '生成分享长图'}</span>
                  </button>
                )}
              </div>
            </div>

            {/* Team filter chips (Frosted Glass Filter Chips) */}
            {analysis && analysis.hasData && (
              <div className="flex items-center gap-1.5 text-xs">
                <button
                  onClick={() => setTeamFilter('all')}
                  className={`px-3 py-1 rounded-full border transition-all cursor-pointer font-medium ${
                    teamFilter === 'all'
                      ? 'bg-cyan-500/25 border-cyan-400/60 text-cyan-200 shadow-[0_0_10px_rgba(34,211,238,0.25)]'
                      : 'glass-pill text-slate-400 hover:text-slate-200'
                  }`}
                >
                  {t.filterAll} ({analysis.blueTeam.length + analysis.redTeam.length})
                </button>
                <button
                  onClick={() => setTeamFilter('blue')}
                  className={`px-3 py-1 rounded-full border transition-all cursor-pointer font-medium ${
                    teamFilter === 'blue'
                      ? 'bg-cyan-500/25 border-cyan-400 text-cyan-200 shadow-[0_0_10px_rgba(34,211,238,0.25)]'
                      : 'glass-pill text-slate-400 hover:text-slate-200'
                  }`}
                >
                  {t.filterAlly} ({analysis.blueTeam.length})
                </button>
                {analysis.redTeam.length > 0 && (
                  <button
                    onClick={() => setTeamFilter('red')}
                    className={`px-3 py-1 rounded-full border transition-all cursor-pointer font-medium ${
                      teamFilter === 'red'
                        ? 'bg-rose-500/25 border-rose-400 text-rose-200 shadow-[0_0_10px_rgba(251,113,133,0.25)]'
                        : 'glass-pill text-slate-400 hover:text-slate-200'
                    }`}
                  >
                    {t.filterEnemy} ({analysis.redTeam.length})
                  </button>
                )}
              </div>
            )}

            {/* Horse Report Console (Vibrancy Glass Card) */}
            {analysis && analysis.hasData && (
              <div className="rounded-2xl glass-card border border-amber-500/25 p-3.5 space-y-2.5 shadow-xl backdrop-blur">
                <div className="flex flex-wrap items-center justify-between gap-2 text-xs">
                  <div className="font-bold text-amber-300 flex items-center gap-2">
                    <MessageSquare className="w-4 h-4 text-amber-400" />
                    <span>{t.reportTitle}</span>
                  </div>
                  <div className="flex flex-wrap items-center gap-1.5">
                    <div className="flex items-center p-0.5 rounded-lg bg-black/35 border border-white/10 text-[10px]">
                      {([
                        { id: 'teammates', label: t.reportModeTeammates },
                        { id: 'summary', label: t.reportModeSummary },
                        { id: 'streaks', label: t.reportModeStreaks },
                      ] as const).map((m) => (
                        <button
                          key={m.id}
                          onClick={() => setReportMode(m.id)}
                          className={`px-2 py-0.5 rounded-md font-semibold transition-all cursor-pointer ${
                            reportMode === m.id
                              ? 'bg-amber-500/25 text-amber-200 border border-amber-400/40'
                              : 'text-slate-400 hover:text-slate-200'
                          }`}
                        >
                          {m.label}
                        </button>
                      ))}
                    </div>
                    <button
                      onClick={handleSendChat}
                      disabled={isSendingChat}
                      title={t.sendChampSelect}
                      className="px-3 py-1 text-xs rounded-xl bg-amber-500/20 hover:bg-amber-500/30 text-amber-200 border border-amber-400/40 flex items-center gap-1.5 transition-all cursor-pointer font-medium active:scale-95 disabled:opacity-50"
                    >
                      <Send className="w-3.5 h-3.5 text-amber-300" />
                      <span>{isSendingChat ? t.sending : t.sendChampSelect}</span>
                    </button>
                    <button
                      onClick={handleCopyReport}
                      title={t.sendInGame}
                      className="px-3 py-1 text-xs rounded-xl glass-pill text-slate-200 flex items-center gap-1.5 transition-all cursor-pointer font-medium active:scale-95"
                    >
                      {copiedReport ? <Check className="w-3.5 h-3.5 text-emerald-400" /> : <Copy className="w-3.5 h-3.5 text-cyan-400" />}
                      <span>{copiedReport ? t.copied : t.sendInGame}</span>
                    </button>
                  </div>
                </div>

                <div className="relative">
                  <textarea
                    value={reportText}
                    onChange={(e) => setReportText(e.target.value)}
                    rows={3}
                    className="w-full bg-black/40 border border-white/[0.1] focus:border-amber-400/60 rounded-xl p-2.5 text-xs font-mono text-slate-200 focus:outline-none resize-none leading-relaxed transition-colors shadow-inner"
                    placeholder={t.reportPlaceholder}
                  />
                </div>

                <div className="flex items-center justify-between text-[11px] text-slate-400 px-0.5">
                  <span>{t.reportTip}</span>
                </div>

                {chatFeedback && (
                  <div className={`text-xs flex items-center gap-1.5 ${chatFeedback.type === 'success' ? 'text-emerald-400' : 'text-rose-400'}`}>
                    {chatFeedback.type === 'success' ? <CheckCircle2 className="w-3.5 h-3.5" /> : <AlertCircle className="w-3.5 h-3.5" />}
                    <span>{chatFeedback.msg}</span>
                  </div>
                )}
              </div>
            )}

            {/* Analysis Content */}
            {!analysis || !analysis.hasData ? (
              <div className="rounded-2xl glass-panel p-8 text-center space-y-2.5">
                <div className="w-12 h-12 rounded-2xl bg-cyan-500/10 border border-cyan-400/25 flex items-center justify-center mx-auto text-cyan-400 shadow-inner">
                  <Swords className="w-6 h-6" />
                </div>
                <div className="text-sm font-semibold text-slate-100">
                  {t.noActiveMatch}
                </div>
                <div className="text-xs text-slate-400 max-w-sm mx-auto leading-relaxed">
                  {t.noActiveMatchDesc}
                </div>
                {status.connected && (
                  <button
                    onClick={handleRefreshAnalysis}
                    className="mt-2 px-3.5 py-1.5 text-xs font-medium rounded-xl bg-cyan-500/15 border border-cyan-400/30 text-cyan-200 hover:bg-cyan-500/25 transition-all inline-flex items-center gap-1.5 cursor-pointer shadow-sm active:scale-95"
                  >
                    <RefreshCw className="w-3.5 h-3.5 text-cyan-400" />
                    <span>{t.tryDetect}</span>
                  </button>
                )}
              </div>
            ) : (
              <div className={teamFilter === 'all' && analysis.redTeam.length > 0 ? 'grid grid-cols-1 lg:grid-cols-2 gap-3' : 'space-y-2.5'}>
                {/* Blue Team List */}
                {(teamFilter === 'all' || teamFilter === 'blue') && (
                  <div className="space-y-2.5">
                    {teamFilter === 'all' && analysis.redTeam.length > 0 && (
                      <div className="text-xs font-bold text-cyan-300 px-0.5 flex items-center gap-2">
                        <span className="w-2 h-2 rounded-full bg-cyan-400 shadow-[0_0_8px_rgba(34,211,238,0.7)]"></span>
                        <span>{t.filterAlly} ({analysis.blueTeam.length})</span>
                      </div>
                    )}
                    {[...analysis.blueTeam]
                      .sort((a, b) => (b.isSelf ? 1 : 0) - (a.isSelf ? 1 : 0))
                      .map((p, i) => (
                        <PlayerHorseCard
                          key={`blue-${p.puuid || i}`}
                          player={p}
                          t={t}
                          onEditNote={(pl) =>
                            setEditingNote({
                              puuid: pl.puuid,
                              summonerName: pl.summonerName,
                              tag: pl.userTag || 'note',
                              note: pl.userNote || '',
                            })
                          }
                        />
                      ))}
                  </div>
                )}

                {/* Red Team List */}
                {(teamFilter === 'all' || teamFilter === 'red') && (
                  <div className="space-y-2.5">
                    {teamFilter === 'all' && analysis.redTeam.length > 0 && (
                      <div className="text-xs font-bold text-rose-300 px-0.5 flex items-center gap-2">
                        <span className="w-2 h-2 rounded-full bg-rose-400 shadow-[0_0_8px_rgba(251,113,133,0.7)]"></span>
                        <span>{t.filterEnemy} ({analysis.redTeam.length})</span>
                      </div>
                    )}
                    {analysis.redTeam.map((p, i) => (
                      <PlayerHorseCard
                        key={`red-${p.puuid || i}`}
                        player={p}
                        t={t}
                        onEditNote={(pl) =>
                          setEditingNote({
                            puuid: pl.puuid,
                            summonerName: pl.summonerName,
                            tag: pl.userTag || 'note',
                            note: pl.userNote || '',
                          })
                        }
                      />
                    ))}
                  </div>
                )}
              </div>
            )}

            {/* SQLite Player Watchlist / Pitfall Notebook */}
            <div className="rounded-2xl glass-panel p-3.5 space-y-2">
              <div className="flex items-center justify-between text-xs">
                <div className="font-bold text-slate-200 flex items-center gap-1.5">
                  <Tag className="w-3.5 h-3.5 text-cyan-400" />
                  <span>{t.notebookTitle}</span>
                  <span className="text-[10px] font-mono px-1.5 py-0.2 rounded bg-white/5 text-slate-400">
                    {playerNotes.length}
                  </span>
                </div>
              </div>
              {playerNotes.length === 0 ? (
                <div className="text-[11px] text-slate-400 py-1">{t.notebookEmpty}</div>
              ) : (
                <div className="grid grid-cols-1 sm:grid-cols-2 gap-2 max-h-40 overflow-y-auto pr-1">
                  {playerNotes.map((n) => (
                    <div
                      key={n.puuid}
                      className="flex items-center justify-between gap-2 px-2.5 py-1.5 rounded-xl surface-inset text-[11px]"
                    >
                      <div className="min-w-0 flex-1">
                        <div className="flex items-center gap-1.5">
                          <span className="font-semibold text-slate-100 truncate">{n.summonerName}</span>
                          <span className={`text-[9px] px-1.5 py-0.2 rounded font-bold shrink-0 ${
                            n.tag === 'carry'
                              ? 'bg-emerald-500/20 text-emerald-300'
                              : n.tag === 'troll' || n.tag === 'toxic' || n.tag === 'afk'
                              ? 'bg-rose-500/20 text-rose-300'
                              : 'bg-slate-500/20 text-slate-300'
                          }`}>
                            {n.tag === 'carry' ? t.noteTagCarry : n.tag === 'troll' ? t.noteTagTroll : n.tag === 'toxic' ? t.noteTagToxic : n.tag === 'afk' ? t.noteTagAfk : t.noteTagNote}
                          </span>
                        </div>
                        {n.note && <div className="text-[10px] text-slate-400 truncate mt-0.5">{n.note}</div>}
                      </div>
                      <button
                        onClick={() => handleDeletePlayerNote(n.puuid)}
                        title={t.noteDelete}
                        className="p-1 rounded-lg text-slate-400 hover:text-rose-300 hover:bg-rose-500/15 transition-colors cursor-pointer shrink-0"
                      >
                        <Trash2 className="w-3 h-3" />
                      </button>
                    </div>
                  ))}
                </div>
              )}
            </div>
          </div>
        )}

        {/* TAB 3: Player Search & Individual Rating */}
        {activeTab === 'search' && (
          <PlayerSearchView
            t={t}
            clientConnected={status.connected}
            currentSummoner={status.summoner}
            onViewAlgorithm={() => openSettings('algorithm')}
            autoLoadSelfToken={selfSearchToken}
          />
        )}

        {/* TAB: Apple Messages Style Friend Chat */}
        {activeTab === 'friends' && (
          <FriendsChatView
            lang={lang}
            clientConnected={status.connected}
            currentPhase={status.phase}
            chatEnabled={Boolean(config.friendChat?.enabled)}
            soundEnabled={config.friendChat?.soundEnabled !== false}
            onToggleChatEnabled={(enabled) => {
              updateConfig({
                friendChat: {
                  ...(config.friendChat || defaultFriendChatConfig),
                  enabled,
                },
              });
              if (!enabled) {
                setUnreadByPid({});
              } else if (status.connected) {
                WailsBridge.getFriends().then(setFriends);
              }
            }}
            onToggleSoundEnabled={(soundEnabled) =>
              updateConfig({
                friendChat: {
                  ...(config.friendChat || defaultFriendChatConfig),
                  soundEnabled,
                },
              })
            }
            friends={friends}
            unreadByPid={unreadByPid}
            selectedPid={selectedFriendPid}
            onSelectFriend={handleSelectFriend}
            onRefreshFriends={() => WailsBridge.getFriends().then(setFriends)}
            reportText={reportText}
          />
        )}

        {/* TAB 5: Desktop Companion (Health, Wellness & Bedtime Guard) */}
        {activeTab === 'companion' && (
          <div className="space-y-5">
            {/* 1. System & Network Pre-Queue Health Check */}
            <section className="space-y-2.5">
              <div className="flex items-center justify-between px-1">
                <span className="text-[11px] font-semibold uppercase tracking-wider text-slate-400">
                  {lang === 'en' ? 'Network & System Health' : '开排前网络与系统体检'}
                </span>
                <button
                  onClick={handleRefreshSystemHealth}
                  disabled={isCheckingHealth}
                  className="text-[11px] text-slate-300 hover:text-white flex items-center gap-1.5 px-2.5 py-1 rounded-lg bg-white/[0.06] hover:bg-white/[0.12] border border-[var(--theme-border)] transition-colors cursor-pointer disabled:opacity-50"
                >
                  <RefreshCw className={`w-3 h-3 ${isCheckingHealth ? 'animate-spin' : ''}`} />
                  <span>{lang === 'en' ? 'Check Now' : '重新体检'}</span>
                </button>
              </div>

              <div className="grid grid-cols-1 sm:grid-cols-3 gap-3">
                {/* CPU */}
                <div className="apple-group p-4 space-y-2">
                  <div className="flex items-center justify-between text-xs text-slate-400">
                    <span className="flex items-center gap-1.5">
                      <Cpu className="w-3.5 h-3.5 text-[var(--theme-primary)]" />
                      <span>CPU</span>
                    </span>
                    <span className="font-mono font-semibold text-white">
                      {sysHealth ? `${sysHealth.cpuPercent.toFixed(1)}%` : '--'}
                    </span>
                  </div>
                  <div className="w-full h-1.5 rounded-full bg-white/10 overflow-hidden">
                    <div
                      className={`h-full rounded-full transition-all duration-300 ${
                        (sysHealth?.cpuPercent ?? 0) > 80 ? 'bg-rose-400' : 'bg-[var(--theme-primary)]'
                      }`}
                      style={{ width: `${Math.min(100, sysHealth?.cpuPercent ?? 0)}%` }}
                    />
                  </div>
                </div>

                {/* Memory */}
                <div className="apple-group p-4 space-y-2">
                  <div className="flex items-center justify-between text-xs text-slate-400">
                    <span>{lang === 'en' ? 'Memory' : '内存占用'}</span>
                    <span className="font-mono font-semibold text-white">
                      {sysHealth ? `${sysHealth.memPercent}%` : '--'}
                    </span>
                  </div>
                  <div className="w-full h-1.5 rounded-full bg-white/10 overflow-hidden">
                    <div
                      className={`h-full rounded-full transition-all duration-300 ${
                        (sysHealth?.memPercent ?? 0) > 85 ? 'bg-amber-400' : 'bg-[#30d158]'
                      }`}
                      style={{ width: `${Math.min(100, sysHealth?.memPercent ?? 0)}%` }}
                    />
                  </div>
                  <div className="text-[10px] font-mono text-slate-400">
                    {sysHealth ? `${sysHealth.memUsedGb} / ${sysHealth.memTotalGb} GB` : '--'}
                  </div>
                </div>

                {/* Network Ping */}
                <div className="apple-group p-4 space-y-1.5">
                  <div className="flex items-center justify-between text-xs text-slate-400">
                    <span className="flex items-center gap-1.5">
                      <Wifi className="w-3.5 h-3.5 text-[#30d158]" />
                      <span>{lang === 'en' ? 'Network' : '网络延迟'}</span>
                    </span>
                    <span
                      className={`text-[10px] px-1.5 py-0.5 rounded font-semibold ${
                        sysHealth?.networkStatus === 'excellent'
                          ? 'bg-emerald-500/20 text-emerald-300'
                          : sysHealth?.networkStatus === 'good'
                          ? 'bg-sky-500/20 text-sky-300'
                          : sysHealth?.networkStatus === 'unstable'
                          ? 'bg-amber-500/20 text-amber-300'
                          : 'bg-rose-500/20 text-rose-300'
                      }`}
                    >
                      {sysHealth?.networkStatus === 'excellent'
                        ? (lang === 'en' ? 'Excellent' : '极佳')
                        : sysHealth?.networkStatus === 'good'
                        ? (lang === 'en' ? 'Good' : '良好')
                        : sysHealth?.networkStatus === 'unstable'
                        ? (lang === 'en' ? 'Unstable' : '有波动')
                        : (lang === 'en' ? 'Offline' : '检测中/离线')}
                    </span>
                  </div>
                  <div className="text-[15px] font-mono font-bold text-white">
                    {sysHealth && sysHealth.pingMs > 0 ? `${sysHealth.pingMs} ms` : '--'}
                    {sysHealth && sysHealth.pingMs > 0 && (
                      <span className="text-[11px] font-normal text-slate-400 ml-1.5">
                        ±{sysHealth.jitterMs}ms
                      </span>
                    )}
                  </div>
                  <div className="text-[10px] text-slate-500 truncate font-mono">
                    {sysHealth?.probeTarget || 'AliDNS / DNSPod'}
                  </div>
                </div>
              </div>
            </section>

            {/* 2. Game-Aware Eye Care & Break Reminder */}
            <section className="space-y-2.5">
              <div className="px-1 text-[11px] font-semibold uppercase tracking-wider text-slate-400">
                {lang === 'en' ? 'Game-Aware Break & Eye Care' : '游戏感知型护眼 / 喝水提醒'}
              </div>
              <div className="apple-group">
                <div className="apple-group-row flex items-center justify-between gap-4">
                  <div className="flex items-center gap-3 min-w-0">
                    <div className="w-8 h-8 rounded-lg bg-[#30d158]/15 text-[#30d158] flex items-center justify-center shrink-0">
                      <Heart className="w-4 h-4" />
                    </div>
                    <div className="min-w-0">
                      <div className="text-[13px] font-medium text-white">
                        {lang === 'en' ? 'Gentle Break Reminder (Silent In-Game)' : '久坐喝水护眼提醒（对局中绝不打扰）'}
                      </div>
                      <div className="text-[11px] text-slate-400 mt-0.5">
                        {lang === 'en'
                          ? `Active session: ${elapsedBreakMins} min. Queues silently during matches and reminds you after.`
                          : `本次已连续使用 ${elapsedBreakMins} 分钟；打团期间完全静默，对局结束后温柔提醒`}
                      </div>
                    </div>
                  </div>
                  <button
                    onClick={() =>
                      updateConfig({
                        wellness: {
                          ...(config.wellness || defaultWellnessConfig),
                          breakReminderEnabled: !config.wellness?.breakReminderEnabled,
                        },
                      })
                    }
                    className={`relative inline-flex h-[24px] w-[42px] shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors duration-200 ease-out focus:outline-none ${
                      config.wellness?.breakReminderEnabled ? 'bg-[#30d158]' : 'bg-white/15'
                    }`}
                  >
                    <span
                      className={`pointer-events-none inline-block h-[20px] w-[20px] transform rounded-full bg-white shadow-sm transition-transform duration-200 ease-[cubic-bezier(0.22,1,0.36,1)] ${
                        config.wellness?.breakReminderEnabled ? 'translate-x-[18px]' : 'translate-x-0'
                      }`}
                    />
                  </button>
                </div>

                <div className="apple-group-row flex flex-wrap items-center justify-between gap-3">
                  <span className="text-xs text-slate-300">
                    {lang === 'en' ? 'Reminder Interval' : '提醒间隔'}
                  </span>
                  <div className="flex items-center gap-1 apple-segmented text-[11px]">
                    {[30, 45, 60, 90, 120].map((m) => (
                      <button
                        key={m}
                        onClick={() =>
                          updateConfig({
                            wellness: {
                              ...(config.wellness || defaultWellnessConfig),
                              breakIntervalMinutes: m,
                            },
                          })
                        }
                        className={`px-2.5 py-1 rounded-lg font-mono font-medium cursor-pointer transition-all ${
                          (config.wellness?.breakIntervalMinutes ?? 60) === m
                            ? 'bg-[var(--theme-primary)] text-white'
                            : 'text-slate-400 hover:text-white'
                        }`}
                      >
                        {m}{lang === 'en' ? 'm' : '分'}
                      </button>
                    ))}
                  </div>
                </div>
              </div>
            </section>

            {/* 3. Bedtime Guard & Post-Match Auto-Shutdown */}
            <section className="space-y-2.5">
              <div className="px-1 text-[11px] font-semibold uppercase tracking-wider text-slate-400">
                {lang === 'en' ? 'Bedtime Guard & Post-Match Shutdown' : '防熬夜守护 & 赛后自动关机'}
              </div>
              <div className="apple-group">
                <div className="apple-group-row flex items-center justify-between gap-4">
                  <div className="flex items-center gap-3 min-w-0">
                    <div className="w-8 h-8 rounded-lg bg-indigo-500/15 text-indigo-300 flex items-center justify-center shrink-0">
                      <Moon className="w-4 h-4" />
                    </div>
                    <div className="min-w-0">
                      <div className="text-[13px] font-medium text-white">
                        {lang === 'en' ? 'Bedtime & Max-Games Guard' : '防熬夜守护（到点 / 满局自动暂停排队）'}
                      </div>
                      <div className="text-[11px] text-slate-400 mt-0.5">
                        {lang === 'en'
                          ? 'Automatically pauses Smart Queue past bedtime or after your nightly game cap.'
                          : '超过设定睡觉时间或达到今晚最大对局数时，自动暂停智能排队并提醒早睡'}
                      </div>
                    </div>
                  </div>
                  <button
                    onClick={() =>
                      updateConfig({
                        wellness: {
                          ...(config.wellness || defaultWellnessConfig),
                          bedtimeEnabled: !config.wellness?.bedtimeEnabled,
                        },
                      })
                    }
                    className={`relative inline-flex h-[24px] w-[42px] shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors duration-200 ease-out focus:outline-none ${
                      config.wellness?.bedtimeEnabled ? 'bg-[#30d158]' : 'bg-white/15'
                    }`}
                  >
                    <span
                      className={`pointer-events-none inline-block h-[20px] w-[20px] transform rounded-full bg-white shadow-sm transition-transform duration-200 ease-[cubic-bezier(0.22,1,0.36,1)] ${
                        config.wellness?.bedtimeEnabled ? 'translate-x-[18px]' : 'translate-x-0'
                      }`}
                    />
                  </button>
                </div>

                {config.wellness?.bedtimeEnabled && (
                  <div className="apple-group-row space-y-3">
                    <div className="flex flex-wrap items-center justify-between gap-2">
                      <span className="text-xs text-slate-300">
                        {lang === 'en' ? 'Latest Bedtime' : '最晚睡觉时间'}
                      </span>
                      <div className="flex flex-wrap items-center gap-1 apple-segmented text-[11px]">
                        {[
                          { h: 22, m: 30, label: '22:30' },
                          { h: 23, m: 0, label: '23:00' },
                          { h: 23, m: 30, label: '23:30' },
                          { h: 0, m: 0, label: '00:00' },
                          { h: 0, m: 30, label: '00:30' },
                          { h: 1, m: 0, label: '01:00' },
                          { h: 2, m: 0, label: '02:00' },
                          { h: 3, m: 0, label: '03:00' },
                          { h: 4, m: 0, label: '04:00' },
                        ].map((opt) => {
                          const active =
                            (config.wellness?.bedtimeHour ?? 0) === opt.h &&
                            (config.wellness?.bedtimeMinute ?? 30) === opt.m;
                          return (
                            <button
                              key={opt.label}
                              onClick={() =>
                                updateConfig({
                                  wellness: {
                                    ...(config.wellness || defaultWellnessConfig),
                                    bedtimeHour: opt.h,
                                    bedtimeMinute: opt.m,
                                  },
                                })
                              }
                              className={`px-2 py-1 rounded-lg font-mono font-medium cursor-pointer transition-all ${
                                active ? 'bg-[var(--theme-primary)] text-white' : 'text-slate-400 hover:text-white'
                              }`}
                            >
                              {opt.label}
                            </button>
                          );
                        })}
                      </div>
                    </div>

                    <div className="flex flex-wrap items-center justify-between gap-2">
                      <span className="text-xs text-slate-300">
                        {lang === 'en' ? 'Max Games Today' : '今晚最多对局数'}
                      </span>
                      <div className="flex items-center gap-1 apple-segmented text-[11px]">
                        {[0, 1, 2, 3, 5].map((cnt) => (
                          <button
                            key={cnt}
                            onClick={() =>
                              updateConfig({
                                wellness: {
                                  ...(config.wellness || defaultWellnessConfig),
                                  maxGamesTonight: cnt,
                                },
                              })
                            }
                            className={`px-2.5 py-1 rounded-lg font-medium cursor-pointer transition-all ${
                              (config.wellness?.maxGamesTonight ?? 0) === cnt
                                ? 'bg-[var(--theme-primary)] text-white'
                                : 'text-slate-400 hover:text-white'
                            }`}
                          >
                            {cnt === 0 ? (lang === 'en' ? 'Any' : '不限') : `${cnt}${lang === 'en' ? '' : '局'}`}
                          </button>
                        ))}
                      </div>
                    </div>
                  </div>
                )}

                <div className="apple-group-row flex items-center justify-between gap-4">
                  <div className="flex items-center gap-3 min-w-0">
                    <div className="w-8 h-8 rounded-lg bg-rose-500/15 text-rose-400 flex items-center justify-center shrink-0">
                      <Power className="w-4 h-4" />
                    </div>
                    <div className="min-w-0">
                      <div className="text-[13px] font-medium text-white">
                        {lang === 'en' ? 'Auto-Shutdown After Current Match (One-Shot)' : '打完这把自动关机（单次生效 · 60秒可取消）'}
                      </div>
                      <div className="text-[11px] text-slate-400 mt-0.5">
                        {lang === 'en'
                          ? 'Triggers a cancellable 60s Windows shutdown when the current match ends, then resets automatically.'
                          : '对局结束进入结算时触发 60 秒倒计时关机并自动复位开关，随时可一键取消'}
                      </div>
                    </div>
                  </div>
                  <button
                    onClick={() =>
                      updateConfig({
                        wellness: {
                          ...(config.wellness || defaultWellnessConfig),
                          autoShutdownAfterMatch: !config.wellness?.autoShutdownAfterMatch,
                        },
                      })
                    }
                    className={`relative inline-flex h-[24px] w-[42px] shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors duration-200 ease-out focus:outline-none ${
                      config.wellness?.autoShutdownAfterMatch ? 'bg-rose-500' : 'bg-white/15'
                    }`}
                  >
                    <span
                      className={`pointer-events-none inline-block h-[20px] w-[20px] transform rounded-full bg-white shadow-sm transition-transform duration-200 ease-[cubic-bezier(0.22,1,0.36,1)] ${
                        config.wellness?.autoShutdownAfterMatch ? 'translate-x-[18px]' : 'translate-x-0'
                      }`}
                    />
                  </button>
                </div>
              </div>
            </section>
          </div>
        )}
          </div>
        </div>

        {/* Minimal Footer */}
        <footer className="h-7 px-5 border-t border-[var(--theme-border)] flex items-center justify-between text-[10px] text-slate-500 shrink-0">
          <div className="flex items-center gap-1.5">
            <span className="w-1.5 h-1.5 rounded-full bg-[#30d158]" />
            <span>{t.backgroundActive}</span>
          </div>
          <div className="font-mono">{t.footerBrand.replace('{version}', appVersion)}</div>
        </footer>
      </div>

      {/* Settings & Control Center Modal */}
      <SettingsModal
        isOpen={showSettingsModal}
        onClose={() => setShowSettingsModal(false)}
        initialTab={settingsTab}
        t={t}
        lang={lang}
        appVersion={appVersion}
        config={config}
        status={status}
        onUpdateConfig={updateConfig}
        onChangeLang={(nextLang) => {
          setLang(nextLang);
          localStorage.setItem('lol_helper_lang', nextLang);
        }}
        onSimulateDeath={(sec) => {
          const testInfo: DeathInfo = {
            isDead: true,
            respawnTimer: sec,
            championName: 'Aatrox',
            summonerName: lang === 'en' ? 'Test Player' : '测试玩家',
            isTest: true,
          };
          setDeathInfo(testInfo);
          WailsBridge.triggerTestDeath(sec);
        }}
        updateInfo={updateInfo}
        isCheckingUpdate={isCheckingUpdate}
        isUpdating={isUpdating}
        updateProgress={updateProgress}
        onCheckUpdate={() => handleCheckUpdate(true)}
        onStartUpdate={handleStartUpdate}
      />

      {/* Player Note / Pitfall Modal */}
      {editingNote && (
        <div
          className="fixed inset-0 z-50 bg-black/60 backdrop-blur-sm flex items-center justify-center p-4"
          onClick={() => setEditingNote(null)}
        >
          <div
            className="w-full max-w-md rounded-2xl bg-[var(--theme-dropdown-bg)] border border-[var(--theme-border-highlight)] p-4 shadow-2xl space-y-3"
            onClick={(e) => e.stopPropagation()}
          >
            <div className="flex items-center justify-between">
              <div className="text-xs font-bold text-white flex items-center gap-1.5">
                <Tag className="w-4 h-4 text-cyan-400" />
                <span>{t.noteModalTitle}</span>
                <span className="text-cyan-300 font-mono">· {editingNote.summonerName}</span>
              </div>
              <button
                onClick={() => setEditingNote(null)}
                className="p-1 rounded-lg text-slate-400 hover:text-white cursor-pointer"
              >
                <X className="w-4 h-4" />
              </button>
            </div>

            <div className="flex flex-wrap gap-1.5">
              {([
                { key: 'carry', label: t.noteTagCarry, cls: 'bg-emerald-500/20 text-emerald-300 border-emerald-400/40' },
                { key: 'troll', label: t.noteTagTroll, cls: 'bg-rose-500/20 text-rose-300 border-rose-400/40' },
                { key: 'toxic', label: t.noteTagToxic, cls: 'bg-orange-500/20 text-orange-300 border-orange-400/40' },
                { key: 'afk', label: t.noteTagAfk, cls: 'bg-amber-500/20 text-amber-300 border-amber-400/40' },
                { key: 'note', label: t.noteTagNote, cls: 'bg-slate-500/20 text-slate-200 border-slate-400/40' },
              ] as const).map((item) => (
                <button
                  key={item.key}
                  onClick={() => setEditingNote({ ...editingNote, tag: item.key })}
                  className={`px-2.5 py-1 rounded-lg text-[11px] font-bold border transition-all cursor-pointer ${
                    editingNote.tag === item.key
                      ? item.cls + ' ring-1 ring-white/30'
                      : 'bg-black/25 text-slate-400 border-white/10 hover:text-slate-200'
                  }`}
                >
                  {item.label}
                </button>
              ))}
            </div>

            <textarea
              value={editingNote.note}
              onChange={(e) => setEditingNote({ ...editingNote, note: e.target.value })}
              rows={3}
              placeholder={t.notePlaceholder}
              className="w-full rounded-xl bg-black/35 border border-white/10 focus:border-cyan-400/50 p-2.5 text-xs text-slate-100 focus:outline-none resize-none"
            />

            <div className="flex items-center justify-between pt-1">
              <button
                onClick={() => handleDeletePlayerNote(editingNote.puuid)}
                className="px-3 py-1.5 rounded-xl bg-rose-500/15 hover:bg-rose-500/25 text-rose-300 border border-rose-500/30 text-xs font-semibold cursor-pointer"
              >
                {t.noteDelete}
              </button>
              <button
                onClick={handleSavePlayerNote}
                className="px-4 py-1.5 rounded-xl bg-cyan-500/25 hover:bg-cyan-500/35 text-cyan-100 border border-cyan-400/50 text-xs font-bold cursor-pointer"
              >
                {t.noteSave}
              </button>
            </div>
          </div>
        </div>
      )}

      {/* Death Video Overlay (Triggered on In-game Death or Simulation Test) */}
      {deathInfo && (config.deathVideo?.enabled || deathInfo.isTest) && (
        <DeathVideoOverlay
          deathInfo={deathInfo}
          config={config.deathVideo}
          activePlatformKey={activePlatformKey}
          lang={lang}
          onClose={() => setDeathInfo(null)}
          onUpdateFolder={(folder) =>
            updateConfig({ deathVideo: { ...config.deathVideo, localFolder: folder } })
          }
        />
      )}

      {/* Floating Toast Notification (Rendered on top of all modals) */}
      {updateToast && (
        <div className="fixed top-6 left-1/2 -translate-x-1/2 z-[9999] px-4 py-2 rounded-full bg-[#091428]/95 border-2 border-[#c89b3c] shadow-2xl text-xs flex items-center gap-2 backdrop-blur pointer-events-none animate-in fade-in slide-in-from-top-3 duration-200">
          {updateToast.type === 'success' ? (
            <CheckCircle2 className="w-4 h-4 text-emerald-400 shrink-0" />
          ) : updateToast.type === 'warn' ? (
            <AlertCircle className="w-4 h-4 text-amber-400 shrink-0" />
          ) : (
            <Loader2 className="w-4 h-4 text-[#0ac8b9] animate-spin shrink-0" />
          )}
          <span className="text-[#f0e6d2] font-medium">{updateToast.msg}</span>
        </div>
      )}
    </div>
  );
}

// Single Player Horse Card Component
function PlayerHorseCard({
  player,
  t,
  onEditNote,
}: {
  player: PlayerAnalysis;
  t: typeof translations.zh;
  onEditNote?: (player: PlayerAnalysis) => void;
}) {
  const [copiedSingle, setCopiedSingle] = useState(false);
  const tier = player.horseTier;

  const handleCopySingle = () => {
    const cleanName = (player.summonerName || '').split('#')[0] || t.unknownPlayer;
    const rankStr = [player.horseRank, player.horseName].filter(Boolean).join('·');
    const txt = `${cleanName}(${rankStr} ${(player.winRate ?? 0).toFixed(0)}%胜 ${(player.kda ?? 0).toFixed(1)}KDA)${player.horseTag ? ' ' + player.horseTag : ''}`;
    navigator.clipboard.writeText(txt).then(() => {
      setCopiedSingle(true);
      setTimeout(() => setCopiedSingle(false), 1800);
    });
  };

  // 6-Tier Visual Theme Configuration with Vibrancy Tonal Badges
  let badgeBg = 'bg-cyan-500/15 border-cyan-400/40 text-cyan-300';
  let tierIcon = '🛡️';
  let tierDisplay = player.horseRank ? `${player.horseRank} · ${player.horseName}` : 'A 中等 · 中流砥柱';

  if (tier === 's_plus') {
    badgeBg = 'bg-amber-500/20 border-amber-400/50 text-amber-200';
    tierIcon = '👑';
    tierDisplay = player.horseRank ? `${player.horseRank} · ${player.horseName}` : 'S+ 特等 · 降维通天代';
  } else if (tier === 's' || tier === 'top') {
    badgeBg = 'bg-emerald-500/18 border-emerald-400/40 text-emerald-300';
    tierIcon = '⚔️';
    tierDisplay = player.horseRank ? `${player.horseRank} · ${player.horseName}` : 'S 上等 · 全场掌舵者';
  } else if (tier === 'a' || tier === 'mid') {
    badgeBg = 'bg-sky-500/18 border-sky-400/40 text-sky-200';
    tierIcon = '🛡️';
    tierDisplay = player.horseRank ? `${player.horseRank} · ${player.horseName}` : 'A 中等 · 中流砥柱';
  } else if (tier === 'b') {
    badgeBg = 'bg-slate-500/18 border-slate-400/35 text-slate-300';
    tierIcon = '⚠️';
    tierDisplay = player.horseRank ? `${player.horseRank} · ${player.horseName}` : 'B 次等 · 状态摇摆者';
  } else if (tier === 'c' || tier === 'bottom') {
    badgeBg = 'bg-orange-500/18 border-orange-400/40 text-orange-300';
    tierIcon = '🚨';
    tierDisplay = player.horseRank ? `${player.horseRank} · ${player.horseName}` : 'C 下等 · 红温突破口';
  } else if (tier === 'd') {
    badgeBg = 'bg-rose-500/20 border-rose-500/45 text-rose-300';
    tierIcon = '🐮';
    tierDisplay = player.horseRank ? `${player.horseRank} · ${player.horseName}` : 'D 劣等 · 下水道纯牛马';
  }

  const winRateNum = player.winRate ?? 0;
  const avgKillsNum = player.avgKills ?? 0;
  const avgDeathsNum = player.avgDeaths ?? 0;
  const avgAssistsNum = player.avgAssists ?? 0;
  const kdaNum = player.kda ?? 0;
  const avgKpNum = player.avgKp ?? (avgKillsNum + avgAssistsNum);

  const avgDmgK = player.avgDamage ? (player.avgDamage / 1000).toFixed(1) : '0';
  const avgTankK = player.avgDamageTaken ? (player.avgDamageTaken / 1000).toFixed(1) : '0';
  const dmgShare = player.damageShare !== undefined ? player.damageShare.toFixed(0) : '20';
  const tankShare = player.damageTakenShare !== undefined ? player.damageTakenShare.toFixed(0) : '20';
  const guardianPct = player.guardianRatio !== undefined ? `${player.guardianRatio.toFixed(0)}%` : '0%';

  return (
    <div
      className={`rounded-2xl glass-card p-3 transition-all duration-200 ${
        player.team === 'blue'
          ? 'border-cyan-500/30 hover:border-cyan-400/50 hover:shadow-[0_8px_24px_rgba(34,211,238,0.18)]'
          : 'border-rose-500/30 hover:border-rose-400/50 hover:shadow-[0_8px_24px_rgba(251,113,133,0.18)]'
      }`}
    >
      {/* Header: Name, Rank, 6-Tier Rating Badge */}
      <div className="flex items-center justify-between mb-2">
        <div className="flex items-center gap-1.5 overflow-hidden">
          <span
            className={`text-[10px] px-1.5 py-0.5 rounded-md font-bold uppercase tracking-wider ${
              player.team === 'blue' ? 'bg-cyan-500/20 text-cyan-300 border border-cyan-400/30' : 'bg-rose-500/20 text-rose-300 border border-rose-500/30'
            }`}
          >
            {player.team === 'blue' ? t.allyBadge : t.enemyBadge}
          </span>
          {player.isSelf && (
            <span className="text-[10px] px-1.5 py-0.5 rounded-md font-bold bg-amber-500/20 text-amber-300 border border-amber-400/40 shrink-0 shadow-[0_0_8px_rgba(251,191,36,0.2)]">
              {t.selfBadge}
            </span>
          )}
          <span className="text-xs font-semibold text-slate-100 truncate max-w-[150px] sm:max-w-[200px] md:max-w-xs flex items-baseline" title={player.summonerName}>
            {player.summonerName && player.summonerName !== '未知玩家' ? (
              player.summonerName.includes('#') ? (
                <>
                  <span className="truncate">{player.summonerName.split('#')[0]}</span>
                  <span className="text-[10px] text-slate-400 font-mono font-normal ml-0.5 shrink-0">
                    #{player.summonerName.split('#')[1]}
                  </span>
                </>
              ) : (
                player.summonerName
              )
            ) : (
              t.unknownPlayer
            )}
          </span>
          <span className="text-[10px] text-slate-300 font-mono truncate max-w-[90px] px-1.5 py-0.5 rounded glass-pill">
            {player.rankTier}
          </span>
          {player.premadeGroup && (player.premadeSize ?? 0) >= 2 && (
            <span className="text-[10px] px-1.5 py-0.5 rounded-md font-bold bg-indigo-500/20 text-indigo-200 border border-indigo-400/40 shrink-0">
              {t.premadeSquadBadge
                .replace('{group}', player.premadeGroup)
                .replace('{size}', String(player.premadeSize))}
            </span>
          )}
        </div>

        {/* Right Actions + 6-Tier Unified Badge */}
        <div className="flex items-center gap-1.5 shrink-0">
          <button
            onClick={handleCopySingle}
            title={copiedSingle ? t.copiedSinglePlayer : t.copySinglePlayer}
            className="p-1 rounded-lg glass-pill text-slate-300 hover:text-cyan-300 transition-colors cursor-pointer"
          >
            {copiedSingle ? <Check className="w-3 h-3 text-emerald-400" /> : <Copy className="w-3 h-3" />}
          </button>
          {onEditNote && player.puuid && (
            <button
              onClick={() => onEditNote(player)}
              title={player.userTag ? t.noteBtnEdit : t.noteBtnAdd}
              className={`px-1.5 py-0.5 rounded-lg border text-[10px] font-semibold flex items-center gap-1 transition-colors cursor-pointer ${
                player.userTag
                  ? 'bg-amber-500/20 border-amber-400/40 text-amber-200'
                  : 'glass-pill text-slate-300 hover:text-white'
              }`}
            >
              <Tag className="w-2.5 h-2.5" />
              <span>{player.userTag ? t.noteBtnEdit : t.noteBtnAdd}</span>
            </button>
          )}
          <div
            className={`px-2.5 py-1 rounded-full border text-[11px] font-bold flex items-center gap-1.5 shrink-0 transition-transform ${badgeBg}`}
          >
            <span>{tierIcon}</span>
            <span>{tierDisplay}</span>
            {player.score !== undefined && (
              <span className="text-[10px] font-mono opacity-85 ml-0.5 font-semibold">({player.score})</span>
            )}
          </div>
        </div>
      </div>

      {/* Saved SQLite User Note / Pitfall Warning Strip */}
      {(player.userTag || player.userNote) && (
        <div className={`mb-2 px-2.5 py-1 rounded-xl border text-[11px] flex items-center justify-between gap-2 ${
          player.userTag === 'carry'
            ? 'bg-emerald-500/15 border-emerald-400/35 text-emerald-200'
            : player.userTag === 'troll' || player.userTag === 'toxic' || player.userTag === 'afk'
            ? 'bg-rose-500/15 border-rose-400/40 text-rose-200'
            : 'bg-slate-500/15 border-slate-400/30 text-slate-200'
        }`}>
          <span className="font-bold shrink-0">
            {player.userTag === 'carry'
              ? t.noteTagCarry
              : player.userTag === 'troll'
              ? t.noteTagTroll
              : player.userTag === 'toxic'
              ? t.noteTagToxic
              : player.userTag === 'afk'
              ? t.noteTagAfk
              : t.noteTagNote}
          </span>
          {player.userNote && <span className="truncate opacity-90">{player.userNote}</span>}
        </div>
      )}

      {/* Row 1: 近N场胜率 & KDA & 参团贡献 */}
      <div className="grid grid-cols-3 gap-1.5 bg-black/40 rounded-xl p-2 text-[11px] mb-1.5 border border-white/[0.06]">
        <div>
          <div className="text-[10px] text-slate-400">
            {t.recentWr.replace('{count}', String(player.totalGames || 20))}
          </div>
          <div
            className={`font-mono font-bold text-xs mt-0.5 ${
              winRateNum >= 65 ? 'text-amber-300' : winRateNum >= 50 ? 'text-emerald-400' : winRateNum <= 35 ? 'text-rose-400' : 'text-slate-200'
            }`}
          >
            {winRateNum.toFixed(0)}%{' '}
            <span className="text-[10px] font-normal text-slate-400">
              ({t.winLoss.replace('{wins}', String(player.wins || 0)).replace('{losses}', String(player.losses || 0))})
            </span>
          </div>
        </div>
        <div>
          <div className="text-[10px] text-slate-400">{t.avgKda}</div>
          <div className="font-mono text-slate-200 text-xs mt-0.5">
            {avgKillsNum.toFixed(1)} / {avgDeathsNum.toFixed(1)} / {avgAssistsNum.toFixed(1)}
          </div>
        </div>
        <div>
          <div className="text-[10px] text-slate-400">{t.avgKp}</div>
          <div className="font-mono font-bold text-cyan-300 text-xs mt-0.5">
            {avgKpNum.toFixed(1)}
            <span className="text-[9px] font-normal text-slate-400 ml-1">
              ({t.kdaRatio} {kdaNum.toFixed(1)})
            </span>
          </div>
        </div>
      </div>

      {/* Row 2: 核心战术占比排 (输出占比 & 承伤占比 & 守护者出装) */}
      <div className="grid grid-cols-3 gap-1.5 bg-black/25 rounded-lg px-2 py-1.5 text-[10px] mb-2 border border-white/[0.04] font-mono">
        <div className="flex items-center gap-1">
          <span className="text-slate-400">{t.noData === 'No Data' ? '💥DMG:' : '💥输出:'}</span>
          <span className="font-bold text-amber-300">{avgDmgK}k</span>
          <span className="text-[9px] text-slate-500">({dmgShare}%)</span>
        </div>
        <div className="flex items-center gap-1">
          <span className="text-slate-400">{t.noData === 'No Data' ? '🛡️Tank:' : '🛡️承伤:'}</span>
          <span className="font-bold text-cyan-300">{avgTankK}k</span>
          <span className="text-[9px] text-slate-500">({tankShare}%)</span>
        </div>
        <div className="flex items-center gap-1 truncate">
          <span className="text-slate-400">{t.noData === 'No Data' ? '🎒Guard:' : '🎒守护者:'}</span>
          <span className={`font-semibold ${player.guardianRatio && player.guardianRatio >= 25 ? 'text-emerald-400' : 'text-slate-400'}`}>
            {guardianPct}
          </span>
        </div>
      </div>

      {/* Row 3: Top Champions & Highlights Tags */}
      <div className="flex items-center justify-between text-[10px]">
        <div className="flex items-center gap-1 overflow-hidden">
          <span className="text-slate-400 shrink-0">{t.oftenPlays}</span>
          {player.topChampions && player.topChampions.length > 0 ? (
            player.topChampions.map((c, i) => (
              <span
                key={i}
                className="px-2 py-0.5 rounded-md glass-pill text-slate-300 truncate max-w-[95px] font-medium"
              >
                {c.championName} ({c.games}{t.noData === 'No Data' ? 'G' : '把'} {(c.winRate ?? 0).toFixed(0)}%)
              </span>
            ))
          ) : (
            <span className="text-slate-500">{t.noData}</span>
          )}
        </div>

        <div className="flex items-center gap-1 shrink-0">
          {player.tags &&
            player.tags.map((tagItem, i) => (
              <span
                key={i}
                className={`px-2 py-0.5 rounded-md border font-semibold flex items-center gap-0.5 ${
                  tagItem.includes('五杀') || tagItem.includes('🔥')
                    ? 'bg-amber-500/20 text-amber-300 border-amber-500/40 shadow-[0_0_6px_rgba(251,191,36,0.2)]'
                    : tagItem.includes('⚠️')
                    ? 'bg-rose-500/20 text-rose-300 border-rose-500/40'
                    : 'bg-cyan-500/15 text-cyan-300 border-cyan-400/30'
                }`}
              >
                {tagItem}
              </span>
            ))}
        </div>
      </div>
    </div>
  );
}
