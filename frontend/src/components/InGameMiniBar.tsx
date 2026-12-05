import { useState } from 'react';
import { Maximize2, X, Minus, Flame } from 'lucide-react';
import type { PlayerAnalysis } from '../services/wailsBridge';
import type { Language } from '../i18n/translations';
import appLogo from '../assets/appicon.png';

interface InGameMiniBarProps {
  players: PlayerAnalysis[];
  lang?: Language;
  onRestore: () => void;
  onMinimize: () => void;
  onClose: () => void;
}

export function InGameMiniBar({
  players,
  lang = 'zh',
  onRestore,
  onMinimize,
  onClose,
}: InGameMiniBarProps) {
  const isEn = lang === 'en';
  const [hoveredPlayer, setHoveredPlayer] = useState<PlayerAnalysis | null>(null);

  const getTierBadge = (tier: string) => {
    switch (tier) {
      case 's_plus':
        return { bg: 'bg-amber-500/20 border-amber-400/50 text-amber-200', label: 'S+' };
      case 's':
        return { bg: 'bg-emerald-500/20 border-emerald-400/45 text-emerald-200', label: 'S' };
      case 'a':
        return { bg: 'bg-sky-500/20 border-sky-400/45 text-sky-200', label: 'A' };
      case 'b':
        return { bg: 'bg-slate-500/20 border-slate-400/40 text-slate-200', label: 'B' };
      case 'c':
        return { bg: 'bg-orange-500/20 border-orange-400/45 text-orange-200', label: 'C' };
      case 'd':
      default:
        return { bg: 'bg-rose-500/20 border-rose-400/50 text-rose-200', label: 'D' };
    }
  };

  const allyList = players.length > 0 ? players.slice(0, 5) : [];

  return (
    <div
      style={{ '--wails-draggable': 'drag' } as React.CSSProperties}
      className="w-full h-full bg-[var(--theme-header-bg)]/95 border border-[var(--theme-border)] rounded-2xl px-3 py-1.5 flex items-center justify-between shadow-[0_10px_28px_rgba(0,0,0,0.45)] select-none relative"
    >
      <div className="flex items-center gap-2 shrink-0">
        <div className="w-5 h-5 rounded-md overflow-hidden border border-white/10">
          <img src={appLogo} alt="Logo" className="w-full h-full object-cover" />
        </div>
        <span className="text-[11px] font-semibold text-slate-200 hidden sm:inline">
          {isEn ? 'Radar' : '战力胶囊'}
        </span>
      </div>

      <div
        style={{ '--wails-draggable': 'no-drag' } as React.CSSProperties}
        className="flex items-center gap-1.5 flex-1 justify-center px-2"
      >
        {allyList.length > 0 ? (
          allyList.map((p, idx) => {
            const badge = getTierBadge(p.horseTier);
            return (
              <div
                key={p.puuid || idx}
                onMouseEnter={() => setHoveredPlayer(p)}
                onMouseLeave={() => setHoveredPlayer(null)}
                title={`${p.summonerName} · ${p.horseRank || badge.label} · ${(p.winRate ?? 0).toFixed(0)}%`}
                className={`px-2 py-0.5 rounded-md border text-[11px] font-bold cursor-default transition-transform hover:scale-105 flex items-center gap-1 ${badge.bg}`}
              >
                <span>{badge.label}</span>
                {p.score !== undefined && (
                  <span className="text-[10px] font-mono opacity-80">{p.score}</span>
                )}
                {p.isTilted && <Flame className="w-2.5 h-2.5 text-rose-400" />}
              </div>
            );
          })
        ) : (
          <span className="text-[11px] text-slate-400">
            {isEn ? 'Waiting for match...' : '进入对局自动感知战力'}
          </span>
        )}
      </div>

      <div
        style={{ '--wails-draggable': 'no-drag' } as React.CSSProperties}
        className="flex items-center gap-1 shrink-0"
      >
        <button
          onClick={onRestore}
          title={isEn ? 'Expand' : '展开窗口'}
          className="w-6 h-6 rounded-md hover:bg-white/10 text-slate-400 hover:text-white flex items-center justify-center transition-colors cursor-pointer"
        >
          <Maximize2 className="w-3.5 h-3.5" />
        </button>
        <button
          onClick={onMinimize}
          title={isEn ? 'Minimize' : '最小化'}
          className="w-6 h-6 rounded-md hover:bg-white/10 text-slate-400 hover:text-white flex items-center justify-center transition-colors cursor-pointer"
        >
          <Minus className="w-3.5 h-3.5" />
        </button>
        <button
          onClick={onClose}
          title={isEn ? 'Close' : '关闭'}
          className="w-6 h-6 rounded-md hover:bg-rose-500/25 text-slate-400 hover:text-rose-200 flex items-center justify-center transition-colors cursor-pointer"
        >
          <X className="w-3.5 h-3.5" />
        </button>
      </div>

      {hoveredPlayer && (
        <div
          style={{ '--wails-draggable': 'no-drag' } as React.CSSProperties}
          className="fixed bottom-1 left-1/2 -translate-x-1/2 z-50 bg-[var(--theme-dropdown-bg)] border border-[var(--theme-border)] rounded-xl px-3 py-1.5 shadow-xl text-left pointer-events-none whitespace-nowrap"
        >
          <span className="text-[11px] font-semibold text-white mr-2">{hoveredPlayer.summonerName}</span>
          <span className="text-[11px] text-amber-300 font-mono">{hoveredPlayer.score}</span>
        </div>
      )}
    </div>
  );
}
