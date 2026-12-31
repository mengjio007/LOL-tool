import React, { useEffect, useRef, useState } from 'react';
import {
  Languages,
  Play,
  Square,
  Download,
  FolderOpen,
  Trash2,
  Eye,
  ShieldCheck,
  Cloud,
  Sparkles,
  Volume2,
  Copy,
  Check,
  MousePointerClick,
  Upload,
  AlertCircle,
  Loader2,
  Cpu,
} from 'lucide-react';
import {
  WailsBridge,
  defaultLiveTranslateConfig,
  type LiveTranslateConfig,
  type LiveTranslateProgress,
  type LiveTranslateStatus,
  type LiveTranslateSubtitle,
} from '../services/wailsBridge';
import type { Language } from '../i18n/translations';

interface LiveTranslateViewProps {
  lang: Language;
  config: LiveTranslateConfig;
  onChangeConfig: (next: LiveTranslateConfig) => void;
  onActiveChange?: (active: boolean) => void;
}

const CLOUD_PRESETS = [
  {
    name: '硅基流动 (推荐/国内直连)',
    apiBase: 'https://api.siliconflow.cn/v1',
    model: 'Qwen/Qwen2.5-7B-Instruct',
    asrEndpoint: 'https://api.siliconflow.cn/v1/audio/transcriptions',
    asrModel: 'FunAudioLLM/SenseVoiceSmall',
    asrMode: 'whisper_api' as const,
  },
  {
    name: 'DeepSeek 官方',
    apiBase: 'https://api.deepseek.com/v1',
    model: 'deepseek-chat',
    asrEndpoint: 'https://api.siliconflow.cn/v1/audio/transcriptions',
    asrModel: 'FunAudioLLM/SenseVoiceSmall',
    asrMode: 'whisper_api' as const,
  },
  {
    name: '阿里云百炼 (Qwen-Omni)',
    apiBase: 'https://dashscope.aliyuncs.com/compatible-mode/v1',
    model: 'qwen-omni-turbo',
    asrEndpoint: 'https://api.siliconflow.cn/v1/audio/transcriptions',
    asrModel: 'FunAudioLLM/SenseVoiceSmall',
    asrMode: 'audio_llm' as const,
  },
  {
    name: '本机 Ollama',
    apiBase: 'http://127.0.0.1:11434/v1',
    model: 'qwen2.5:3b',
    asrEndpoint: 'https://api.siliconflow.cn/v1/audio/transcriptions',
    asrModel: 'FunAudioLLM/SenseVoiceSmall',
    asrMode: 'whisper_api' as const,
  },
];

export const LiveTranslateView: React.FC<LiveTranslateViewProps> = ({
  config,
  onChangeConfig,
  onActiveChange,
}) => {
  const cfg = { ...defaultLiveTranslateConfig, ...config };
  const [status, setStatus] = useState<LiveTranslateStatus | null>(null);
  const [progress, setProgress] = useState<LiveTranslateProgress | null>(null);
  const [level, setLevel] = useState(0);
  const [subtitles, setSubtitles] = useState<LiveTranslateSubtitle[]>([]);
  const [busy, setBusy] = useState<string | null>(null);
  const [errorMsg, setErrorMsg] = useState<string | null>(null);
  const [copiedId, setCopiedId] = useState<number | 'all' | null>(null);
  const listRef = useRef<HTMLDivElement | null>(null);

  const refreshStatus = async () => {
    const st = await WailsBridge.getLiveTranslateStatus();
    if (st) {
      setStatus(st);
      onActiveChange?.(st.running);
    }
  };

  useEffect(() => {
    refreshStatus();
    const unsubProg = WailsBridge.onLiveTranslateProgress((p) => {
      setProgress(p);
      if (p.percent >= 100) {
        setTimeout(() => setProgress(null), 1800);
      }
    });
    const unsubSub = WailsBridge.onLiveTranslateSubtitle((sub) => {
      setSubtitles((prev) => [...prev.slice(-119), sub]);
    });
    const unsubLvl = WailsBridge.onLiveTranslateLevel((lvl) => {
      setLevel(lvl);
    });
    const unsubSt = WailsBridge.onLiveTranslateStatus((st) => {
      setStatus(st);
      onActiveChange?.(st.running);
      if (st.lastError) setErrorMsg(st.lastError);
    });
    return () => {
      unsubProg();
      unsubSub();
      unsubLvl();
      unsubSt();
    };
  }, []);

  useEffect(() => {
    if (listRef.current) {
      listRef.current.scrollTop = listRef.current.scrollHeight;
    }
  }, [subtitles.length]);

  const patchCfg = (patch: Partial<LiveTranslateConfig>) => {
    const next: LiveTranslateConfig = { ...cfg, ...patch };
    onChangeConfig(next);
    WailsBridge.updateLiveTranslateConfig(next).catch(() => {});
  };

  const handleToggleRun = async () => {
    setErrorMsg(null);
    if (status?.running) {
      setBusy('stop');
      try {
        await WailsBridge.stopLiveTranslate();
        setLevel(0);
        await refreshStatus();
      } finally {
        setBusy(null);
      }
      return;
    }
    setBusy('start');
    try {
      await WailsBridge.startLiveTranslate(cfg);
      await refreshStatus();
    } catch (e: any) {
      setErrorMsg(String(e?.message || e));
    } finally {
      setBusy(null);
    }
  };

  const handleInstallFullLocal = async () => {
    setErrorMsg(null);
    setBusy('install_full');
    setProgress({ stage: '准备安装', percent: 2, detail: '正在连接国内镜像源...' });
    try {
      await WailsBridge.installLiveTranslateFullLocal(cfg.localLlmModel || 'sakura');
      await refreshStatus();
    } catch (e: any) {
      setErrorMsg(String(e?.message || e));
    } finally {
      setBusy(null);
    }
  };

  const handleInstallASR = async () => {
    setErrorMsg(null);
    setBusy('install_asr');
    setProgress({ stage: '准备安装', percent: 2, detail: '正在准备本地语音识别环境...' });
    try {
      await WailsBridge.installLiveTranslateASR();
      await refreshStatus();
    } catch (e: any) {
      setErrorMsg(String(e?.message || e));
    } finally {
      setBusy(null);
    }
  };

  const handleInstallLLM = async (key: string) => {
    setErrorMsg(null);
    setBusy(`install_llm_${key}`);
    setProgress({ stage: '下载本地模型', percent: 3, detail: '正在拉取翻译模型...' });
    try {
      await WailsBridge.installLiveTranslateLocalLLM(key);
      patchCfg({ localLlmModel: key });
      await refreshStatus();
    } catch (e: any) {
      setErrorMsg(String(e?.message || e));
    } finally {
      setBusy(null);
    }
  };

  const handleImportGGUF = async () => {
    setErrorMsg(null);
    try {
      const name = await WailsBridge.importLocalTranslateGGUF();
      if (name) {
        patchCfg({ localLlmModel: name });
        await refreshStatus();
      }
    } catch (e: any) {
      setErrorMsg(String(e?.message || e));
    }
  };

  const handleUninstall = async () => {
    if (!window.confirm('确认卸载本地实时翻译插件及已下载模型吗？这会释放本地磁盘空间。')) return;
    setErrorMsg(null);
    setBusy('uninstall');
    try {
      await WailsBridge.uninstallLiveTranslate();
      await refreshStatus();
    } finally {
      setBusy(null);
    }
  };

  const handleCopyAll = () => {
    const text = subtitles
      .map((s) => (cfg.bilingual && s.original ? `${s.original}\n${s.translated}` : s.translated))
      .join('\n');
    navigator.clipboard.writeText(text).then(() => {
      setCopiedId('all');
      setTimeout(() => setCopiedId(null), 1500);
    });
  };

  const isRunning = Boolean(status?.running);
  const isInstalling = Boolean(status?.installing) || busy?.startsWith('install');
  const needsLocalSetup = cfg.mode === 'local' && (!status?.asrInstalled || !status?.llmInstalled);
  const needsHybridSetup = cfg.mode === 'hybrid' && !status?.asrInstalled;

  return (
    <div className="space-y-4">
      {/* Header Control Bar */}
      <section className="apple-group">
        <div className="apple-group-row flex flex-wrap items-center justify-between gap-4">
          <div className="flex items-center gap-3 min-w-0">
            <div
              className={`w-10 h-10 rounded-xl flex items-center justify-center shrink-0 transition-colors ${
                isRunning
                  ? 'bg-emerald-500/20 text-emerald-400 border border-emerald-500/35'
                  : 'bg-[var(--theme-primary)]/15 text-[var(--theme-primary)] border border-[var(--theme-primary)]/25'
              }`}
            >
              <Languages className="w-5 h-5" />
            </div>
            <div className="min-w-0">
              <div className="flex items-center gap-2 flex-wrap">
                <h2 className="text-[15px] font-semibold text-white">网页视频实时翻译字幕</h2>
                <span
                  className={`text-[10.5px] px-2 py-0.5 rounded-full font-medium border ${
                    isRunning
                      ? 'bg-emerald-500/15 text-emerald-400 border-emerald-500/30'
                      : 'bg-white/[0.06] text-slate-400 border-white/10'
                  }`}
                >
                  {isRunning ? '正在监听系统声音' : '待机中'}
                </span>
                {status?.installSizeMb ? (
                  <span className="text-[10.5px] font-mono text-slate-400">
                    本地已占 {status.installSizeMb.toFixed(0)} MB
                  </span>
                ) : null}
              </div>
              <p className="text-[11.5px] text-slate-400 mt-0.5">
                自动抓取浏览器播放声，智能过滤喘息与背景杂音，桌面置顶输出口语化精简字幕（免装虚拟声卡）
              </p>
            </div>
          </div>

          <div className="flex items-center gap-2 shrink-0">
            <button
              onClick={() => WailsBridge.previewLiveTranslateOverlay(cfg)}
              className="px-3 py-2 rounded-xl bg-white/[0.06] hover:bg-white/[0.11] border border-white/10 text-xs text-slate-200 flex items-center gap-1.5 cursor-pointer transition-colors"
            >
              <Eye className="w-3.5 h-3.5" />
              <span>预览悬浮字幕</span>
            </button>
            <button
              disabled={busy === 'start' || busy === 'stop' || Boolean(isInstalling)}
              onClick={handleToggleRun}
              className={`px-4 py-2 rounded-xl text-xs font-semibold flex items-center gap-1.5 cursor-pointer transition-all disabled:opacity-50 ${
                isRunning
                  ? 'bg-rose-500 hover:bg-rose-600 text-white'
                  : 'bg-emerald-500 hover:bg-emerald-600 text-white'
              }`}
            >
              {busy === 'start' ? (
                <Loader2 className="w-3.5 h-3.5 animate-spin" />
              ) : isRunning ? (
                <Square className="w-3.5 h-3.5" />
              ) : (
                <Play className="w-3.5 h-3.5" />
              )}
              <span>{busy === 'start' ? '启动引擎中...' : isRunning ? '停止翻译' : '开始实时翻译'}</span>
            </button>
          </div>
        </div>

        {/* Live System Audio Level + Latency Bar */}
        <div className="apple-group-row flex flex-wrap items-center gap-4">
          <div className="flex items-center gap-2.5 flex-1 min-w-[200px]">
            <Volume2 className={`w-4 h-4 shrink-0 ${isRunning && level > 5 ? 'text-emerald-400' : 'text-slate-500'}`} />
            <div className="flex-1 space-y-1">
              <div className="flex justify-between text-[10px] font-mono text-slate-400">
                <span>网页 / 系统声音电平</span>
                <span>{level}%</span>
              </div>
              <div className="h-2 rounded-full bg-white/10 overflow-hidden">
                <div
                  className="h-full bg-gradient-to-r from-emerald-400 via-sky-400 to-amber-400 transition-all duration-100"
                  style={{ width: `${level}%` }}
                />
              </div>
            </div>
          </div>

          <div className="flex items-center gap-2 text-[11px] font-mono flex-wrap">
            {isRunning && status?.lastLatencyMs ? (
              <span
                className={`px-2 py-0.5 rounded-md border font-semibold ${
                  status.lastLatencyMs < 1800
                    ? 'bg-emerald-500/15 border-emerald-500/30 text-emerald-400'
                    : status.lastLatencyMs < 3200
                      ? 'bg-amber-500/15 border-amber-500/30 text-amber-400'
                      : 'bg-rose-500/15 border-rose-500/30 text-rose-400'
                }`}
              >
                延迟 {status.lastLatencyMs}ms
              </span>
            ) : null}
            {isRunning ? (
              <span className="px-2 py-0.5 rounded-md bg-white/[0.05] border border-white/10 text-slate-300">
                已过滤杂音/喘息 {status?.filteredCount ?? 0} 段
              </span>
            ) : null}
          </div>
        </div>
      </section>

      {/* Error Banner */}
      {errorMsg && (
        <div className="rounded-xl bg-rose-500/15 border border-rose-500/35 px-4 py-2.5 flex items-center gap-2.5 text-xs text-rose-200">
          <AlertCircle className="w-4 h-4 shrink-0 text-rose-400" />
          <span className="flex-1 break-all">{errorMsg}</span>
          <button onClick={() => setErrorMsg(null)} className="text-[11px] text-rose-300 hover:text-white cursor-pointer">
            关闭
          </button>
        </div>
      )}

      {/* Install Progress Bar */}
      {progress && (
        <section className="apple-group">
          <div className="apple-group-row space-y-2">
            <div className="flex items-center justify-between text-xs">
              <span className="font-semibold text-white flex items-center gap-2">
                <Loader2 className="w-3.5 h-3.5 animate-spin text-[var(--theme-primary)]" />
                {progress.stage}
              </span>
              <span className="font-mono text-[var(--theme-primary)] font-semibold">{progress.percent}%</span>
            </div>
            <div className="h-2 rounded-full bg-white/10 overflow-hidden">
              <div
                className="h-full bg-[var(--theme-primary)] transition-all duration-200"
                style={{ width: `${progress.percent}%` }}
              />
            </div>
            <div className="text-[11px] text-slate-400 font-mono truncate">{progress.detail}</div>
          </div>
        </section>
      )}

      {/* 3-Mode Selector */}
      <section className="apple-group">
        <div className="apple-group-row space-y-3">
          <div className="flex flex-wrap items-center justify-between gap-2">
            <span className="text-xs font-semibold text-slate-200">运行模式选择</span>
            <div className="flex items-center gap-1.5">
              {status?.installSizeMb ? (
                <>
                  <button
                    onClick={() => WailsBridge.openLiveTranslateDir()}
                    className="px-2.5 py-1 rounded-lg bg-white/[0.05] hover:bg-white/[0.1] border border-white/10 text-[11px] text-slate-300 flex items-center gap-1 cursor-pointer"
                  >
                    <FolderOpen className="w-3 h-3" />
                    <span>插件目录</span>
                  </button>
                  <button
                    disabled={busy === 'uninstall' || isRunning}
                    onClick={handleUninstall}
                    className="px-2.5 py-1 rounded-lg bg-rose-500/12 hover:bg-rose-500/20 border border-rose-500/25 text-[11px] text-rose-300 flex items-center gap-1 cursor-pointer disabled:opacity-40"
                  >
                    <Trash2 className="w-3 h-3" />
                    <span>卸载插件</span>
                  </button>
                </>
              ) : null}
            </div>
          </div>

          <div className="grid grid-cols-1 md:grid-cols-3 gap-2.5">
            {(
              [
                {
                  id: 'local',
                  icon: ShieldCheck,
                  title: '纯本地隐私模式',
                  badge: '推荐 · 离线无审核',
                  desc: 'SenseVoiceSmall + Sakura-1.5B 全本机运行，不上传任何音频，无内容审查、零 API 费用。',
                },
                {
                  id: 'hybrid',
                  icon: Sparkles,
                  title: '本地识别 + 云端润色',
                  badge: '省流量 · 高质量',
                  desc: '本地语音转文字（不上传录音），再交给云端大模型结合上下文润色，长难句最准确。',
                },
                {
                  id: 'cloud',
                  icon: Cloud,
                  title: '全云端超轻模式',
                  badge: '免装引擎 · CPU <2%',
                  desc: '零本地模型下载，直接调用云端 ASR + 大模型或音频直出模型，老旧电脑零负担。',
                },
              ] as const
            ).map((m) => {
              const Icon = m.icon;
              const active = cfg.mode === m.id;
              return (
                <button
                  key={m.id}
                  onClick={() => patchCfg({ mode: m.id })}
                  className={`p-3 rounded-xl border text-left transition-all cursor-pointer space-y-1.5 ${
                    active
                      ? 'bg-[var(--theme-primary)]/16 border-[var(--theme-primary)] text-white'
                      : 'bg-white/[0.025] border-white/10 text-slate-300 hover:bg-white/[0.06]'
                  }`}
                >
                  <div className="flex items-center justify-between gap-2">
                    <div className="flex items-center gap-1.5 font-semibold text-xs">
                      <Icon className={`w-4 h-4 ${active ? 'text-[var(--theme-primary)]' : 'text-slate-400'}`} />
                      <span>{m.title}</span>
                    </div>
                  </div>
                  <div className="text-[10px] font-medium text-emerald-400">{m.badge}</div>
                  <p className="text-[11px] text-slate-400 leading-relaxed">{m.desc}</p>
                </button>
              );
            })}
          </div>
        </div>

        {/* Mode 1: Pure Local Setup & Model Selector */}
        {cfg.mode === 'local' && (
          <div className="apple-group-row space-y-3">
            <div className="flex flex-wrap items-center justify-between gap-3">
              <div className="space-y-0.5">
                <div className="text-xs font-semibold text-white flex items-center gap-2">
                  <Cpu className="w-3.5 h-3.5 text-emerald-400" />
                  <span>本地离线引擎状态</span>
                </div>
                <div className="text-[11px] text-slate-400 flex flex-wrap gap-3">
                  <span className={status?.asrInstalled ? 'text-emerald-400' : 'text-amber-400'}>
                    {status?.asrInstalled ? '● 语音识别 (SenseVoiceSmall) 已就绪' : '○ 语音识别未安装 (~250 MB)'}
                  </span>
                  <span className={status?.llmInstalled ? 'text-emerald-400' : 'text-amber-400'}>
                    {status?.llmInstalled ? '● 本地翻译引擎 (llama.cpp) 已就绪' : '○ 翻译引擎/模型未安装 (~1.2 GB)'}
                  </span>
                </div>
              </div>

              <div className="flex items-center gap-2">
                <button
                  onClick={handleImportGGUF}
                  className="px-3 py-1.5 rounded-lg bg-white/[0.06] hover:bg-white/[0.12] border border-white/10 text-[11px] text-slate-200 flex items-center gap-1 cursor-pointer"
                >
                  <Upload className="w-3.5 h-3.5" />
                  <span>导入本地 .gguf</span>
                </button>
                {needsLocalSetup && (
                  <button
                    disabled={Boolean(isInstalling)}
                    onClick={handleInstallFullLocal}
                    className="px-3.5 py-1.5 rounded-lg bg-[var(--theme-primary)] hover:opacity-90 text-white text-xs font-semibold flex items-center gap-1.5 cursor-pointer disabled:opacity-50"
                  >
                    <Download className="w-3.5 h-3.5" />
                    <span>一键安装纯本地引擎</span>
                  </button>
                )}
              </div>
            </div>

            <div className="flex flex-wrap items-center gap-2 pt-1">
              <span className="text-[11px] text-slate-400">语音识别引擎：</span>
              <button
                onClick={() => patchCfg({ localAsrEngine: 'sensevoice' })}
                className={`px-2.5 py-1 rounded-lg text-[11px] border cursor-pointer transition-all ${
                  (cfg.localAsrEngine || 'sensevoice') === 'sensevoice'
                    ? 'bg-[var(--theme-primary)]/20 border-[var(--theme-primary)] text-white'
                    : 'bg-white/[0.03] border-white/10 text-slate-300 hover:bg-white/[0.06]'
                }`}
              >
                SenseVoiceSmall (轻量 CPU)
              </button>
              <button
                disabled={!status?.whisperInstalled}
                onClick={() => status?.whisperInstalled && patchCfg({ localAsrEngine: 'whisper_turbo' })}
                className={`px-2.5 py-1 rounded-lg text-[11px] border transition-all ${
                  cfg.localAsrEngine === 'whisper_turbo' && status?.whisperInstalled
                    ? 'bg-[var(--theme-primary)]/20 border-[var(--theme-primary)] text-white cursor-pointer'
                    : status?.whisperInstalled
                      ? 'bg-white/[0.03] border-white/10 text-slate-300 hover:bg-white/[0.06] cursor-pointer'
                      : 'bg-white/[0.02] border-white/[0.06] text-slate-500 cursor-not-allowed'
                }`}
              >
                {status?.whisperInstalled ? 'Whisper large-v3-turbo (高清 GPU)' : 'Whisper large-v3-turbo (未下载)'}
              </button>
            </div>

            <div className="grid grid-cols-1 sm:grid-cols-2 gap-2.5">
              {(status?.models || []).map((mod) => {
                const selected = cfg.localLlmModel === mod.key || cfg.localLlmModel === mod.fileName;
                return (
                  <div
                    key={mod.fileName}
                    onClick={() => mod.installed && patchCfg({ localLlmModel: mod.key })}
                    className={`p-3 rounded-xl border flex items-center justify-between gap-2 transition-all ${
                      selected && mod.installed
                        ? 'bg-[var(--theme-primary)]/16 border-[var(--theme-primary)] cursor-pointer'
                        : mod.installed
                          ? 'bg-white/[0.03] border-white/10 hover:bg-white/[0.06] cursor-pointer'
                          : 'bg-white/[0.02] border-white/[0.07]'
                    }`}
                  >
                    <div className="min-w-0">
                      <div className="text-xs font-semibold text-white truncate">{mod.name}</div>
                      <div className="text-[10px] font-mono text-slate-400 truncate mt-0.5">
                        {mod.installed ? `${mod.sizeMb.toFixed(0)} MB · 已就绪` : mod.fileName}
                      </div>
                    </div>
                    {!mod.installed ? (
                      <button
                        disabled={Boolean(isInstalling)}
                        onClick={(e) => {
                          e.stopPropagation();
                          handleInstallLLM(mod.key);
                        }}
                        className="px-2.5 py-1 rounded-lg bg-[var(--theme-primary)] text-white text-[11px] font-medium shrink-0 cursor-pointer disabled:opacity-50"
                      >
                        下载
                      </button>
                    ) : (
                      <span
                        className={`text-[10px] px-2 py-0.5 rounded-md font-semibold shrink-0 ${
                          selected
                            ? 'bg-emerald-500/20 text-emerald-400'
                            : 'bg-white/[0.06] text-slate-400'
                        }`}
                      >
                        {selected ? '使用中' : '选用'}
                      </span>
                    )}
                  </div>
                );
              })}
            </div>
          </div>
        )}

        {/* Mode 2: Local ASR prompt */}
        {cfg.mode === 'hybrid' && needsHybridSetup && (
          <div className="apple-group-row flex flex-wrap items-center justify-between gap-3">
            <div className="text-xs text-amber-300">
              混合模式需先安装轻量本地语音识别引擎（Silero-VAD + SenseVoiceSmall，约 250 MB，无需本地大模型）。
            </div>
            <button
              disabled={Boolean(isInstalling)}
              onClick={handleInstallASR}
              className="px-3.5 py-1.5 rounded-lg bg-[var(--theme-primary)] text-white text-xs font-semibold flex items-center gap-1.5 cursor-pointer disabled:opacity-50"
            >
              <Download className="w-3.5 h-3.5" />
              <span>一键安装语音识别</span>
            </button>
          </div>
        )}

        {/* Mode 2 & 3: Cloud API Settings */}
        {(cfg.mode === 'hybrid' || cfg.mode === 'cloud') && (
          <div className="apple-group-row space-y-3">
            <div className="flex flex-wrap items-center gap-1.5">
              <span className="text-[11px] text-slate-400 mr-1">快捷预设：</span>
              {CLOUD_PRESETS.map((p) => (
                <button
                  key={p.name}
                  onClick={() =>
                    patchCfg({
                      cloudApiBase: p.apiBase,
                      cloudModel: p.model,
                      cloudAsrEndpoint: p.asrEndpoint,
                      cloudAsrModel: p.asrModel,
                      cloudAsrMode: p.asrMode,
                    })
                  }
                  className="px-2.5 py-1 rounded-lg bg-white/[0.05] hover:bg-white/[0.11] border border-white/10 text-[11px] text-slate-200 cursor-pointer"
                >
                  {p.name}
                </button>
              ))}
            </div>

            <div className="grid grid-cols-1 md:grid-cols-3 gap-2.5">
              <div className="space-y-1">
                <label className="text-[11px] text-slate-400">API 接口地址</label>
                <input
                  value={cfg.cloudApiBase}
                  onChange={(e) => patchCfg({ cloudApiBase: e.target.value })}
                  placeholder="https://api.siliconflow.cn/v1"
                  className="w-full px-3 py-1.5 rounded-lg surface-inset text-xs font-mono text-slate-100 focus:outline-none"
                />
              </div>
              <div className="space-y-1">
                <label className="text-[11px] text-slate-400">模型名称</label>
                <input
                  value={cfg.cloudModel}
                  onChange={(e) => patchCfg({ cloudModel: e.target.value })}
                  placeholder="Qwen/Qwen2.5-7B-Instruct"
                  className="w-full px-3 py-1.5 rounded-lg surface-inset text-xs font-mono text-slate-100 focus:outline-none"
                />
              </div>
              <div className="space-y-1">
                <label className="text-[11px] text-slate-400">API Key（Ollama 可留空）</label>
                <input
                  type="password"
                  value={cfg.cloudApiKey}
                  onChange={(e) => patchCfg({ cloudApiKey: e.target.value })}
                  placeholder="sk-..."
                  className="w-full px-3 py-1.5 rounded-lg surface-inset text-xs font-mono text-slate-100 focus:outline-none"
                />
              </div>
            </div>

            {cfg.mode === 'cloud' && (
              <div className="pt-2 border-t border-white/[0.06] space-y-2.5">
                <div className="flex flex-wrap items-center justify-between gap-2">
                  <span className="text-[11px] text-slate-400">云端听写方式</span>
                  <div className="apple-segmented inline-flex text-[11px]">
                    <button
                      onClick={() => patchCfg({ cloudAsrMode: 'whisper_api' })}
                      className={`px-3 py-1 rounded-lg cursor-pointer ${
                        cfg.cloudAsrMode === 'whisper_api'
                          ? 'bg-[var(--theme-primary)] text-white font-semibold'
                          : 'text-slate-400 hover:text-white'
                      }`}
                    >
                      两段式 (ASR + 翻译)
                    </button>
                    <button
                      onClick={() => patchCfg({ cloudAsrMode: 'audio_llm' })}
                      className={`px-3 py-1 rounded-lg cursor-pointer ${
                        cfg.cloudAsrMode === 'audio_llm'
                          ? 'bg-[var(--theme-primary)] text-white font-semibold'
                          : 'text-slate-400 hover:text-white'
                      }`}
                    >
                      音频大模型直出 (Omni)
                    </button>
                  </div>
                </div>

                {cfg.cloudAsrMode === 'whisper_api' && (
                  <div className="grid grid-cols-1 md:grid-cols-2 gap-2.5">
                    <div className="space-y-1">
                      <label className="text-[11px] text-slate-400">ASR 识别接口地址</label>
                      <input
                        value={cfg.cloudAsrEndpoint}
                        onChange={(e) => patchCfg({ cloudAsrEndpoint: e.target.value })}
                        className="w-full px-3 py-1.5 rounded-lg surface-inset text-xs font-mono text-slate-100 focus:outline-none"
                      />
                    </div>
                    <div className="space-y-1">
                      <label className="text-[11px] text-slate-400">ASR 模型（如 FunAudioLLM/SenseVoiceSmall）</label>
                      <input
                        value={cfg.cloudAsrModel}
                        onChange={(e) => patchCfg({ cloudAsrModel: e.target.value })}
                        className="w-full px-3 py-1.5 rounded-lg surface-inset text-xs font-mono text-slate-100 focus:outline-none"
                      />
                    </div>
                  </div>
                )}
              </div>
            )}
          </div>
        )}
      </section>

      {/* Language, Anti-Breath Filter & Floating Overlay Controls */}
      <section className="apple-group">
        <div className="apple-group-row grid grid-cols-1 md:grid-cols-3 gap-4">
          <div className="space-y-1.5">
            <div className="text-xs text-slate-300">视频原语言</div>
            <div className="apple-segmented grid grid-cols-4 text-[11px]">
              {(
                [
                  { id: 'ja', label: '日语' },
                  { id: 'en', label: '英语' },
                  { id: 'ko', label: '韩语' },
                  { id: 'auto', label: '自动' },
                ] as const
              ).map((o) => (
                <button
                  key={o.id}
                  onClick={() => patchCfg({ sourceLang: o.id })}
                  className={`py-1 rounded-lg cursor-pointer ${
                    cfg.sourceLang === o.id
                      ? 'bg-[var(--theme-primary)] text-white font-semibold'
                      : 'text-slate-400 hover:text-white'
                  }`}
                >
                  {o.label}
                </button>
              ))}
            </div>
          </div>

          <div className="space-y-1.5">
            <div className="text-xs text-slate-300">目标字幕语言</div>
            <div className="apple-segmented grid grid-cols-2 text-[11px]">
              {(
                [
                  { id: 'zh', label: '简体中文' },
                  { id: 'en', label: 'English' },
                ] as const
              ).map((o) => (
                <button
                  key={o.id}
                  onClick={() => patchCfg({ targetLang: o.id })}
                  className={`py-1 rounded-lg cursor-pointer ${
                    cfg.targetLang === o.id
                      ? 'bg-[var(--theme-primary)] text-white font-semibold'
                      : 'text-slate-400 hover:text-white'
                  }`}
                >
                  {o.label}
                </button>
              ))}
            </div>
          </div>

          <div className="space-y-1.5">
            <div className="text-xs text-slate-300">喘息 / 杂音过滤</div>
            <div className="apple-segmented grid grid-cols-3 text-[11px]">
              {(
                [
                  { id: 'strict', label: '严格过滤' },
                  { id: 'normal', label: '标准' },
                  { id: 'loose', label: '宽松' },
                ] as const
              ).map((o) => (
                <button
                  key={o.id}
                  onClick={() => patchCfg({ filterLevel: o.id })}
                  className={`py-1 rounded-lg cursor-pointer ${
                    cfg.filterLevel === o.id
                      ? 'bg-[var(--theme-primary)] text-white font-semibold'
                      : 'text-slate-400 hover:text-white'
                  }`}
                >
                  {o.label}
                </button>
              ))}
            </div>
          </div>
        </div>

        <div className="apple-group-row grid grid-cols-1 md:grid-cols-2 gap-4 items-center">
          <div className="flex flex-wrap items-center gap-2">
            <button
              onClick={() => patchCfg({ showOverlay: !cfg.showOverlay })}
              className={`px-3 py-1.5 rounded-lg border text-xs font-medium cursor-pointer ${
                cfg.showOverlay
                  ? 'bg-emerald-500/18 border-emerald-500/35 text-emerald-400'
                  : 'bg-white/[0.04] border-white/10 text-slate-400'
              }`}
            >
              {cfg.showOverlay ? '悬浮字幕已开启' : '悬浮字幕已隐藏'}
            </button>
            <button
              onClick={() => patchCfg({ bilingual: !cfg.bilingual })}
              className={`px-3 py-1.5 rounded-lg border text-xs font-medium cursor-pointer ${
                cfg.bilingual
                  ? 'bg-[var(--theme-primary)]/18 border-[var(--theme-primary)]/40 text-white'
                  : 'bg-white/[0.04] border-white/10 text-slate-400'
              }`}
            >
              {cfg.bilingual ? '双语对照' : '仅译文'}
            </button>
            <button
              onClick={() => patchCfg({ overlayClickThrough: !cfg.overlayClickThrough })}
              className={`px-3 py-1.5 rounded-lg border text-xs font-medium flex items-center gap-1 cursor-pointer ${
                cfg.overlayClickThrough
                  ? 'bg-amber-500/18 border-amber-500/35 text-amber-300'
                  : 'bg-white/[0.04] border-white/10 text-slate-400'
              }`}
            >
              <MousePointerClick className="w-3.5 h-3.5" />
              <span>{cfg.overlayClickThrough ? '鼠标穿透已开' : '可拖动位置'}</span>
            </button>
          </div>

          <div className="grid grid-cols-2 gap-3">
            <div className="space-y-1">
              <div className="flex justify-between text-[11px] text-slate-400 font-mono">
                <span>字号</span>
                <span>{cfg.overlayFontSize}px</span>
              </div>
              <input
                type="range"
                min={16}
                max={38}
                step={1}
                value={cfg.overlayFontSize}
                onChange={(e) => patchCfg({ overlayFontSize: Number(e.target.value) })}
                className="w-full accent-[var(--theme-primary)]"
              />
            </div>
            <div className="space-y-1">
              <div className="flex justify-between text-[11px] text-slate-400 font-mono">
                <span>背景透明度</span>
                <span>{cfg.overlayOpacity}%</span>
              </div>
              <input
                type="range"
                min={35}
                max={95}
                step={5}
                value={cfg.overlayOpacity}
                onChange={(e) => patchCfg({ overlayOpacity: Number(e.target.value) })}
                className="w-full accent-[var(--theme-primary)]"
              />
            </div>
          </div>
        </div>
      </section>

      {/* Live Transcript Log */}
      <section className="apple-group">
        <div className="apple-group-row flex items-center justify-between gap-2">
          <div className="flex items-center gap-2 text-xs font-semibold text-slate-200">
            <span>实时字幕记录</span>
            <span className="text-[10.5px] font-mono text-slate-400">({subtitles.length})</span>
          </div>
          <div className="flex items-center gap-1.5">
            <button
              disabled={subtitles.length === 0}
              onClick={handleCopyAll}
              className="px-2.5 py-1 rounded-lg bg-white/[0.05] hover:bg-white/[0.1] border border-white/10 text-[11px] text-slate-300 flex items-center gap-1 cursor-pointer disabled:opacity-40"
            >
              {copiedId === 'all' ? <Check className="w-3 h-3 text-emerald-400" /> : <Copy className="w-3 h-3" />}
              <span>{copiedId === 'all' ? '已复制' : '复制全部'}</span>
            </button>
            <button
              disabled={subtitles.length === 0}
              onClick={() => setSubtitles([])}
              className="px-2.5 py-1 rounded-lg bg-white/[0.05] hover:bg-white/[0.1] border border-white/10 text-[11px] text-slate-300 cursor-pointer disabled:opacity-40"
            >
              清空
            </button>
          </div>
        </div>
        <div ref={listRef} className="max-h-72 overflow-y-auto divide-y divide-white/[0.05]">
          {subtitles.length === 0 ? (
            <div className="px-4 py-10 text-center text-xs text-slate-500">
              点击右上角「开始实时翻译」，然后在浏览器播放视频，这里和桌面底部悬浮字幕条就会同步出现口语译文。
            </div>
          ) : (
            subtitles.map((s) => (
              <div key={s.id} className="px-4 py-2.5 flex items-start justify-between gap-3 hover:bg-white/[0.02]">
                <div className="min-w-0 space-y-0.5">
                  {s.original && (
                    <div className="text-[11px] text-slate-400 break-words">{s.original}</div>
                  )}
                  <div className="text-[13px] font-medium text-white break-words">{s.translated}</div>
                </div>
                <div className="flex items-center gap-2 shrink-0 text-[10px] font-mono text-slate-500">
                  <span>{s.latencyMs}ms</span>
                  <span>{s.timestamp}</span>
                  <button
                    onClick={() => {
                      navigator.clipboard.writeText(s.translated);
                      setCopiedId(s.id);
                      setTimeout(() => setCopiedId(null), 1200);
                    }}
                    className="p-1 rounded hover:bg-white/10 text-slate-400 hover:text-white cursor-pointer"
                  >
                    {copiedId === s.id ? <Check className="w-3 h-3 text-emerald-400" /> : <Copy className="w-3 h-3" />}
                  </button>
                </div>
              </div>
            ))
          )}
        </div>
      </section>
    </div>
  );
};
