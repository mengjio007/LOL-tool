import React, { useState } from 'react';
import {
  Search,
  Shield,
  Swords,
  Heart,
  Loader2,
  AlertCircle,
  Award,
  CheckCircle2,
  ExternalLink,
  Globe,
  Settings2,
  History,
} from 'lucide-react';
import { WailsBridge, type OW2PlayerSummary } from '../../services/wailsBridge';

export type Ow2SubTab = 'career' | 'counters';

interface Ow2ViewProps {
  lang: 'zh' | 'en';
  subTab: Ow2SubTab;
}

const OW2_CN_API_KEY = 'lol_helper_ow2_cn_api_v1';
const OW2_CN_TOKEN_KEY = 'lol_helper_ow2_cn_token_v1';

const HERO_COUNTERS = [
  { hero: '法老之鹰 (Pharah)', role: 'Damage', counters: ['士兵：76', '卡西迪', '艾什', '黑百合', 'D.Va', '巴蒂斯特'] },
  { hero: '源氏 (Genji)', role: 'Damage', counters: ['温斯顿', '查莉娅', '莫伊拉', '小美', '秩序之光', '布丽吉塔'] },
  { hero: '猎空 (Tracer)', role: 'Damage', counters: ['卡西迪', '托比昂', '布丽吉塔', '索杰恩', '雾子'] },
  { hero: '黑百合 (Widowmaker)', role: 'Damage', counters: ['黑影', '温斯顿', '破坏球', '源氏', 'D.Va'] },
  { hero: '末日铁拳 (Doomfist)', role: 'Tank', counters: ['奥丽莎', '黑影', '卡西迪', '安娜', '路霸'] },
  { hero: '温斯顿 (Winston)', role: 'Tank', counters: ['死神', '堡垒', '毛加', '路霸', 'D.Va'] },
  { hero: 'D.Va', role: 'Tank', counters: ['查莉娅', '秩序之光', '小美', '布丽吉塔'] },
  { hero: '路霸 (Roadhog)', role: 'Tank', counters: ['安娜 (禁疗)', '死神', '奥丽莎', '禅雅塔', '毛加'] },
  { hero: '查莉娅 (Zarya)', role: 'Tank', counters: ['莱因哈特', '法老之鹰', '堡垒', '回声', '温斯顿'] },
  { hero: '天使 (Mercy)', role: 'Support', counters: ['士兵：76', '艾什', '黑影', '温斯顿', '卡西迪'] },
];

export const Ow2View: React.FC<Ow2ViewProps> = ({ lang, subTab }) => {
  const isEn = lang === 'en';
  const [region, setRegion] = useState<'cn' | 'global'>('cn');
  const [battleTag, setBattleTag] = useState('');
  const [cnApiBase, setCnApiBase] = useState(() => {
    try {
      return localStorage.getItem(OW2_CN_API_KEY) || '';
    } catch {
      return '';
    }
  });
  const [cnToken, setCnToken] = useState(() => {
    try {
      return localStorage.getItem(OW2_CN_TOKEN_KEY) || '';
    } catch {
      return '';
    }
  });
  const [showCnApiConfig, setShowCnApiConfig] = useState(false);
  const [loading, setLoading] = useState(false);
  const [summary, setSummary] = useState<OW2PlayerSummary | null>(null);
  const [error, setError] = useState('');
  const [filter, setFilter] = useState('');

  const handleSearch = async () => {
    if (!battleTag.trim()) return;
    setLoading(true);
    setError('');
    try {
      const res =
        region === 'cn'
          ? await WailsBridge.queryOW2CNPlayer(battleTag.trim(), cnApiBase, cnToken)
          : await WailsBridge.queryOW2Player(battleTag.trim());
      setSummary(res);
    } catch (e: any) {
      setError(String(e?.message || e));
    } finally {
      setLoading(false);
    }
  };

  const handleOpenCNWindow = async (site: 'dashen' | 'blizzard' | 'dd') => {
    setError('');
    try {
      await WailsBridge.openOW2CNStatsWindow(site);
    } catch (e: any) {
      setError(String(e?.message || e));
    }
  };

  const roleMeta = (role: string) => {
    if (role === 'tank') return { label: isEn ? 'Tank' : '重装 (Tank)', icon: Shield, color: 'text-sky-400' };
    if (role === 'damage') return { label: isEn ? 'Damage' : '输出 (Damage)', icon: Swords, color: 'text-rose-400' };
    return { label: isEn ? 'Support' : '支援 (Support)', icon: Heart, color: 'text-emerald-400' };
  };

  const filteredCounters = HERO_COUNTERS.filter(
    (h) =>
      !filter.trim() ||
      h.hero.toLowerCase().includes(filter.toLowerCase()) ||
      h.counters.some((c) => c.toLowerCase().includes(filter.toLowerCase()))
  );

  return (
    <div className="space-y-4 apple-fade-in">
      {subTab === 'career' && (
        <>
          {/* Region Switcher */}
          <div className="apple-segmented p-1 rounded-xl grid grid-cols-2 gap-1 max-w-md">
            <button
              onClick={() => {
                setRegion('cn');
                setError('');
              }}
              className={`py-1.5 px-3 rounded-lg text-xs font-medium flex items-center justify-center gap-1.5 cursor-pointer transition-all ${
                region === 'cn'
                  ? 'bg-[var(--theme-primary)] text-white shadow-sm'
                  : 'text-slate-400 hover:text-white'
              }`}
            >
              <span>🇨🇳 {isEn ? 'CN Server (NetEase)' : '国服（网易战网）'}</span>
            </button>
            <button
              onClick={() => {
                setRegion('global');
                setError('');
              }}
              className={`py-1.5 px-3 rounded-lg text-xs font-medium flex items-center justify-center gap-1.5 cursor-pointer transition-all ${
                region === 'global'
                  ? 'bg-[var(--theme-primary)] text-white shadow-sm'
                  : 'text-slate-400 hover:text-white'
              }`}
            >
              <Globe className="w-3.5 h-3.5" />
              <span>{isEn ? 'Global (OverFast)' : '国际服（美/欧/亚服）'}</span>
            </button>
          </div>

          {/* CN Official Standalone Window Card */}
          {region === 'cn' && (
            <div className="apple-card p-4 space-y-3 border border-amber-500/20 bg-amber-500/[0.04]">
              <div className="flex flex-wrap items-center justify-between gap-2">
                <div>
                  <div className="text-xs font-semibold text-white">
                    {isEn ? 'CN Official Match History Window (Persistent Login)' : '国服官方战绩与最近对局独立小窗（推荐 · 永不失效）'}
                  </div>
                  <div className="text-[11px] text-slate-400 mt-0.5">
                    {isEn
                      ? 'Isolated persistent browser profile — scan QR once to view full CN match history, KDA, damage & healing.'
                      : '独立持久化 Cookie 小窗，扫码登录一次永久免登，直接看最全的国服最近对局、每局击杀/伤害/治疗与段位曲线'}
                  </div>
                </div>
              </div>
              <div className="flex flex-wrap gap-2">
                <button
                  onClick={() => handleOpenCNWindow('dashen')}
                  className="flex items-center gap-1.5 px-3.5 py-2 rounded-lg bg-amber-500 hover:brightness-110 text-slate-950 font-semibold text-xs cursor-pointer transition-all"
                >
                  <ExternalLink className="w-3.5 h-3.5" />
                  <span>{isEn ? 'NetEase Dashen OW2 Stats' : '打开网易大神 · 国服战绩小窗'}</span>
                </button>
                <button
                  onClick={() => handleOpenCNWindow('dd')}
                  className="flex items-center gap-1.5 px-3 py-2 rounded-lg bg-white/[0.08] hover:bg-white/[0.14] text-slate-100 text-xs font-medium cursor-pointer transition-all"
                >
                  <ExternalLink className="w-3.5 h-3.5" />
                  <span>{isEn ? 'NetEase DD Stats' : '网易 DD 战绩中心'}</span>
                </button>
                <button
                  onClick={() => handleOpenCNWindow('blizzard')}
                  className="flex items-center gap-1.5 px-3 py-2 rounded-lg bg-white/[0.06] hover:bg-white/[0.12] text-slate-300 text-xs font-medium cursor-pointer transition-all"
                >
                  <ExternalLink className="w-3.5 h-3.5" />
                  <span>{isEn ? 'CN Official Hero Stats' : '国服官网 · 英雄榜'}</span>
                </button>
              </div>
            </div>
          )}

          {/* Native BattleTag Lookup Card */}
          <div className="apple-card p-4 space-y-3">
            <div className="flex flex-wrap items-center justify-between gap-2">
              <div className="text-xs font-semibold text-white">
                {region === 'cn'
                  ? isEn
                    ? 'CN Native Card Lookup (Overstats Compatible API)'
                    : '国服原生战绩卡片查询（兼容 Overstats 本地/自建接口）'
                  : isEn
                  ? 'Overwatch 2 Global Public Career Lookup (OverFast API)'
                  : '守望先锋 2 国际服公开生涯战绩查询（OverFast）'}
              </div>
              {region === 'cn' && (
                <button
                  onClick={() => setShowCnApiConfig((v) => !v)}
                  className="text-[11px] text-slate-400 hover:text-white flex items-center gap-1 cursor-pointer"
                >
                  <Settings2 className="w-3 h-3" />
                  <span>{showCnApiConfig ? '收起接口配置' : '配置国服 API 地址 / Token'}</span>
                </button>
              )}
            </div>

            {region === 'cn' && showCnApiConfig && (
              <div className="grid grid-cols-1 sm:grid-cols-2 gap-2 p-2.5 rounded-lg bg-black/25 border border-white/10">
                <input
                  value={cnApiBase}
                  onChange={(e) => {
                    setCnApiBase(e.target.value);
                    try {
                      localStorage.setItem(OW2_CN_API_KEY, e.target.value);
                    } catch {
                      // ignore
                    }
                  }}
                  placeholder="Overstats 接口地址（如 http://127.0.0.1:8000）"
                  className="px-2.5 py-1.5 rounded-md bg-black/30 border border-white/10 text-xs font-mono text-white focus:outline-none focus:border-[var(--theme-primary)]"
                />
                <input
                  value={cnToken}
                  onChange={(e) => {
                    setCnToken(e.target.value);
                    try {
                      localStorage.setItem(OW2_CN_TOKEN_KEY, e.target.value);
                    } catch {
                      // ignore
                    }
                  }}
                  placeholder="可选：网易大神 / Overstats Token"
                  className="px-2.5 py-1.5 rounded-md bg-black/30 border border-white/10 text-xs font-mono text-white focus:outline-none focus:border-[var(--theme-primary)]"
                />
              </div>
            )}

            <div className="flex gap-2">
              <div className="relative flex-1">
                <Search className="w-3.5 h-3.5 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2" />
                <input
                  value={battleTag}
                  onChange={(e) => setBattleTag(e.target.value)}
                  onKeyDown={(e) => e.key === 'Enter' && handleSearch()}
                  placeholder={
                    region === 'cn'
                      ? '输入国服战网 ID（例如 老清秀、#5707）...'
                      : isEn
                      ? 'Enter Global BattleTag (e.g. Player#1234)...'
                      : '输入国际服战网 ID（例如 Player#1234，需生涯公开）...'
                  }
                  className="w-full pl-8 pr-3 py-2 rounded-lg bg-black/30 border border-white/10 text-xs text-white focus:outline-none focus:border-[var(--theme-primary)]"
                />
              </div>
              <button
                onClick={handleSearch}
                disabled={loading}
                className="flex items-center gap-1.5 px-4 py-2 rounded-lg bg-[var(--theme-primary)] text-white text-xs font-medium cursor-pointer disabled:opacity-50"
              >
                {loading ? <Loader2 className="w-3.5 h-3.5 animate-spin" /> : <Search className="w-3.5 h-3.5" />}
                <span>{isEn ? 'Search' : '查询'}</span>
              </button>
            </div>

            {error && (
              <div className="px-3 py-2 rounded-lg bg-rose-500/15 border border-rose-500/30 text-rose-300 text-xs flex items-center gap-2">
                <AlertCircle className="w-4 h-4 shrink-0" />
                <span>{error}</span>
              </div>
            )}
          </div>

          {summary && (
            <div className="apple-card p-4 space-y-4">
              <div className="flex items-center justify-between gap-3">
                <div className="flex items-center gap-3">
                  {summary.avatar && (
                    <img
                      src={summary.avatar}
                      alt={summary.username}
                      className="w-12 h-12 rounded-xl border border-white/15 object-cover"
                    />
                  )}
                  <div>
                    <div className="text-sm font-bold text-white flex flex-wrap items-center gap-2">
                      <span>{summary.username || summary.battleTag}</span>
                      <span className="px-2 py-0.5 rounded-full text-[10px] bg-cyan-500/15 text-cyan-300 border border-cyan-500/30">
                        {summary.source || summary.privacy}
                      </span>
                      {typeof summary.winRate === 'number' && summary.winRate > 0 && (
                        <span className="px-2 py-0.5 rounded-full text-[10px] bg-emerald-500/15 text-emerald-300 border border-emerald-500/30">
                          胜率 {summary.winRate.toFixed(1)}%
                        </span>
                      )}
                    </div>
                    <div className="text-[11px] text-slate-400 mt-0.5 flex items-center gap-2">
                      {summary.title && <span>{summary.title}</span>}
                      <span className="flex items-center gap-1 text-amber-300">
                        <Award className="w-3 h-3" /> {isEn ? 'Endorsement' : '赞赏等级'} Lv.{summary.endorsement}
                      </span>
                    </div>
                  </div>
                </div>
                <span className="text-[11px] font-mono text-slate-500">{summary.fetchedAt}</span>
              </div>

              {summary.ranks.length === 0 ? (
                <div className="p-3 rounded-xl surface-inset text-xs text-slate-400">
                  {isEn
                    ? 'No PC competitive ranks visible (profile may be private or unplaced).'
                    : '未获取到 PC 竞技段位（可能为未定级或生涯未设为公开）。'}
                </div>
              ) : (
                <div className="grid grid-cols-1 md:grid-cols-3 gap-3">
                  {summary.ranks.map((r) => {
                    const meta = roleMeta(r.role);
                    const Icon = meta.icon;
                    return (
                      <div key={r.role} className="p-3.5 rounded-xl surface-inset border border-white/10 flex items-center justify-between">
                        <div>
                          <div className={`text-[11px] font-medium flex items-center gap-1 ${meta.color}`}>
                            <Icon className="w-3.5 h-3.5" />
                            <span>{meta.label}</span>
                          </div>
                          <div className="text-sm font-bold text-white capitalize mt-1">
                            {r.division} {r.tier}
                          </div>
                        </div>
                        {r.rankIcon && <img src={r.rankIcon} alt={r.division} className="w-10 h-10 object-contain" />}
                      </div>
                    );
                  })}
                </div>
              )}

              {/* Recent Matches List (when returned by CN API) */}
              {summary.recentMatches && summary.recentMatches.length > 0 && (
                <div className="space-y-2 pt-2 border-t border-white/10">
                  <div className="text-xs font-semibold text-white flex items-center gap-1.5">
                    <History className="w-3.5 h-3.5 text-amber-400" />
                    <span>{isEn ? 'Recent Matches' : '最近对局记录'}</span>
                  </div>
                  <div className="space-y-1.5">
                    {summary.recentMatches.map((m, idx) => {
                      const isWin = m.result?.toLowerCase() === 'win';
                      const isLoss = m.result?.toLowerCase() === 'loss';
                      return (
                        <div
                          key={idx}
                          className="px-3 py-2 rounded-lg bg-white/[0.03] border border-white/[0.06] flex flex-wrap items-center justify-between gap-2 text-xs"
                        >
                          <div className="flex items-center gap-2">
                            <span
                              className={`px-1.5 py-0.5 rounded text-[10px] font-bold ${
                                isWin
                                  ? 'bg-emerald-500/20 text-emerald-300'
                                  : isLoss
                                  ? 'bg-rose-500/20 text-rose-300'
                                  : 'bg-slate-500/20 text-slate-300'
                              }`}
                            >
                              {isWin ? '胜' : isLoss ? '负' : '平'}
                            </span>
                            <span className="font-semibold text-white">{m.hero || '—'}</span>
                            <span className="text-slate-400">{m.mapName}</span>
                            {m.mode && <span className="text-[10px] text-slate-500">{m.mode}</span>}
                          </div>
                          <div className="flex items-center gap-3 font-mono text-[11px] text-slate-300">
                            <span>
                              KDA {m.eliminations}/{m.deaths}/{m.assists}
                            </span>
                            {m.damage > 0 && <span className="text-rose-300">伤害 {m.damage}</span>}
                            {m.healing > 0 && <span className="text-emerald-300">治疗 {m.healing}</span>}
                            {m.playedAt && <span className="text-slate-500">{m.playedAt}</span>}
                          </div>
                        </div>
                      );
                    })}
                  </div>
                </div>
              )}
            </div>
          )}
        </>
      )}

      {subTab === 'counters' && (
        <div className="apple-card p-4 space-y-3">
          <div className="flex items-center justify-between gap-2">
            <div className="text-xs font-semibold text-white flex items-center gap-2">
              <CheckCircle2 className="w-4 h-4 text-cyan-400" />
              <span>{isEn ? 'Hero Counter Quick Sheet' : '常见棘手英雄克制速查表'}</span>
            </div>
            <input
              value={filter}
              onChange={(e) => setFilter(e.target.value)}
              placeholder={isEn ? 'Filter hero...' : '搜索英雄名...'}
              className="px-3 py-1 rounded-lg bg-black/30 border border-white/10 text-xs text-white w-48"
            />
          </div>

          <div className="grid grid-cols-1 md:grid-cols-2 gap-2.5">
            {filteredCounters.map((item) => (
              <div key={item.hero} className="p-3 rounded-xl bg-white/[0.04] border border-white/10 space-y-2">
                <div className="flex items-center justify-between">
                  <span className="text-xs font-semibold text-white">{item.hero}</span>
                  <span className="text-[10px] px-1.5 py-0.5 rounded bg-white/10 text-slate-300">{item.role}</span>
                </div>
                <div className="flex flex-wrap gap-1.5">
                  {item.counters.map((c) => (
                    <span
                      key={c}
                      className="px-2 py-0.5 rounded-md text-[11px] bg-cyan-500/15 text-cyan-200 border border-cyan-500/25"
                    >
                      {c}
                    </span>
                  ))}
                </div>
              </div>
            ))}
          </div>
        </div>
      )}
    </div>
  );
};
