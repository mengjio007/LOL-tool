export interface VoiceRefClip {
  name: string;
  fileName: string;
  sizeBytes: number;
}

export interface VoicePluginStatus {
  installed: boolean;
  running: boolean;
  installing: boolean;
  pluginDir: string;
  installSizeMb: number;
  endpointUrl: string;
  backend: string;
  gpuName: string;
  hasNvidia: boolean;
  recommendedDevice: string;
  pythonFound: boolean;
  pythonPath: string;
  refVoices: VoiceRefClip[];
  lastError: string;
}

export interface VoiceModelInfo {
  id: string;
  name: string;
  emoji: string;
  category: string;
  description: string;
  defaultPitch: number;
  fileName: string;
  indexFileName: string;
  downloadUrl: string;
  sizeMb: number;
  installed: boolean;
  isCustom: boolean;
}

export interface VoiceModelDownloadProgress {
  modelId: string;
  percent: number;
  detail: string;
}

export interface VoicePluginProgress {
  stage: string;
  percent: number;
  detail: string;
}

export interface ToolboxHashResult {
  md5Lower32: string;
  md5Upper32: string;
  md5Lower16: string;
  md5Upper16: string;
  sha1: string;
  sha256: string;
  sha512: string;
  hmacSha256: string;
}

export interface ToolboxIPLocationResult {
  ip: string;
  resolvedFrom: string;
  country: string;
  province: string;
  city: string;
  isp: string;
  fullAddr: string;
  source: string;
  ip138Url: string;
}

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

export interface AramBenchTier {
  name: string;
  championIds: number[];
}

export interface AramBenchConfig {
  enabled: boolean;
  autoSwap: boolean;
  priorityMode?: 'ordered' | 'tiers' | 'hybrid';
  favoriteChampions: number[];
  priorityTiers?: AramBenchTier[];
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

export type GameWorkspaceId = 'home' | 'lol' | 'pubg' | 'cs2' | 'ow2' | 'singleplayer';

export interface GamesHubConfig {
  enabledModules: string[];
  autoSwitchOnLaunch: boolean;
  pubgApiKey: string;
  pubgPlatform: string;
  pubgConfigPath: string;
  cs2GsiEnabled: boolean;
  cs2GsiPort: number;
  cs2DeathVideoBridge: boolean;
  cs2CfgDir: string;
}

export interface ScreenshotConfig {
  enabled: boolean;
  hotkey: string;
  hideWindowOnCapture: boolean;
}

export interface ScreenshotCaptureResult {
  dataUrl: string;
  width: number;
  height: number;
}

export interface ScreenshotHotkeyStatus {
  enabled: boolean;
  hotkey: string;
  registered: boolean;
  conflict: boolean;
  message: string;
}

export interface RunningGameInfo {
  moduleId: string;
  displayName: string;
  processName: string;
  gameId: number;
  startedAt: string;
}

export interface SingleplayerGame {
  id: number;
  name: string;
  slug: string;
  installDir: string;
  modDir: string;
  saveDir: string;
  exeName: string;
  notes: string;
  coverColor: string;
  createdAt?: string;
  updatedAt?: string;
}

export interface GameMod {
  id: number;
  gameId: number;
  name: string;
  version: string;
  category: string;
  sourceUrl: string;
  filePath: string;
  enabled: boolean;
  dependencies: string;
  notes: string;
  updatedAt?: string;
}

export interface GameSaveSnapshot {
  id: number;
  gameId: number;
  name: string;
  note: string;
  zipPath: string;
  sizeBytes: number;
  createdAt: string;
}

export interface CS2Crosshair {
  id: number;
  name: string;
  author: string;
  code: string;
  tags: string;
  isFavorite: boolean;
  createdAt?: string;
}

export interface CS2LiveState {
  connected: boolean;
  mapName: string;
  mode: string;
  mapPhase: string;
  roundPhase: string;
  roundNum: number;
  scoreCT: number;
  scoreT: number;
  playerName: string;
  team: string;
  health: number;
  armor: number;
  money: number;
  kills: number;
  deaths: number;
  assists: number;
  mvps: number;
  activeWeapon: string;
  updatedAt: string;
}

export interface PubgModeStats {
  mode: string;
  roundsPlayed: number;
  wins: number;
  top10s: number;
  kills: number;
  assists: number;
  losses: number;
  damageDealt: number;
  headshotKills: number;
  longestKill: number;
  avgDamage: number;
  kd: number;
  winRate: number;
}

export interface PubgPlayerSummary {
  playerId: string;
  playerName: string;
  platform: string;
  recentMatchIds: string[];
  modes: PubgModeStats[];
  fetchedAt: string;
}

export interface PubgConfigProfile {
  id: number;
  name: string;
  note: string;
  filePath: string;
  createdAt: string;
}

export interface OW2RoleRank {
  role: string;
  division: string;
  tier: number;
  rankIcon: string;
}

export interface OW2RecentMatch {
  mapName: string;
  hero: string;
  mode: string;
  result: string;
  eliminations: number;
  deaths: number;
  assists: number;
  damage: number;
  healing: number;
  duration: string;
  playedAt: string;
}

export interface OW2PlayerSummary {
  battleTag: string;
  username: string;
  avatar: string;
  title: string;
  endorsement: number;
  privacy: string;
  region?: string;
  source?: string;
  gamesPlayed?: number;
  winRate?: number;
  ranks: OW2RoleRank[];
  recentMatches?: OW2RecentMatch[];
  fetchedAt: string;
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

export interface LiveTranslateConfig {
  mode: 'local' | 'hybrid' | 'cloud';
  sourceLang: 'ja' | 'en' | 'ko' | 'auto';
  targetLang: 'zh' | 'en';
  filterLevel: 'strict' | 'normal' | 'loose';
  localAsrEngine?: 'sensevoice' | 'whisper_turbo';
  localLlmModel: string;
  cloudApiBase: string;
  cloudApiKey: string;
  cloudModel: string;
  cloudAsrMode: 'whisper_api' | 'audio_llm';
  cloudAsrEndpoint: string;
  cloudAsrKey: string;
  cloudAsrModel: string;
  showOverlay: boolean;
  bilingual: boolean;
  overlayFontSize: number;
  overlayOpacity: number;
  overlayClickThrough: boolean;
  overlayYPercent: number;
}

export const defaultLiveTranslateConfig: LiveTranslateConfig = {
  mode: 'local',
  sourceLang: 'ja',
  targetLang: 'zh',
  filterLevel: 'strict',
  localLlmModel: 'sakura',
  cloudApiBase: 'https://api.siliconflow.cn/v1',
  cloudApiKey: '',
  cloudModel: 'Qwen/Qwen2.5-7B-Instruct',
  cloudAsrMode: 'whisper_api',
  cloudAsrEndpoint: 'https://api.siliconflow.cn/v1/audio/transcriptions',
  cloudAsrKey: '',
  cloudAsrModel: 'FunAudioLLM/SenseVoiceSmall',
  showOverlay: true,
  bilingual: false,
  overlayFontSize: 22,
  overlayOpacity: 78,
  overlayClickThrough: false,
  overlayYPercent: 85,
};

export interface LiveTranslateLocalModel {
  key: string;
  name: string;
  fileName: string;
  sizeMb: number;
  installed: boolean;
  isCustom: boolean;
}

export interface LiveTranslateStatus {
  asrInstalled: boolean;
  whisperInstalled?: boolean;
  llamaInstalled: boolean;
  llmInstalled: boolean;
  running: boolean;
  installing: boolean;
  activeMode: string;
  backendLabel: string;
  pluginDir: string;
  installSizeMb: number;
  lastLatencyMs: number;
  filteredCount: number;
  lastError: string;
  models: LiveTranslateLocalModel[];
}

export interface LiveTranslateSubtitle {
  id: number;
  timestamp: string;
  original: string;
  translated: string;
  latencyMs: number;
  mode: string;
  filtered?: boolean;
}

export interface LiveTranslateProgress {
  stage: string;
  percent: number;
  detail: string;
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
  gamesHub?: GamesHubConfig;
  screenshot?: ScreenshotConfig;
  liveTranslate?: LiveTranslateConfig;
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

export interface RecentMatchItem {
  gameId: number;
  queueId: number;
  queueName: string;
  gameMode: string;
  gameCreation: number;
  gameDuration: number;
  championId: number;
  championName: string;
  champLevel: number;
  win: boolean;
  kills: number;
  deaths: number;
  assists: number;
  damageDealt: number;
  damageTaken: number;
  goldEarned: number;
  cs: number;
  items: number[];
  multiKill?: string;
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
  recentMatches?: RecentMatchItem[];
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
  priorityMode: 'hybrid',
  favoriteChampions: [],
  priorityTiers: [
    { name: 'A', championIds: [] },
    { name: 'B', championIds: [] },
    { name: 'C', championIds: [] },
  ],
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

export const defaultGamesHubConfig: GamesHubConfig = {
  enabledModules: ['lol', 'pubg', 'cs2', 'ow2', 'singleplayer'],
  autoSwitchOnLaunch: false,
  pubgApiKey: '',
  pubgPlatform: 'steam',
  pubgConfigPath: '',
  cs2GsiEnabled: true,
  cs2GsiPort: 59822,
  cs2DeathVideoBridge: false,
  cs2CfgDir: '',
};

export const defaultScreenshotConfig: ScreenshotConfig = {
  enabled: true,
  hotkey: 'Alt+A',
  hideWindowOnCapture: true,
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
          GetAutoStart?: () => Promise<boolean>;
          SetAutoStart?: (enabled: boolean) => Promise<void>;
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
          InstallVBCable: () => Promise<void>;
          GetVBCableStatus: () => Promise<{ installed: boolean; deviceId: number; deviceName: string }>;
          StartVBCablePCMBridge: () => Promise<string>;
          GetVBCableStats: () => Promise<{ connected: boolean; packetsWritten: number; peakPercent: number; lastError: string }>;
          PlayVBCableTestTone: () => Promise<void>;
          ToolboxComputeHashes: (input: string, hmacKey: string) => Promise<ToolboxHashResult>;
          ToolboxAESEncrypt: (plaintext: string, passphrase: string) => Promise<string>;
          ToolboxAESDecrypt: (ciphertextB64: string, passphrase: string) => Promise<string>;
          ToolboxQueryIPLocation: (query: string, ip138Token: string) => Promise<ToolboxIPLocationResult>;
          QueryOW2CNPlayer: (battleTag: string, apiBase: string, token: string) => Promise<OW2PlayerSummary>;
          OpenOW2CNStatsWindow: (site: string) => Promise<void>;
          GetVoicePluginStatus: () => Promise<VoicePluginStatus>;
          InstallVoicePlugin: (zipSourceURL: string, installSeedVC: boolean) => Promise<void>;
          StartVoicePlugin: () => Promise<void>;
          StopVoicePlugin: () => Promise<void>;
          UninstallVoicePlugin: () => Promise<void>;
          ImportVoiceRefClips: () => Promise<VoiceRefClip[]>;
          DeleteVoiceRefClip: (fileName: string) => Promise<VoiceRefClip[]>;
          OpenVoicePluginDir: () => Promise<void>;
          ListVoiceModels: (manifestURL: string) => Promise<VoiceModelInfo[]>;
          DownloadVoiceModel: (modelID: string, downloadURL: string, fileName: string) => Promise<void>;
          ImportLocalVoiceModels: (manifestURL: string) => Promise<VoiceModelInfo[]>;
          DeleteVoiceModel: (fileName: string, manifestURL: string) => Promise<VoiceModelInfo[]>;
          // Novel Reader (Legado 3.0 compatible)
          NovelListSources: () => Promise<NovelBookSource[]>;
          NovelImportSourcesJSON: (raw: string) => Promise<number>;
          NovelImportSourcesURL: (rawURL: string) => Promise<number>;
          NovelImportLocalSourcesFile: () => Promise<number>;
          NovelToggleSource: (id: string, enabled: boolean) => Promise<void>;
          NovelDeleteSource: (id: string) => Promise<void>;
          NovelClearCustomSources: () => Promise<void>;
          NovelTestSources: () => Promise<NovelSourceTestResult[]>;
          NovelSearch: (keyword: string) => Promise<NovelAggregatedBook[]>;
          NovelGetToc: (sourceID: string, bookURL: string) => Promise<NovelChapterItem[]>;
          NovelGetChapterContent: (sourceID: string, chapterURL: string, chapterTitle: string) => Promise<NovelChapterContent>;
          NovelListShelf: () => Promise<NovelShelfBook[]>;
          NovelSaveShelfBook: (book: NovelShelfBook) => Promise<void>;
          NovelRemoveShelfBook: (id: string) => Promise<void>;
          NovelImportLocalTXT: () => Promise<NovelShelfBook>;
          PreviewAramHUDToast: () => Promise<void>;
          // AI Real-Time Video Subtitle Translator
          GetLiveTranslateStatus: () => Promise<LiveTranslateStatus>;
          ListLiveTranslateModels: () => Promise<LiveTranslateLocalModel[]>;
          InstallLiveTranslateASR: () => Promise<void>;
          InstallLiveTranslateLocalLLM: (modelKey: string) => Promise<void>;
          InstallLiveTranslateFullLocal: (modelKey: string) => Promise<void>;
          ImportLocalTranslateGGUF: () => Promise<string>;
          StartLiveTranslate: (cfg: LiveTranslateConfig) => Promise<void>;
          StopLiveTranslate: () => Promise<void>;
          UpdateLiveTranslateConfig: (cfg: LiveTranslateConfig) => Promise<void>;
          PreviewLiveTranslateOverlay: (cfg: LiveTranslateConfig) => Promise<void>;
          UninstallLiveTranslate: () => Promise<void>;
          OpenLiveTranslateDir: () => Promise<void>;
          GetMatchDetail: (gameID: number) => Promise<MatchDetail | null>;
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
          // Multi-game hub bindings
          GetRunningGames: () => Promise<RunningGameInfo[]>;
          SelectGameDirectory: (title: string) => Promise<string>;
          OpenDirectoryInExplorer: (dirPath: string) => Promise<void>;
          GetSingleplayerGames: () => Promise<SingleplayerGame[]>;
          SaveSingleplayerGame: (g: SingleplayerGame) => Promise<SingleplayerGame>;
          DeleteSingleplayerGame: (id: number) => Promise<void>;
          GetGameMods: (gameID: number) => Promise<GameMod[]>;
          SaveGameMod: (m: GameMod) => Promise<GameMod>;
          ToggleGameMod: (modID: number, enable: boolean) => Promise<GameMod>;
          DeleteGameMod: (modID: number) => Promise<void>;
          ScanGameModsFromDir: (gameID: number) => Promise<number>;
          GetGameSaves: (gameID: number) => Promise<GameSaveSnapshot[]>;
          CreateGameSaveSnapshot: (gameID: number, name: string, note: string) => Promise<GameSaveSnapshot>;
          RestoreGameSaveSnapshot: (saveID: number) => Promise<void>;
          DeleteGameSaveSnapshot: (saveID: number) => Promise<void>;
          QueryPubgPlayer: (apiKey: string, platform: string, playerName: string) => Promise<PubgPlayerSummary>;
          DetectPubgConfigPath: () => Promise<string>;
          GetPubgProfiles: () => Promise<PubgConfigProfile[]>;
          BackupPubgConfig: (customPath: string, name: string, note: string) => Promise<PubgConfigProfile>;
          RestorePubgConfig: (profileID: number, customPath: string) => Promise<void>;
          DeletePubgProfile: (profileID: number) => Promise<void>;
          GetCS2LiveState: () => Promise<CS2LiveState>;
          SetCS2DeathVideoBridge: (enabled: boolean) => Promise<void>;
          DetectCS2CfgDir: () => Promise<string>;
          InstallCS2GSIConfig: (cfgDir: string, port: number) => Promise<string>;
          GetCS2Crosshairs: () => Promise<CS2Crosshair[]>;
          SaveCS2Crosshair: (c: CS2Crosshair) => Promise<CS2Crosshair>;
          DeleteCS2Crosshair: (id: number) => Promise<void>;
          QueryOW2Player: (battleTag: string) => Promise<OW2PlayerSummary>;
          // Screenshot & Pin bindings
          GetScreenshotHotkeyStatus: () => Promise<ScreenshotHotkeyStatus>;
          UpdateScreenshotHotkey: (enabled: boolean, hotkey: string) => Promise<ScreenshotHotkeyStatus>;
          StartScreenshotCapture: () => Promise<ScreenshotCaptureResult>;
          FinishScreenshotSession: () => Promise<void>;
          CopyScreenshotToClipboard: (dataURL: string) => Promise<void>;
          SaveScreenshotToFile: (dataURL: string) => Promise<string>;
          PinScreenshotToScreen: (dataURL: string, x: number, y: number) => Promise<void>;
          GetPinnedScreenshotCount: () => Promise<number>;
          CloseAllPinnedScreenshots: () => Promise<void>;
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
        gamesHub: cfg.gamesHub || defaultGamesHubConfig,
        screenshot: cfg.screenshot || defaultScreenshotConfig,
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

  async getAutoStart(): Promise<boolean> {
    if (window.go?.main?.App?.GetAutoStart) {
      return await window.go.main.App.GetAutoStart();
    }
    return false;
  },

  async setAutoStart(enabled: boolean): Promise<void> {
    if (window.go?.main?.App?.SetAutoStart) {
      await window.go.main.App.SetAutoStart(enabled);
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

  async installVBCable(): Promise<void> {
    if (window.go?.main?.App?.InstallVBCable) {
      await window.go.main.App.InstallVBCable();
    }
  },

  async getVBCableStatus(): Promise<{ installed: boolean; deviceId: number; deviceName: string }> {
    if (window.go?.main?.App?.GetVBCableStatus) {
      return await window.go.main.App.GetVBCableStatus();
    }
    return { installed: false, deviceId: -1, deviceName: '' };
  },

  async startVBCablePCMBridge(): Promise<string> {
    if (window.go?.main?.App?.StartVBCablePCMBridge) {
      return await window.go.main.App.StartVBCablePCMBridge();
    }
    return '';
  },

  async getVBCableStats(): Promise<{ connected: boolean; packetsWritten: number; peakPercent: number; lastError: string }> {
    if (window.go?.main?.App?.GetVBCableStats) {
      return await window.go.main.App.GetVBCableStats();
    }
    return { connected: false, packetsWritten: 0, peakPercent: 0, lastError: '' };
  },

  async playVBCableTestTone(): Promise<void> {
    if (window.go?.main?.App?.PlayVBCableTestTone) {
      await window.go.main.App.PlayVBCableTestTone();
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

  // --- Multi-game hub methods ---
  async getRunningGames(): Promise<RunningGameInfo[]> {
    if (window.go?.main?.App?.GetRunningGames) {
      return (await window.go.main.App.GetRunningGames()) || [];
    }
    return [];
  },

  onRunningGamesChange(callback: (games: RunningGameInfo[]) => void): () => void {
    return subscribeWailsEvent('games:running_change', (list: RunningGameInfo[]) => {
      callback(list || []);
    });
  },

  onGameLaunched(callback: (info: RunningGameInfo) => void): () => void {
    return subscribeWailsEvent('games:launched', (info: RunningGameInfo) => {
      if (info) callback(info);
    });
  },

  async selectGameDirectory(title: string): Promise<string> {
    if (window.go?.main?.App?.SelectGameDirectory) {
      return (await window.go.main.App.SelectGameDirectory(title)) || '';
    }
    return '';
  },

  async openDirectoryInExplorer(dirPath: string): Promise<void> {
    if (window.go?.main?.App?.OpenDirectoryInExplorer) {
      await window.go.main.App.OpenDirectoryInExplorer(dirPath);
    }
  },

  async getSingleplayerGames(): Promise<SingleplayerGame[]> {
    if (window.go?.main?.App?.GetSingleplayerGames) {
      return (await window.go.main.App.GetSingleplayerGames()) || [];
    }
    return [];
  },

  async saveSingleplayerGame(g: SingleplayerGame): Promise<SingleplayerGame> {
    if (window.go?.main?.App?.SaveSingleplayerGame) {
      return await window.go.main.App.SaveSingleplayerGame(g);
    }
    return g;
  },

  async deleteSingleplayerGame(id: number): Promise<void> {
    if (window.go?.main?.App?.DeleteSingleplayerGame) {
      await window.go.main.App.DeleteSingleplayerGame(id);
    }
  },

  async getGameMods(gameId: number): Promise<GameMod[]> {
    if (window.go?.main?.App?.GetGameMods) {
      return (await window.go.main.App.GetGameMods(gameId)) || [];
    }
    return [];
  },

  async saveGameMod(m: GameMod): Promise<GameMod> {
    if (window.go?.main?.App?.SaveGameMod) {
      return await window.go.main.App.SaveGameMod(m);
    }
    return m;
  },

  async toggleGameMod(modId: number, enable: boolean): Promise<GameMod> {
    if (window.go?.main?.App?.ToggleGameMod) {
      return await window.go.main.App.ToggleGameMod(modId, enable);
    }
    throw new Error('Wails runtime unavailable');
  },

  async deleteGameMod(modId: number): Promise<void> {
    if (window.go?.main?.App?.DeleteGameMod) {
      await window.go.main.App.DeleteGameMod(modId);
    }
  },

  async scanGameModsFromDir(gameId: number): Promise<number> {
    if (window.go?.main?.App?.ScanGameModsFromDir) {
      return await window.go.main.App.ScanGameModsFromDir(gameId);
    }
    return 0;
  },

  async getGameSaves(gameId: number): Promise<GameSaveSnapshot[]> {
    if (window.go?.main?.App?.GetGameSaves) {
      return (await window.go.main.App.GetGameSaves(gameId)) || [];
    }
    return [];
  },

  async createGameSaveSnapshot(gameId: number, name: string, note: string): Promise<GameSaveSnapshot> {
    if (window.go?.main?.App?.CreateGameSaveSnapshot) {
      return await window.go.main.App.CreateGameSaveSnapshot(gameId, name, note);
    }
    throw new Error('Wails runtime unavailable');
  },

  async restoreGameSaveSnapshot(saveId: number): Promise<void> {
    if (window.go?.main?.App?.RestoreGameSaveSnapshot) {
      await window.go.main.App.RestoreGameSaveSnapshot(saveId);
    }
  },

  async deleteGameSaveSnapshot(saveId: number): Promise<void> {
    if (window.go?.main?.App?.DeleteGameSaveSnapshot) {
      await window.go.main.App.DeleteGameSaveSnapshot(saveId);
    }
  },

  async queryPubgPlayer(apiKey: string, platform: string, playerName: string): Promise<PubgPlayerSummary> {
    if (window.go?.main?.App?.QueryPubgPlayer) {
      return await window.go.main.App.QueryPubgPlayer(apiKey, platform, playerName);
    }
    throw new Error('Wails runtime unavailable');
  },

  async detectPubgConfigPath(): Promise<string> {
    if (window.go?.main?.App?.DetectPubgConfigPath) {
      return await window.go.main.App.DetectPubgConfigPath();
    }
    return '';
  },

  async getPubgProfiles(): Promise<PubgConfigProfile[]> {
    if (window.go?.main?.App?.GetPubgProfiles) {
      return (await window.go.main.App.GetPubgProfiles()) || [];
    }
    return [];
  },

  async backupPubgConfig(customPath: string, name: string, note: string): Promise<PubgConfigProfile> {
    if (window.go?.main?.App?.BackupPubgConfig) {
      return await window.go.main.App.BackupPubgConfig(customPath, name, note);
    }
    throw new Error('Wails runtime unavailable');
  },

  async restorePubgConfig(profileId: number, customPath: string): Promise<void> {
    if (window.go?.main?.App?.RestorePubgConfig) {
      await window.go.main.App.RestorePubgConfig(profileId, customPath);
    }
  },

  async deletePubgProfile(profileId: number): Promise<void> {
    if (window.go?.main?.App?.DeletePubgProfile) {
      await window.go.main.App.DeletePubgProfile(profileId);
    }
  },

  async getCS2LiveState(): Promise<CS2LiveState> {
    if (window.go?.main?.App?.GetCS2LiveState) {
      return await window.go.main.App.GetCS2LiveState();
    }
    return {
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
    };
  },

  onCS2GsiUpdate(callback: (state: CS2LiveState) => void): () => void {
    return subscribeWailsEvent('cs2:gsi_update', (state: CS2LiveState) => {
      if (state) callback(state);
    });
  },

  async setCS2DeathVideoBridge(enabled: boolean): Promise<void> {
    if (window.go?.main?.App?.SetCS2DeathVideoBridge) {
      await window.go.main.App.SetCS2DeathVideoBridge(enabled);
    }
  },

  async detectCS2CfgDir(): Promise<string> {
    if (window.go?.main?.App?.DetectCS2CfgDir) {
      return await window.go.main.App.DetectCS2CfgDir();
    }
    return '';
  },

  async installCS2GSIConfig(cfgDir: string, port: number): Promise<string> {
    if (window.go?.main?.App?.InstallCS2GSIConfig) {
      return await window.go.main.App.InstallCS2GSIConfig(cfgDir, port);
    }
    throw new Error('Wails runtime unavailable');
  },

  async getCS2Crosshairs(): Promise<CS2Crosshair[]> {
    if (window.go?.main?.App?.GetCS2Crosshairs) {
      return (await window.go.main.App.GetCS2Crosshairs()) || [];
    }
    return [];
  },

  async saveCS2Crosshair(c: CS2Crosshair): Promise<CS2Crosshair> {
    if (window.go?.main?.App?.SaveCS2Crosshair) {
      return await window.go.main.App.SaveCS2Crosshair(c);
    }
    return c;
  },

  async deleteCS2Crosshair(id: number): Promise<void> {
    if (window.go?.main?.App?.DeleteCS2Crosshair) {
      await window.go.main.App.DeleteCS2Crosshair(id);
    }
  },

  async queryOW2Player(battleTag: string): Promise<OW2PlayerSummary> {
    if (window.go?.main?.App?.QueryOW2Player) {
      return await window.go.main.App.QueryOW2Player(battleTag);
    }
    throw new Error('Wails runtime unavailable');
  },

  // --- Screenshot & Pin methods ---
  async getScreenshotHotkeyStatus(): Promise<ScreenshotHotkeyStatus> {
    if (window.go?.main?.App?.GetScreenshotHotkeyStatus) {
      return await window.go.main.App.GetScreenshotHotkeyStatus();
    }
    return { enabled: true, hotkey: 'Alt+A', registered: false, conflict: false, message: '' };
  },

  async updateScreenshotHotkey(enabled: boolean, hotkey: string): Promise<ScreenshotHotkeyStatus> {
    if (window.go?.main?.App?.UpdateScreenshotHotkey) {
      return await window.go.main.App.UpdateScreenshotHotkey(enabled, hotkey);
    }
    return { enabled, hotkey, registered: false, conflict: false, message: '' };
  },

  async startScreenshotCapture(): Promise<ScreenshotCaptureResult | null> {
    if (window.go?.main?.App?.StartScreenshotCapture) {
      return await window.go.main.App.StartScreenshotCapture();
    }
    return null;
  },

  async finishScreenshotSession(): Promise<void> {
    if (window.go?.main?.App?.FinishScreenshotSession) {
      await window.go.main.App.FinishScreenshotSession();
    }
  },

  async copyScreenshotToClipboard(dataURL: string): Promise<void> {
    if (window.go?.main?.App?.CopyScreenshotToClipboard) {
      await window.go.main.App.CopyScreenshotToClipboard(dataURL);
    }
  },

  async saveScreenshotToFile(dataURL: string): Promise<string> {
    if (window.go?.main?.App?.SaveScreenshotToFile) {
      return (await window.go.main.App.SaveScreenshotToFile(dataURL)) || '';
    }
    return '';
  },

  async pinScreenshotToScreen(dataURL: string, x: number, y: number): Promise<void> {
    if (window.go?.main?.App?.PinScreenshotToScreen) {
      await window.go.main.App.PinScreenshotToScreen(dataURL, x, y);
    }
  },

  async getPinnedScreenshotCount(): Promise<number> {
    if (window.go?.main?.App?.GetPinnedScreenshotCount) {
      return await window.go.main.App.GetPinnedScreenshotCount();
    }
    return 0;
  },

  async closeAllPinnedScreenshots(): Promise<void> {
    if (window.go?.main?.App?.CloseAllPinnedScreenshots) {
      await window.go.main.App.CloseAllPinnedScreenshots();
    }
  },

  onScreenshotCaptured(callback: (res: ScreenshotCaptureResult) => void): () => void {
    return subscribeWailsEvent('screenshot:captured', (res: ScreenshotCaptureResult) => {
      if (res) callback(res);
    });
  },

  onScreenshotHotkeyStatus(callback: (st: ScreenshotHotkeyStatus) => void): () => void {
    return subscribeWailsEvent('screenshot:hotkey_status', (st: ScreenshotHotkeyStatus) => {
      if (st) callback(st);
    });
  },

  // --- Dev & Utility Toolbox (v2.2.0) ---
  async toolboxComputeHashes(input: string, hmacKey = ''): Promise<ToolboxHashResult> {
    if (window.go?.main?.App?.ToolboxComputeHashes) {
      return await window.go.main.App.ToolboxComputeHashes(input, hmacKey);
    }
    return {
      md5Lower32: '',
      md5Upper32: '',
      md5Lower16: '',
      md5Upper16: '',
      sha1: '',
      sha256: '',
      sha512: '',
      hmacSha256: '',
    };
  },

  async toolboxAESEncrypt(plaintext: string, passphrase: string): Promise<string> {
    if (window.go?.main?.App?.ToolboxAESEncrypt) {
      return await window.go.main.App.ToolboxAESEncrypt(plaintext, passphrase);
    }
    throw new Error('Wails runtime unavailable');
  },

  async toolboxAESDecrypt(ciphertextB64: string, passphrase: string): Promise<string> {
    if (window.go?.main?.App?.ToolboxAESDecrypt) {
      return await window.go.main.App.ToolboxAESDecrypt(ciphertextB64, passphrase);
    }
    throw new Error('Wails runtime unavailable');
  },

  async toolboxQueryIPLocation(query: string, ip138Token = ''): Promise<ToolboxIPLocationResult> {
    if (window.go?.main?.App?.ToolboxQueryIPLocation) {
      return await window.go.main.App.ToolboxQueryIPLocation(query, ip138Token);
    }
    throw new Error('Wails runtime unavailable');
  },

  async queryOW2CNPlayer(battleTag: string, apiBase: string, token = ''): Promise<OW2PlayerSummary> {
    if (window.go?.main?.App?.QueryOW2CNPlayer) {
      return await window.go.main.App.QueryOW2CNPlayer(battleTag, apiBase, token);
    }
    throw new Error('Wails runtime unavailable');
  },

  async openOW2CNStatsWindow(site: 'dashen' | 'blizzard' | 'dd' = 'dashen'): Promise<void> {
    if (window.go?.main?.App?.OpenOW2CNStatsWindow) {
      await window.go.main.App.OpenOW2CNStatsWindow(site);
    }
  },

  // --- Optional AI Voice Plugin (Papagei-style Zero-Shot) ---
  async getVoicePluginStatus(): Promise<VoicePluginStatus> {
    if (window.go?.main?.App?.GetVoicePluginStatus) {
      return await window.go.main.App.GetVoicePluginStatus();
    }
    return {
      installed: false,
      running: false,
      installing: false,
      pluginDir: '',
      installSizeMb: 0,
      endpointUrl: 'http://127.0.0.1:18990',
      backend: '',
      gpuName: '',
      hasNvidia: false,
      recommendedDevice: 'cpu',
      pythonFound: false,
      pythonPath: '',
      refVoices: [],
      lastError: '',
    };
  },

  async installVoicePlugin(zipSourceURL = '', installSeedVC = true): Promise<void> {
    if (window.go?.main?.App?.InstallVoicePlugin) {
      await window.go.main.App.InstallVoicePlugin(zipSourceURL, installSeedVC);
    }
  },

  async startVoicePlugin(): Promise<void> {
    if (window.go?.main?.App?.StartVoicePlugin) {
      await window.go.main.App.StartVoicePlugin();
    }
  },

  async stopVoicePlugin(): Promise<void> {
    if (window.go?.main?.App?.StopVoicePlugin) {
      await window.go.main.App.StopVoicePlugin();
    }
  },

  async uninstallVoicePlugin(): Promise<void> {
    if (window.go?.main?.App?.UninstallVoicePlugin) {
      await window.go.main.App.UninstallVoicePlugin();
    }
  },

  async importVoiceRefClips(): Promise<VoiceRefClip[]> {
    if (window.go?.main?.App?.ImportVoiceRefClips) {
      return (await window.go.main.App.ImportVoiceRefClips()) || [];
    }
    return [];
  },

  async deleteVoiceRefClip(fileName: string): Promise<VoiceRefClip[]> {
    if (window.go?.main?.App?.DeleteVoiceRefClip) {
      return (await window.go.main.App.DeleteVoiceRefClip(fileName)) || [];
    }
    return [];
  },

  async openVoicePluginDir(): Promise<void> {
    if (window.go?.main?.App?.OpenVoicePluginDir) {
      await window.go.main.App.OpenVoicePluginDir();
    }
  },

  onVoicePluginProgress(callback: (p: VoicePluginProgress) => void): () => void {
    return subscribeWailsEvent('voiceplugin:progress', (p: VoicePluginProgress) => {
      if (p) callback(p);
    });
  },

  async getLiveTranslateStatus(): Promise<LiveTranslateStatus | null> {
    if (window.go?.main?.App?.GetLiveTranslateStatus) {
      return await window.go.main.App.GetLiveTranslateStatus();
    }
    return null;
  },

  async listLiveTranslateModels(): Promise<LiveTranslateLocalModel[]> {
    if (window.go?.main?.App?.ListLiveTranslateModels) {
      return (await window.go.main.App.ListLiveTranslateModels()) || [];
    }
    return [];
  },

  async installLiveTranslateASR(): Promise<void> {
    if (window.go?.main?.App?.InstallLiveTranslateASR) {
      await window.go.main.App.InstallLiveTranslateASR();
    }
  },

  async installLiveTranslateLocalLLM(modelKey: string): Promise<void> {
    if (window.go?.main?.App?.InstallLiveTranslateLocalLLM) {
      await window.go.main.App.InstallLiveTranslateLocalLLM(modelKey);
    }
  },

  async installLiveTranslateFullLocal(modelKey: string): Promise<void> {
    if (window.go?.main?.App?.InstallLiveTranslateFullLocal) {
      await window.go.main.App.InstallLiveTranslateFullLocal(modelKey);
    }
  },

  async importLocalTranslateGGUF(): Promise<string> {
    if (window.go?.main?.App?.ImportLocalTranslateGGUF) {
      return (await window.go.main.App.ImportLocalTranslateGGUF()) || '';
    }
    return '';
  },

  async startLiveTranslate(cfg: LiveTranslateConfig): Promise<void> {
    if (window.go?.main?.App?.StartLiveTranslate) {
      await window.go.main.App.StartLiveTranslate(cfg);
    }
  },

  async stopLiveTranslate(): Promise<void> {
    if (window.go?.main?.App?.StopLiveTranslate) {
      await window.go.main.App.StopLiveTranslate();
    }
  },

  async updateLiveTranslateConfig(cfg: LiveTranslateConfig): Promise<void> {
    if (window.go?.main?.App?.UpdateLiveTranslateConfig) {
      await window.go.main.App.UpdateLiveTranslateConfig(cfg);
    }
  },

  async previewLiveTranslateOverlay(cfg: LiveTranslateConfig): Promise<void> {
    if (window.go?.main?.App?.PreviewLiveTranslateOverlay) {
      await window.go.main.App.PreviewLiveTranslateOverlay(cfg);
    }
  },

  async uninstallLiveTranslate(): Promise<void> {
    if (window.go?.main?.App?.UninstallLiveTranslate) {
      await window.go.main.App.UninstallLiveTranslate();
    }
  },

  async openLiveTranslateDir(): Promise<void> {
    if (window.go?.main?.App?.OpenLiveTranslateDir) {
      await window.go.main.App.OpenLiveTranslateDir();
    }
  },

  onLiveTranslateProgress(callback: (p: LiveTranslateProgress) => void): () => void {
    return subscribeWailsEvent('livetranslate:progress', (p: LiveTranslateProgress) => {
      if (p) callback(p);
    });
  },

  onLiveTranslateSubtitle(callback: (sub: LiveTranslateSubtitle) => void): () => void {
    return subscribeWailsEvent('livetranslate:subtitle', (sub: LiveTranslateSubtitle) => {
      if (sub) callback(sub);
    });
  },

  onLiveTranslateLevel(callback: (lvl: number) => void): () => void {
    return subscribeWailsEvent('livetranslate:level', (lvl: number) => {
      if (typeof lvl === 'number') callback(lvl);
    });
  },

  onLiveTranslateStatus(callback: (st: LiveTranslateStatus) => void): () => void {
    return subscribeWailsEvent('livetranslate:status', (st: LiveTranslateStatus) => {
      if (st) callback(st);
    });
  },

  async listVoiceModels(manifestURL = ''): Promise<VoiceModelInfo[]> {
    if (window.go?.main?.App?.ListVoiceModels) {
      return (await window.go.main.App.ListVoiceModels(manifestURL)) || [];
    }
    return [];
  },

  async downloadVoiceModel(modelID: string, downloadURL: string, fileName: string): Promise<void> {
    if (window.go?.main?.App?.DownloadVoiceModel) {
      await window.go.main.App.DownloadVoiceModel(modelID, downloadURL, fileName);
    }
  },

  async importLocalVoiceModels(manifestURL = ''): Promise<VoiceModelInfo[]> {
    if (window.go?.main?.App?.ImportLocalVoiceModels) {
      return (await window.go.main.App.ImportLocalVoiceModels(manifestURL)) || [];
    }
    return [];
  },

  async deleteVoiceModel(fileName: string, manifestURL = ''): Promise<VoiceModelInfo[]> {
    if (window.go?.main?.App?.DeleteVoiceModel) {
      return (await window.go.main.App.DeleteVoiceModel(fileName, manifestURL)) || [];
    }
    return [];
  },

  onVoiceModelProgress(callback: (p: VoiceModelDownloadProgress) => void): () => void {
    return subscribeWailsEvent('voiceplugin:model_progress', (p: VoiceModelDownloadProgress) => {
      if (p) callback(p);
    });
  },

  // --- Novel Reader (Legado 3.0 compatible) ---
  async novelListSources(): Promise<NovelBookSource[]> {
    if (window.go?.main?.App?.NovelListSources) {
      return (await window.go.main.App.NovelListSources()) || [];
    }
    return [];
  },

  async novelImportSourcesJSON(raw: string): Promise<number> {
    if (window.go?.main?.App?.NovelImportSourcesJSON) {
      return await window.go.main.App.NovelImportSourcesJSON(raw);
    }
    return 0;
  },

  async novelImportSourcesURL(rawURL = ''): Promise<number> {
    if (window.go?.main?.App?.NovelImportSourcesURL) {
      return await window.go.main.App.NovelImportSourcesURL(rawURL);
    }
    return 0;
  },

  async novelImportLocalSourcesFile(): Promise<number> {
    if (window.go?.main?.App?.NovelImportLocalSourcesFile) {
      return await window.go.main.App.NovelImportLocalSourcesFile();
    }
    return 0;
  },

  async novelToggleSource(id: string, enabled: boolean): Promise<void> {
    if (window.go?.main?.App?.NovelToggleSource) {
      await window.go.main.App.NovelToggleSource(id, enabled);
    }
  },

  async novelDeleteSource(id: string): Promise<void> {
    if (window.go?.main?.App?.NovelDeleteSource) {
      await window.go.main.App.NovelDeleteSource(id);
    }
  },

  async novelClearCustomSources(): Promise<void> {
    if (window.go?.main?.App?.NovelClearCustomSources) {
      await window.go.main.App.NovelClearCustomSources();
    }
  },

  async novelTestSources(): Promise<NovelSourceTestResult[]> {
    if (window.go?.main?.App?.NovelTestSources) {
      return (await window.go.main.App.NovelTestSources()) || [];
    }
    return [];
  },

  async novelSearch(keyword: string): Promise<NovelAggregatedBook[]> {
    if (window.go?.main?.App?.NovelSearch) {
      return (await window.go.main.App.NovelSearch(keyword)) || [];
    }
    return [];
  },

  async novelGetToc(sourceID: string, bookURL: string): Promise<NovelChapterItem[]> {
    if (window.go?.main?.App?.NovelGetToc) {
      return (await window.go.main.App.NovelGetToc(sourceID, bookURL)) || [];
    }
    return [];
  },

  async novelGetChapterContent(sourceID: string, chapterURL: string, chapterTitle: string): Promise<NovelChapterContent> {
    if (window.go?.main?.App?.NovelGetChapterContent) {
      return await window.go.main.App.NovelGetChapterContent(sourceID, chapterURL, chapterTitle);
    }
    return { title: chapterTitle, paragraphs: [], wordCount: 0, sourceName: '' };
  },

  async novelListShelf(): Promise<NovelShelfBook[]> {
    if (window.go?.main?.App?.NovelListShelf) {
      return (await window.go.main.App.NovelListShelf()) || [];
    }
    return [];
  },

  async novelSaveShelfBook(book: NovelShelfBook): Promise<void> {
    if (window.go?.main?.App?.NovelSaveShelfBook) {
      await window.go.main.App.NovelSaveShelfBook(book);
    }
  },

  async novelRemoveShelfBook(id: string): Promise<void> {
    if (window.go?.main?.App?.NovelRemoveShelfBook) {
      await window.go.main.App.NovelRemoveShelfBook(id);
    }
  },

  async novelImportLocalTXT(): Promise<NovelShelfBook | null> {
    if (window.go?.main?.App?.NovelImportLocalTXT) {
      const b = await window.go.main.App.NovelImportLocalTXT();
      return b && b.id ? b : null;
    }
    return null;
  },

  async previewAramHUDToast(): Promise<void> {
    if (window.go?.main?.App?.PreviewAramHUDToast) {
      await window.go.main.App.PreviewAramHUDToast();
    }
  },

  async getMatchDetail(gameID: number): Promise<MatchDetail | null> {
    if (window.go?.main?.App?.GetMatchDetail) {
      return await window.go.main.App.GetMatchDetail(gameID);
    }
    return null;
  },
};

export interface MatchDetailPlayer {
  summonerName: string;
  puuid: string;
  teamId: number;
  championId: number;
  championName: string;
  champLevel: number;
  win: boolean;
  kills: number;
  deaths: number;
  assists: number;
  damageDealt: number;
  damageTaken: number;
  damagePercent: number;
  goldEarned: number;
  cs: number;
  items: number[];
  multiKill?: string;
}

export interface MatchDetail {
  gameId: number;
  queueName: string;
  gameDuration: number;
  blueWin: boolean;
  blueKills: number;
  redKills: number;
  blueTeam: MatchDetailPlayer[];
  redTeam: MatchDetailPlayer[];
}

export interface NovelBookSource {
  id: string;
  bookSourceName: string;
  bookSourceUrl: string;
  bookSourceGroup?: string;
  enabled: boolean;
  isBuiltIn?: boolean;
  lastLatencyMs?: number;
  lastStatus?: string;
}

export interface NovelBookSourceHit {
  sourceId: string;
  sourceName: string;
  bookUrl: string;
  lastChapter: string;
  latencyMs: number;
}

export interface NovelAggregatedBook {
  key: string;
  name: string;
  author: string;
  kind: string;
  wordCount: string;
  lastChapter: string;
  intro: string;
  coverUrl: string;
  sourceCount: number;
  sources: NovelBookSourceHit[];
}

export interface NovelChapterItem {
  index: number;
  title: string;
  url: string;
}

export interface NovelChapterContent {
  title: string;
  paragraphs: string[];
  wordCount: number;
  sourceName: string;
}

export interface NovelShelfBook {
  id: string;
  name: string;
  author: string;
  coverUrl: string;
  intro: string;
  kind: string;
  lastChapter: string;
  sourceId: string;
  sourceName: string;
  bookUrl: string;
  sources?: NovelBookSourceHit[];
  isLocal: boolean;
  localFile?: string;
  chapterIndex: number;
  chapterTitle: string;
  totalChapters: number;
  scrollPercent: number;
  updatedAt: number;
}

export interface NovelSourceTestResult {
  sourceId: string;
  sourceName: string;
  ok: boolean;
  latencyMs: number;
  detail: string;
}
