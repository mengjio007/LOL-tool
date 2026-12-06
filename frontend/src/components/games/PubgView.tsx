import React, { useEffect, useState } from 'react';
import {
  Search,
  Key,
  Save,
  RotateCcw,
  Trash2,
  FolderOpen,
  Trophy,
  Target,
  Flame,
  Loader2,
  CheckCircle2,
  AlertCircle,
  Sliders,
} from 'lucide-react';
import {
  WailsBridge,
  type GamesHubConfig,
  type PubgPlayerSummary,
  type PubgConfigProfile,
} from '../../services/wailsBridge';

export type PubgSubTab = 'stats' | 'profiles';

interface PubgViewProps {
  lang: 'zh' | 'en';
  subTab: PubgSubTab;
  hubConfig: GamesHubConfig;
  onUpdateHubConfig: (patch: Partial<GamesHubConfig>) => void;
}

export const PubgView: React.FC<PubgViewProps> = ({
  lang,
  subTab,
  hubConfig,
  onUpdateHubConfig,
}) => {
  const isEn = lang === 'en';
  const [apiKey, setApiKey] = useState(hubConfig.pubgApiKey || '');
  const [platform, setPlatform] = useState(hubConfig.pubgPlatform || 'steam');
  const [playerName, setPlayerName] = useState('');
  const [loading, setLoading] = useState(false);
  const [summary, setSummary] = useState<PubgPlayerSummary | null>(null);
  const [toast, setToast] = useState<{ type: 'ok' | 'err'; text: string } | null>(null);

  // Profiles state
  const [configPath, setConfigPath] = useState(hubConfig.pubgConfigPath || '');
  const [profiles, setProfiles] = useState<PubgConfigProfile[]>([]);
  const [profileName, setProfileName] = useState('');
  const [profileNote, setProfileNote] = useState('');

  const showToast = (type: 'ok' | 'err', text: string) => {
    setToast({ type, text });
    setTimeout(() => setToast(null), 3500);
  };

  useEffect(() => {
    WailsBridge.detectPubgConfigPath().then((p) => {
      if (p && !configPath) setConfigPath(p);
    });
    WailsBridge.getPubgProfiles().then(setProfiles);
  }, []);

  const handleSaveApiConfig = () => {
    onUpdateHubConfig({ pubgApiKey: apiKey.trim(), pubgPlatform: platform });
    showToast('ok', isEn ? 'PUBG API settings saved' : 'PUBG API 配置已保存');
  };

  const handleQuery = async () => {
    if (!playerName.trim()) return;
    setLoading(true);
    try {
      onUpdateHubConfig({ pubgApiKey: apiKey.trim(), pubgPlatform: platform });
      const res = await WailsBridge.queryPubgPlayer(apiKey.trim(), platform, playerName.trim());
      setSummary(res);
      showToast('ok', isEn ? `Loaded stats for ${res.playerName}` : `已获取 ${res.playerName} 生涯战绩`);
    } catch (e: any) {
      showToast('err', String(e?.message || e));
    } finally {
      setLoading(false);
    }
  };

  const handleBackupProfile = async () => {
    try {
      onUpdateHubConfig({ pubgConfigPath: configPath.trim() });
      await WailsBridge.backupPubgConfig(configPath.trim(), profileName.trim(), profileNote.trim());
      setProfileName('');
      setProfileNote('');
      const list = await WailsBridge.getPubgProfiles();
      setProfiles(list);
      showToast('ok', isEn ? 'Config snapshot backed up' : 'PUBG 配置文件已备份');
    } catch (e: any) {
      showToast('err', String(e?.message || e));
    }
  };

  const handleRestoreProfile = async (p: PubgConfigProfile) => {
    try {
      await WailsBridge.restorePubgConfig(p.id, configPath.trim());
      showToast('ok', isEn ? `Restored profile ${p.name}` : `已应用配置方案「${p.name}」`);
    } catch (e: any) {
      showToast('err', String(e?.message || e));
    }
  };

  const handleDeleteProfile = async (id: number) => {
    await WailsBridge.deletePubgProfile(id);
    setProfiles((prev) => prev.filter((p) => p.id !== id));
  };

  const modeLabel = (m: string) => {
    const map: Record<string, string> = {
      squad: 'TPP 四排',
      'squad-fpp': 'FPP 四排',
      duo: 'TPP 双排',
      'duo-fpp': 'FPP 双排',
      solo: 'TPP 单排',
      'solo-fpp': 'FPP 单排',
    };
    return isEn ? m.toUpperCase() : map[m] || m;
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

      {subTab === 'stats' && (
        <>
          <div className="apple-card p-4 space-y-3">
            <div className="flex items-center justify-between">
              <div className="text-xs font-semibold text-white flex items-center gap-2">
                <Key className="w-4 h-4 text-orange-400" />
                <span>{isEn ? 'PUBG Official Developer API' : 'PUBG 官方开发者 API 配置'}</span>
              </div>
              <span className="text-[10px] text-slate-400">developer.pubg.com</span>
            </div>
            <div className="grid grid-cols-1 md:grid-cols-4 gap-2">
              <input
                type="password"
                value={apiKey}
                onChange={(e) => setApiKey(e.target.value)}
                placeholder={isEn ? 'Paste PUBG API Key...' : '粘贴免费申请的 PUBG API Key...'}
                className="md:col-span-2 px-3 py-1.5 rounded-lg bg-black/30 border border-white/10 text-xs text-white font-mono"
              />
              <select
                value={platform}
                onChange={(e) => setPlatform(e.target.value)}
                className="px-3 py-1.5 rounded-lg bg-black/40 border border-white/10 text-xs text-white"
              >
                <option value="steam">Steam (PC)</option>
                <option value="kakao">Kakao (PC)</option>
                <option value="psn">PlayStation</option>
                <option value="xbox">Xbox</option>
              </select>
              <button
                onClick={handleSaveApiConfig}
                className="px-3 py-1.5 rounded-lg bg-white/10 hover:bg-white/15 text-xs text-white font-medium cursor-pointer"
              >
                {isEn ? 'Save Key' : '保存 Key'}
              </button>
            </div>

            <div className="flex gap-2 pt-1">
              <div className="relative flex-1">
                <Search className="w-3.5 h-3.5 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2" />
                <input
                  value={playerName}
                  onChange={(e) => setPlayerName(e.target.value)}
                  onKeyDown={(e) => e.key === 'Enter' && handleQuery()}
                  placeholder={isEn ? 'Exact PUBG ID (case-sensitive)...' : '输入精确 PUBG 游戏 ID（区分大小写）...'}
                  className="w-full pl-8 pr-3 py-2 rounded-lg bg-black/30 border border-white/10 text-xs text-white focus:outline-none focus:border-[var(--theme-primary)]"
                />
              </div>
              <button
                onClick={handleQuery}
                disabled={loading}
                className="flex items-center gap-1.5 px-4 py-2 rounded-lg bg-[var(--theme-primary)] text-white text-xs font-medium cursor-pointer disabled:opacity-50"
              >
                {loading ? <Loader2 className="w-3.5 h-3.5 animate-spin" /> : <Search className="w-3.5 h-3.5" />}
                <span>{isEn ? 'Lookup' : '查询战绩'}</span>
              </button>
            </div>
          </div>

          {summary && (
            <div className="space-y-3">
              <div className="apple-card p-4 flex items-center justify-between">
                <div>
                  <div className="text-sm font-bold text-white">{summary.playerName}</div>
                  <div className="text-[11px] text-slate-400 font-mono">
                    {summary.platform.toUpperCase()} · {summary.recentMatchIds.length} recent matches · {summary.fetchedAt}
                  </div>
                </div>
                <span className="px-2.5 py-1 rounded-full text-[11px] bg-orange-500/15 text-orange-300 border border-orange-500/30">
                  Lifetime Stats
                </span>
              </div>

              <div className="grid grid-cols-1 md:grid-cols-2 gap-3">
                {summary.modes.map((m) => (
                  <div key={m.mode} className="apple-card p-4 space-y-3">
                    <div className="flex items-center justify-between">
                      <span className="text-xs font-bold text-white">{modeLabel(m.mode)}</span>
                      <span className="text-[11px] text-slate-400">{m.roundsPlayed} {isEn ? 'matches' : '场'}</span>
                    </div>
                    <div className="grid grid-cols-3 gap-2">
                      <div className="p-2.5 rounded-xl surface-inset">
                        <div className="text-[10px] text-slate-400 flex items-center gap-1">
                          <Target className="w-3 h-3 text-orange-400" /> K/D
                        </div>
                        <div className="text-sm font-bold text-white font-mono mt-0.5">{m.kd.toFixed(2)}</div>
                      </div>
                      <div className="p-2.5 rounded-xl surface-inset">
                        <div className="text-[10px] text-slate-400 flex items-center gap-1">
                          <Flame className="w-3 h-3 text-rose-400" /> {isEn ? 'Avg Dmg' : '场均伤害'}
                        </div>
                        <div className="text-sm font-bold text-white font-mono mt-0.5">{Math.round(m.avgDamage)}</div>
                      </div>
                      <div className="p-2.5 rounded-xl surface-inset">
                        <div className="text-[10px] text-slate-400 flex items-center gap-1">
                          <Trophy className="w-3 h-3 text-amber-400" /> {isEn ? 'Win %' : '吃鸡率'}
                        </div>
                        <div className="text-sm font-bold text-amber-300 font-mono mt-0.5">{m.winRate.toFixed(1)}%</div>
                      </div>
                    </div>
                    <div className="flex items-center justify-between text-[11px] text-slate-400 pt-1 border-t border-white/10">
                      <span>{isEn ? 'Wins' : '吃鸡'}: {m.wins} · Top10: {m.top10s}</span>
                      <span>{isEn ? 'Longest' : '最远击杀'}: {Math.round(m.longestKill)}m</span>
                    </div>
                  </div>
                ))}
              </div>
            </div>
          )}
        </>
      )}

      {subTab === 'profiles' && (
        <div className="apple-card p-4 space-y-4">
          <div className="space-y-2">
            <div className="flex items-center justify-between">
              <div className="text-xs font-semibold text-white flex items-center gap-2">
                <Sliders className="w-4 h-4 text-orange-400" />
                <span>{isEn ? 'GameUserSettings.ini Path' : 'PUBG 灵敏度与画质配置文件路径'}</span>
              </div>
              {configPath && (
                <button
                  onClick={() => WailsBridge.openDirectoryInExplorer(configPath.replace(/\\[^\\]+$/, ''))}
                  className="text-[11px] text-[var(--theme-primary)] hover:underline cursor-pointer flex items-center gap-1"
                >
                  <FolderOpen className="w-3 h-3" />
                  <span>{isEn ? 'Open Folder' : '打开所在目录'}</span>
                </button>
              )}
            </div>
            <input
              value={configPath}
              onChange={(e) => setConfigPath(e.target.value)}
              className="w-full px-3 py-1.5 rounded-lg bg-black/30 border border-white/10 text-xs text-white font-mono"
            />
          </div>

          <div className="p-3 rounded-xl surface-inset border border-white/10 grid grid-cols-1 md:grid-cols-3 gap-2">
            <input
              value={profileName}
              onChange={(e) => setProfileName(e.target.value)}
              placeholder={isEn ? 'Preset name (e.g. Comp Low)' : '方案名称（如：竞技低画质+800DPI）'}
              className="px-3 py-1.5 rounded-lg bg-black/30 border border-white/10 text-xs text-white"
            />
            <input
              value={profileNote}
              onChange={(e) => setProfileNote(e.target.value)}
              placeholder={isEn ? 'Note (DPI, ADS sens...)' : '备注（DPI/开镜灵敏度等）'}
              className="px-3 py-1.5 rounded-lg bg-black/30 border border-white/10 text-xs text-white"
            />
            <button
              onClick={handleBackupProfile}
              className="flex items-center justify-center gap-1.5 px-3 py-1.5 rounded-lg bg-[var(--theme-primary)] text-white text-xs font-medium cursor-pointer"
            >
              <Save className="w-3.5 h-3.5" />
              <span>{isEn ? 'Backup Current INI' : '备份当前配置'}</span>
            </button>
          </div>

          {profiles.length === 0 ? (
            <div className="py-8 text-center text-xs text-slate-500">
              {isEn ? 'No saved INI profiles yet.' : '暂无配置方案备份。可一键备份当前的 GameUserSettings.ini，重装或换机器随时还原。'}
            </div>
          ) : (
            <div className="space-y-2">
              {profiles.map((p) => (
                <div
                  key={p.id}
                  className="p-3 rounded-xl bg-white/[0.04] border border-white/10 flex items-center justify-between gap-3"
                >
                  <div className="min-w-0">
                    <div className="text-xs font-semibold text-white">{p.name}</div>
                    <div className="text-[11px] text-slate-400">
                      {p.note ? `${p.note} · ` : ''}
                      {new Date(p.createdAt).toLocaleString()}
                    </div>
                  </div>
                  <div className="flex items-center gap-2 shrink-0">
                    <button
                      onClick={() => handleRestoreProfile(p)}
                      className="flex items-center gap-1 px-2.5 py-1 rounded-lg bg-emerald-500/20 hover:bg-emerald-500/30 border border-emerald-500/30 text-emerald-300 text-xs cursor-pointer"
                    >
                      <RotateCcw className="w-3 h-3" />
                      <span>{isEn ? 'Apply' : '应用配置'}</span>
                    </button>
                    <button
                      onClick={() => handleDeleteProfile(p.id)}
                      className="p-1.5 rounded-lg hover:bg-rose-500/20 text-slate-400 hover:text-rose-300 cursor-pointer"
                    >
                      <Trash2 className="w-3.5 h-3.5" />
                    </button>
                  </div>
                </div>
              ))}
            </div>
          )}
        </div>
      )}
    </div>
  );
};
