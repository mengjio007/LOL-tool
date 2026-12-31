export namespace analysis {
	
	export class ChampionOption {
	    id: number;
	    name: string;
	
	    static createFrom(source: any = {}) {
	        return new ChampionOption(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	    }
	}
	export class ChampionStat {
	    championId: number;
	    championName: string;
	    games: number;
	    wins: number;
	    winRate: number;
	
	    static createFrom(source: any = {}) {
	        return new ChampionStat(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.championId = source["championId"];
	        this.championName = source["championName"];
	        this.games = source["games"];
	        this.wins = source["wins"];
	        this.winRate = source["winRate"];
	    }
	}
	export class RecentMatchItem {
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
	
	    static createFrom(source: any = {}) {
	        return new RecentMatchItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.gameId = source["gameId"];
	        this.queueId = source["queueId"];
	        this.queueName = source["queueName"];
	        this.gameMode = source["gameMode"];
	        this.gameCreation = source["gameCreation"];
	        this.gameDuration = source["gameDuration"];
	        this.championId = source["championId"];
	        this.championName = source["championName"];
	        this.champLevel = source["champLevel"];
	        this.win = source["win"];
	        this.kills = source["kills"];
	        this.deaths = source["deaths"];
	        this.assists = source["assists"];
	        this.damageDealt = source["damageDealt"];
	        this.damageTaken = source["damageTaken"];
	        this.goldEarned = source["goldEarned"];
	        this.cs = source["cs"];
	        this.items = source["items"];
	        this.multiKill = source["multiKill"];
	    }
	}
	export class PlayerAnalysis {
	    summonerId: number;
	    puuid: string;
	    summonerName: string;
	    team: string;
	    isSelf: boolean;
	    role: string;
	    rankTier: string;
	    totalGames: number;
	    wins: number;
	    losses: number;
	    winRate: number;
	    avgKills: number;
	    avgDeaths: number;
	    avgAssists: number;
	    avgKp: number;
	    kda: number;
	    score: number;
	    horseTier: string;
	    horseRank: string;
	    horseName: string;
	    horseTag: string;
	    avgDamage: number;
	    avgDamageTaken: number;
	    avgMitigated: number;
	    avgHeal: number;
	    avgTurretDamage: number;
	    damageShare: number;
	    damageTakenShare: number;
	    healShare: number;
	    guardianRatio: number;
	    pentaCount: number;
	    quadraCount: number;
	    tripleCount: number;
	    streak: number;
	    isTilted: boolean;
	    tags: string[];
	    topChampions: ChampionStat[];
	    recentMatches: RecentMatchItem[];
	    premadeGroup: string;
	    premadeSize: number;
	    userTag: string;
	    userNote: string;
	
	    static createFrom(source: any = {}) {
	        return new PlayerAnalysis(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.summonerId = source["summonerId"];
	        this.puuid = source["puuid"];
	        this.summonerName = source["summonerName"];
	        this.team = source["team"];
	        this.isSelf = source["isSelf"];
	        this.role = source["role"];
	        this.rankTier = source["rankTier"];
	        this.totalGames = source["totalGames"];
	        this.wins = source["wins"];
	        this.losses = source["losses"];
	        this.winRate = source["winRate"];
	        this.avgKills = source["avgKills"];
	        this.avgDeaths = source["avgDeaths"];
	        this.avgAssists = source["avgAssists"];
	        this.avgKp = source["avgKp"];
	        this.kda = source["kda"];
	        this.score = source["score"];
	        this.horseTier = source["horseTier"];
	        this.horseRank = source["horseRank"];
	        this.horseName = source["horseName"];
	        this.horseTag = source["horseTag"];
	        this.avgDamage = source["avgDamage"];
	        this.avgDamageTaken = source["avgDamageTaken"];
	        this.avgMitigated = source["avgMitigated"];
	        this.avgHeal = source["avgHeal"];
	        this.avgTurretDamage = source["avgTurretDamage"];
	        this.damageShare = source["damageShare"];
	        this.damageTakenShare = source["damageTakenShare"];
	        this.healShare = source["healShare"];
	        this.guardianRatio = source["guardianRatio"];
	        this.pentaCount = source["pentaCount"];
	        this.quadraCount = source["quadraCount"];
	        this.tripleCount = source["tripleCount"];
	        this.streak = source["streak"];
	        this.isTilted = source["isTilted"];
	        this.tags = source["tags"];
	        this.topChampions = this.convertValues(source["topChampions"], ChampionStat);
	        this.recentMatches = this.convertValues(source["recentMatches"], RecentMatchItem);
	        this.premadeGroup = source["premadeGroup"];
	        this.premadeSize = source["premadeSize"];
	        this.userTag = source["userTag"];
	        this.userNote = source["userNote"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class MatchAnalysisResult {
	    phase: string;
	    hasData: boolean;
	    blueTeam: PlayerAnalysis[];
	    redTeam: PlayerAnalysis[];
	    lastUpdated: string;
	
	    static createFrom(source: any = {}) {
	        return new MatchAnalysisResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.phase = source["phase"];
	        this.hasData = source["hasData"];
	        this.blueTeam = this.convertValues(source["blueTeam"], PlayerAnalysis);
	        this.redTeam = this.convertValues(source["redTeam"], PlayerAnalysis);
	        this.lastUpdated = source["lastUpdated"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class MatchDetailPlayer {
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
	
	    static createFrom(source: any = {}) {
	        return new MatchDetailPlayer(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.summonerName = source["summonerName"];
	        this.puuid = source["puuid"];
	        this.teamId = source["teamId"];
	        this.championId = source["championId"];
	        this.championName = source["championName"];
	        this.champLevel = source["champLevel"];
	        this.win = source["win"];
	        this.kills = source["kills"];
	        this.deaths = source["deaths"];
	        this.assists = source["assists"];
	        this.damageDealt = source["damageDealt"];
	        this.damageTaken = source["damageTaken"];
	        this.damagePercent = source["damagePercent"];
	        this.goldEarned = source["goldEarned"];
	        this.cs = source["cs"];
	        this.items = source["items"];
	        this.multiKill = source["multiKill"];
	    }
	}
	export class MatchDetail {
	    gameId: number;
	    queueName: string;
	    gameDuration: number;
	    blueWin: boolean;
	    blueKills: number;
	    redKills: number;
	    blueTeam: MatchDetailPlayer[];
	    redTeam: MatchDetailPlayer[];
	
	    static createFrom(source: any = {}) {
	        return new MatchDetail(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.gameId = source["gameId"];
	        this.queueName = source["queueName"];
	        this.gameDuration = source["gameDuration"];
	        this.blueWin = source["blueWin"];
	        this.blueKills = source["blueKills"];
	        this.redKills = source["redKills"];
	        this.blueTeam = this.convertValues(source["blueTeam"], MatchDetailPlayer);
	        this.redTeam = this.convertValues(source["redTeam"], MatchDetailPlayer);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	
	
	export class TodayStats {
	    date: string;
	    games: number;
	    wins: number;
	    losses: number;
	    winRate: number;
	    currentStreak: number;
	    avgKda: number;
	    tiltWarning: boolean;
	
	    static createFrom(source: any = {}) {
	        return new TodayStats(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.date = source["date"];
	        this.games = source["games"];
	        this.wins = source["wins"];
	        this.losses = source["losses"];
	        this.winRate = source["winRate"];
	        this.currentStreak = source["currentStreak"];
	        this.avgKda = source["avgKda"];
	        this.tiltWarning = source["tiltWarning"];
	    }
	}

}

export namespace articles {
	
	export class ArticleMeta {
	    id: string;
	    title: string;
	    summary: string;
	    tag: string;
	    date: string;
	    author: string;
	    file: string;
	
	    static createFrom(source: any = {}) {
	        return new ArticleMeta(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.title = source["title"];
	        this.summary = source["summary"];
	        this.tag = source["tag"];
	        this.date = source["date"];
	        this.author = source["author"];
	        this.file = source["file"];
	    }
	}
	export class ArticleDetail {
	    meta: ArticleMeta;
	    content: string;
	
	    static createFrom(source: any = {}) {
	        return new ArticleDetail(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.meta = this.convertValues(source["meta"], ArticleMeta);
	        this.content = source["content"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace config {
	
	export class AlgorithmConfig {
	    customWeightsEnabled: boolean;
	    damageWeight: number;
	    tankWeight: number;
	    healWeight: number;
	    kdaWeight: number;
	    winRateWeight: number;
	    streakWeight: number;
	    guardianWeight: number;
	    rankTierWeight: number;
	    highlightWeight: number;
	    strictTiltPenalty: boolean;
	
	    static createFrom(source: any = {}) {
	        return new AlgorithmConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.customWeightsEnabled = source["customWeightsEnabled"];
	        this.damageWeight = source["damageWeight"];
	        this.tankWeight = source["tankWeight"];
	        this.healWeight = source["healWeight"];
	        this.kdaWeight = source["kdaWeight"];
	        this.winRateWeight = source["winRateWeight"];
	        this.streakWeight = source["streakWeight"];
	        this.guardianWeight = source["guardianWeight"];
	        this.rankTierWeight = source["rankTierWeight"];
	        this.highlightWeight = source["highlightWeight"];
	        this.strictTiltPenalty = source["strictTiltPenalty"];
	    }
	}
	export class AramBenchTier {
	    name: string;
	    championIds: number[];

	    static createFrom(source: any = {}) {
	        return new AramBenchTier(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.championIds = source["championIds"];
	    }
	}
	export class AramBenchConfig {
	    enabled: boolean;
	    autoSwap: boolean;
	    priorityMode: string;
	    favoriteChampions: number[];
	    priorityTiers: AramBenchTier[];

	    static createFrom(source: any = {}) {
	        return new AramBenchConfig(source);
	    }

	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.enabled = source["enabled"];
	        this.autoSwap = source["autoSwap"];
	        this.priorityMode = source["priorityMode"];
	        this.favoriteChampions = source["favoriteChampions"];
	        this.priorityTiers = this.convertValues(source["priorityTiers"], AramBenchTier);
	    }

		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class LiveTranslateConfig {
	    mode: string;
	    sourceLang: string;
	    targetLang: string;
	    filterLevel: string;
	    localAsrEngine: string;
	    localLlmModel: string;
	    cloudApiBase: string;
	    cloudApiKey: string;
	    cloudModel: string;
	    cloudAsrMode: string;
	    cloudAsrEndpoint: string;
	    cloudAsrKey: string;
	    cloudAsrModel: string;
	    showOverlay: boolean;
	    bilingual: boolean;
	    overlayFontSize: number;
	    overlayOpacity: number;
	    overlayClickThrough: boolean;
	    overlayYPercent: number;
	
	    static createFrom(source: any = {}) {
	        return new LiveTranslateConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.mode = source["mode"];
	        this.sourceLang = source["sourceLang"];
	        this.targetLang = source["targetLang"];
	        this.filterLevel = source["filterLevel"];
	        this.localAsrEngine = source["localAsrEngine"];
	        this.localLlmModel = source["localLlmModel"];
	        this.cloudApiBase = source["cloudApiBase"];
	        this.cloudApiKey = source["cloudApiKey"];
	        this.cloudModel = source["cloudModel"];
	        this.cloudAsrMode = source["cloudAsrMode"];
	        this.cloudAsrEndpoint = source["cloudAsrEndpoint"];
	        this.cloudAsrKey = source["cloudAsrKey"];
	        this.cloudAsrModel = source["cloudAsrModel"];
	        this.showOverlay = source["showOverlay"];
	        this.bilingual = source["bilingual"];
	        this.overlayFontSize = source["overlayFontSize"];
	        this.overlayOpacity = source["overlayOpacity"];
	        this.overlayClickThrough = source["overlayClickThrough"];
	        this.overlayYPercent = source["overlayYPercent"];
	    }
	}
	export class ScreenshotConfig {
	    enabled: boolean;
	    hotkey: string;
	    hideWindowOnCapture: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ScreenshotConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.enabled = source["enabled"];
	        this.hotkey = source["hotkey"];
	        this.hideWindowOnCapture = source["hideWindowOnCapture"];
	    }
	}
	export class GamesHubConfig {
	    enabledModules: string[];
	    autoSwitchOnLaunch: boolean;
	    pubgApiKey: string;
	    pubgPlatform: string;
	    pubgConfigPath: string;
	    cs2GsiEnabled: boolean;
	    cs2GsiPort: number;
	    cs2DeathVideoBridge: boolean;
	    cs2CfgDir: string;
	
	    static createFrom(source: any = {}) {
	        return new GamesHubConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.enabledModules = source["enabledModules"];
	        this.autoSwitchOnLaunch = source["autoSwitchOnLaunch"];
	        this.pubgApiKey = source["pubgApiKey"];
	        this.pubgPlatform = source["pubgPlatform"];
	        this.pubgConfigPath = source["pubgConfigPath"];
	        this.cs2GsiEnabled = source["cs2GsiEnabled"];
	        this.cs2GsiPort = source["cs2GsiPort"];
	        this.cs2DeathVideoBridge = source["cs2DeathVideoBridge"];
	        this.cs2CfgDir = source["cs2CfgDir"];
	    }
	}
	export class FriendChatConfig {
	    enabled: boolean;
	    soundEnabled: boolean;
	    volume: number;
	
	    static createFrom(source: any = {}) {
	        return new FriendChatConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.enabled = source["enabled"];
	        this.soundEnabled = source["soundEnabled"];
	        this.volume = source["volume"];
	    }
	}
	export class WellnessConfig {
	    breakReminderEnabled: boolean;
	    breakIntervalMinutes: number;
	    bedtimeEnabled: boolean;
	    bedtimeHour: number;
	    bedtimeMinute: number;
	    maxGamesTonight: number;
	    autoShutdownAfterMatch: boolean;
	
	    static createFrom(source: any = {}) {
	        return new WellnessConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.breakReminderEnabled = source["breakReminderEnabled"];
	        this.breakIntervalMinutes = source["breakIntervalMinutes"];
	        this.bedtimeEnabled = source["bedtimeEnabled"];
	        this.bedtimeHour = source["bedtimeHour"];
	        this.bedtimeMinute = source["bedtimeMinute"];
	        this.maxGamesTonight = source["maxGamesTonight"];
	        this.autoShutdownAfterMatch = source["autoShutdownAfterMatch"];
	    }
	}
	export class SoundPackConfig {
	    enabled: boolean;
	    volume: number;
	    firstBlood: boolean;
	    multiKill: boolean;
	    objectiveSteal: boolean;
	    deathStreak: boolean;
	
	    static createFrom(source: any = {}) {
	        return new SoundPackConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.enabled = source["enabled"];
	        this.volume = source["volume"];
	        this.firstBlood = source["firstBlood"];
	        this.multiKill = source["multiKill"];
	        this.objectiveSteal = source["objectiveSteal"];
	        this.deathStreak = source["deathStreak"];
	    }
	}
	export class TiltGuardConfig {
	    enabled: boolean;
	    pauseAutoQueueOnTilt: boolean;
	    lossStreakLimit: number;
	
	    static createFrom(source: any = {}) {
	        return new TiltGuardConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.enabled = source["enabled"];
	        this.pauseAutoQueueOnTilt = source["pauseAutoQueueOnTilt"];
	        this.lossStreakLimit = source["lossStreakLimit"];
	    }
	}
	export class DeathVideoConfig {
	    enabled: boolean;
	    source: string;
	    localFolder: string;
	    volume: number;
	    autoCloseOnRespawn: boolean;
	    showCountdown: boolean;
	    minRespawnSeconds: number;
	
	    static createFrom(source: any = {}) {
	        return new DeathVideoConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.enabled = source["enabled"];
	        this.source = source["source"];
	        this.localFolder = source["localFolder"];
	        this.volume = source["volume"];
	        this.autoCloseOnRespawn = source["autoCloseOnRespawn"];
	        this.showCountdown = source["showCountdown"];
	        this.minRespawnSeconds = source["minRespawnSeconds"];
	    }
	}
	export class Config {
	    autoAccept: boolean;
	    acceptDelayMs: number;
	    autoQueue: boolean;
	    targetMembers: number;
	    autoPlayAgain: boolean;
	    autoHonor: boolean;
	    startWithOS: boolean;
	    minimizeToTray: boolean;
	    alwaysOnTop: boolean;
	    theme: string;
	    fontScale: string;
	    algorithm: AlgorithmConfig;
	    deathVideo: DeathVideoConfig;
	    aramBench: AramBenchConfig;
	    tiltGuard: TiltGuardConfig;
	    soundPack: SoundPackConfig;
	    wellness: WellnessConfig;
	    friendChat: FriendChatConfig;
	    gamesHub: GamesHubConfig;
	    screenshot: ScreenshotConfig;
	    liveTranslate: LiveTranslateConfig;
	
	    static createFrom(source: any = {}) {
	        return new Config(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.autoAccept = source["autoAccept"];
	        this.acceptDelayMs = source["acceptDelayMs"];
	        this.autoQueue = source["autoQueue"];
	        this.targetMembers = source["targetMembers"];
	        this.autoPlayAgain = source["autoPlayAgain"];
	        this.autoHonor = source["autoHonor"];
	        this.startWithOS = source["startWithOS"];
	        this.minimizeToTray = source["minimizeToTray"];
	        this.alwaysOnTop = source["alwaysOnTop"];
	        this.theme = source["theme"];
	        this.fontScale = source["fontScale"];
	        this.algorithm = this.convertValues(source["algorithm"], AlgorithmConfig);
	        this.deathVideo = this.convertValues(source["deathVideo"], DeathVideoConfig);
	        this.aramBench = this.convertValues(source["aramBench"], AramBenchConfig);
	        this.tiltGuard = this.convertValues(source["tiltGuard"], TiltGuardConfig);
	        this.soundPack = this.convertValues(source["soundPack"], SoundPackConfig);
	        this.wellness = this.convertValues(source["wellness"], WellnessConfig);
	        this.friendChat = this.convertValues(source["friendChat"], FriendChatConfig);
	        this.gamesHub = this.convertValues(source["gamesHub"], GamesHubConfig);
	        this.screenshot = this.convertValues(source["screenshot"], ScreenshotConfig);
	        this.liveTranslate = this.convertValues(source["liveTranslate"], LiveTranslateConfig);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	
	
	
	
	
	

}

export namespace db {
	
	export class CS2Crosshair {
	    id: number;
	    name: string;
	    author: string;
	    code: string;
	    tags: string;
	    isFavorite: boolean;
	    // Go type: time
	    createdAt: any;
	
	    static createFrom(source: any = {}) {
	        return new CS2Crosshair(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.author = source["author"];
	        this.code = source["code"];
	        this.tags = source["tags"];
	        this.isFavorite = source["isFavorite"];
	        this.createdAt = this.convertValues(source["createdAt"], null);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class GameMod {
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
	    // Go type: time
	    updatedAt: any;
	
	    static createFrom(source: any = {}) {
	        return new GameMod(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.gameId = source["gameId"];
	        this.name = source["name"];
	        this.version = source["version"];
	        this.category = source["category"];
	        this.sourceUrl = source["sourceUrl"];
	        this.filePath = source["filePath"];
	        this.enabled = source["enabled"];
	        this.dependencies = source["dependencies"];
	        this.notes = source["notes"];
	        this.updatedAt = this.convertValues(source["updatedAt"], null);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class GameSaveSnapshot {
	    id: number;
	    gameId: number;
	    name: string;
	    note: string;
	    zipPath: string;
	    sizeBytes: number;
	    // Go type: time
	    createdAt: any;
	
	    static createFrom(source: any = {}) {
	        return new GameSaveSnapshot(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.gameId = source["gameId"];
	        this.name = source["name"];
	        this.note = source["note"];
	        this.zipPath = source["zipPath"];
	        this.sizeBytes = source["sizeBytes"];
	        this.createdAt = this.convertValues(source["createdAt"], null);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class PlayerNote {
	    puuid: string;
	    summonerName: string;
	    tag: string;
	    note: string;
	    // Go type: time
	    updatedAt: any;
	
	    static createFrom(source: any = {}) {
	        return new PlayerNote(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.puuid = source["puuid"];
	        this.summonerName = source["summonerName"];
	        this.tag = source["tag"];
	        this.note = source["note"];
	        this.updatedAt = this.convertValues(source["updatedAt"], null);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class PubgConfigProfile {
	    id: number;
	    name: string;
	    note: string;
	    filePath: string;
	    // Go type: time
	    createdAt: any;
	
	    static createFrom(source: any = {}) {
	        return new PubgConfigProfile(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.note = source["note"];
	        this.filePath = source["filePath"];
	        this.createdAt = this.convertValues(source["createdAt"], null);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class SingleplayerGame {
	    id: number;
	    name: string;
	    slug: string;
	    installDir: string;
	    modDir: string;
	    saveDir: string;
	    exeName: string;
	    notes: string;
	    coverColor: string;
	    // Go type: time
	    createdAt: any;
	    // Go type: time
	    updatedAt: any;
	
	    static createFrom(source: any = {}) {
	        return new SingleplayerGame(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.slug = source["slug"];
	        this.installDir = source["installDir"];
	        this.modDir = source["modDir"];
	        this.saveDir = source["saveDir"];
	        this.exeName = source["exeName"];
	        this.notes = source["notes"];
	        this.coverColor = source["coverColor"];
	        this.createdAt = this.convertValues(source["createdAt"], null);
	        this.updatedAt = this.convertValues(source["updatedAt"], null);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class VideoHistory {
	    id: number;
	    platformKey: string;
	    triggerType: string;
	    championName: string;
	    durationSec: number;
	    // Go type: time
	    createdAt: any;
	
	    static createFrom(source: any = {}) {
	        return new VideoHistory(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.platformKey = source["platformKey"];
	        this.triggerType = source["triggerType"];
	        this.championName = source["championName"];
	        this.durationSec = source["durationSec"];
	        this.createdAt = this.convertValues(source["createdAt"], null);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class VideoPlatform {
	    id: number;
	    key: string;
	    name: string;
	    url: string;
	    windowWidth: number;
	    windowHeight: number;
	    profileDir: string;
	    isActive: boolean;
	    // Go type: time
	    createdAt: any;
	    // Go type: time
	    updatedAt: any;
	
	    static createFrom(source: any = {}) {
	        return new VideoPlatform(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.key = source["key"];
	        this.name = source["name"];
	        this.url = source["url"];
	        this.windowWidth = source["windowWidth"];
	        this.windowHeight = source["windowHeight"];
	        this.profileDir = source["profileDir"];
	        this.isActive = source["isActive"];
	        this.createdAt = this.convertValues(source["createdAt"], null);
	        this.updatedAt = this.convertValues(source["updatedAt"], null);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace games {
	
	export class CS2LiveState {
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
	
	    static createFrom(source: any = {}) {
	        return new CS2LiveState(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.connected = source["connected"];
	        this.mapName = source["mapName"];
	        this.mode = source["mode"];
	        this.mapPhase = source["mapPhase"];
	        this.roundPhase = source["roundPhase"];
	        this.roundNum = source["roundNum"];
	        this.scoreCT = source["scoreCT"];
	        this.scoreT = source["scoreT"];
	        this.playerName = source["playerName"];
	        this.team = source["team"];
	        this.health = source["health"];
	        this.armor = source["armor"];
	        this.money = source["money"];
	        this.kills = source["kills"];
	        this.deaths = source["deaths"];
	        this.assists = source["assists"];
	        this.mvps = source["mvps"];
	        this.activeWeapon = source["activeWeapon"];
	        this.updatedAt = source["updatedAt"];
	    }
	}
	export class OW2RecentMatch {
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
	
	    static createFrom(source: any = {}) {
	        return new OW2RecentMatch(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.mapName = source["mapName"];
	        this.hero = source["hero"];
	        this.mode = source["mode"];
	        this.result = source["result"];
	        this.eliminations = source["eliminations"];
	        this.deaths = source["deaths"];
	        this.assists = source["assists"];
	        this.damage = source["damage"];
	        this.healing = source["healing"];
	        this.duration = source["duration"];
	        this.playedAt = source["playedAt"];
	    }
	}
	export class OW2RoleRank {
	    role: string;
	    division: string;
	    tier: number;
	    rankIcon: string;
	
	    static createFrom(source: any = {}) {
	        return new OW2RoleRank(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.role = source["role"];
	        this.division = source["division"];
	        this.tier = source["tier"];
	        this.rankIcon = source["rankIcon"];
	    }
	}
	export class OW2PlayerSummary {
	    battleTag: string;
	    username: string;
	    avatar: string;
	    title: string;
	    endorsement: number;
	    privacy: string;
	    region: string;
	    source: string;
	    gamesPlayed: number;
	    winRate: number;
	    ranks: OW2RoleRank[];
	    recentMatches: OW2RecentMatch[];
	    fetchedAt: string;
	
	    static createFrom(source: any = {}) {
	        return new OW2PlayerSummary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.battleTag = source["battleTag"];
	        this.username = source["username"];
	        this.avatar = source["avatar"];
	        this.title = source["title"];
	        this.endorsement = source["endorsement"];
	        this.privacy = source["privacy"];
	        this.region = source["region"];
	        this.source = source["source"];
	        this.gamesPlayed = source["gamesPlayed"];
	        this.winRate = source["winRate"];
	        this.ranks = this.convertValues(source["ranks"], OW2RoleRank);
	        this.recentMatches = this.convertValues(source["recentMatches"], OW2RecentMatch);
	        this.fetchedAt = source["fetchedAt"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	
	export class PubgModeStats {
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
	
	    static createFrom(source: any = {}) {
	        return new PubgModeStats(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.mode = source["mode"];
	        this.roundsPlayed = source["roundsPlayed"];
	        this.wins = source["wins"];
	        this.top10s = source["top10s"];
	        this.kills = source["kills"];
	        this.assists = source["assists"];
	        this.losses = source["losses"];
	        this.damageDealt = source["damageDealt"];
	        this.headshotKills = source["headshotKills"];
	        this.longestKill = source["longestKill"];
	        this.avgDamage = source["avgDamage"];
	        this.kd = source["kd"];
	        this.winRate = source["winRate"];
	    }
	}
	export class PubgPlayerSummary {
	    playerId: string;
	    playerName: string;
	    platform: string;
	    recentMatchIds: string[];
	    modes: PubgModeStats[];
	    fetchedAt: string;
	
	    static createFrom(source: any = {}) {
	        return new PubgPlayerSummary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.playerId = source["playerId"];
	        this.playerName = source["playerName"];
	        this.platform = source["platform"];
	        this.recentMatchIds = source["recentMatchIds"];
	        this.modes = this.convertValues(source["modes"], PubgModeStats);
	        this.fetchedAt = source["fetchedAt"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class RunningGameInfo {
	    moduleId: string;
	    displayName: string;
	    processName: string;
	    gameId: number;
	    startedAt: string;
	
	    static createFrom(source: any = {}) {
	        return new RunningGameInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.moduleId = source["moduleId"];
	        this.displayName = source["displayName"];
	        this.processName = source["processName"];
	        this.gameId = source["gameId"];
	        this.startedAt = source["startedAt"];
	    }
	}

}

export namespace lcu {
	
	export class ChatMessage {
	    id: string;
	    conversationId: string;
	    fromPid: string;
	    fromSummonerId: number;
	    body: string;
	    timestamp: string;
	    type: string;
	    isSelf: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ChatMessage(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.conversationId = source["conversationId"];
	        this.fromPid = source["fromPid"];
	        this.fromSummonerId = source["fromSummonerId"];
	        this.body = source["body"];
	        this.timestamp = source["timestamp"];
	        this.type = source["type"];
	        this.isSelf = source["isSelf"];
	    }
	}
	export class FriendInfo {
	    pid: string;
	    puuid: string;
	    summonerId: number;
	    name: string;
	    gameName: string;
	    gameTag: string;
	    availability: string;
	    statusMessage: string;
	    gameStatus: string;
	    groupName: string;
	
	    static createFrom(source: any = {}) {
	        return new FriendInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.pid = source["pid"];
	        this.puuid = source["puuid"];
	        this.summonerId = source["summonerId"];
	        this.name = source["name"];
	        this.gameName = source["gameName"];
	        this.gameTag = source["gameTag"];
	        this.availability = source["availability"];
	        this.statusMessage = source["statusMessage"];
	        this.gameStatus = source["gameStatus"];
	        this.groupName = source["groupName"];
	    }
	}
	export class SummonerInfo {
	    summonerId: number;
	    puuid: string;
	    displayName: string;
	    gameName: string;
	    tagLine: string;
	    profileIconId: number;
	    summonerLevel: number;
	
	    static createFrom(source: any = {}) {
	        return new SummonerInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.summonerId = source["summonerId"];
	        this.puuid = source["puuid"];
	        this.displayName = source["displayName"];
	        this.gameName = source["gameName"];
	        this.tagLine = source["tagLine"];
	        this.profileIconId = source["profileIconId"];
	        this.summonerLevel = source["summonerLevel"];
	    }
	}

}

export namespace livetranslate {
	
	export class LocalModelInfo {
	    key: string;
	    name: string;
	    fileName: string;
	    sizeMb: number;
	    installed: boolean;
	    isCustom: boolean;
	
	    static createFrom(source: any = {}) {
	        return new LocalModelInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.key = source["key"];
	        this.name = source["name"];
	        this.fileName = source["fileName"];
	        this.sizeMb = source["sizeMb"];
	        this.installed = source["installed"];
	        this.isCustom = source["isCustom"];
	    }
	}
	export class Status {
	    asrInstalled: boolean;
	    whisperInstalled: boolean;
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
	    models: LocalModelInfo[];
	
	    static createFrom(source: any = {}) {
	        return new Status(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.asrInstalled = source["asrInstalled"];
	        this.whisperInstalled = source["whisperInstalled"];
	        this.llamaInstalled = source["llamaInstalled"];
	        this.llmInstalled = source["llmInstalled"];
	        this.running = source["running"];
	        this.installing = source["installing"];
	        this.activeMode = source["activeMode"];
	        this.backendLabel = source["backendLabel"];
	        this.pluginDir = source["pluginDir"];
	        this.installSizeMb = source["installSizeMb"];
	        this.lastLatencyMs = source["lastLatencyMs"];
	        this.filteredCount = source["filteredCount"];
	        this.lastError = source["lastError"];
	        this.models = this.convertValues(source["models"], LocalModelInfo);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace main {
	
	export class SoundboardClip {
	    name: string;
	    fileName: string;
	    sizeBytes: number;
	
	    static createFrom(source: any = {}) {
	        return new SoundboardClip(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.fileName = source["fileName"];
	        this.sizeBytes = source["sizeBytes"];
	    }
	}

}

export namespace novel {
	
	export class BookSourceHit {
	    sourceId: string;
	    sourceName: string;
	    bookUrl: string;
	    lastChapter: string;
	    latencyMs: number;
	
	    static createFrom(source: any = {}) {
	        return new BookSourceHit(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.sourceId = source["sourceId"];
	        this.sourceName = source["sourceName"];
	        this.bookUrl = source["bookUrl"];
	        this.lastChapter = source["lastChapter"];
	        this.latencyMs = source["latencyMs"];
	    }
	}
	export class AggregatedBook {
	    key: string;
	    name: string;
	    author: string;
	    kind: string;
	    wordCount: string;
	    lastChapter: string;
	    intro: string;
	    coverUrl: string;
	    sourceCount: number;
	    sources: BookSourceHit[];
	
	    static createFrom(source: any = {}) {
	        return new AggregatedBook(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.key = source["key"];
	        this.name = source["name"];
	        this.author = source["author"];
	        this.kind = source["kind"];
	        this.wordCount = source["wordCount"];
	        this.lastChapter = source["lastChapter"];
	        this.intro = source["intro"];
	        this.coverUrl = source["coverUrl"];
	        this.sourceCount = source["sourceCount"];
	        this.sources = this.convertValues(source["sources"], BookSourceHit);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class RuleContent {
	    content?: string;
	    nextContentUrl?: string;
	    replaceRegex?: string;
	
	    static createFrom(source: any = {}) {
	        return new RuleContent(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.content = source["content"];
	        this.nextContentUrl = source["nextContentUrl"];
	        this.replaceRegex = source["replaceRegex"];
	    }
	}
	export class RuleToc {
	    chapterList?: string;
	    chapterName?: string;
	    chapterUrl?: string;
	    nextTocUrl?: string;
	
	    static createFrom(source: any = {}) {
	        return new RuleToc(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.chapterList = source["chapterList"];
	        this.chapterName = source["chapterName"];
	        this.chapterUrl = source["chapterUrl"];
	        this.nextTocUrl = source["nextTocUrl"];
	    }
	}
	export class RuleBookInfo {
	    name?: string;
	    author?: string;
	    intro?: string;
	    coverUrl?: string;
	    lastChapter?: string;
	    tocUrl?: string;
	
	    static createFrom(source: any = {}) {
	        return new RuleBookInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.author = source["author"];
	        this.intro = source["intro"];
	        this.coverUrl = source["coverUrl"];
	        this.lastChapter = source["lastChapter"];
	        this.tocUrl = source["tocUrl"];
	    }
	}
	export class RuleSearch {
	    bookList?: string;
	    name?: string;
	    author?: string;
	    kind?: string;
	    wordCount?: string;
	    lastChapter?: string;
	    intro?: string;
	    coverUrl?: string;
	    bookUrl?: string;
	
	    static createFrom(source: any = {}) {
	        return new RuleSearch(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.bookList = source["bookList"];
	        this.name = source["name"];
	        this.author = source["author"];
	        this.kind = source["kind"];
	        this.wordCount = source["wordCount"];
	        this.lastChapter = source["lastChapter"];
	        this.intro = source["intro"];
	        this.coverUrl = source["coverUrl"];
	        this.bookUrl = source["bookUrl"];
	    }
	}
	export class BookSource {
	    id: string;
	    bookSourceName: string;
	    bookSourceUrl: string;
	    bookSourceGroup?: string;
	    bookSourceType?: number;
	    enabled: boolean;
	    header?: string;
	    searchUrl?: string;
	    ruleSearch?: RuleSearch;
	    ruleBookInfo?: RuleBookInfo;
	    ruleToc?: RuleToc;
	    ruleContent?: RuleContent;
	    isBuiltIn?: boolean;
	    lastLatencyMs?: number;
	    lastStatus?: string;
	
	    static createFrom(source: any = {}) {
	        return new BookSource(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.bookSourceName = source["bookSourceName"];
	        this.bookSourceUrl = source["bookSourceUrl"];
	        this.bookSourceGroup = source["bookSourceGroup"];
	        this.bookSourceType = source["bookSourceType"];
	        this.enabled = source["enabled"];
	        this.header = source["header"];
	        this.searchUrl = source["searchUrl"];
	        this.ruleSearch = this.convertValues(source["ruleSearch"], RuleSearch);
	        this.ruleBookInfo = this.convertValues(source["ruleBookInfo"], RuleBookInfo);
	        this.ruleToc = this.convertValues(source["ruleToc"], RuleToc);
	        this.ruleContent = this.convertValues(source["ruleContent"], RuleContent);
	        this.isBuiltIn = source["isBuiltIn"];
	        this.lastLatencyMs = source["lastLatencyMs"];
	        this.lastStatus = source["lastStatus"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class ChapterContent {
	    title: string;
	    paragraphs: string[];
	    wordCount: number;
	    sourceName: string;
	
	    static createFrom(source: any = {}) {
	        return new ChapterContent(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.title = source["title"];
	        this.paragraphs = source["paragraphs"];
	        this.wordCount = source["wordCount"];
	        this.sourceName = source["sourceName"];
	    }
	}
	export class ChapterItem {
	    index: number;
	    title: string;
	    url: string;
	
	    static createFrom(source: any = {}) {
	        return new ChapterItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.index = source["index"];
	        this.title = source["title"];
	        this.url = source["url"];
	    }
	}
	
	
	
	
	export class ShelfBook {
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
	    sources?: BookSourceHit[];
	    isLocal: boolean;
	    localFile?: string;
	    chapterIndex: number;
	    chapterTitle: string;
	    totalChapters: number;
	    scrollPercent: number;
	    updatedAt: number;
	
	    static createFrom(source: any = {}) {
	        return new ShelfBook(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.author = source["author"];
	        this.coverUrl = source["coverUrl"];
	        this.intro = source["intro"];
	        this.kind = source["kind"];
	        this.lastChapter = source["lastChapter"];
	        this.sourceId = source["sourceId"];
	        this.sourceName = source["sourceName"];
	        this.bookUrl = source["bookUrl"];
	        this.sources = this.convertValues(source["sources"], BookSourceHit);
	        this.isLocal = source["isLocal"];
	        this.localFile = source["localFile"];
	        this.chapterIndex = source["chapterIndex"];
	        this.chapterTitle = source["chapterTitle"];
	        this.totalChapters = source["totalChapters"];
	        this.scrollPercent = source["scrollPercent"];
	        this.updatedAt = source["updatedAt"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class SourceTestResult {
	    sourceId: string;
	    sourceName: string;
	    ok: boolean;
	    latencyMs: number;
	    detail: string;
	
	    static createFrom(source: any = {}) {
	        return new SourceTestResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.sourceId = source["sourceId"];
	        this.sourceName = source["sourceName"];
	        this.ok = source["ok"];
	        this.latencyMs = source["latencyMs"];
	        this.detail = source["detail"];
	    }
	}

}

export namespace screenshot {
	
	export class CaptureResult {
	    dataUrl: string;
	    width: number;
	    height: number;
	
	    static createFrom(source: any = {}) {
	        return new CaptureResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.dataUrl = source["dataUrl"];
	        this.width = source["width"];
	        this.height = source["height"];
	    }
	}
	export class HotkeyStatus {
	    enabled: boolean;
	    hotkey: string;
	    registered: boolean;
	    conflict: boolean;
	    message: string;
	
	    static createFrom(source: any = {}) {
	        return new HotkeyStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.enabled = source["enabled"];
	        this.hotkey = source["hotkey"];
	        this.registered = source["registered"];
	        this.conflict = source["conflict"];
	        this.message = source["message"];
	    }
	}

}

export namespace service {
	
	export class LogEntry {
	    time: string;
	    level: string;
	    message: string;
	
	    static createFrom(source: any = {}) {
	        return new LogEntry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.time = source["time"];
	        this.level = source["level"];
	        this.message = source["message"];
	    }
	}
	export class ServiceStatus {
	    connected: boolean;
	    port: number;
	    phase: string;
	    summoner?: lcu.SummonerInfo;
	    statusMessage: string;
	    lobbyMembers: number;
	    lobbyReady: boolean;
	    targetMembers: number;
	
	    static createFrom(source: any = {}) {
	        return new ServiceStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.connected = source["connected"];
	        this.port = source["port"];
	        this.phase = source["phase"];
	        this.summoner = this.convertValues(source["summoner"], lcu.SummonerInfo);
	        this.statusMessage = source["statusMessage"];
	        this.lobbyMembers = source["lobbyMembers"];
	        this.lobbyReady = source["lobbyReady"];
	        this.targetMembers = source["targetMembers"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace sysmon {
	
	export class SystemHealth {
	    cpuPercent: number;
	    memUsedGb: number;
	    memTotalGb: number;
	    memPercent: number;
	    pingMs: number;
	    jitterMs: number;
	    networkStatus: string;
	    probeTarget: string;
	    checkedAt: string;
	
	    static createFrom(source: any = {}) {
	        return new SystemHealth(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.cpuPercent = source["cpuPercent"];
	        this.memUsedGb = source["memUsedGb"];
	        this.memTotalGb = source["memTotalGb"];
	        this.memPercent = source["memPercent"];
	        this.pingMs = source["pingMs"];
	        this.jitterMs = source["jitterMs"];
	        this.networkStatus = source["networkStatus"];
	        this.probeTarget = source["probeTarget"];
	        this.checkedAt = source["checkedAt"];
	    }
	}

}

export namespace toolbox {
	
	export class HashResult {
	    md5Lower32: string;
	    md5Upper32: string;
	    md5Lower16: string;
	    md5Upper16: string;
	    sha1: string;
	    sha256: string;
	    sha512: string;
	    hmacSha256: string;
	
	    static createFrom(source: any = {}) {
	        return new HashResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.md5Lower32 = source["md5Lower32"];
	        this.md5Upper32 = source["md5Upper32"];
	        this.md5Lower16 = source["md5Lower16"];
	        this.md5Upper16 = source["md5Upper16"];
	        this.sha1 = source["sha1"];
	        this.sha256 = source["sha256"];
	        this.sha512 = source["sha512"];
	        this.hmacSha256 = source["hmacSha256"];
	    }
	}
	export class IPLocationResult {
	    ip: string;
	    resolvedFrom: string;
	    country: string;
	    province: string;
	    city: string;
	    isp: string;
	    fullAddr: string;
	    source: string;
	    ip138Url: string;
	
	    static createFrom(source: any = {}) {
	        return new IPLocationResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ip = source["ip"];
	        this.resolvedFrom = source["resolvedFrom"];
	        this.country = source["country"];
	        this.province = source["province"];
	        this.city = source["city"];
	        this.isp = source["isp"];
	        this.fullAddr = source["fullAddr"];
	        this.source = source["source"];
	        this.ip138Url = source["ip138Url"];
	    }
	}

}

export namespace updater {
	
	export class UpdateInfo {
	    currentVersion: string;
	    latestVersion: string;
	    hasUpdate: boolean;
	    releaseName: string;
	    releaseNotes: string;
	    releaseUrl: string;
	    gitCodeUrl: string;
	    downloadUrl: string;
	    assetSize: number;
	    publishedAt: string;
	    sourceChannel: string;
	
	    static createFrom(source: any = {}) {
	        return new UpdateInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.currentVersion = source["currentVersion"];
	        this.latestVersion = source["latestVersion"];
	        this.hasUpdate = source["hasUpdate"];
	        this.releaseName = source["releaseName"];
	        this.releaseNotes = source["releaseNotes"];
	        this.releaseUrl = source["releaseUrl"];
	        this.gitCodeUrl = source["gitCodeUrl"];
	        this.downloadUrl = source["downloadUrl"];
	        this.assetSize = source["assetSize"];
	        this.publishedAt = source["publishedAt"];
	        this.sourceChannel = source["sourceChannel"];
	    }
	}

}

export namespace vbcable {
	
	export class BridgeStats {
	    connected: boolean;
	    packetsWritten: number;
	    peakPercent: number;
	    lastError: string;
	
	    static createFrom(source: any = {}) {
	        return new BridgeStats(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.connected = source["connected"];
	        this.packetsWritten = source["packetsWritten"];
	        this.peakPercent = source["peakPercent"];
	        this.lastError = source["lastError"];
	    }
	}

}

export namespace voiceplugin {
	
	export class RefVoiceClip {
	    name: string;
	    fileName: string;
	    sizeBytes: number;
	
	    static createFrom(source: any = {}) {
	        return new RefVoiceClip(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.fileName = source["fileName"];
	        this.sizeBytes = source["sizeBytes"];
	    }
	}
	export class PluginStatus {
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
	    refVoices: RefVoiceClip[];
	    lastError: string;
	
	    static createFrom(source: any = {}) {
	        return new PluginStatus(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.installed = source["installed"];
	        this.running = source["running"];
	        this.installing = source["installing"];
	        this.pluginDir = source["pluginDir"];
	        this.installSizeMb = source["installSizeMb"];
	        this.endpointUrl = source["endpointUrl"];
	        this.backend = source["backend"];
	        this.gpuName = source["gpuName"];
	        this.hasNvidia = source["hasNvidia"];
	        this.recommendedDevice = source["recommendedDevice"];
	        this.pythonFound = source["pythonFound"];
	        this.pythonPath = source["pythonPath"];
	        this.refVoices = this.convertValues(source["refVoices"], RefVoiceClip);
	        this.lastError = source["lastError"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class VoiceModelInfo {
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
	
	    static createFrom(source: any = {}) {
	        return new VoiceModelInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.emoji = source["emoji"];
	        this.category = source["category"];
	        this.description = source["description"];
	        this.defaultPitch = source["defaultPitch"];
	        this.fileName = source["fileName"];
	        this.indexFileName = source["indexFileName"];
	        this.downloadUrl = source["downloadUrl"];
	        this.sizeMb = source["sizeMb"];
	        this.installed = source["installed"];
	        this.isCustom = source["isCustom"];
	    }
	}

}

