import { useState, useEffect } from 'react';
import {
  Search,
  User,
  Loader2,
  Sparkles,
  Swords,
  Shield,
  Flame,
  Award,
  Crown,
  AlertTriangle,
  History,
  X,
  BookOpen,
  ChevronDown,
  ChevronUp,
} from 'lucide-react';
import type { PlayerAnalysis, SummonerInfo, MatchDetail, MatchDetailPlayer } from '../services/wailsBridge';
import { WailsBridge } from '../services/wailsBridge';
import type { translations } from '../i18n/translations';

interface PlayerSearchViewProps {
  t: (typeof translations)['zh'];
  clientConnected: boolean;
  currentSummoner?: SummonerInfo | null;
  onViewAlgorithm: () => void;
  autoLoadSelfToken?: number;
}

function formatMatchDuration(sec: number): string {
  const m = Math.floor(sec / 60);
  const s = sec % 60;
  return `${m}分${String(s).padStart(2, '0')}秒`;
}

function formatRelativeTime(ms: number): string {
  if (!ms) return '';
  const diffMin = Math.floor((Date.now() - ms) / 60000);
  if (diffMin < 1) return '刚刚';
  if (diffMin < 60) return `${diffMin}分钟前`;
  const diffHr = Math.floor(diffMin / 60);
  if (diffHr < 24) return `${diffHr}小时前`;
  const d = new Date(ms);
  return `${d.getMonth() + 1}-${d.getDate()} ${String(d.getHours()).padStart(2, '0')}:${String(d.getMinutes()).padStart(2, '0')}`;
}

export function PlayerSearchView({
  t,
  clientConnected,
  currentSummoner,
  onViewAlgorithm,
  autoLoadSelfToken = 0,
}: PlayerSearchViewProps) {
  const [query, setQuery] = useState('');
  const [isLoading, setIsLoading] = useState(false);
  const [errorMsg, setErrorMsg] = useState<string | null>(null);
  const [result, setResult] = useState<PlayerAnalysis | null>(null);
  const [queueFilter, setQueueFilter] = useState<string>('all');
  const [expandedGameId, setExpandedGameId] = useState<number | null>(null);
  const [matchDetailCache, setMatchDetailCache] = useState<Record<number, MatchDetail>>({});
  const [loadingGameId, setLoadingGameId] = useState<number | null>(null);

  const toggleMatchDetail = async (gameId: number) => {
    if (expandedGameId === gameId) {
      setExpandedGameId(null);
      return;
    }
    setExpandedGameId(gameId);
    if (matchDetailCache[gameId]) return;
    setLoadingGameId(gameId);
    try {
      const detail = await WailsBridge.getMatchDetail(gameId);
      if (detail) {
        setMatchDetailCache((prev) => ({ ...prev, [gameId]: detail }));
      }
    } catch {
      // ignore
    } finally {
      setLoadingGameId((cur) => (cur === gameId ? null : cur));
    }
  };
  const [recentSearches, setRecentSearches] = useState<string[]>(() => {
    try {
      const saved = localStorage.getItem('lol_helper_recent_searches');
      return saved ? JSON.parse(saved) : [];
    } catch {
      return [];
    }
  });

  const saveRecentSearch = (name: string) => {
    if (!name.trim()) return;
    try {
      const next = [name.trim(), ...recentSearches.filter((s) => s !== name.trim())].slice(0, 6);
      setRecentSearches(next);
      localStorage.setItem('lol_helper_recent_searches', JSON.stringify(next));
    } catch {
      // ignore localStorage errors
    }
  };

  const removeRecentSearch = (name: string) => {
    const next = recentSearches.filter((s) => s !== name);
    setRecentSearches(next);
    localStorage.setItem('lol_helper_recent_searches', JSON.stringify(next));
  };

  const handleSearch = async (targetQuery?: string) => {
    const q = (targetQuery !== undefined ? targetQuery : query).trim();
    if (!clientConnected) {
      setErrorMsg(t.clientRequiredWarning);
      return;
    }

    setIsLoading(true);
    setErrorMsg(null);

    try {
      const res = await WailsBridge.searchPlayerAnalysis(q);
      if (res) {
        setResult(res);
        if (res.summonerName) {
          saveRecentSearch(res.summonerName);
        }
      } else {
        setErrorMsg(t.searchNoGames);
      }
    } catch (err: any) {
      setErrorMsg(err?.message || t.searchFailed);
    } finally {
      setIsLoading(false);
    }
  };

  const handleSearchSelf = () => {
    setQuery('');
    setQueueFilter('all');
    handleSearch('');
  };

  useEffect(() => {
    if (autoLoadSelfToken > 0 && clientConnected) {
      handleSearchSelf();
    }
  }, [autoLoadSelfToken, clientConnected]);

  // If user hits Enter
  const handleKeyDown = (e: React.KeyboardEvent<HTMLInputElement>) => {
    if (e.key === 'Enter') {
      handleSearch();
    }
  };

  // Auto-fill self if empty initially
  useEffect(() => {
    if (clientConnected && !result && !query && currentSummoner?.displayName) {
      // Don't auto-fetch, but can show self as quick chip
    }
  }, [clientConnected]);

  // Color config for 6 tiers
  const getTierTheme = (tier: string) => {
    switch (tier) {
      case 's_plus':
        return {
          border: 'border-amber-400/70',
          bg: 'bg-[#181528]/95',
          badge: 'bg-gradient-to-r from-amber-500 via-fuchsia-500 to-indigo-500 text-white',
          glow: 'bg-amber-400/20',
          textColor: 'text-amber-300',
        };
      case 's':
        return {
          border: 'border-emerald-400/60',
          bg: 'bg-[#121c24]/95',
          badge: 'bg-emerald-500/20 border border-emerald-400/50 text-emerald-300',
          glow: 'bg-emerald-500/15',
          textColor: 'text-emerald-300',
        };
      case 'a':
        return {
          border: 'border-sky-500/50',
          bg: 'bg-[#141b28]/95',
          badge: 'bg-sky-500/20 border border-sky-400/50 text-sky-300',
          glow: 'bg-sky-500/15',
          textColor: 'text-sky-300',
        };
      case 'b':
        return {
          border: 'border-amber-400/40',
          bg: 'bg-[#181920]/95',
          badge: 'bg-amber-500/20 border border-amber-400/40 text-amber-300',
          glow: 'bg-amber-500/15',
          textColor: 'text-amber-300',
        };
      case 'c':
        return {
          border: 'border-orange-500/50',
          bg: 'bg-[#1e161c]/95',
          badge: 'bg-orange-500/20 border border-orange-400/40 text-orange-300',
          glow: 'bg-orange-500/15',
          textColor: 'text-orange-300',
        };
      case 'd':
      default:
        return {
          border: 'border-rose-500/60',
          bg: 'bg-[#221218]/95',
          badge: 'bg-rose-500/25 border border-rose-500/50 text-rose-300',
          glow: 'bg-rose-500/20',
          textColor: 'text-rose-300',
        };
    }
  };

  const theme = result ? getTierTheme(result.horseTier) : null;

  return (
    <div className="space-y-3.5 text-slate-100 pb-6 max-w-4xl mx-auto w-full">
      {/* 1. Search Box Card */}
      <section className="relative overflow-hidden rounded-2xl glass-panel p-4 shadow-xl">
        <div className="flex items-start justify-between gap-3">
          <div>
            <h2 className="text-sm font-bold text-slate-100 flex items-center gap-2">
              <Sparkles className="w-4 h-4 text-cyan-400" />
              <span>{t.searchTabTitle}</span>
            </h2>
            <p className="text-xs text-slate-400 leading-relaxed mt-1">
              {t.searchTabDesc}
            </p>
          </div>

          <button
            onClick={onViewAlgorithm}
            className="text-xs text-cyan-300 hover:text-white flex items-center gap-1.5 glass-pill px-2.5 py-1 rounded-xl transition-all shrink-0 cursor-pointer font-medium active:scale-95"
            title={t.viewAlgorithmHelp}
          >
            <BookOpen className="w-3.5 h-3.5 text-cyan-400" />
            <span>{t.tabAlgorithm}</span>
          </button>
        </div>

        {/* Input Bar */}
        <div className="mt-3.5 flex items-center gap-2">
          <div className="relative flex-1">
            <Search className="w-4 h-4 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2" />
            <input
              type="text"
              value={query}
              onChange={(e) => setQuery(e.target.value)}
              onKeyDown={handleKeyDown}
              placeholder={t.searchPlaceholder}
              disabled={isLoading}
              className="w-full pl-9 pr-8 py-2 rounded-xl bg-black/40 border border-white/[0.1] focus:border-cyan-400 focus:outline-none text-xs text-slate-100 placeholder:text-slate-500 font-sans transition-colors shadow-inner"
            />
            {query && (
              <button
                onClick={() => setQuery('')}
                className="absolute right-2.5 top-1/2 -translate-y-1/2 text-slate-400 hover:text-white"
              >
                <X className="w-3.5 h-3.5" />
              </button>
            )}
          </div>

          <button
            onClick={() => handleSearch()}
            disabled={isLoading}
            className="py-2 px-4 rounded-xl bg-gradient-to-r from-cyan-400 to-indigo-500 hover:from-cyan-300 hover:to-indigo-400 text-slate-950 font-bold text-xs flex items-center justify-center gap-1.5 shadow-md shadow-cyan-500/25 transition-all shrink-0 cursor-pointer disabled:opacity-50 active:scale-95"
          >
            {isLoading ? (
              <Loader2 className="w-3.5 h-3.5 animate-spin" />
            ) : (
              <Search className="w-3.5 h-3.5" />
            )}
            <span>{isLoading ? t.searching : t.searchBtn}</span>
          </button>

          <button
            onClick={handleSearchSelf}
            disabled={isLoading || !clientConnected}
            className="py-2 px-3 rounded-xl glass-pill text-cyan-300 hover:text-white text-xs flex items-center justify-center gap-1.5 transition-colors shrink-0 cursor-pointer disabled:opacity-40 font-medium active:scale-95"
            title={t.searchSelfBtn}
          >
            <User className="w-3.5 h-3.5" />
            <span className="hidden sm:inline">{t.searchSelfBtn}</span>
          </button>
        </div>

        {/* Client Offline Notice */}
        {!clientConnected && (
          <div className="mt-3 rounded-xl bg-amber-500/10 border border-amber-500/25 p-2.5 text-xs text-amber-300 leading-relaxed flex items-start gap-2">
            <AlertTriangle className="w-4 h-4 text-amber-400 shrink-0 mt-0.5" />
            <span>{t.clientRequiredWarning}</span>
          </div>
        )}

        {/* Recent Searches */}
        {recentSearches.length > 0 && (
          <div className="mt-3 flex items-center gap-1.5 flex-wrap text-xs">
            <span className="text-slate-400 flex items-center gap-1 shrink-0 text-[11px]">
              <History className="w-3 h-3 text-slate-400" />
              {t.searchRecent}
            </span>
            {recentSearches.map((name) => (
              <div
                key={name}
                className="group flex items-center gap-1 px-2.5 py-0.5 rounded-lg glass-pill text-slate-300 transition-colors text-[11px]"
              >
                <button
                  onClick={() => {
                    setQuery(name);
                    handleSearch(name);
                  }}
                  className="hover:text-cyan-300 cursor-pointer font-medium"
                >
                  {name}
                </button>
                <button
                  onClick={() => removeRecentSearch(name)}
                  className="text-slate-500 hover:text-slate-300 transition-colors cursor-pointer"
                  title="删除记录"
                >
                  <X className="w-2.5 h-2.5" />
                </button>
              </div>
            ))}
          </div>
        )}
      </section>

      {/* Error Message Alert */}
      {errorMsg && (
        <div className="rounded-2xl border border-rose-500/40 bg-rose-950/30 p-3 text-xs text-rose-300 flex items-center gap-2">
          <AlertTriangle className="w-4 h-4 text-rose-400 shrink-0" />
          <span>{errorMsg}</span>
        </div>
      )}

      {/* 2. Search Result Showcase */}
      {result && theme && (
        <section className={`relative overflow-hidden rounded-2xl glass-panel border ${theme.border} p-4 shadow-2xl space-y-4`}>
          {/* Background Ambient Glow */}
          <div className={`absolute -top-16 -right-16 w-44 h-44 ${theme.glow} rounded-full blur-3xl pointer-events-none`} />

          {/* Hero Header */}
          <div className="relative z-10 flex flex-wrap items-start justify-between gap-3">
            <div className="space-y-1">
              <div className="flex items-center gap-2">
                <span className={`text-xs font-black px-2.5 py-0.5 rounded-md shadow-sm ${theme.badge}`}>
                  {result.horseRank}
                </span>
                <span className={`text-sm font-bold ${theme.textColor}`}>
                  {result.horseName}
                </span>
                {(result.streak ?? 0) >= 3 && (
                  <span className="text-[10px] bg-rose-500/20 text-rose-300 border border-rose-500/40 px-1.5 py-0.5 rounded flex items-center gap-0.5 font-bold">
                    <Flame className="w-3 h-3 text-rose-400" />
                    {result.streak}连胜
                  </span>
                )}
                {result.isTilted && (
                  <span className="text-[10px] bg-rose-950/40 text-rose-400 border border-rose-600/50 px-1.5 py-0.5 rounded flex items-center gap-0.5 font-bold">
                    <AlertTriangle className="w-3 h-3 text-rose-500" />
                    当天连败红温
                  </span>
                )}
              </div>

              <div className="flex items-center gap-2 text-xs pt-1">
                <span className="text-base font-bold text-slate-100">{result.summonerName}</span>
                <span className="text-slate-300 font-mono text-[11px] glass-pill px-2 py-0.5 rounded">
                  {result.rankTier || '段位未知'}
                </span>
              </div>
            </div>

            {/* Score Bubble */}
            <div className="text-right shrink-0">
              <div className="text-[10px] text-slate-400 font-medium">综合战力评分</div>
              <div className="text-2xl font-black font-mono text-cyan-300 flex items-baseline justify-end gap-0.5">
                <span>{result.score || 500}</span>
                <span className="text-xs font-normal text-slate-400">分</span>
              </div>
            </div>
          </div>

          {/* Tactical Tag / Highlights */}
          {result.horseTag && (
            <div className="rounded-xl glass-card p-2.5 text-xs text-slate-200 flex items-center gap-2">
              <Award className="w-4 h-4 text-amber-400 shrink-0" />
              <span>{result.horseTag}</span>
            </div>
          )}

          {/* Key Metrics Grid */}
          <div className="grid grid-cols-2 sm:grid-cols-4 gap-2 text-xs">
            {/* Win rate */}
            <div className="rounded-xl glass-card p-2.5 space-y-0.5">
              <div className="text-[10px] text-slate-400">近期战绩</div>
              <div className="text-sm font-bold text-slate-100 font-mono">
                {result.winRate.toFixed(1)}%
              </div>
              <div className="text-[10px] text-slate-400 font-sans">
                {result.wins}胜 {result.losses}负 ({result.totalGames}场)
              </div>
            </div>

            {/* KDA */}
            <div className="rounded-xl glass-card p-2.5 space-y-0.5">
              <div className="text-[10px] text-slate-400">场均 KDA</div>
              <div className="text-sm font-bold text-amber-300 font-mono">
                {result.kda.toFixed(2)}
              </div>
              <div className="text-[10px] text-slate-400 font-sans">
                {result.avgKills.toFixed(1)} / {result.avgDeaths.toFixed(1)} / {result.avgAssists.toFixed(1)}
              </div>
            </div>

            {/* Damage Share */}
            <div className="rounded-xl glass-card p-2.5 space-y-0.5">
              <div className="text-[10px] text-slate-400">全队伤害占比</div>
              <div className="text-sm font-bold text-rose-300 font-mono">
                {result.damageShare !== undefined ? result.damageShare.toFixed(1) : '20.0'}%
              </div>
              <div className="text-[10px] text-slate-400 font-sans">
                均线: 20% · 场均 {result.avgDamage ? (result.avgDamage / 1000).toFixed(1) : 0}k
              </div>
            </div>

            {/* Damage Taken Share */}
            <div className="rounded-xl glass-card p-2.5 space-y-0.5">
              <div className="text-[10px] text-slate-400">全队承伤占比</div>
              <div className="text-sm font-bold text-cyan-300 font-mono">
                {result.damageTakenShare !== undefined ? result.damageTakenShare.toFixed(1) : '20.0'}%
              </div>
              <div
                className="text-[10px] text-slate-400 font-sans"
                title={result.guardianRatio && result.guardianRatio > 0 ? `守护者装备出装率: ${result.guardianRatio.toFixed(0)}%` : undefined}
              >
                均线: 20% · 场均 {result.avgDamageTaken ? (result.avgDamageTaken / 1000).toFixed(1) : 0}k
                {result.guardianRatio && result.guardianRatio >= 10 ? ` · 号角 ${result.guardianRatio.toFixed(0)}%` : ''}
              </div>
            </div>
          </div>

          {/* Highlights & Tags */}
          <div className="flex items-center gap-1.5 flex-wrap">
            {(result.pentaCount ?? 0) > 0 && (
              <span className="text-[10px] font-bold px-2 py-0.5 rounded bg-purple-500/20 border border-purple-500/40 text-purple-300 flex items-center gap-1">
                <Crown className="w-3 h-3 text-purple-400" />
                五杀收割 x{result.pentaCount}
              </span>
            )}
            {(result.quadraCount ?? 0) > 0 && (
              <span className="text-[10px] font-bold px-2 py-0.5 rounded bg-purple-500/15 border border-purple-500/30 text-purple-200">
                四杀 x{result.quadraCount}
              </span>
            )}
            {(result.avgTurretDamage ?? 0) > 2000 && (
              <span className="text-[10px] font-bold px-2 py-0.5 rounded bg-amber-500/20 border border-amber-500/40 text-amber-300 flex items-center gap-1">
                <Swords className="w-3 h-3 text-amber-400" />
                拆塔分奴 (场均{result.avgTurretDamage})
              </span>
            )}
            {result.tags &&
              result.tags.map((tg, i) => (
                <span
                  key={i}
                  className="text-[10px] px-2 py-0.5 rounded bg-white/[0.05] border border-white/[0.08] text-slate-300 font-sans"
                >
                  {tg}
                </span>
              ))}
          </div>

          {/* Top Champions */}
          {result.topChampions && result.topChampions.length > 0 && (
            <div className="rounded-xl bg-[#0b0f17]/40 border border-white/[0.06] p-3 space-y-2">
              <div className="text-xs font-semibold text-slate-200 flex items-center gap-1.5">
                <Shield className="w-3.5 h-3.5 text-sky-400" />
                <span>近期常用英雄</span>
              </div>
              <div className="grid grid-cols-2 sm:grid-cols-3 gap-2">
                {result.topChampions.map((c) => (
                  <div
                    key={c.championId}
                    className="flex items-center justify-between p-2 rounded-lg bg-[#0b0f17]/60 border border-white/[0.05] text-xs"
                  >
                    <span className="font-medium text-slate-200 truncate">{c.championName}</span>
                    <div className="text-right shrink-0">
                      <span className="font-mono text-sky-400 font-bold">{c.winRate.toFixed(0)}%</span>
                      <span className="text-[10px] text-slate-400 ml-1">({c.games}局)</span>
                    </div>
                  </div>
                ))}
              </div>
            </div>
          )}
          {/* Recent Match History with 6+1 Item Builds, Damage, Gold, CS & Mode Filter */}
          {result.recentMatches && result.recentMatches.length > 0 && (() => {
            const allMatches = result.recentMatches;
            const modes = Array.from(new Set(allMatches.map((m) => m.queueName || '常规对局')));
            const filtered = queueFilter === 'all' ? allMatches : allMatches.filter((m) => (m.queueName || '常规对局') === queueFilter);
            return (
              <div className="rounded-xl bg-[#0b0f17]/40 border border-white/[0.06] p-3 space-y-2.5">
                <div className="flex flex-wrap items-center justify-between gap-2">
                  <div className="text-xs font-semibold text-slate-200 flex items-center gap-1.5">
                    <History className="w-3.5 h-3.5 text-amber-400" />
                    <span>近期对局明细与出装（{filtered.length} 场）</span>
                  </div>
                  <div className="flex flex-wrap items-center gap-1">
                    <button
                      onClick={() => setQueueFilter('all')}
                      className={`px-2 py-0.5 rounded-md text-[10.5px] cursor-pointer transition-colors ${
                        queueFilter === 'all'
                          ? 'bg-[var(--theme-primary)] text-white font-semibold'
                          : 'bg-white/[0.05] text-slate-400 hover:text-slate-200'
                      }`}
                    >
                      全部
                    </button>
                    {modes.map((md) => (
                      <button
                        key={md}
                        onClick={() => setQueueFilter(md)}
                        className={`px-2 py-0.5 rounded-md text-[10.5px] cursor-pointer transition-colors ${
                          queueFilter === md
                            ? 'bg-[var(--theme-primary)] text-white font-semibold'
                            : 'bg-white/[0.05] text-slate-400 hover:text-slate-200'
                        }`}
                      >
                        {md}
                      </button>
                    ))}
                  </div>
                </div>

                <div className="space-y-2">
                  {filtered.map((m, idx) => {
                    const kdaVal = m.deaths > 0 ? ((m.kills + m.assists) / m.deaths).toFixed(1) : 'Perfect';
                    const coreItems = (m.items || []).slice(0, 6);
                    const trinket = (m.items || [])[6] || 0;
                    const isExpanded = expandedGameId === m.gameId;
                    const detail = matchDetailCache[m.gameId];
                    const isLoadingThis = loadingGameId === m.gameId;

                    const renderTeamBlock = (label: string, won: boolean, kills: number, players: MatchDetailPlayer[], accent: 'blue' | 'red') => (
                      <div className="space-y-1">
                        <div className="flex items-center justify-between text-[10.5px] px-1">
                          <span className={`font-bold ${accent === 'blue' ? 'text-sky-400' : 'text-rose-400'}`}>
                            {label} · {won ? '胜利' : '失败'}
                          </span>
                          <span className="font-mono text-slate-400">总击杀 {kills}</span>
                        </div>
                        <div className="space-y-1">
                          {players.map((pl, pIdx) => {
                            const isViewed =
                              (result.puuid && pl.puuid && pl.puuid === result.puuid) ||
                              pl.summonerName === result.summonerName;
                            const pItems = (pl.items || []).slice(0, 6);
                            const pTrinket = (pl.items || [])[6] || 0;
                            return (
                              <div
                                key={`${pl.puuid || pl.summonerName}-${pIdx}`}
                                className={`px-2 py-1.5 rounded-lg flex flex-wrap items-center justify-between gap-2 text-[11px] border ${
                                  isViewed
                                    ? 'bg-sky-500/12 border-sky-400/40'
                                    : 'bg-black/25 border-white/[0.05]'
                                }`}
                              >
                                <div className="flex items-center gap-2 min-w-[155px] max-w-[200px]">
                                  <span className="text-[10px] font-mono text-slate-400 w-7 shrink-0">Lv.{pl.champLevel}</span>
                                  <div className="min-w-0">
                                    <button
                                      onClick={(ev) => {
                                        ev.stopPropagation();
                                        setQuery(pl.summonerName);
                                        setExpandedGameId(null);
                                        handleSearch(pl.summonerName);
                                      }}
                                      className="font-semibold text-white hover:text-sky-400 truncate block max-w-[140px] text-left cursor-pointer"
                                      title={`点击查询 ${pl.summonerName} 的战绩`}
                                    >
                                      {pl.summonerName}
                                    </button>
                                    <div className="text-[10px] text-slate-400 flex items-center gap-1">
                                      <span>{pl.championName}</span>
                                      {pl.multiKill && (
                                        <span className="px-1 rounded bg-purple-500/20 text-purple-300 text-[9px]">{pl.multiKill}</span>
                                      )}
                                    </div>
                                  </div>
                                </div>

                                <div className="font-mono text-[11px] min-w-[115px] text-center">
                                  <div className="text-white font-semibold">
                                    {pl.kills}/<span className="text-rose-400">{pl.deaths}</span>/{pl.assists}
                                  </div>
                                  <div className="text-[9.5px] text-slate-400">
                                    伤 {(pl.damageDealt / 1000).toFixed(1)}k ({pl.damagePercent.toFixed(0)}%) · 刀 {pl.cs}
                                  </div>
                                </div>

                                <div className="flex items-center gap-0.5 shrink-0">
                                  {pItems.map((iid, ii) => (
                                    <div
                                      key={ii}
                                      className="w-6 h-6 rounded bg-black/40 border border-white/10 overflow-hidden shrink-0"
                                    >
                                      {iid > 0 && (
                                        <img
                                          src={`https://game.gtimg.cn/images/lol/act/img/item/${iid}.png`}
                                          alt=""
                                          loading="lazy"
                                          className="w-full h-full object-cover"
                                          onError={(e) => {
                                            (e.currentTarget as HTMLImageElement).style.display = 'none';
                                          }}
                                        />
                                      )}
                                    </div>
                                  ))}
                                  <div className="w-5 h-5 rounded-full bg-black/40 border border-amber-500/30 overflow-hidden shrink-0 ml-0.5">
                                    {pTrinket > 0 && (
                                      <img
                                        src={`https://game.gtimg.cn/images/lol/act/img/item/${pTrinket}.png`}
                                        alt=""
                                        loading="lazy"
                                        className="w-full h-full object-cover"
                                        onError={(e) => {
                                          (e.currentTarget as HTMLImageElement).style.display = 'none';
                                        }}
                                      />
                                    )}
                                  </div>
                                </div>
                              </div>
                            );
                          })}
                        </div>
                      </div>
                    );

                    return (
                      <div
                        key={`${m.gameId}-${idx}`}
                        className={`rounded-xl border transition-colors overflow-hidden ${
                          m.win
                            ? 'bg-emerald-500/[0.06] border-emerald-500/20'
                            : 'bg-rose-500/[0.06] border-rose-500/20'
                        }`}
                      >
                        <div
                          onClick={() => toggleMatchDetail(m.gameId)}
                          className="p-2.5 flex flex-wrap items-center justify-between gap-3 cursor-pointer hover:bg-white/[0.02]"
                          title="点击展开全场 10 人战绩与出装"
                        >
                        {/* Left: Win/Loss + Champion + Mode */}
                        <div className="flex items-center gap-2.5 min-w-[165px]">
                          <div
                            className={`w-1 self-stretch rounded-full shrink-0 ${
                              m.win ? 'bg-emerald-400' : 'bg-rose-400'
                            }`}
                          />
                          <div className="min-w-0">
                            <div className="flex items-center gap-1.5">
                              <span
                                className={`text-[10.5px] font-bold px-1.5 py-0.5 rounded ${
                                  m.win ? 'bg-emerald-500/20 text-emerald-300' : 'bg-rose-500/20 text-rose-300'
                                }`}
                              >
                                {m.win ? '胜利' : '失败'}
                              </span>
                              <span className="text-xs font-bold text-white truncate">{m.championName}</span>
                              {m.champLevel > 0 && (
                                <span className="text-[10px] font-mono text-slate-400">Lv.{m.champLevel}</span>
                              )}
                              {m.multiKill && (
                                <span className="text-[10px] px-1.5 py-0.5 rounded bg-purple-500/20 text-purple-300 font-semibold">
                                  {m.multiKill}
                                </span>
                              )}
                            </div>
                            <div className="text-[10px] text-slate-400 mt-0.5 flex items-center gap-1.5 font-mono">
                              <span className="font-sans">{m.queueName}</span>
                              <span>·</span>
                              <span>{formatMatchDuration(m.gameDuration)}</span>
                              {m.gameCreation > 0 && (
                                <>
                                  <span>·</span>
                                  <span className="font-sans">{formatRelativeTime(m.gameCreation)}</span>
                                </>
                              )}
                            </div>
                          </div>
                        </div>

                        {/* Middle: KDA + Combat Metrics */}
                        <div className="flex flex-col items-start sm:items-center min-w-[120px]">
                          <div className="text-xs font-bold font-mono text-white">
                            <span>{m.kills}</span>
                            <span className="text-slate-500 mx-0.5">/</span>
                            <span className="text-rose-400">{m.deaths}</span>
                            <span className="text-slate-500 mx-0.5">/</span>
                            <span>{m.assists}</span>
                            <span className="ml-1.5 text-[10px] text-sky-400 font-normal">({kdaVal})</span>
                          </div>
                          <div className="text-[10px] text-slate-400 font-mono mt-0.5">
                            伤 {(m.damageDealt / 1000).toFixed(1)}k · 经 {(m.goldEarned / 1000).toFixed(1)}k · 刀 {m.cs}
                          </div>
                        </div>

                        {/* Right: 6 Core Item Slots + 1 Trinket Slot + Expand Chevron */}
                        <div className="flex items-center gap-1 shrink-0">
                          {coreItems.map((itemId, sIdx) => (
                            <div
                              key={sIdx}
                              className="w-7 h-7 rounded-md bg-black/35 border border-white/10 overflow-hidden flex items-center justify-center shrink-0"
                              title={itemId > 0 ? `装备 ID: ${itemId}` : '空装备格'}
                            >
                              {itemId > 0 && (
                                <img
                                  src={`https://game.gtimg.cn/images/lol/act/img/item/${itemId}.png`}
                                  alt=""
                                  loading="lazy"
                                  className="w-full h-full object-cover"
                                  onError={(e) => {
                                    (e.currentTarget as HTMLImageElement).style.display = 'none';
                                  }}
                                />
                              )}
                            </div>
                          ))}
                          <div
                            className="w-6 h-6 rounded-full bg-black/35 border border-amber-500/30 overflow-hidden flex items-center justify-center shrink-0 ml-0.5"
                            title={trinket > 0 ? `饰品 ID: ${trinket}` : '饰品格'}
                          >
                            {trinket > 0 && (
                              <img
                                src={`https://game.gtimg.cn/images/lol/act/img/item/${trinket}.png`}
                                alt=""
                                loading="lazy"
                                className="w-full h-full object-cover"
                                onError={(e) => {
                                  (e.currentTarget as HTMLImageElement).style.display = 'none';
                                }}
                              />
                            )}
                          </div>
                          <span className="ml-1 text-slate-400">
                            {isExpanded ? <ChevronUp className="w-4 h-4" /> : <ChevronDown className="w-4 h-4" />}
                          </span>
                        </div>
                        </div>

                        {/* Expanded 10-Player Full Match Scoreboard */}
                        {isExpanded && (
                          <div className="px-3 pb-3 pt-2 border-t border-white/[0.06] bg-black/20 space-y-3">
                            {isLoadingThis ? (
                              <div className="py-4 flex items-center justify-center gap-2 text-xs text-slate-400">
                                <Loader2 className="w-4 h-4 animate-spin" />
                                <span>正在加载全场 10 人战绩与出装...</span>
                              </div>
                            ) : detail ? (
                              <>
                                {renderTeamBlock('蓝色方', detail.blueWin, detail.blueKills, detail.blueTeam, 'blue')}
                                {renderTeamBlock('红色方', !detail.blueWin, detail.redKills, detail.redTeam, 'red')}
                                <div className="text-[10px] text-slate-500 text-right">
                                  提示：点击任意玩家 ID 可直接跳转查询其近期战绩
                                </div>
                              </>
                            ) : (
                              <div className="py-3 text-center text-xs text-slate-400">
                                未获取到本局详细数据（请确认 LOL 客户端在线）
                              </div>
                            )}
                          </div>
                        )}
                      </div>
                    );
                  })}
                </div>
              </div>
            );
          })()}
        </section>
      )}

      {/* Empty State / Search Guide */}
      {!result && !isLoading && !errorMsg && (
        <div className="rounded-2xl border border-white/[0.08] bg-[#141b28]/60 p-8 text-center space-y-2.5 backdrop-blur">
          <div className="w-12 h-12 rounded-2xl bg-sky-500/10 border border-sky-500/20 flex items-center justify-center text-sky-400 mx-auto shadow-inner">
            <Search className="w-6 h-6" />
          </div>
          <h3 className="text-sm font-bold text-slate-200">{t.searchTabTitle}</h3>
          <p className="text-xs text-slate-400 max-w-sm mx-auto leading-relaxed">
            {t.searchEmptyHint}
          </p>
        </div>
      )}
    </div>
  );
}
