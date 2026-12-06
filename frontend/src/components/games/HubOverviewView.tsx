import React from 'react';
import {
  Gamepad2,
  Swords,
  Crosshair,
  Shield,
  Package,
  Radio,
  Mic,
  Heart,
  ArrowRight,
  Zap,
  Sparkles,
} from 'lucide-react';
import type {
  GameWorkspaceId,
  RunningGameInfo,
  GamesHubConfig,
  ServiceStatus,
  CS2LiveState,
} from '../../services/wailsBridge';

interface HubOverviewViewProps {
  lang: 'zh' | 'en';
  runningGames: RunningGameInfo[];
  lolStatus: ServiceStatus;
  cs2State: CS2LiveState;
  hubConfig: GamesHubConfig;
  isVoiceLive: boolean;
  onSelectWorkspace: (ws: GameWorkspaceId) => void;
  onOpenGlobalTool: (tool: 'voice' | 'companion') => void;
  onUpdateHubConfig: (patch: Partial<GamesHubConfig>) => void;
}

export const HubOverviewView: React.FC<HubOverviewViewProps> = ({
  lang,
  runningGames,
  lolStatus,
  cs2State,
  hubConfig,
  isVoiceLive,
  onSelectWorkspace,
  onOpenGlobalTool,
  onUpdateHubConfig,
}) => {
  const isEn = lang === 'en';

  const isRunning = (moduleId: string) =>
    runningGames.some((g) => g.moduleId === moduleId) || (moduleId === 'lol' && lolStatus.connected);

  const cards: Array<{
    id: GameWorkspaceId;
    name: string;
    subtitle: string;
    icon: React.ComponentType<{ className?: string }>;
    iconTone: string;
    statusText: string;
    running: boolean;
  }> = [
    {
      id: 'lol',
      name: isEn ? 'League of Legends' : '英雄联盟 (LOL)',
      subtitle: isEn
        ? 'Auto flow, match analysis, LCU chat, death video'
        : '智能自动流 · 对局战绩分析 · 好友聊天 · 死亡摸鱼',
      icon: Swords,
      iconTone: 'text-amber-400 bg-amber-500/10 border-amber-500/20',
      statusText: lolStatus.connected
        ? `${lolStatus.summoner?.displayName || 'LCU'} · ${lolStatus.phase}`
        : isEn
        ? 'Waiting for client'
        : '等待客户端',
      running: isRunning('lol'),
    },
    {
      id: 'pubg',
      name: isEn ? 'PUBG: Battlegrounds' : '绝地求生 (PUBG)',
      subtitle: isEn
        ? 'Official API stats, INI sensitivity & video presets'
        : '官方 API 战绩分析 · 灵敏度/画质配置文件备份还原',
      icon: Radio,
      iconTone: 'text-orange-400 bg-orange-500/10 border-orange-500/20',
      statusText: isRunning('pubg')
        ? isEn
          ? 'TslGame.exe Running'
          : '游戏运行中'
        : isEn
        ? 'Idle'
        : '未运行',
      running: isRunning('pubg'),
    },
    {
      id: 'cs2',
      name: 'Counter-Strike 2',
      subtitle: isEn
        ? 'Live GSI telemetry, death video bridge, pro crosshairs'
        : '官方 GSI 实时战况 · 阵亡联动摸鱼 · 职业哥准星库',
      icon: Crosshair,
      iconTone: 'text-sky-400 bg-sky-500/10 border-sky-500/20',
      statusText: cs2State.connected
        ? `${cs2State.mapName || 'GSI'} · CT ${cs2State.scoreCT}:${cs2State.scoreT} T`
        : isRunning('cs2')
        ? isEn
          ? 'cs2.exe Running'
          : '游戏运行中'
        : isEn
        ? 'GSI Listening'
        : 'GSI 待命中',
      running: isRunning('cs2') || cs2State.connected,
    },
    {
      id: 'ow2',
      name: isEn ? 'Overwatch 2' : '守望先锋 2 (OW2)',
      subtitle: isEn
        ? 'Career rank lookup & hero counter quick sheet'
        : '战网公开生涯段位查询 · 英雄定位与克制速查表',
      icon: Shield,
      iconTone: 'text-cyan-400 bg-cyan-500/10 border-cyan-500/20',
      statusText: isRunning('ow2')
        ? isEn
          ? 'Overwatch.exe Running'
          : '游戏运行中'
        : isEn
        ? 'Idle'
        : '未运行',
      running: isRunning('ow2'),
    },
    {
      id: 'singleplayer',
      name: isEn ? 'Singleplayer & Mod Hub' : '单机游戏 & Mod 空间',
      subtitle: isEn
        ? 'Mod ledger & toggle, ZIP save snapshots, play notes'
        : '多游戏 Mod 账本与一键启停 · 存档快照回档 · 攻略笔记',
      icon: Package,
      iconTone: 'text-violet-400 bg-violet-500/10 border-violet-500/20',
      statusText: isRunning('singleplayer')
        ? runningGames.find((g) => g.moduleId === 'singleplayer')?.displayName || '运行中'
        : isEn
        ? 'Local Library Ready'
        : '本地游戏库就绪',
      running: isRunning('singleplayer'),
    },
  ];

  const toggleModuleEnabled = (id: string) => {
    const cur = hubConfig.enabledModules || ['lol', 'pubg', 'cs2', 'ow2', 'singleplayer'];
    const exists = cur.includes(id);
    // 至少保留一个游戏模块
    if (exists && cur.length <= 1) return;
    const next = exists ? cur.filter((x) => x !== id) : [...cur, id];
    onUpdateHubConfig({ enabledModules: next });
  };

  return (
    <div className="space-y-5 apple-fade-in">
      {/* Hero Banner */}
      <div className="apple-card p-5 flex flex-col md:flex-row md:items-center md:justify-between gap-4">
        <div className="space-y-1.5">
          <div className="flex items-center gap-2">
            <Gamepad2 className="w-5 h-5 text-[var(--theme-primary)]" />
            <h2 className="text-base font-bold text-white">
              {isEn ? 'Multi-Game Assistant Hub' : '多游戏助手总览'}
            </h2>
            <span className="px-2 py-0.5 rounded-full text-[10px] font-semibold bg-[var(--theme-primary)]/15 text-[var(--theme-primary)] border border-[var(--theme-primary)]/30">
              v2.2 Workspace
            </span>
          </div>
          <p className="text-xs text-slate-400">
            {isEn
              ? 'Switch workspaces from the top-left menu or launch any game to monitor status automatically.'
              : '通过左上角 Workspace 下拉菜单快速切换游戏空间，后台进程监听自动感知正在运行的游戏。'}
          </p>
        </div>

        <label className="flex items-center gap-2.5 px-3 py-2 rounded-xl surface-inset cursor-pointer shrink-0">
          <Zap className="w-4 h-4 text-amber-400" />
          <div className="text-left">
            <div className="text-xs font-medium text-white">
              {isEn ? 'Auto-switch on launch' : '游戏启动时自动切换空间'}
            </div>
            <div className="text-[10px] text-slate-400">
              {isEn ? 'Follow active game process' : '检测到新游戏进程自动跳转'}
            </div>
          </div>
          <input
            type="checkbox"
            checked={Boolean(hubConfig.autoSwitchOnLaunch)}
            onChange={(e) => onUpdateHubConfig({ autoSwitchOnLaunch: e.target.checked })}
            className="ml-2 accent-[var(--theme-primary)] w-4 h-4 cursor-pointer"
          />
        </label>
      </div>

      {/* Live Running Games Strip */}
      <div className="apple-card p-4">
        <div className="flex items-center justify-between mb-2.5">
          <span className="text-xs font-semibold text-slate-300 flex items-center gap-1.5">
            <Sparkles className="w-3.5 h-3.5 text-emerald-400" />
            {isEn ? 'Active Game Processes' : '当前运行中的游戏'}
          </span>
          <span className="text-[11px] font-mono text-slate-400">
            {runningGames.length} {isEn ? 'detected' : '个运行中'}
          </span>
        </div>
        {runningGames.length === 0 ? (
          <div className="text-xs text-slate-500 py-2">
            {isEn
              ? 'No supported game process detected right now. Launch LOL, PUBG, CS2, OW2, or any configured singleplayer game.'
              : '暂未检测到正在运行的游戏进程。启动 LOL、PUBG、CS2、OW2 或已配置进程名的单机游戏后将在此实时高亮。'}
          </div>
        ) : (
          <div className="flex flex-wrap gap-2">
            {runningGames.map((g, i) => (
              <button
                key={`${g.moduleId}-${g.processName}-${i}`}
                onClick={() => onSelectWorkspace(g.moduleId as GameWorkspaceId)}
                className="flex items-center gap-2 px-3 py-1.5 rounded-lg bg-emerald-500/15 border border-emerald-500/30 text-emerald-300 text-xs font-medium hover:bg-emerald-500/25 transition-colors cursor-pointer"
              >
                <span className="w-2 h-2 rounded-full bg-emerald-400 animate-pulse" />
                <span>{g.displayName}</span>
                <span className="text-[10px] opacity-70 font-mono">({g.processName})</span>
              </button>
            ))}
          </div>
        )}
      </div>

      {/* Workspace Cards Grid (Linear/Apple Matte Surface - No Rainbow Gradients) */}
      <div className="grid grid-cols-1 md:grid-cols-2 gap-3.5">
        {cards.map((card) => {
          const Icon = card.icon;
          const enabled = (hubConfig.enabledModules || ['lol', 'pubg', 'cs2', 'ow2', 'singleplayer']).includes(card.id);
          return (
            <div
              key={card.id}
              className={`apple-card apple-card-interactive p-4 flex flex-col justify-between gap-3.5 ${
                enabled ? 'opacity-100' : 'opacity-45'
              }`}
            >
              <div className="flex items-start justify-between gap-3">
                <div className="flex items-center gap-3 min-w-0">
                  <div className={`w-9 h-9 rounded-xl border flex items-center justify-center shrink-0 ${card.iconTone}`}>
                    <Icon className="w-[18px] h-[18px]" />
                  </div>
                  <div className="min-w-0">
                    <div className="flex items-center gap-2">
                      <h3 className="text-[13px] font-semibold tracking-[-0.01em] text-white truncate">{card.name}</h3>
                      {card.running && (
                        <span className="inline-flex items-center gap-1 px-1.5 py-0.5 rounded-md text-[10px] font-medium bg-emerald-500/12 text-emerald-400 border border-emerald-500/25 shrink-0">
                          <span className="w-1.5 h-1.5 rounded-full bg-emerald-400 animate-pulse" />
                          {isEn ? 'Live' : '运行中'}
                        </span>
                      )}
                    </div>
                    <p className="text-[11px] text-slate-400 mt-0.5 line-clamp-2 leading-relaxed">{card.subtitle}</p>
                  </div>
                </div>
                <label className="text-[10px] text-slate-400 hover:text-slate-200 flex items-center gap-1.5 shrink-0 cursor-pointer">
                  <input
                    type="checkbox"
                    checked={enabled}
                    onChange={() => toggleModuleEnabled(card.id)}
                    className="accent-[var(--theme-primary)] cursor-pointer rounded"
                  />
                  <span>{isEn ? 'Show' : '显示'}</span>
                </label>
              </div>

              <div className="flex items-center justify-between pt-2.5 border-t border-[var(--theme-border)]">
                <span className="text-[11px] text-slate-400 flex items-center gap-1.5 truncate">
                  <span
                    className={`w-1.5 h-1.5 rounded-full shrink-0 ${
                      card.running ? 'bg-emerald-400' : 'bg-slate-600'
                    }`}
                  />
                  <span className="truncate">{card.statusText}</span>
                </span>
                <button
                  onClick={() => onSelectWorkspace(card.id)}
                  className="flex items-center gap-1 px-2.5 py-1 rounded-lg bg-white/[0.06] hover:bg-white/[0.12] border border-[var(--theme-border)] text-slate-200 hover:text-white text-[11px] font-medium transition-colors cursor-pointer shrink-0"
                >
                  <span>{isEn ? 'Open' : '进入'}</span>
                  <ArrowRight className="w-3 h-3" />
                </button>
              </div>
            </div>
          );
        })}
      </div>

      {/* Global Tools Quick Strip */}
      <div className="grid grid-cols-1 md:grid-cols-2 gap-3.5">
        <button
          onClick={() => onOpenGlobalTool('voice')}
          className="apple-card p-4 flex items-center justify-between hover:bg-white/[0.06] transition-colors cursor-pointer text-left"
        >
          <div className="flex items-center gap-3">
            <div className="w-9 h-9 rounded-xl bg-emerald-500/15 border border-emerald-500/30 flex items-center justify-center">
              <Mic className="w-4 h-4 text-emerald-400" />
            </div>
            <div>
              <div className="text-xs font-semibold text-white flex items-center gap-2">
                {isEn ? 'Global Voice Changer' : '全局实时变声器'}
                {isVoiceLive && (
                  <span className="w-2 h-2 rounded-full bg-emerald-400 animate-pulse" />
                )}
              </div>
              <div className="text-[11px] text-slate-400">
                {isEn ? 'Works across LOL, PUBG, CS2, OW2 voice chat' : '跨游戏开黑通用，支持虚拟麦克风实时变声'}
              </div>
            </div>
          </div>
          <ArrowRight className="w-4 h-4 text-slate-400" />
        </button>

        <button
          onClick={() => onOpenGlobalTool('companion')}
          className="apple-card p-4 flex items-center justify-between hover:bg-white/[0.06] transition-colors cursor-pointer text-left"
        >
          <div className="flex items-center gap-3">
            <div className="w-9 h-9 rounded-xl bg-rose-500/15 border border-rose-500/30 flex items-center justify-center">
              <Heart className="w-4 h-4 text-rose-400" />
            </div>
            <div>
              <div className="text-xs font-semibold text-white">
                {isEn ? 'Desktop Companion' : '全局桌面伴侣'}
              </div>
              <div className="text-[11px] text-slate-400">
                {isEn ? 'System health, break & bedtime reminders' : '硬件性能与网络延迟监控 · 久坐与防熬夜守护'}
              </div>
            </div>
          </div>
          <ArrowRight className="w-4 h-4 text-slate-400" />
        </button>
      </div>
    </div>
  );
};
