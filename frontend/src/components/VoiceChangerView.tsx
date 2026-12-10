import { useState, useEffect, useRef, useCallback } from 'react';
import {
  Mic,
  MicOff,
  Headphones,
  Download,
  Trash2,
  FolderOpen,
  Play,
  Square,
  Plus,
  Cpu,
  CheckCircle2,
  AlertCircle,
  RefreshCw,
  Sparkles,
  Music,
  Power,
  Volume2,
  VolumeX,
} from 'lucide-react';
import {
  WailsBridge,
  type VoicePluginStatus,
  type VoicePluginProgress,
  type VoiceModelInfo,
  type VoiceModelDownloadProgress,
  type SoundboardClip,
} from '../services/wailsBridge';
import { AIVoiceClient, type AudioDeviceOption } from '../utils/aiVoiceClient';
import type { Language } from '../i18n/translations';

interface VoiceChangerViewProps {
  lang: Language;
  onActiveChange?: (active: boolean) => void;
}

export function VoiceChangerView({ lang, onActiveChange }: VoiceChangerViewProps) {
  const isEn = lang === 'en';
  const clientRef = useRef<AIVoiceClient | null>(null);

  const [pluginStatus, setPluginStatus] = useState<VoicePluginStatus | null>(null);
  const [installProgress, setInstallProgress] = useState<VoicePluginProgress | null>(null);
  const [customZipUrl, setCustomZipUrl] = useState('');
  const [installSeedVC, setInstallSeedVC] = useState(true);
  const [showAdvancedInstall, setShowAdvancedInstall] = useState(false);

  const [isLive, setIsLive] = useState(false);
  const [monitorOn, setMonitorOn] = useState(true);
  const [vuLevel, setVuLevel] = useState(0);
  const [voiceMode, setVoiceMode] = useState<'models' | 'zeroshot'>('models');
  const [voiceModels, setVoiceModels] = useState<VoiceModelInfo[]>([]);
  const [selectedModelFile, setSelectedModelFile] = useState('');
  const [manifestUrl, setManifestUrl] = useState(() => {
    try {
      return localStorage.getItem('lol_helper_voice_manifest_v1') || '';
    } catch {
      return '';
    }
  });
  const [showManifestInput, setShowManifestInput] = useState(false);
  const [modelProgress, setModelProgress] = useState<VoiceModelDownloadProgress | null>(null);
  const [downloadingModelId, setDownloadingModelId] = useState<string | null>(null);
  const [selectedRefVoice, setSelectedRefVoice] = useState('');
  const [pitchShift, setPitchShift] = useState(0);
  const [diffusionSteps, setDiffusionSteps] = useState(4);
  const [noiseGateDb, setNoiseGateDb] = useState(-45);
  const [volume, setVolume] = useState(100);

  const [inputs, setInputs] = useState<AudioDeviceOption[]>([]);
  const [selectedInput, setSelectedInput] = useState('');
  const [vbStatus, setVbStatus] = useState<{ installed: boolean; deviceId: number; deviceName: string }>({
    installed: false,
    deviceId: -1,
    deviceName: '',
  });
  const [vbStats, setVbStats] = useState<{ connected: boolean; packetsWritten: number; peakPercent: number; lastError: string }>({
    connected: false,
    packetsWritten: 0,
    peakPercent: 0,
    lastError: '',
  });
  const [isInstallingVB, setIsInstallingVB] = useState(false);
  const [showVBRebootModal, setShowVBRebootModal] = useState(false);
  const [isTestingTone, setIsTestingTone] = useState(false);

  const [clips, setClips] = useState<SoundboardClip[]>([]);
  const [playingClip, setPlayingClip] = useState<string | null>(null);
  const [errorMsg, setErrorMsg] = useState<string | null>(null);
  const [busyAction, setBusyAction] = useState<string | null>(null);

  const getClient = () => {
    if (!clientRef.current) {
      clientRef.current = new AIVoiceClient();
    }
    return clientRef.current;
  };

  const refreshAll = useCallback(async () => {
    try {
      const [st, vb, sb, models] = await Promise.all([
        WailsBridge.getVoicePluginStatus(),
        WailsBridge.getVBCableStatus(),
        WailsBridge.listSoundboardClips(),
        WailsBridge.listVoiceModels(manifestUrl),
      ]);
      setPluginStatus(st || null);
      setVbStatus(vb || { installed: false, deviceId: -1, deviceName: '' });
      setClips(Array.isArray(sb) ? sb : []);
      const safeModels = Array.isArray(models) ? models : [];
      setVoiceModels(safeModels);
      const firstInstalledModel = safeModels.find((m) => m.installed);
      if (firstInstalledModel && !selectedModelFile) {
        setSelectedModelFile(firstInstalledModel.fileName);
      }
      const safeRefs = Array.isArray(st?.refVoices) ? st.refVoices : [];
      if (safeRefs.length > 0 && !selectedRefVoice) {
        setSelectedRefVoice(safeRefs[0].fileName);
      }
      if (vb.installed) {
        const wsUrl = await WailsBridge.startVBCablePCMBridge().catch(() => '');
        getClient().configureEndpoints(st.endpointUrl, wsUrl);
      } else {
        getClient().configureEndpoints(st.endpointUrl, '');
      }
      const ins = await getClient().listInputDevices();
      setInputs(ins);
    } catch {
      // ignore
    }
  }, [selectedRefVoice]);

  useEffect(() => {
    refreshAll();
    const unsub = WailsBridge.onVoicePluginProgress((p) => setInstallProgress(p));
    const unsubModel = WailsBridge.onVoiceModelProgress((p) => setModelProgress(p));
    return () => {
      unsub();
      unsubModel();
      clientRef.current?.destroy();
      clientRef.current = null;
      onActiveChange?.(false);
    };
  }, []);

  useEffect(() => {
    if (!isLive) {
      setVuLevel(0);
      return;
    }
    let lastLevel = -1;
    const vuTmr = window.setInterval(() => {
      if (!clientRef.current) return;
      const next = clientRef.current.getLevel();
      if (next !== lastLevel) {
        lastLevel = next;
        setVuLevel(next);
      }
    }, 100);
    const statusTmr = window.setInterval(() => {
      WailsBridge.getVoicePluginStatus()
        .then((st) => {
          if (st) setPluginStatus(st);
        })
        .catch(() => {});
    }, 3000);
    return () => {
      clearInterval(vuTmr);
      clearInterval(statusTmr);
    };
  }, [isLive]);

  useEffect(() => {
    if (!vbStatus.installed || !isLive) return;
    let alive = true;
    const tmr = window.setInterval(() => {
      WailsBridge.getVBCableStats()
        .then((s) => {
          if (alive) setVbStats(s);
        })
        .catch(() => {});
    }, 1000);
    return () => {
      alive = false;
      clearInterval(tmr);
    };
  }, [vbStatus.installed, isLive]);

  const handleInstallPlugin = async () => {
    setErrorMsg(null);
    setBusyAction('install');
    setInstallProgress({ stage: '初始化安装', percent: 5, detail: '正在准备插件目录...' });
    try {
      await WailsBridge.installVoicePlugin(customZipUrl, installSeedVC);
      await refreshAll();
    } catch (e: any) {
      setErrorMsg(String(e?.message || e));
    } finally {
      setBusyAction(null);
    }
  };

  const handleUninstallPlugin = async () => {
    setErrorMsg(null);
    if (isLive) {
      getClient().stopLive();
      setIsLive(false);
      onActiveChange?.(false);
    }
    setBusyAction('uninstall');
    try {
      await WailsBridge.uninstallVoicePlugin();
      setInstallProgress(null);
      await refreshAll();
    } catch (e: any) {
      setErrorMsg(String(e?.message || e));
    } finally {
      setBusyAction(null);
    }
  };

  const handleToggleLive = async () => {
    setErrorMsg(null);
    const client = getClient();
    if (isLive) {
      client.stopLive();
      setIsLive(false);
      onActiveChange?.(false);
      return;
    }
    setBusyAction('start');
    try {
      await WailsBridge.startVoicePlugin();
      const st = await WailsBridge.getVoicePluginStatus();
      setPluginStatus(st);
      const latestVb = await WailsBridge.getVBCableStatus().catch(() => vbStatus);
      setVbStatus(latestVb);
      let vbUrl = '';
      if (latestVb.installed) {
        vbUrl = await WailsBridge.startVBCablePCMBridge().catch(() => '');
      }
      client.configureEndpoints(st.endpointUrl, vbUrl);
      client.setMonitorEnabled(monitorOn);
      client.setOutputGain(volume / 100);
      client.updateParams({
        refVoice: selectedRefVoice,
        modelFile: selectedModelFile,
        pitchShift,
        diffusionSteps,
        noiseGateDb,
      });
      await client.startLive(selectedInput || undefined);
      setIsLive(true);
      onActiveChange?.(true);
    } catch (e: any) {
      setIsLive(false);
      onActiveChange?.(false);
      setErrorMsg(String(e?.message || e));
    } finally {
      setBusyAction(null);
    }
  };

  const handleImportRefVoices = async () => {
    try {
      const list = await WailsBridge.importVoiceRefClips();
      setPluginStatus((prev) => (prev ? { ...prev, refVoices: list } : prev));
      if (list.length > 0 && !selectedRefVoice) {
        setSelectedRefVoice(list[0].fileName);
        getClient().updateParams({ refVoice: list[0].fileName });
      }
    } catch (e: any) {
      setErrorMsg(String(e?.message || e));
    }
  };

  const handleDeleteRefVoice = async (fileName: string) => {
    try {
      const list = await WailsBridge.deleteVoiceRefClip(fileName);
      setPluginStatus((prev) => (prev ? { ...prev, refVoices: list } : prev));
      if (selectedRefVoice === fileName) {
        const next = list[0]?.fileName || '';
        setSelectedRefVoice(next);
        getClient().updateParams({ refVoice: next });
      }
    } catch (e: any) {
      setErrorMsg(String(e?.message || e));
    }
  };

  const handlePlaySoundboard = async (clip: SoundboardClip) => {
    const client = getClient();
    if (playingClip === clip.fileName) {
      client.stopSoundboard();
      setPlayingClip(null);
      return;
    }
    try {
      const dataUrl = await WailsBridge.readSoundboardClipDataURL(clip.fileName);
      if (!dataUrl) return;
      setPlayingClip(clip.fileName);
      await client.playSoundboardClip(clip.fileName, dataUrl, () => setPlayingClip(null));
    } catch (e: any) {
      setPlayingClip(null);
      setErrorMsg(String(e?.message || e));
    }
  };

  const installed = Boolean(pluginStatus?.installed) && !pluginStatus?.installing && busyAction !== 'install';

  return (
    <div className="space-y-4">
      {/* Header Banner */}
      <div className="apple-card p-4 space-y-3">
        <div className="flex flex-wrap items-center justify-between gap-3">
          <div className="flex items-center gap-3 min-w-0">
            <div
              className={`w-10 h-10 rounded-xl flex items-center justify-center shrink-0 ${
                isLive
                  ? 'bg-emerald-500/20 text-emerald-400 border border-emerald-500/35'
                  : 'bg-[var(--theme-primary)]/15 text-[var(--theme-primary)] border border-[var(--theme-primary)]/30'
              }`}
            >
              {isLive ? <Mic className="w-5 h-5" /> : <Sparkles className="w-5 h-5" />}
            </div>
            <div className="min-w-0">
              <div className="text-sm font-semibold text-white flex flex-wrap items-center gap-2">
                <span>{isEn ? 'Papagei-Style AI Voice Plugin (Zero-Shot)' : 'AI 实时变声插件（Papagei 免训练架构）'}</span>
                <span className="text-[10px] px-2 py-0.5 rounded-full bg-white/[0.06] text-slate-300 font-mono">
                  {installed
                    ? `${(pluginStatus?.installSizeMb ?? 0).toFixed(0)} MB · ${pluginStatus?.running ? pluginStatus?.backend || '运行中' : '已安装'}`
                    : isEn
                    ? 'On-Demand Plugin · 0 MB Core Bloat'
                    : '按需下载 · 主程序零体积负担'}
                </span>
              </div>
              <div className="text-[11px] text-slate-400 mt-0.5 flex flex-wrap items-center gap-2">
                <span className="inline-flex items-center gap-1">
                  <Cpu className="w-3 h-3 text-sky-400" />
                  <span>{pluginStatus?.gpuName || '正在检测硬件...'}</span>
                </span>
                {pluginStatus?.hasNvidia ? (
                  <span className="text-emerald-400 font-mono text-[10px]">CUDA 显卡加速可用（达标）</span>
                ) : (
                  <span className="text-amber-400 font-mono text-[10px]">核显 / CPU 兼容推理</span>
                )}
              </div>
            </div>
          </div>

          <div className="flex items-center gap-2 shrink-0">
            <button
              onClick={refreshAll}
              className="p-2 rounded-lg bg-white/[0.05] hover:bg-white/[0.1] text-slate-300 cursor-pointer"
              title={isEn ? 'Refresh' : '刷新状态'}
            >
              <RefreshCw className="w-3.5 h-3.5" />
            </button>
            {installed && (
              <>
                <button
                  onClick={() => WailsBridge.openVoicePluginDir()}
                  className="px-2.5 py-1.5 rounded-lg bg-white/[0.05] hover:bg-white/[0.1] text-[11px] text-slate-300 flex items-center gap-1 cursor-pointer"
                >
                  <FolderOpen className="w-3.5 h-3.5" />
                  <span>插件目录</span>
                </button>
                <button
                  disabled={busyAction !== null}
                  onClick={handleUninstallPlugin}
                  className="px-2.5 py-1.5 rounded-lg bg-rose-500/10 hover:bg-rose-500/20 text-[11px] text-rose-300 flex items-center gap-1 cursor-pointer"
                >
                  <Trash2 className="w-3.5 h-3.5" />
                  <span>卸载插件</span>
                </button>
              </>
            )}
          </div>
        </div>

        {/* Minimum GPU Hardware Requirement Notice */}
        <div
          className={`px-3 py-2 rounded-lg border text-[11px] leading-relaxed flex items-start gap-2 ${
            pluginStatus?.hasNvidia
              ? 'bg-emerald-500/10 border-emerald-500/25 text-emerald-300'
              : 'bg-amber-500/10 border-amber-500/30 text-amber-300'
          }`}
        >
          <Cpu className="w-3.5 h-3.5 shrink-0 mt-0.5" />
          <div>
            {pluginStatus?.hasNvidia ? (
              <span>
                <strong>硬件达标（NVIDIA 独显）：</strong>
                支持 RVC 神经网络实时低延迟变声（推荐最低配置：GTX 1650 / RTX 3050 4GB+，实测延迟约 150~350ms）。
              </span>
            ) : (
              <span>
                <strong>最低显卡配置提醒：</strong>
                RVC 实时 AI 变声推荐最低配置为 <strong>NVIDIA GTX 1650 / RTX 3050 (4GB 显存及以上)</strong> 独立显卡以获得 150~350ms 流畅体验。当前设备为核显/CPU 兼容模式，<strong>完整 .pth 变声功能均可正常使用</strong>，但首次加载底座较慢且转换会有约 0.8~2 秒延迟。
              </span>
            )}
          </div>
        </div>

        {errorMsg && (
          <div className="px-3 py-2 rounded-lg bg-rose-500/15 border border-rose-500/30 text-xs text-rose-300 flex items-center gap-2">
            <AlertCircle className="w-4 h-4 shrink-0" />
            <span>{errorMsg}</span>
          </div>
        )}
      </div>

      {/* STATE 1: PLUGIN NOT INSTALLED (Clean On-Demand Installer) */}
      {!installed && (
        <div className="apple-card p-5 space-y-4">
          <div className="space-y-1.5">
            <div className="text-sm font-semibold text-white">
              {isEn ? 'Install Optional AI Voice Engine (Zero-Training Seed-VC)' : '按需安装 AI 变声扩展插件（免训练 · 3~10 秒音频克隆音色）'}
            </div>
            <p className="text-xs text-slate-400 leading-relaxed">
              为了保持主程序轻巧（不给不玩变声器的用户增加几百 MB 负担），AI 变声推理引擎与虚拟声卡均采用
              <strong className="text-slate-200">独立插件化按需安装</strong>，安装目录位于{' '}
              <code className="text-slate-300 font-mono">%APPDATA%\lol-helper\plugins\ai-voice</code>，随时可一键卸载释放全部空间。
            </p>
          </div>

          <div className="grid grid-cols-1 sm:grid-cols-3 gap-2.5 text-xs">
            <div className="p-3 rounded-xl surface-inset space-y-1">
              <div className="font-semibold text-emerald-300">免训练零样本</div>
              <div className="text-[11px] text-slate-400">无需炼丹，导入 3~10 秒任意清晰人声即可实时转换音色</div>
            </div>
            <div className="p-3 rounded-xl surface-inset space-y-1">
              <div className="font-semibold text-sky-300">原生驱动直通</div>
              <div className="text-[11px] text-slate-400">推理结果经 Go 原生 winmm.dll 直通 VB-Cable 虚拟麦</div>
            </div>
            <div className="p-3 rounded-xl surface-inset space-y-1">
              <div className="font-semibold text-amber-300">智能噪声门</div>
              <div className="text-[11px] text-slate-400">自动切静音过滤键盘与风扇底噪，开黑语音干净通透</div>
            </div>
          </div>

          <div className="space-y-2.5 pt-1">
            <div className="flex flex-wrap items-center gap-3 text-xs text-slate-300">
              <label className="flex items-center gap-1.5 cursor-pointer">
                <input
                  type="checkbox"
                  checked={installSeedVC}
                  onChange={(e) => setInstallSeedVC(e.target.checked)}
                />
                <span>同时安装 PyTorch / Seed-VC 零样本 AI 推理包（{pluginStatus?.hasNvidia ? '自动匹配 CUDA 显卡加速' : 'CPU 兼容版'}）</span>
              </label>
              <button
                onClick={() => setShowAdvancedInstall((v) => !v)}
                className="text-[11px] text-slate-400 hover:text-white underline cursor-pointer"
              >
                {showAdvancedInstall ? '收起便携包地址' : '或导入便携插件 .zip 地址'}
              </button>
            </div>

            {showAdvancedInstall && (
              <input
                value={customZipUrl}
                onChange={(e) => setCustomZipUrl(e.target.value)}
                placeholder="可选：填入预打包便携插件 .zip 下载链接或本地路径（留空则自动通过清华源创建隔离环境）"
                className="w-full px-3 py-2 rounded-lg surface-inset text-xs font-mono text-slate-100 placeholder:text-slate-500 focus:outline-none"
              />
            )}

            <div className="flex flex-wrap items-center gap-2.5">
              <button
                disabled={busyAction !== null}
                onClick={handleInstallPlugin}
                className="px-4 py-2.5 rounded-xl bg-[var(--theme-primary)] hover:brightness-110 disabled:opacity-50 text-white text-xs font-semibold flex items-center gap-2 cursor-pointer"
              >
                <Download className="w-4 h-4" />
                <span>{busyAction === 'install' ? '正在下载安装插件...' : '一键下载安装 AI 变声插件'}</span>
              </button>
              <span className="text-[11px] text-slate-400">
                {pluginStatus?.pythonFound
                  ? `已检测到本机 Python，将创建独立隔离 venv`
                  : `无需预先安装 Python，将自动从国内高速镜像拉取 11MB 独立便携环境`}
              </span>
            </div>

            {installProgress && (
              <div className="p-3 rounded-xl surface-inset space-y-1.5">
                <div className="flex justify-between text-xs">
                  <span className="text-slate-200 font-medium">{installProgress.stage}</span>
                  <span className="font-mono text-[var(--theme-primary)]">{installProgress.percent}%</span>
                </div>
                <div className="h-1.5 rounded-full bg-white/10 overflow-hidden">
                  <div
                    className="h-full bg-[var(--theme-primary)] transition-all duration-300"
                    style={{ width: `${installProgress.percent}%` }}
                  />
                </div>
                <div className="text-[11px] text-slate-400">{installProgress.detail}</div>
              </div>
            )}
          </div>
        </div>
      )}

      {/* STATE 2: PLUGIN INSTALLED (Papagei-Style AI Voice Studio) */}
      {installed && (
        <>
          {/* Live Control Bar */}
          <div className="apple-card p-4 space-y-3">
            <div className="flex flex-wrap items-center justify-between gap-3">
              <div className="flex items-center gap-2.5">
                <button
                  disabled={busyAction !== null}
                  onClick={handleToggleLive}
                  className={`px-4 py-2.5 rounded-xl text-xs font-semibold flex items-center gap-2 cursor-pointer transition-all ${
                    isLive
                      ? 'bg-rose-500 hover:brightness-110 text-white'
                      : 'bg-emerald-500 hover:brightness-110 text-slate-950'
                  }`}
                >
                  {isLive ? <MicOff className="w-4 h-4" /> : <Power className="w-4 h-4" />}
                  <span>
                    {busyAction === 'start'
                      ? '正在拉起 AI 引擎...'
                      : isLive
                      ? '停止实时 AI 变声'
                      : '开启实时 AI 变声'}
                  </span>
                </button>

                <button
                  onClick={() => {
                    const next = !monitorOn;
                    setMonitorOn(next);
                    getClient().setMonitorEnabled(next);
                  }}
                  className={`px-3 py-2.5 rounded-xl text-xs font-medium flex items-center gap-1.5 cursor-pointer border ${
                    monitorOn
                      ? 'bg-sky-500/15 border-sky-500/35 text-sky-300'
                      : 'bg-white/[0.04] border-white/10 text-slate-400'
                  }`}
                >
                  {monitorOn ? <Headphones className="w-3.5 h-3.5" /> : <VolumeX className="w-3.5 h-3.5" />}
                  <span>{monitorOn ? '耳返已开' : '耳返已关'}</span>
                </button>
              </div>

              {/* Live VU Meter */}
              <div className="flex-1 min-w-[160px] max-w-xs space-y-1">
                <div className="flex justify-between text-[10px] text-slate-400 font-mono">
                  <span>AI 输出电平</span>
                  <span>{vuLevel}%</span>
                </div>
                <div className="h-2 rounded-full bg-white/10 overflow-hidden">
                  <div
                    className="h-full bg-gradient-to-r from-emerald-400 via-sky-400 to-amber-400 transition-all duration-75"
                    style={{ width: `${vuLevel}%` }}
                  />
                </div>
              </div>
            </div>
          </div>

          {/* Voice Selector: .pth Pretrained Model Store + Zero-Shot Reference Clips */}
          <section className="apple-group">
            <div className="apple-group-row space-y-3">
              <div className="flex flex-wrap items-center justify-between gap-2">
                <div className="apple-segmented inline-flex text-[11px]">
                  <button
                    onClick={() => setVoiceMode('models')}
                    className={`px-3 py-1 rounded-lg font-medium cursor-pointer transition-all ${
                      voiceMode === 'models'
                        ? 'bg-[var(--theme-primary)] text-white font-semibold'
                        : 'text-slate-400 hover:text-white'
                    }`}
                  >
                    预设 .pth 音色库（免音频）
                  </button>
                  <button
                    onClick={() => setVoiceMode('zeroshot')}
                    className={`px-3 py-1 rounded-lg font-medium cursor-pointer transition-all ${
                      voiceMode === 'zeroshot'
                        ? 'bg-[var(--theme-primary)] text-white font-semibold'
                        : 'text-slate-400 hover:text-white'
                    }`}
                  >
                    免训练参考音频（3~10秒克隆）
                  </button>
                </div>

                {voiceMode === 'models' ? (
                  <div className="flex items-center gap-2">
                    <button
                      onClick={() => setShowManifestInput((v) => !v)}
                      className="text-[11px] text-slate-400 hover:text-white underline cursor-pointer"
                    >
                      {showManifestInput ? '收起云端清单' : '云端音色源 (models.json)'}
                    </button>
                    <button
                      onClick={async () => {
                        try {
                          const list = await WailsBridge.importLocalVoiceModels(manifestUrl);
                          setVoiceModels(list);
                        } catch (e: any) {
                          setErrorMsg(String(e?.message || e));
                        }
                      }}
                      className="px-3 py-1.5 rounded-lg bg-[var(--theme-primary)] hover:brightness-110 text-white text-xs font-medium flex items-center gap-1 shrink-0 cursor-pointer"
                    >
                      <Plus className="w-3.5 h-3.5" />
                      <span>导入本地 .pth</span>
                    </button>
                  </div>
                ) : (
                  <button
                    onClick={handleImportRefVoices}
                    className="px-3 py-1.5 rounded-lg bg-[var(--theme-primary)] hover:brightness-110 text-white text-xs font-medium flex items-center gap-1 shrink-0 cursor-pointer"
                  >
                    <Plus className="w-3.5 h-3.5" />
                    <span>导入参考音频</span>
                  </button>
                )}
              </div>

              {voiceMode === 'models' && showManifestInput && (
                <div className="flex gap-2">
                  <input
                    value={manifestUrl}
                    onChange={(e) => {
                      setManifestUrl(e.target.value);
                      try {
                        localStorage.setItem('lol_helper_voice_manifest_v1', e.target.value);
                      } catch {
                        // ignore
                      }
                    }}
                    placeholder="填入自定义云端 models.json 清单 URL（如 GitCode / GitHub Raw），拉取可一键下载的 .pth 音色列表"
                    className="flex-1 px-3 py-1.5 rounded-lg surface-inset text-xs font-mono text-slate-100 placeholder:text-slate-500 focus:outline-none"
                  />
                  <button
                    onClick={refreshAll}
                    className="px-3 py-1.5 rounded-lg bg-white/[0.08] hover:bg-white/[0.14] text-xs text-slate-100 cursor-pointer"
                  >
                    拉取清单
                  </button>
                </div>
              )}

              {voiceMode === 'models' ? (
                <div className="grid grid-cols-1 sm:grid-cols-2 gap-2.5">
                  {voiceModels.map((m) => {
                    const active = m.installed && selectedModelFile === m.fileName;
                    const isDownloading = downloadingModelId === m.id;
                    return (
                      <div
                        key={m.id}
                        onClick={() => {
                          if (!m.installed) return;
                          setSelectedModelFile(m.fileName);
                          setPitchShift(m.defaultPitch);
                          getClient().updateParams({ modelFile: m.fileName, pitchShift: m.defaultPitch });
                        }}
                        className={`p-3.5 rounded-xl border flex flex-col justify-between gap-2.5 transition-all group ${
                          active
                            ? 'bg-[var(--theme-primary)]/18 border-[var(--theme-primary)] text-white cursor-pointer'
                            : m.installed
                            ? 'bg-white/[0.03] border-white/10 text-slate-200 hover:bg-white/[0.06] cursor-pointer'
                            : 'bg-white/[0.02] border-white/[0.07] text-slate-300'
                        }`}
                      >
                        <div className="space-y-1.5">
                          <div className="flex items-center justify-between gap-2">
                            <div className="flex items-center gap-2 min-w-0">
                              <span className="text-lg leading-none shrink-0">{m.emoji || '🎙️'}</span>
                              <span className="text-[13px] font-semibold text-white whitespace-nowrap">{m.name}</span>
                            </div>
                            {m.installed && (
                              <div className="flex items-center gap-1 shrink-0">
                                <span className="text-[10px] px-1.5 py-0.5 rounded bg-emerald-500/20 text-emerald-300 font-medium">
                                  {active ? '使用中' : '已就绪'}
                                </span>
                                <button
                                  onClick={async (e) => {
                                    e.stopPropagation();
                                    const next = await WailsBridge.deleteVoiceModel(m.fileName, manifestUrl);
                                    setVoiceModels(next);
                                    if (selectedModelFile === m.fileName) setSelectedModelFile('');
                                  }}
                                  className="p-1 rounded text-slate-500 hover:text-rose-400 opacity-0 group-hover:opacity-100 cursor-pointer"
                                  title="删除模型"
                                >
                                  <Trash2 className="w-3 h-3" />
                                </button>
                              </div>
                            )}
                          </div>
                          <div className="text-[11px] text-slate-400 leading-relaxed">{m.description}</div>
                        </div>

                        <div className="flex items-center justify-between gap-2 pt-2 border-t border-white/[0.06]">
                          <span className="text-[10.5px] text-slate-400 font-mono">
                            {(m.sizeMb ?? 0) > 0 ? `${(m.sizeMb ?? 0).toFixed(0)} MB` : '.pth'} · 推荐{' '}
                            {(m.defaultPitch ?? 0) > 0 ? `+${m.defaultPitch}` : m.defaultPitch ?? 0}st
                          </span>
                          {!m.installed && (
                            m.downloadUrl ? (
                              <button
                                disabled={downloadingModelId !== null}
                                onClick={async (e) => {
                                  e.stopPropagation();
                                  setDownloadingModelId(m.id);
                                  setErrorMsg(null);
                                  try {
                                    await WailsBridge.downloadVoiceModel(m.id, m.downloadUrl, m.fileName);
                                    const next = await WailsBridge.listVoiceModels(manifestUrl);
                                    setVoiceModels(next);
                                    setSelectedModelFile(m.fileName);
                                    setPitchShift(m.defaultPitch);
                                    getClient().updateParams({ modelFile: m.fileName, pitchShift: m.defaultPitch });
                                  } catch (err: any) {
                                    setErrorMsg(String(err?.message || err));
                                  } finally {
                                    setDownloadingModelId(null);
                                    setModelProgress(null);
                                  }
                                }}
                                className="px-2.5 py-1 rounded-md bg-[var(--theme-primary)] hover:brightness-110 disabled:opacity-50 text-white text-[11px] font-medium flex items-center gap-1 shrink-0 cursor-pointer"
                              >
                                <Download className="w-3 h-3" />
                                <span>{isDownloading ? `${modelProgress?.percent ?? 0}%` : '一键下载'}</span>
                              </button>
                            ) : (
                              <button
                                onClick={async (e) => {
                                  e.stopPropagation();
                                  const list = await WailsBridge.importLocalVoiceModels(manifestUrl);
                                  setVoiceModels(list);
                                }}
                                className="px-2.5 py-1 rounded-md bg-white/[0.08] hover:bg-white/[0.15] text-slate-200 text-[11px] shrink-0 cursor-pointer"
                              >
                                导入 .pth
                              </button>
                            )
                          )}
                        </div>

                        {isDownloading && modelProgress && (
                          <div className="space-y-1">
                            <div className="h-1 rounded-full bg-white/10 overflow-hidden">
                              <div
                                className="h-full bg-[var(--theme-primary)] transition-all"
                                style={{ width: `${modelProgress.percent}%` }}
                              />
                            </div>
                            <div className="text-[10px] text-slate-400 font-mono">{modelProgress.detail}</div>
                          </div>
                        )}
                      </div>
                    );
                  })}
                </div>
              ) : (pluginStatus?.refVoices || []).length === 0 ? (
                <div className="p-4 rounded-xl surface-inset text-center text-xs text-slate-400">
                  暂无参考音色，点击右上角「导入参考音频」添加一段 3~10 秒目标声音（例如甜妹/御姐/角色干声）。
                </div>
              ) : (
                <div className="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 gap-2">
                  {pluginStatus!.refVoices.map((v) => {
                    const active = selectedRefVoice === v.fileName;
                    return (
                      <div
                        key={v.fileName}
                        onClick={() => {
                          setSelectedRefVoice(v.fileName);
                          getClient().updateParams({ refVoice: v.fileName });
                        }}
                        className={`p-2.5 rounded-xl border flex items-center justify-between gap-2 cursor-pointer transition-all group ${
                          active
                            ? 'bg-[var(--theme-primary)]/18 border-[var(--theme-primary)] text-white'
                            : 'bg-white/[0.03] border-white/10 text-slate-300 hover:bg-white/[0.06]'
                        }`}
                      >
                        <div className="min-w-0">
                          <div className="text-xs font-medium truncate">{v.name}</div>
                          <div className="text-[10px] text-slate-400 font-mono">
                            {(v.sizeBytes / 1024).toFixed(0)} KB
                          </div>
                        </div>
                        <button
                          onClick={(e) => {
                            e.stopPropagation();
                            handleDeleteRefVoice(v.fileName);
                          }}
                          className="p-1 rounded text-slate-500 hover:text-rose-400 opacity-0 group-hover:opacity-100 cursor-pointer"
                        >
                          <Trash2 className="w-3 h-3" />
                        </button>
                      </div>
                    );
                  })}
                </div>
              )}
            </div>

            {/* AI Parameters */}
            <div className="apple-group-row grid grid-cols-1 sm:grid-cols-3 gap-4">
              <div className="space-y-1.5">
                <div className="flex justify-between text-xs">
                  <span className="text-slate-300">音高偏移 (Pitch)</span>
                  <span className="font-mono text-[var(--theme-primary)]">
                    {pitchShift > 0 ? `+${pitchShift}` : pitchShift} st
                  </span>
                </div>
                <input
                  type="range"
                  min={-12}
                  max={12}
                  step={1}
                  value={pitchShift}
                  onChange={(e) => {
                    const v = Number(e.target.value);
                    setPitchShift(v);
                    getClient().updateParams({ pitchShift: v });
                  }}
                  className="w-full accent-[var(--theme-primary)]"
                />
              </div>

              <div className="space-y-1.5">
                <div className="flex justify-between text-xs">
                  <span className="text-slate-300">推理步数 (画质/延迟)</span>
                  <span className="font-mono text-emerald-400">{diffusionSteps} 步</span>
                </div>
                <div className="apple-segmented grid grid-cols-3 text-[11px]">
                  {[
                    { label: '极速 4', val: 4 },
                    { label: '均衡 8', val: 8 },
                    { label: '高保真 12', val: 12 },
                  ].map((opt) => (
                    <button
                      key={opt.val}
                      onClick={() => {
                        setDiffusionSteps(opt.val);
                        getClient().updateParams({ diffusionSteps: opt.val });
                      }}
                      className={`py-1 rounded-lg cursor-pointer ${
                        diffusionSteps === opt.val
                          ? 'bg-[var(--theme-primary)] text-white font-semibold'
                          : 'text-slate-400 hover:text-white'
                      }`}
                    >
                      {opt.label}
                    </button>
                  ))}
                </div>
              </div>

              <div className="space-y-1.5">
                <div className="flex justify-between text-xs">
                  <span className="text-slate-300">智能噪声门</span>
                  <span className="font-mono text-sky-400">{noiseGateDb} dB</span>
                </div>
                <input
                  type="range"
                  min={-70}
                  max={-20}
                  step={1}
                  value={noiseGateDb}
                  onChange={(e) => {
                    const v = Number(e.target.value);
                    setNoiseGateDb(v);
                    getClient().updateParams({ noiseGateDb: v });
                  }}
                  className="w-full accent-sky-400"
                />
              </div>
            </div>

            {/* Volume & Mic */}
            <div className="apple-group-row grid grid-cols-1 sm:grid-cols-2 gap-4 items-center">
              <div className="flex items-center gap-3">
                <Volume2 className="w-4 h-4 text-slate-400 shrink-0" />
                <input
                  type="range"
                  min={0}
                  max={150}
                  step={5}
                  value={volume}
                  onChange={(e) => {
                    const v = Number(e.target.value);
                    setVolume(v);
                    getClient().setOutputGain(v / 100);
                  }}
                  className="flex-1 accent-[var(--theme-primary)]"
                />
                <span className="text-xs font-mono text-slate-300 w-10 text-right">{volume}%</span>
              </div>

              <select
                value={selectedInput}
                onChange={(e) => setSelectedInput(e.target.value)}
                className="w-full px-2.5 py-1.5 rounded-lg surface-inset text-xs text-slate-100 bg-[#181b22] focus:outline-none"
              >
                <option value="">系统默认麦克风</option>
                {inputs.map((d) => (
                  <option key={d.deviceId} value={d.deviceId}>
                    {d.label}
                  </option>
                ))}
              </select>
            </div>
          </section>
        </>
      )}

      {/* Virtual Mic (On-Demand VB-Cable Bridge — shared across both states) */}
      <section className="apple-group">
        <div className="apple-group-row space-y-2.5">
          <div className="text-xs font-semibold text-white">游戏虚拟麦克风直通（按需安装 VB-Cable · 绝不占用主程序体积）</div>
          {vbStatus.installed ? (
            <div className="px-3 py-2 rounded-lg bg-emerald-500/10 border border-emerald-500/30 flex flex-wrap items-center justify-between gap-2 text-[11px]">
              <div className="space-y-0.5 text-emerald-300">
                <div className="flex items-center gap-1.5">
                  <CheckCircle2 className="w-3.5 h-3.5 shrink-0" />
                  <span>已直通 -&gt; {vbStatus.deviceName}（在游戏语音输入选择「CABLE Output」即可）</span>
                </div>
                <div className="pl-5 text-[10px] font-mono text-emerald-200/80">
                  {vbStats.connected
                    ? `推流中 · 已发 ${vbStats.packetsWritten} 包 · 虚拟麦音量 ${vbStats.peakPercent}%`
                    : '虚拟麦就绪 · 开启实时 AI 变声后自动推流'}
                </div>
              </div>
              <button
                disabled={isTestingTone}
                onClick={async () => {
                  setIsTestingTone(true);
                  try {
                    await WailsBridge.playVBCableTestTone();
                  } finally {
                    setIsTestingTone(false);
                  }
                }}
                className="px-2.5 py-1 rounded-md bg-emerald-500/20 hover:bg-emerald-500/30 border border-emerald-400/40 text-emerald-200 text-[11px] cursor-pointer"
              >
                {isTestingTone ? '正在发送测试音...' : '发送测试音到游戏'}
              </button>
            </div>
          ) : (
            <div className="px-3 py-2 rounded-lg bg-amber-500/10 border border-amber-500/30 flex flex-wrap items-center justify-between gap-2 text-[11px]">
              <span className="text-amber-200">
                未检测到 VB-Cable 虚拟声卡（需要把变声发给游戏队友时再按需下载安装）：
              </span>
              <button
                disabled={isInstallingVB}
                onClick={async () => {
                  setIsInstallingVB(true);
                  setErrorMsg(null);
                  try {
                    await WailsBridge.installVBCable();
                    await refreshAll();
                    setShowVBRebootModal(true);
                  } catch (e: any) {
                    setErrorMsg(String(e?.message || e));
                  } finally {
                    setIsInstallingVB(false);
                  }
                }}
                className="px-3 py-1 rounded-md bg-amber-400 hover:brightness-110 disabled:opacity-50 text-slate-950 font-semibold text-[11px] cursor-pointer"
              >
                {isInstallingVB ? '正在按需下载安装...' : '按需下载安装 VB-Cable'}
              </button>
            </div>
          )}
        </div>
      </section>

      {/* Compact Soundboard */}
      <section className="apple-group">
        <div className="apple-group-row space-y-2.5">
          <div className="flex items-center justify-between">
            <span className="text-xs font-semibold text-white flex items-center gap-1.5">
              <Music className="w-3.5 h-3.5 text-amber-400" />
              <span>开黑语音包（本地 .mp3 / .wav）</span>
            </span>
            <button
              onClick={async () => {
                const updated = await WailsBridge.importSoundboardClips();
                setClips(updated);
              }}
              className="px-2.5 py-1 rounded-lg bg-white/[0.06] hover:bg-white/[0.12] text-[11px] text-slate-200 flex items-center gap-1 cursor-pointer"
            >
              <Plus className="w-3 h-3" />
              <span>导入语音</span>
            </button>
          </div>
          {clips.length > 0 && (
            <div className="flex flex-wrap gap-1.5">
              {clips.map((c) => {
                const playing = playingClip === c.fileName;
                return (
                  <button
                    key={c.fileName}
                    onClick={() => handlePlaySoundboard(c)}
                    className={`px-2.5 py-1.5 rounded-lg border text-xs flex items-center gap-1.5 cursor-pointer ${
                      playing
                        ? 'bg-emerald-500/20 border-emerald-500/40 text-emerald-300'
                        : 'bg-white/[0.03] border-white/10 text-slate-200 hover:bg-white/[0.08]'
                    }`}
                  >
                    {playing ? <Square className="w-3 h-3" /> : <Play className="w-3 h-3" />}
                    <span>{c.name}</span>
                  </button>
                );
              })}
            </div>
          )}
        </div>
      </section>

      {/* Post-Install VB-Cable Reboot & Audio Setup Reminder Modal */}
      {showVBRebootModal && (
        <div
          className="fixed inset-0 z-50 bg-black/60 backdrop-blur-sm flex items-center justify-center p-4"
          onClick={() => setShowVBRebootModal(false)}
        >
          <div
            className="apple-card max-w-md w-full p-5 space-y-4 shadow-2xl"
            onClick={(e) => e.stopPropagation()}
          >
            <div className="flex items-start gap-3">
              <div className="w-9 h-9 rounded-xl bg-emerald-500/15 border border-emerald-500/30 text-emerald-400 flex items-center justify-center shrink-0">
                <CheckCircle2 className="w-5 h-5" />
              </div>
              <div className="space-y-1">
                <h3 className="text-sm font-bold text-white">VB-Cable 虚拟声卡安装引导已完成</h3>
                <p className="text-xs text-slate-400 leading-relaxed">
                  为确保虚拟麦克风正常出声，请务必按以下 3 步检查一次：
                </p>
              </div>
            </div>

            <ol className="space-y-2 text-xs text-slate-300 bg-white/[0.03] border border-white/10 rounded-xl p-3.5 list-decimal list-inside leading-relaxed">
              <li>
                <strong className="text-white">建议重启一次电脑（或先重启本软件）</strong>：首次安装虚拟声卡驱动后，重启电脑可让 Windows 音频服务彻底激活虚拟通道。
              </li>
              <li>
                <strong className="text-white">检查 Windows 系统声音设置</strong>：装完驱动后 Windows 常会把默认扬声器和默认麦自动改成 CABLE，请改回你的<strong>物理耳机</strong>和<strong>物理麦克风</strong>。
              </li>
              <li>
                <strong className="text-white">游戏 / 语音软件选 CABLE Output</strong>：在本软件下方选你的物理麦，仅在 LOL / KOOK / YY / 微信里把麦克风选为 <code className="font-mono text-emerald-400">CABLE Output</code>。
              </li>
            </ol>

            <div className="flex justify-end gap-2 pt-1">
              <button
                onClick={() => {
                  setShowVBRebootModal(false);
                  refreshAll();
                }}
                className="px-4 py-2 rounded-xl bg-[var(--theme-primary)] hover:brightness-110 text-white text-xs font-semibold cursor-pointer"
              >
                我知道了，刷新检测状态
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}
