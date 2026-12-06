import React, { useEffect, useState } from 'react';
import {
  Crosshair,
  Activity,
  Copy,
  Check,
  Plus,
  Trash2,
  Star,
  Download,
  Film,
  CheckCircle2,
  AlertCircle,
  Heart,
  Shield,
  DollarSign,
} from 'lucide-react';
import {
  WailsBridge,
  type CS2LiveState,
  type CS2Crosshair,
  type GamesHubConfig,
} from '../../services/wailsBridge';

export type Cs2SubTab = 'gsi' | 'crosshairs';

interface Cs2ViewProps {
  lang: 'zh' | 'en';
  subTab: Cs2SubTab;
  cs2State: CS2LiveState;
  hubConfig: GamesHubConfig;
  onUpdateHubConfig: (patch: Partial<GamesHubConfig>) => void;
}

export const Cs2View: React.FC<Cs2ViewProps> = ({
  lang,
  subTab,
  cs2State,
  hubConfig,
  onUpdateHubConfig,
}) => {
  const isEn = lang === 'en';
  const [cfgDir, setCfgDir] = useState(hubConfig.cs2CfgDir || '');
  const [crosshairs, setCrosshairs] = useState<CS2Crosshair[]>([]);
  const [copiedId, setCopiedId] = useState<number | null>(null);
  const [showAdd, setShowAdd] = useState(false);
  const [form, setForm] = useState({ name: '', author: '', code: '', tags: '' });
  const [toast, setToast] = useState<{ type: 'ok' | 'err'; text: string } | null>(null);

  const showToast = (type: 'ok' | 'err', text: string) => {
    setToast({ type, text });
    setTimeout(() => setToast(null), 3500);
  };

  useEffect(() => {
    WailsBridge.detectCS2CfgDir().then((d) => {
      if (d && !cfgDir) setCfgDir(d);
    });
    WailsBridge.getCS2Crosshairs().then(setCrosshairs);
  }, []);

  const handleBrowseCfg = async () => {
    const picked = await WailsBridge.selectGameDirectory('选择 CS2 cfg 目录 (game/csgo/cfg)');
    if (picked) {
      setCfgDir(picked);
      onUpdateHubConfig({ cs2CfgDir: picked });
    }
  };

  const handleInstallGSI = async () => {
    try {
      const port = hubConfig.cs2GsiPort || 59822;
      const written = await WailsBridge.installCS2GSIConfig(cfgDir.trim(), port);
      onUpdateHubConfig({ cs2CfgDir: cfgDir.trim() });
      showToast('ok', isEn ? `GSI config written to ${written}` : `已成功写入 GSI 配置文件：${written}（重启 CS2 生效）`);
    } catch (e: any) {
      showToast('err', String(e?.message || e));
    }
  };

  const handleToggleDeathBridge = async (enabled: boolean) => {
    onUpdateHubConfig({ cs2DeathVideoBridge: enabled });
    await WailsBridge.setCS2DeathVideoBridge(enabled);
    showToast(
      'ok',
      enabled
        ? isEn
          ? 'CS2 death video bridge enabled'
          : '已开启 CS2 阵亡联动摸鱼视频'
        : isEn
        ? 'CS2 death video bridge disabled'
        : '已关闭 CS2 阵亡联动'
    );
  };

  const handleCopyCode = async (ch: CS2Crosshair) => {
    await navigator.clipboard.writeText(ch.code);
    setCopiedId(ch.id);
    setTimeout(() => setCopiedId(null), 1800);
  };

  const handleAddCrosshair = async () => {
    if (!form.name.trim() || !form.code.trim()) return;
    try {
      await WailsBridge.saveCS2Crosshair({
        id: 0,
        name: form.name.trim(),
        author: form.author.trim() || 'Custom',
        code: form.code.trim(),
        tags: form.tags.trim(),
        isFavorite: false,
      });
      setShowAdd(false);
      setForm({ name: '', author: '', code: '', tags: '' });
      setCrosshairs(await WailsBridge.getCS2Crosshairs());
      showToast('ok', isEn ? 'Crosshair saved' : '准星代码已保存');
    } catch (e: any) {
      showToast('err', String(e?.message || e));
    }
  };

  const handleToggleFav = async (ch: CS2Crosshair) => {
    await WailsBridge.saveCS2Crosshair({ ...ch, isFavorite: !ch.isFavorite });
    setCrosshairs(await WailsBridge.getCS2Crosshairs());
  };

  const handleDeleteCrosshair = async (id: number) => {
    await WailsBridge.deleteCS2Crosshair(id);
    setCrosshairs((prev) => prev.filter((c) => c.id !== id));
  };

  return (
    <div className="space-y-4 apple-fade-in">
      {toast && (
        <div
          className={`px-3.5 py-2 rounded-xl text-xs font-medium flex items-center gap-2 border ${
            toast.type === 'ok'
              ? 'bg-emerald-500/15 border-emerald-500/30 text-emerald-300'
              : 'bg-rose-500/15 border-rose-500/30 text-rose-300'
          }`}
        >
          {toast.type === 'ok' ? <CheckCircle2 className="w-4 h-4" /> : <AlertCircle className="w-4 h-4" />}
          <span>{toast.text}</span>
        </div>
      )}

      {subTab === 'gsi' && (
        <>
          {/* GSI Setup Card */}
          <div className="apple-card p-4 space-y-3">
            <div className="flex items-center justify-between">
              <div className="text-xs font-semibold text-white flex items-center gap-2">
                <Activity className="w-4 h-4 text-sky-400" />
                <span>{isEn ? 'CS2 Official GSI (Game State Integration)' : 'CS2 官方 GSI 实时战况接入'}</span>
              </div>
              <span className="text-[11px] font-mono text-slate-400">
                127.0.0.1:{hubConfig.cs2GsiPort || 59822}/cs2/gsi
              </span>
            </div>

            <div className="flex gap-2">
              <input
                value={cfgDir}
                onChange={(e) => setCfgDir(e.target.value)}
                placeholder="...\Counter-Strike Global Offensive\game\csgo\cfg"
                className="flex-1 px-3 py-1.5 rounded-lg bg-black/30 border border-white/10 text-xs text-white font-mono"
              />
              <button
                onClick={handleBrowseCfg}
                className="px-3 py-1.5 rounded-lg bg-white/10 hover:bg-white/15 text-xs text-white cursor-pointer"
              >
                {isEn ? 'Browse' : '选择目录'}
              </button>
              <button
                onClick={handleInstallGSI}
                className="flex items-center gap-1.5 px-3 py-1.5 rounded-lg bg-[var(--theme-primary)] text-white text-xs font-medium cursor-pointer"
              >
                <Download className="w-3.5 h-3.5" />
                <span>{isEn ? 'Install GSI CFG' : '一键安装 GSI 配置'}</span>
              </button>
            </div>

            <label className="flex items-center justify-between p-3 rounded-xl surface-inset border border-white/10 cursor-pointer">
              <div className="flex items-center gap-2.5">
                <Film className="w-4 h-4 text-emerald-400" />
                <div>
                  <div className="text-xs font-medium text-white">
                    {isEn ? 'Bridge CS2 Death to Death-Video Overlay' : 'CS2 阵亡自动联动「死亡摸鱼视频」'}
                  </div>
                  <div className="text-[11px] text-slate-400">
                    {isEn
                      ? 'Automatically pops up your death video when eliminated and closes next round'
                      : '回合中阵亡（HP 归零）自动触发摸鱼视频，下回合复活自动关闭'}
                  </div>
                </div>
              </div>
              <input
                type="checkbox"
                checked={Boolean(hubConfig.cs2DeathVideoBridge)}
                onChange={(e) => handleToggleDeathBridge(e.target.checked)}
                className="accent-[var(--theme-primary)] w-4 h-4 cursor-pointer"
              />
            </label>
          </div>

          {/* Live Telemetry Panel */}
          <div className="apple-card p-4 space-y-3">
            <div className="flex items-center justify-between">
              <span className="text-xs font-semibold text-white">
                {isEn ? 'Live Match Telemetry' : '实时局内数据面板'}
              </span>
              <span
                className={`px-2 py-0.5 rounded-full text-[10px] font-semibold ${
                  cs2State.connected
                    ? 'bg-emerald-500/20 text-emerald-300 border border-emerald-500/30'
                    : 'bg-slate-700/60 text-slate-400'
                }`}
              >
                {cs2State.connected ? `LIVE · ${cs2State.updatedAt}` : isEn ? 'Waiting for CS2' : '等待 CS2 推送'}
              </span>
            </div>

            {cs2State.connected ? (
              <div className="space-y-3">
                <div className="p-3.5 rounded-xl surface-inset flex items-center justify-between">
                  <div>
                    <div className="text-sm font-bold text-white">{cs2State.mapName || 'Menu'}</div>
                    <div className="text-[11px] text-slate-400">
                      {cs2State.mode} · Round {cs2State.roundNum} · {cs2State.roundPhase}
                    </div>
                  </div>
                  <div className="flex items-center gap-3 font-mono text-lg font-bold">
                    <span className="text-sky-400">CT {cs2State.scoreCT}</span>
                    <span className="text-slate-500">:</span>
                    <span className="text-amber-400">{cs2State.scoreT} T</span>
                  </div>
                </div>

                <div className="grid grid-cols-2 md:grid-cols-4 gap-2.5">
                  <div className="p-3 rounded-xl surface-inset">
                    <div className="text-[10px] text-slate-400 flex items-center gap-1">
                      <Heart className="w-3 h-3 text-rose-400" /> HP
                    </div>
                    <div className="text-base font-bold text-white font-mono mt-0.5">{cs2State.health}</div>
                  </div>
                  <div className="p-3 rounded-xl surface-inset">
                    <div className="text-[10px] text-slate-400 flex items-center gap-1">
                      <Shield className="w-3 h-3 text-sky-400" /> Armor
                    </div>
                    <div className="text-base font-bold text-white font-mono mt-0.5">{cs2State.armor}</div>
                  </div>
                  <div className="p-3 rounded-xl surface-inset">
                    <div className="text-[10px] text-slate-400 flex items-center gap-1">
                      <DollarSign className="w-3 h-3 text-emerald-400" /> Money
                    </div>
                    <div className="text-base font-bold text-emerald-300 font-mono mt-0.5">${cs2State.money}</div>
                  </div>
                  <div className="p-3 rounded-xl surface-inset">
                    <div className="text-[10px] text-slate-400">K / D / A</div>
                    <div className="text-base font-bold text-white font-mono mt-0.5">
                      {cs2State.kills}/{cs2State.deaths}/{cs2State.assists}
                    </div>
                  </div>
                </div>
              </div>
            ) : (
              <div className="py-8 text-center text-xs text-slate-500">
                {isEn
                  ? 'Click "Install GSI CFG" above and launch CS2 to see live HP, economy, score, and death events here.'
                  : '点击上方「一键安装 GSI 配置」后启动 CS2，进入对局即可在此实时显示血量、经济、比分与阵亡联动。'}
              </div>
            )}
          </div>
        </>
      )}

      {subTab === 'crosshairs' && (
        <div className="apple-card p-4 space-y-3.5">
          <div className="flex items-center justify-between">
            <div className="text-xs font-semibold text-white flex items-center gap-2">
              <Crosshair className="w-4 h-4 text-sky-400" />
              <span>{isEn ? 'CS2 Crosshair Code Library' : 'CS2 职业哥与自定义准星代码库'}</span>
            </div>
            <button
              onClick={() => setShowAdd((v) => !v)}
              className="flex items-center gap-1 px-3 py-1.5 rounded-lg bg-[var(--theme-primary)] text-white text-xs font-medium cursor-pointer"
            >
              <Plus className="w-3.5 h-3.5" />
              <span>{isEn ? 'Add Crosshair' : '添加准星'}</span>
            </button>
          </div>

          {showAdd && (
            <div className="p-3 rounded-xl surface-inset border border-white/10 grid grid-cols-1 md:grid-cols-2 gap-2">
              <input
                value={form.name}
                onChange={(e) => setForm({ ...form, name: e.target.value })}
                placeholder={isEn ? 'Name (e.g. My AK47)' : '准星名称（如：我的点射细绿）'}
                className="px-3 py-1.5 rounded-lg bg-black/30 border border-white/10 text-xs text-white"
              />
              <input
                value={form.author}
                onChange={(e) => setForm({ ...form, author: e.target.value })}
                placeholder={isEn ? 'Player / Author' : '选手/作者'}
                className="px-3 py-1.5 rounded-lg bg-black/30 border border-white/10 text-xs text-white"
              />
              <input
                value={form.code}
                onChange={(e) => setForm({ ...form, code: e.target.value })}
                placeholder="CSGO-xxxxx-xxxxx-xxxxx-xxxxx-xxxxx"
                className="px-3 py-1.5 rounded-lg bg-black/30 border border-white/10 text-xs text-white font-mono"
              />
              <input
                value={form.tags}
                onChange={(e) => setForm({ ...form, tags: e.target.value })}
                placeholder={isEn ? 'Tags (comma separated)' : '标签（逗号分隔，如：步枪,静态）'}
                className="px-3 py-1.5 rounded-lg bg-black/30 border border-white/10 text-xs text-white"
              />
              <div className="md:col-span-2 flex justify-end gap-2">
                <button onClick={() => setShowAdd(false)} className="px-3 py-1 text-xs text-slate-400 cursor-pointer">
                  {isEn ? 'Cancel' : '取消'}
                </button>
                <button onClick={handleAddCrosshair} className="px-3 py-1 rounded-lg bg-[var(--theme-primary)] text-white text-xs cursor-pointer">
                  {isEn ? 'Save' : '保存'}
                </button>
              </div>
            </div>
          )}

          <div className="grid grid-cols-1 md:grid-cols-2 gap-2.5">
            {crosshairs.map((ch) => (
              <div
                key={ch.id}
                className="p-3 rounded-xl bg-white/[0.04] border border-white/10 flex flex-col justify-between gap-2.5"
              >
                <div className="flex items-start justify-between gap-2">
                  <div>
                    <div className="text-xs font-semibold text-white flex items-center gap-1.5">
                      <span>{ch.name}</span>
                      {ch.author && (
                        <span className="text-[10px] text-sky-300 bg-sky-500/15 px-1.5 py-0.5 rounded">
                          {ch.author}
                        </span>
                      )}
                    </div>
                    {ch.tags && <div className="text-[10px] text-slate-400 mt-0.5">{ch.tags}</div>}
                  </div>
                  <div className="flex items-center gap-1">
                    <button
                      onClick={() => handleToggleFav(ch)}
                      className={`p-1 rounded-lg hover:bg-white/10 cursor-pointer ${
                        ch.isFavorite ? 'text-amber-400' : 'text-slate-500'
                      }`}
                    >
                      <Star className="w-3.5 h-3.5" fill={ch.isFavorite ? 'currentColor' : 'none'} />
                    </button>
                    <button
                      onClick={() => handleDeleteCrosshair(ch.id)}
                      className="p-1 rounded-lg hover:bg-rose-500/20 text-slate-500 hover:text-rose-300 cursor-pointer"
                    >
                      <Trash2 className="w-3.5 h-3.5" />
                    </button>
                  </div>
                </div>

                <div className="flex items-center justify-between gap-2 px-2.5 py-1.5 rounded-lg bg-black/30 border border-white/5">
                  <code className="text-[11px] text-slate-300 truncate">{ch.code}</code>
                  <button
                    onClick={() => handleCopyCode(ch)}
                    className="flex items-center gap-1 px-2 py-0.5 rounded bg-white/10 hover:bg-white/20 text-[11px] text-white shrink-0 cursor-pointer"
                  >
                    {copiedId === ch.id ? <Check className="w-3 h-3 text-emerald-400" /> : <Copy className="w-3 h-3" />}
                    <span>{copiedId === ch.id ? (isEn ? 'Copied' : '已复制') : isEn ? 'Copy' : '复制'}</span>
                  </button>
                </div>
              </div>
            ))}
          </div>
        </div>
      )}
    </div>
  );
};
