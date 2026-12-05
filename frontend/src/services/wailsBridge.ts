export interface AlgorithmConfig {
  customWeightsEnabled: boolean;
  damageWeight: number;    // 01 输出压制 (默认 22)
  tankWeight: number;      // 02 承伤抗压 (默认 14)
  healWeight: number;      // 03 治疗护盾 (默认 8)
  kdaWeight: number;       // 04 参团/KDA (默认 14)
  winRateWeight: number;   // 05 胜率基石 (默认 16)
  streakWeight: number;    // 06 连胜/连败心态 (默认 12)
  guardianWeight: number;  // 07 出装理解 (默认 6)
  rankTierWeight: number;  // 08 排位段位 (默认 4)
  highlightWeight: number; // 09 高光爆发与拆塔 (默认 4)
  strictTiltPenalty: boolean; // 连败熔断降级 (默认 true)
}

export interface VideoPlatform {
  id: number;
  key: string;
  name: string;
  url: string;
  windowWidth: number;
  windowHeight: number;
  profileDir: string;
  isActive: boolean;
  createdAt?: string;
  updatedAt?: string;
}

export interface VideoHistory {
  id: number;
  platformKey: string;
  triggerType: string;
  championName: string;
  durationSec: number;
  createdAt: string;
}

export interface DeathVideoConfig {
  enabled: boolean;
  source: 'local' | 'douyin';
  localFolder: string;
  volume: number; // 0-100
  autoCloseOnRespawn: boolean;
  showCountdown: boolean;
  minRespawnSeconds: number;
}

export interface AramBenchConfig {
  enabled: boolean;
  autoSwap: boolean;
  favoriteChampions: number[];
}

export interface TiltGuardConfig {
  enabled: boolean;
  pauseAutoQueueOnTilt: boolean;
  lossStreakLimit: number;
}

export interface SoundPackConfig {
  enabled: boolean;
  volume: number;
  firstBlood: boolean;
  multiKill: boolean;
  objectiveSteal: boolean;
  deathStreak: boolean;
}

export interface WellnessConfig {
  breakReminderEnabled: boolean;
  breakIntervalMinutes: number;
  bedtimeEnabled: boolean;
  bedtimeHour: number;
  bedtimeMinute: number;
  maxGamesTonight: number;
  autoShutdownAfterMatch: boolean;
}

export interface FriendChatConfig {
  enabled: boolean;
  soundEnabled: boolean;
  volume: number;
}

export interface SystemHealth {
  cpuPercent: number;
  memUsedGb: number;
  memTotalGb: number;
  memPercent: number;
  pingMs: number;
  jitterMs: number;
  networkStatus: 'excellent' | 'good' | 'unstable' | 'offline' | string;
  probeTarget: string;
  checkedAt: string;
}

export interface FriendInfo {
  pid: string;
  puuid: string;
  summonerId: number;
  name: string;
  gameName: string;
  gameTag: string;
  availability: string; // "chat", "dnd", "away", "mobile", "offline"
  statusMessage: string;
  gameStatus: string;
  groupName: string;
}

export interface ChatMessage {
  id: string;
  conversationId: string;
  fromPid: string;
  fromSummonerId: number;
  body: string;
  timestamp: string;
  type: string;
  isSelf: boolean;
}

export interface ArticleMeta {
  id: string;
  title: string;
  summary: string;
  tag: string;
  date: string;
  author: string;
  file: string;
}

export interface ArticleDetail {
  meta: ArticleMeta;
  content: string;
}

export interface SoundboardClip {
  name: string;
  fileName: string;
  sizeBytes: number;
}

export interface TodayStats {
  date: string;
  games: number;
  wins: number;
  losses: number;
  winRate: number;
  currentStreak: number;
  avgKda: number;
  tiltWarning: boolean;
}

export interface ChampionOption {
  id: number;
  name: string;
}

export interface GameEvent {
  type: string;
  count: number;
  actor: string;
}

export interface PlayerNote {
  puuid: string;
  summonerName: string;
  tag: 'carry' | 'troll' | 'toxic' | 'afk' | 'note' | string;
  note: string;
  updatedAt?: string;
}

export interface Config {
  autoAccept: boolean;
  acceptDelayMs: number;
  autoQueue: boolean;
  targetMembers: number; // 0: 不限, 1: 单排, 2: 双排, 3: 三排, 4: 四排, 5: 五黑
  autoPlayAgain: boolean;
  autoHonor: boolean;
  startWithOS: boolean;
  minimizeToTray: boolean;
  alwaysOnTop: boolean;
  theme?: 'hextech' | 'aurora' | 'arcane' | 'crimson' | 'azure' | 'iris' | 'slate-white' | 'titanium';
  fontScale?: 'auto' | 'compact' | 'standard' | 'large' | 'extra-large';
  algorithm: AlgorithmConfig;
  deathVideo: DeathVideoConfig;
  aramBench?: AramBenchConfig;
  tiltGuard?: TiltGuardConfig;
  soundPack?: SoundPackConfig;
  wellness?: WellnessConfig;
  friendChat?: FriendChatConfig;
}

export interface DeathInfo {
  isDead: boolean;
  respawnTimer: number;
  championName: string;
  summonerName: string;
  isTest?: boolean;
}

export interface SummonerInfo {
  displayName: string;
  gameName: string;
  tagLine: string;
  profileIconId: number;
  summonerLevel: number;
}

export interface ServiceStatus {
  connected: boolean;
  port: number;
  phase: string;
  summoner?: SummonerInfo | null;
  statusMessage?: string;
  lobbyMembers?: number;
  lobbyReady?: boolean;
  targetMembers?: number;
}

export interface LogEntry {
  time: string;
  level: 'info' | 'success' | 'warn' | 'error';
  message: string;
}

export interface ChampionStat {
  championId: number;
  championName: string;
  games: number;
  wins: number;
  winRate: number;
}

export interface PlayerAnalysis {
  summonerId: number;
  puuid: string;
  summonerName: string;
  team: string; // "blue" or "red"
  isSelf?: boolean;
  role: string;
  rankTier: string;
  totalGames: number;
  wins: number;
  losses: number;
  winRate: number;
  avgKills: number;
  avgDeaths: number;
  avgAssists: number;
  avgKp?: number;
  kda: number;
  score?: number;
  horseTier: 's_plus' | 's' | 'a' | 'b' | 'c' | 'd' | 'top' | 'mid' | 'bottom';
  horseRank?: string;
  horseName: string;
  horseTag: string;
  avgDamage?: number;
  avgDamageTaken?: number;
  avgMitigated?: number;
  avgHeal?: number;
  avgTurretDamage?: number;
  damageShare?: number;
  damageTakenShare?: number;
  healShare?: number;
  guardianRatio?: number;
  pentaCount?: number;
  quadraCount?: number;
  tripleCount?: number;
  streak?: number;
  isTilted?: boolean;
  tags: string[];
  topChampions: ChampionStat[];
  premadeGroup?: string;
  premadeSize?: number;
  userTag?: string;
  userNote?: string;
}

export interface MatchAnalysisResult {
  phase: string;
  hasData: boolean;
  blueTeam: PlayerAnalysis[];
  redTeam: PlayerAnalysis[];
  lastUpdated: string;
}

export interface UpdateInfo {
  currentVersion: string;
  latestVersion: string;
  hasUpdate: boolean;
  releaseName: string;
  releaseNotes: string;
  releaseUrl: string;
  gitCodeUrl?: string;
  downloadUrl: string;
  assetSize: number;
  publishedAt: string;
  sourceChannel?: string;
}

export interface UpdateProgress {
  percent: number;
  downloaded: number;
  total: number;
}

export const defaultAlgorithmConfig: AlgorithmConfig = {
  customWeightsEnabled: false,
  damageWeight: 22,
  tankWeight: 14,
  healWeight: 8,
  kdaWeight: 14,
  winRateWeight: 16,
  streakWeight: 12,
  guardianWeight: 6,
  rankTierWeight: 4,
  highlightWeight: 4,
  strictTiltPenalty: true,
};

export const defaultDeathVideoConfig: DeathVideoConfig = {
  enabled: false,
  source: 'local',
  localFolder: '',
  volume: 40,
  autoCloseOnRespawn: true,
  showCountdown: true,
  minRespawnSeconds: 15,
};

export const defaultAramBenchConfig: AramBenchConfig = {
  enabled: false,
  autoSwap: true,
  favoriteChampions: [],
};

export const defaultTiltGuardConfig: TiltGuardConfig = {
  enabled: true,
  pauseAutoQueueOnTilt: false,
  lossStreakLimit: 3,
};

export const defaultSoundPackConfig: SoundPackConfig = {
  enabled: false,
  volume: 70,
  firstBlood: true,
  multiKill: true,
  objectiveSteal: true,
  deathStreak: true,
};

export const defaultWellnessConfig: WellnessConfig = {
  breakReminderEnabled: false,
  breakIntervalMinutes: 60,
  bedtimeEnabled: false,
  bedtimeHour: 0,
  bedtimeMinute: 30,
  maxGamesTonight: 0,
  autoShutdownAfterMatch: false,
};

export const defaultFriendChatConfig: FriendChatConfig = {
  enabled: false,
  soundEnabled: true,
  volume: 75,
};

// Safely access Wails runtime and bound methods
declare global {
  interface Window {
    go?: {
      main?: {
        App?: {
          GetConfig: () => Promise<Config>;
          SaveConfig: (cfg: Config) => Promise<void>;
          GetStatus: () => Promise<ServiceStatus>;
          GetLogs: () => Promise<LogEntry[]>;
          ClearLogs: () => Promise<void>;
          MinimizeWindow: () => Promise<void>;
          ToggleMaximizeWindow: () => Promise<void>;
          IsWindowMaximized: () => Promise<boolean>;
          CloseApp: () => Promise<void>;
          SetAlwaysOnTop: (onTop: boolean) => Promise<void>;
          StartMatchmaking: () => Promise<void>;
          StopMatchmaking: () => Promise<void>;
          AcceptMatch: () => Promise<void>;
          GetMatchAnalysis: () => Promise<MatchAnalysisResult>;
          SendChatMessage: (msg: string) => Promise<void>;
          GenerateHorseReport: () => Promise<string>;
          GenerateHorseReportWithMode: (mode: string) => Promise<string>;
          GetAppVersion: () => Promise<string>;
          GetPlayerNotes: () => Promise<PlayerNote[]>;
          UpsertPlayerNote: (puuid: string, summonerName: string, tag: string, note: string) => Promise<void>;
          DeletePlayerNote: (puuid: string) => Promise<void>;
          GetTodayStats: () => Promise<TodayStats>;
          GetChampionOptions: () => Promise<ChampionOption[]>;
          TriggerTestGameEvent: (eventType: string) => Promise<void>;
          GetSystemHealth: () => Promise<SystemHealth>;
          CancelScheduledShutdown: () => Promise<void>;
          GetFriends: () => Promise<FriendInfo[]>;
          GetFriendMessages: (friendPid: string) => Promise<ChatMessage[]>;
          SendFriendMessage: (friendPid: string, body: string) => Promise<ChatMessage>;
          InviteFriendToLobby: (summonerId: number) => Promise<void>;
          ListRemoteArticles: (forceRefresh: boolean) => Promise<ArticleMeta[]>;
          GetRemoteArticle: (idOrNum: string, forceRefresh: boolean) => Promise<ArticleDetail>;
          ListSoundboardClips: () => Promise<SoundboardClip[]>;
          ImportSoundboardClips: () => Promise<SoundboardClip[]>;
          ReadSoundboardClipDataURL: (fileName: string) => Promise<string>;
          DeleteSoundboardClip: (fileName: string) => Promise<void>;
          SearchPlayerAnalysis: (query: string) => Promise<PlayerAnalysis>;
          CheckForUpdate: () => Promise<UpdateInfo>;
          DownloadAndApplyUpdate: (downloadUrl: string) => Promise<void>;
          OpenBrowser: (url: string) => Promise<void>;
          SelectDirectory: () => Promise<string>;
          GetRandomVideoURL: (folder: string) => Promise<string>;
          SetMiniMode: (enable: boolean) => Promise<void>;
          TriggerTestDeath: (durationSec: number) => Promise<void>;
          TriggerTestRespawn: () => Promise<void>;
          OpenDouyinWindow: () => Promise<void>;
          CloseDouyinWindow: () => Promise<void>;
          GetVideoPlatforms: () => Promise<VideoPlatform[]>;
          SetActiveVideoPlatform: (key: string) => Promise<void>;
          UpdateVideoPlatformConfig: (key: string, name: string, url: string, width: number, height: number) => Promise<void>;
          GetVideoHistory: () => Promise<VideoHistory[]>;
          OpenWebVideoWindow: (platformKey: string) => Promise<void>;
          CloseWebVideoWindow: () => Promise<void>;
        };
      };
    };
    runtime?: {
      EventsOn: (eventName: string, callback: (...args: any[]) => void) => () => void;
      EventsOff: (eventName: string) => void;
      WindowMinimise: () => void;
      WindowToggleMaximise: () => void;
      WindowIsMaximised: () => Promise<boolean>;
      Quit: () => void;
    };
  }
}

// Multi-subscriber hub so Wails v2 EventsOn cleanup in one component never wipes another component's listener
const eventSubscribers = new Map<string, Set<(...args: any[]) => void>>();

function subscribeWailsEvent(eventName: string, callback: (...args: any[]) => void): () => void {
  let subs = eventSubscribers.get(eventName);
  if (!subs) {
    subs = new Set();
    eventSubscribers.set(eventName, subs);
    if (window.runtime?.EventsOn) {
      window.runtime.EventsOn(eventName, (...args: any[]) => {
        const current = eventSubscribers.get(eventName);
        if (!current) return;
        current.forEach((cb) => {
          try {
            cb(...args);
          } catch {
            // isolate subscriber errors
          }
        });
      });
    }
  }
  subs.add(callback);
  return () => {
    subs?.delete(callback);
  };
}

export const WailsBridge = {
  async getConfig(): Promise<Config> {
    if (window.go?.main?.App?.GetConfig) {
      const cfg = await window.go.main.App.GetConfig();
      return {
        ...cfg,
        algorithm: cfg.algorithm || defaultAlgorithmConfig,
        deathVideo: cfg.deathVideo || defaultDeathVideoConfig,
        aramBench: cfg.aramBench || defaultAramBenchConfig,
        tiltGuard: cfg.tiltGuard || defaultTiltGuardConfig,
        soundPack: cfg.soundPack || defaultSoundPackConfig,
        wellness: cfg.wellness || defaultWellnessConfig,
        friendChat: cfg.friendChat || defaultFriendChatConfig,
      };
    }
    return {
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
    };
  },

  async saveConfig(cfg: Config): Promise<void> {
    if (window.go?.main?.App?.SaveConfig) {
      await window.go.main.App.SaveConfig(cfg);
    }
  },

  async getStatus(): Promise<ServiceStatus> {
    if (window.go?.main?.App?.GetStatus) {
      return await window.go.main.App.GetStatus();
    }
    return {
      connected: false,
      port: 0,
      phase: 'None',
    };
  },

  async getLogs(): Promise<LogEntry[]> {
    if (window.go?.main?.App?.GetLogs) {
      return await window.go.main.App.GetLogs();
    }
    return [];
  },

  async clearLogs(): Promise<void> {
    if (window.go?.main?.App?.ClearLogs) {
      await window.go.main.App.ClearLogs();
    }
  },

  async minimize(): Promise<void> {
    if (window.go?.main?.App?.MinimizeWindow) {
      await window.go.main.App.MinimizeWindow();
    } else if (window.runtime?.WindowMinimise) {
      window.runtime.WindowMinimise();
    }
  },

  async toggleMaximize(): Promise<void> {
    if (window.go?.main?.App?.ToggleMaximizeWindow) {
      await window.go.main.App.ToggleMaximizeWindow();
    } else if (window.runtime?.WindowToggleMaximise) {
      window.runtime.WindowToggleMaximise();
    }
  },

  async isMaximized(): Promise<boolean> {
    if (window.go?.main?.App?.IsWindowMaximized) {
      return await window.go.main.App.IsWindowMaximized();
    } else if (window.runtime?.WindowIsMaximised) {
      return await window.runtime.WindowIsMaximised();
    }
    return false;
  },

  async close(): Promise<void> {
    if (window.go?.main?.App?.CloseApp) {
      await window.go.main.App.CloseApp();
    } else if (window.runtime?.Quit) {
      window.runtime.Quit();
    }
  },

  async setAlwaysOnTop(onTop: boolean): Promise<void> {
    if (window.go?.main?.App?.SetAlwaysOnTop) {
      await window.go.main.App.SetAlwaysOnTop(onTop);
    }
  },

  async setMiniMode(enable: boolean): Promise<void> {
    if (window.go?.main?.App?.SetMiniMode) {
      await window.go.main.App.SetMiniMode(enable);
    }
  },

  async selectDirectory(): Promise<string> {
    if (window.go?.main?.App?.SelectDirectory) {
      return await window.go.main.App.SelectDirectory();
    }
    return '';
  },

  async getRandomVideoURL(folder: string): Promise<string> {
    if (window.go?.main?.App?.GetRandomVideoURL) {
      return await window.go.main.App.GetRandomVideoURL(folder);
    }
    return '';
  },

  async triggerTestDeath(durationSec = 20): Promise<void> {
    if (window.go?.main?.App?.TriggerTestDeath) {
      await window.go.main.App.TriggerTestDeath(durationSec);
    }
  },

  async triggerTestRespawn(): Promise<void> {
    if (window.go?.main?.App?.TriggerTestRespawn) {
      await window.go.main.App.TriggerTestRespawn();
    }
  },

  async startMatchmaking(): Promise<void> {
    if (window.go?.main?.App?.StartMatchmaking) {
      await window.go.main.App.StartMatchmaking();
    }
  },

  async stopMatchmaking(): Promise<void> {
    if (window.go?.main?.App?.StopMatchmaking) {
      await window.go.main.App.StopMatchmaking();
    }
  },

  async acceptMatch(): Promise<void> {
    if (window.go?.main?.App?.AcceptMatch) {
      await window.go.main.App.AcceptMatch();
    }
  },

  async getMatchAnalysis(): Promise<MatchAnalysisResult | null> {
    if (window.go?.main?.App?.GetMatchAnalysis) {
      return await window.go.main.App.GetMatchAnalysis();
    }
    return null;
  },

  async sendChatMessage(msg: string): Promise<void> {
    if (window.go?.main?.App?.SendChatMessage) {
      await window.go.main.App.SendChatMessage(msg);
    }
  },

  async generateHorseReport(): Promise<string> {
    if (window.go?.main?.App?.GenerateHorseReport) {
      return await window.go.main.App.GenerateHorseReport();
    }
    return '';
  },

  async generateHorseReportWithMode(mode: string): Promise<string> {
    if (window.go?.main?.App?.GenerateHorseReportWithMode) {
      return await window.go.main.App.GenerateHorseReportWithMode(mode);
    }
    return this.generateHorseReport();
  },

  async getAppVersion(): Promise<string> {
    if (window.go?.main?.App?.GetAppVersion) {
      return await window.go.main.App.GetAppVersion();
    }
    return 'v2.1.2';
  },

  async getPlayerNotes(): Promise<PlayerNote[]> {
    if (window.go?.main?.App?.GetPlayerNotes) {
      return (await window.go.main.App.GetPlayerNotes()) || [];
    }
    return [];
  },

  async upsertPlayerNote(puuid: string, summonerName: string, tag: string, note: string): Promise<void> {
    if (window.go?.main?.App?.UpsertPlayerNote) {
      await window.go.main.App.UpsertPlayerNote(puuid, summonerName, tag, note);
    }
  },

  async deletePlayerNote(puuid: string): Promise<void> {
    if (window.go?.main?.App?.DeletePlayerNote) {
      await window.go.main.App.DeletePlayerNote(puuid);
    }
  },

  async getTodayStats(): Promise<TodayStats | null> {
    if (window.go?.main?.App?.GetTodayStats) {
      return await window.go.main.App.GetTodayStats();
    }
    return null;
  },

  async getChampionOptions(): Promise<ChampionOption[]> {
    if (window.go?.main?.App?.GetChampionOptions) {
      return (await window.go.main.App.GetChampionOptions()) || [];
    }
    return [];
  },

  async triggerTestGameEvent(eventType: string): Promise<void> {
    if (window.go?.main?.App?.TriggerTestGameEvent) {
      await window.go.main.App.TriggerTestGameEvent(eventType);
    }
  },

  onGameEvent(callback: (ev: GameEvent) => void): () => void {
    if (window.runtime?.EventsOn) {
      return window.runtime.EventsOn('live:game_event', callback);
    }
    return () => {};
  },

  onAramBenchSwapped(callback: (payload: { championId: number }) => void): () => void {
    if (window.runtime?.EventsOn) {
      return window.runtime.EventsOn('aram:bench_swapped', callback);
    }
    return () => {};
  },

  async getSystemHealth(): Promise<SystemHealth | null> {
    if (window.go?.main?.App?.GetSystemHealth) {
      return await window.go.main.App.GetSystemHealth();
    }
    return null;
  },

  async cancelScheduledShutdown(): Promise<void> {
    if (window.go?.main?.App?.CancelScheduledShutdown) {
      await window.go.main.App.CancelScheduledShutdown();
    }
  },

  onShutdownScheduled(callback: (payload: { seconds: number }) => void): () => void {
    if (window.runtime?.EventsOn) {
      return window.runtime.EventsOn('wellness:shutdown_scheduled', callback);
    }
    return () => {};
  },

  onBedtimeReached(callback: (payload: { reason: string; games?: number }) => void): () => void {
    if (window.runtime?.EventsOn) {
      return window.runtime.EventsOn('wellness:bedtime_reached', callback);
    }
    return () => {};
  },

  async getFriends(): Promise<FriendInfo[]> {
    if (window.go?.main?.App?.GetFriends) {
      return (await window.go.main.App.GetFriends()) || [];
    }
    return [];
  },

  async getFriendMessages(friendPid: string): Promise<ChatMessage[]> {
    if (window.go?.main?.App?.GetFriendMessages) {
      return (await window.go.main.App.GetFriendMessages(friendPid)) || [];
    }
    return [];
  },

  async sendFriendMessage(friendPid: string, body: string): Promise<ChatMessage | null> {
    if (window.go?.main?.App?.SendFriendMessage) {
      return await window.go.main.App.SendFriendMessage(friendPid, body);
    }
    return null;
  },

  async inviteFriendToLobby(summonerId: number): Promise<void> {
    if (window.go?.main?.App?.InviteFriendToLobby) {
      await window.go.main.App.InviteFriendToLobby(summonerId);
    }
  },

  onFriendChatMessage(callback: (msg: ChatMessage) => void): () => void {
    return subscribeWailsEvent('chat:message', callback);
  },

  onFriendsChanged(callback: () => void): () => void {
    return subscribeWailsEvent('chat:friends_changed', callback);
  },

  async listRemoteArticles(forceRefresh = false): Promise<ArticleMeta[]> {
    if (window.go?.main?.App?.ListRemoteArticles) {
      return (await window.go.main.App.ListRemoteArticles(forceRefresh)) || [];
    }
    return [];
  },

  async getRemoteArticle(idOrNum: string, forceRefresh = false): Promise<ArticleDetail | null> {
    if (window.go?.main?.App?.GetRemoteArticle) {
      return await window.go.main.App.GetRemoteArticle(idOrNum, forceRefresh);
    }
    return null;
  },

  async listSoundboardClips(): Promise<SoundboardClip[]> {
    if (window.go?.main?.App?.ListSoundboardClips) {
      return (await window.go.main.App.ListSoundboardClips()) || [];
    }
    return [];
  },

  async importSoundboardClips(): Promise<SoundboardClip[]> {
    if (window.go?.main?.App?.ImportSoundboardClips) {
      return (await window.go.main.App.ImportSoundboardClips()) || [];
    }
    return [];
  },

  async readSoundboardClipDataURL(fileName: string): Promise<string> {
    if (window.go?.main?.App?.ReadSoundboardClipDataURL) {
      return await window.go.main.App.ReadSoundboardClipDataURL(fileName);
    }
    return '';
  },

  async deleteSoundboardClip(fileName: string): Promise<void> {
    if (window.go?.main?.App?.DeleteSoundboardClip) {
      await window.go.main.App.DeleteSoundboardClip(fileName);
    }
  },

  async searchPlayerAnalysis(query: string): Promise<PlayerAnalysis | null> {
    if (window.go?.main?.App?.SearchPlayerAnalysis) {
      return await window.go.main.App.SearchPlayerAnalysis(query);
    }
    return null;
  },

  async checkForUpdate(): Promise<UpdateInfo | null> {
    if (window.go?.main?.App?.CheckForUpdate) {
      return await window.go.main.App.CheckForUpdate();
    }
    return null;
  },

  async downloadAndApplyUpdate(downloadUrl: string): Promise<void> {
    if (window.go?.main?.App?.DownloadAndApplyUpdate) {
      await window.go.main.App.DownloadAndApplyUpdate(downloadUrl);
    }
  },

  async openBrowser(url: string): Promise<void> {
    if (window.go?.main?.App?.OpenBrowser) {
      await window.go.main.App.OpenBrowser(url);
    } else {
      window.open(url, '_blank');
    }
  },

  async openDouyinWindow(): Promise<void> {
    if (window.go?.main?.App?.OpenDouyinWindow) {
      await window.go.main.App.OpenDouyinWindow();
    }
  },

  async closeDouyinWindow(): Promise<void> {
    if (window.go?.main?.App?.CloseDouyinWindow) {
      await window.go.main.App.CloseDouyinWindow();
    }
  },

  async getVideoPlatforms(): Promise<VideoPlatform[]> {
    if (window.go?.main?.App?.GetVideoPlatforms) {
      return await window.go.main.App.GetVideoPlatforms();
    }
    return [];
  },

  async setActiveVideoPlatform(key: string): Promise<void> {
    if (window.go?.main?.App?.SetActiveVideoPlatform) {
      await window.go.main.App.SetActiveVideoPlatform(key);
    }
  },

  async updateVideoPlatformConfig(key: string, name: string, url: string, width: number, height: number): Promise<void> {
    if (window.go?.main?.App?.UpdateVideoPlatformConfig) {
      await window.go.main.App.UpdateVideoPlatformConfig(key, name, url, width, height);
    }
  },

  async getVideoHistory(): Promise<VideoHistory[]> {
    if (window.go?.main?.App?.GetVideoHistory) {
      return await window.go.main.App.GetVideoHistory();
    }
    return [];
  },

  async openWebVideoWindow(platformKey?: string): Promise<void> {
    if (window.go?.main?.App?.OpenWebVideoWindow) {
      await window.go.main.App.OpenWebVideoWindow(platformKey || '');
    } else {
      await this.openDouyinWindow();
    }
  },

  async closeWebVideoWindow(): Promise<void> {
    if (window.go?.main?.App?.CloseWebVideoWindow) {
      await window.go.main.App.CloseWebVideoWindow();
    } else {
      await this.closeDouyinWindow();
    }
  },

  onPlayerDied(callback: (info: DeathInfo) => void): () => void {
    if (window.runtime?.EventsOn) {
      return window.runtime.EventsOn('live:player_died', callback);
    }
    return () => {};
  },

  onPlayerRespawned(callback: () => void): () => void {
    if (window.runtime?.EventsOn) {
      return window.runtime.EventsOn('live:player_respawned', callback);
    }
    return () => {};
  },

  onLiveTick(callback: (info: DeathInfo) => void): () => void {
    if (window.runtime?.EventsOn) {
      return window.runtime.EventsOn('live:tick', callback);
    }
    return () => {};
  },

  onUpdateProgress(callback: (progress: UpdateProgress) => void): () => void {
    if (window.runtime?.EventsOn) {
      return window.runtime.EventsOn('update:progress', callback);
    }
    return () => {};
  },

  onStatusChange(callback: (status: ServiceStatus) => void): () => void {
    if (window.runtime?.EventsOn) {
      return window.runtime.EventsOn('status:change', callback);
    }
    return () => {};
  },

  onAnalysisUpdate(callback: (result: MatchAnalysisResult) => void): () => void {
    if (window.runtime?.EventsOn) {
      return window.runtime.EventsOn('analysis:update', callback);
    }
    return () => {};
  },

  onNewLog(callback: (log: LogEntry) => void): () => void {
    if (window.runtime?.EventsOn) {
      return window.runtime.EventsOn('log:new', callback);
    }
    return () => {};
  },

  onClearLogs(callback: () => void): () => void {
    if (window.runtime?.EventsOn) {
      return window.runtime.EventsOn('log:clear', callback);
    }
    return () => {};
  },
};
