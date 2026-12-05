import { useState, useEffect, useRef } from 'react';
import {
  Mic,
  MicOff,
  Volume2,
  VolumeX,
  Play,
  Square,
  RotateCcw,
  Radio,
  Headphones,
  RefreshCw,
  AlertCircle,
} from 'lucide-react';
import {
  VoiceChangerEngine,
  VOICE_PRESETS,
  type VoicePreset,
  type VoicePresetId,
  type AudioDeviceOption,
} from '../utils/voiceChangerEngine';
import type { Language } from '../i18n/translations';

interface VoiceChangerViewProps {
  lang: Language;
  onActiveChange?: (active: boolean) => void;
}

export function VoiceChangerView({ lang, onActiveChange }: VoiceChangerViewProps) {
  const isEn = lang === 'en';
  const engineRef = useRef<VoiceChangerEngine | null>(null);
  const recorderStopRef = useRef<(() => Promise<boolean>) | null>(null);

  const [selectedId, setSelectedId] = useState<VoicePresetId>('female');
  const [semitones, setSemitones] = useState<number>(6.5);
  const [formant, setFormant] = useState<number>(3.6);
  const [highpassHz, setHighpassHz] = useState<number>(135);
  const [lowGain, setLowGain] = useState<number>(-3);
  const [midGain, setMidGain] = useState<number>(1);
  const [highGain, setHighGain] = useState<number>(2);
  const [reverbPct, setReverbPct] = useState<number>(12);
  const [loopSample, setLoopSample] = useState<boolean>(true);
  const [volume, setVolume] = useState<number>(95);
  const [isLive, setIsLive] = useState(false);
  const [monitorOn, setMonitorOn] = useState(true);
  const [isRecording, setIsRecording] = useState(false);
  const [recordSec, setRecordSec] = useState(0);
  const [hasSample, setHasSample] = useState(false);
  const [isPlayingSample, setIsPlayingSample] = useState(false);
  const [vuLevel, setVuLevel] = useState(0);
  const [inputs, setInputs] = useState<AudioDeviceOption[]>([]);
  const [outputs, setOutputs] = useState<AudioDeviceOption[]>([]);
  const [selectedInput, setSelectedInput] = useState('');
  const [selectedOutput, setSelectedOutput] = useState('');
  const [errorMsg, setErrorMsg] = useState<string | null>(null);

  const getEngine = () => {
    if (!engineRef.current) {
      engineRef.current = new VoiceChangerEngine();
    }
    return engineRef.current;
  };

  const refreshDevices = async () => {
    try {
      const eng = getEngine();
      const { inputs: ins, outputs: outs } = await eng.listAudioDevices();
      setInputs(ins);
      setOutputs(outs);
    } catch {
      // ignore
    }
  };

  useEffect(() => {
    refreshDevices();
    return () => {
      engineRef.current?.destroy();
      engineRef.current = null;
      onActiveChange?.(false);
    };
  }, []);

  // Live VU meter animation loop when live or playing sample
  useEffect(() => {
    if (!isLive && !isPlayingSample) {
      setVuLevel(0);
      return;
    }
    let raf = 0;
    const poll = () => {
      if (engineRef.current) {
        setVuLevel(engineRef.current.getLevel());
      }
      raf = requestAnimationFrame(poll);
    };
    raf = requestAnimationFrame(poll);
    return () => cancelAnimationFrame(raf);
  }, [isLive, isPlayingSample]);

  // Recording countdown timer
  useEffect(() => {
    if (!isRecording) {
      setRecordSec(0);
      return;
    }
    const tmr = setInterval(() => {
      setRecordSec((s) => s + 1);
    }, 1000);
    return () => clearInterval(tmr);
  }, [isRecording]);

  const handleSelectPreset = (preset: VoicePreset) => {
    setSelectedId(preset.id);
    setSemitones(preset.semitones);
    setFormant(preset.formantSemitones);
    setHighpassHz(preset.highpassHz);
    setLowGain(preset.lowGain);
    setMidGain(preset.midGain);
    setHighGain(preset.highGain);
    const eng = getEngine();
    eng.setPreset(preset);
  };

  const handleSemitonesChange = (val: number) => {
    setSemitones(val);
    getEngine().setSemitones(val);
  };

  const handleFormantChange = (val: number) => {
    setFormant(val);
    getEngine().setFormantSemitones(val);
  };

  const handleHighpassChange = (val: number) => {
    setHighpassHz(val);
    getEngine().setHighpassHz(val);
  };

  const handleEqChange = (low: number, mid: number, high: number) => {
    setLowGain(low);
    setMidGain(mid);
    setHighGain(high);
    getEngine().setEqGains(low, mid, high);
  };

  const handleReverbChange = (pct: number) => {
    setReverbPct(pct);
    getEngine().setReverbMix(pct / 100);
  };

  const handleVolumeChange = (val: number) => {
    setVolume(val);
    getEngine().setVolume(val / 100);
  };

  const handleToggleLive = async () => {
    setErrorMsg(null);
    const eng = getEngine();
    if (isLive) {
      eng.stopLive();
      setIsLive(false);
      onActiveChange?.(false);
      return;
    }
    try {
      const preset = VOICE_PRESETS.find((p) => p.id === selectedId) || VOICE_PRESETS[1];
      eng.setPreset(preset);
      eng.setSemitones(semitones);
      eng.setFormantSemitones(formant);
      eng.setHighpassHz(highpassHz);
      eng.setEqGains(lowGain, midGain, highGain);
      eng.setReverbMix(reverbPct / 100);
      eng.setVolume(volume / 100);
      if (selectedOutput) {
        await eng.setOutputDevice(selectedOutput);
      }
      await eng.startLive(selectedInput || undefined, monitorOn);
      setIsLive(true);
      onActiveChange?.(true);
      await refreshDevices(); // labels unlock after mic permission granted
    } catch (err: any) {
      setIsLive(false);
      onActiveChange?.(false);
      setErrorMsg(
        isEn
          ? `Microphone access failed: ${err?.message || 'Permission denied'}`
          : `无法打开麦克风：${err?.message || '请检查系统麦克风权限'}`
      );
    }
  };

  const handleToggleMonitor = () => {
    const next = !monitorOn;
    setMonitorOn(next);
    getEngine().setMonitorMuted(!next);
  };

  const handleToggleRecordTest = async () => {
    setErrorMsg(null);
    const eng = getEngine();
    if (isRecording && recorderStopRef.current) {
      const ok = await recorderStopRef.current();
      recorderStopRef.current = null;
      setIsRecording(false);
      if (ok) {
        setHasSample(true);
        await handlePlaySample();
      }
      return;
    }

    if (isLive) {
      eng.stopLive();
      setIsLive(false);
      onActiveChange?.(false);
    }
    eng.stopRecordedSample();
    setIsPlayingSample(false);

    try {
      setIsRecording(true);
      const handle = await eng.recordSample(selectedInput || undefined, 6000);
      recorderStopRef.current = handle.stop;
      await refreshDevices();
      // Auto-stop sync after 6.1s if user didn't stop manually
      window.setTimeout(async () => {
        if (recorderStopRef.current === handle.stop) {
          const ok = await handle.stop();
          recorderStopRef.current = null;
          setIsRecording(false);
          if (ok) {
            setHasSample(true);
            await handlePlaySample();
          }
        }
      }, 6100);
    } catch (err: any) {
      setIsRecording(false);
      setErrorMsg(
        isEn
          ? `Recording failed: ${err?.message || 'Microphone unavailable'}`
          : `录音失败：${err?.message || '请确认麦克风已连接并授权'}`
      );
    }
  };

  const handlePlaySample = async () => {
    const eng = getEngine();
    if (!eng.hasRecordedSample()) return;
    if (isPlayingSample) {
      eng.stopRecordedSample();
      setIsPlayingSample(false);
      return;
    }
    const preset = VOICE_PRESETS.find((p) => p.id === selectedId) || VOICE_PRESETS[1];
    eng.setPreset(preset);
    eng.setSemitones(semitones);
    eng.setFormantSemitones(formant);
    eng.setHighpassHz(highpassHz);
    eng.setEqGains(lowGain, midGain, highGain);
    eng.setReverbMix(reverbPct / 100);
    eng.setVolume(volume / 100);
    if (selectedOutput) {
      await eng.setOutputDevice(selectedOutput);
    }
    setIsPlayingSample(true);
    await eng.playRecordedSample(() => setIsPlayingSample(false), loopSample);
  };

  const activePreset = VOICE_PRESETS.find((p) => p.id === selectedId) || VOICE_PRESETS[1];

  return (
    <div className="space-y-4">
      {/* 1. Hero Live Control & VU Meter */}
      <div className="apple-group">
        <div className="apple-group-row flex flex-wrap items-center justify-between gap-3">
          <div className="flex items-center gap-3 min-w-0">
            <div
              className={`w-10 h-10 rounded-xl flex items-center justify-center shrink-0 transition-all ${
                isLive
                  ? 'bg-[#30d158]/20 text-[#30d158] ring-1 ring-[#30d158]/40'
                  : 'bg-[var(--theme-primary)]/15 text-[var(--theme-primary)]'
              }`}
            >
              {isLive ? <Mic className="w-5 h-5" /> : <MicOff className="w-5 h-5" />}
            </div>
            <div className="min-w-0">
              <div className="text-[14px] font-semibold text-white flex items-center gap-2">
                <span>{isEn ? 'Real-Time DSP Voice Changer' : '实时轻量变声器'}</span>
                <span className="text-[11px] font-normal px-2 py-0.5 rounded-full bg-white/[0.06] text-slate-300">
                  {activePreset.emoji} {isEn ? activePreset.nameEn : activePreset.nameZh}
                </span>
              </div>
              <div className="text-[11px] text-slate-400 mt-0.5">
                {isEn
                  ? 'Signalsmith Stretch WASM Spectral Vocoder · Independent Pitch & Formant · Zero GPU'
                  : 'Signalsmith Stretch WASM 频域声码器 · 音高/共振峰独立分离 · 零显卡占用'}
              </div>
            </div>
          </div>

          <div className="flex items-center gap-2 shrink-0">
            <button
              onClick={handleToggleMonitor}
              className={`inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg border text-xs font-medium transition-colors cursor-pointer ${
                monitorOn
                  ? 'bg-[var(--theme-primary)]/15 border-[var(--theme-primary)]/35 text-[var(--theme-primary)]'
                  : 'bg-white/[0.04] border-[var(--theme-border)] text-slate-400 hover:text-white'
              }`}
              title={isEn ? 'Hear your transformed voice in headphones' : '开关耳机实时监听（戴耳机防啸叫）'}
            >
              {monitorOn ? <Volume2 className="w-3.5 h-3.5" /> : <VolumeX className="w-3.5 h-3.5" />}
              <span>{monitorOn ? (isEn ? 'Monitor On' : '耳返已开') : (isEn ? 'Monitor Off' : '耳返静音')}</span>
            </button>

            <button
              onClick={handleToggleLive}
              className={`inline-flex items-center gap-1.5 px-4 py-1.5 rounded-lg text-xs font-semibold transition-all cursor-pointer ${
                isLive
                  ? 'bg-rose-500 hover:bg-rose-600 text-white shadow-sm'
                  : 'bg-[#30d158] hover:brightness-110 text-slate-950 shadow-sm'
              }`}
            >
              {isLive ? <Square className="w-3 h-3 fill-current" /> : <Mic className="w-3.5 h-3.5" />}
              <span>{isLive ? (isEn ? 'Stop Live' : '停止实时变声') : (isEn ? 'Start Live' : '开启实时变声')}</span>
            </button>
          </div>
        </div>

        {/* Live Audio Level Bar */}
        <div className="apple-group-row flex items-center gap-3 py-2.5">
          <span className="text-[11px] text-slate-400 shrink-0 w-16">
            {isEn ? 'Voice Level' : '实时音量'}
          </span>
          <div className="flex-1 h-2 rounded-full bg-white/[0.06] overflow-hidden">
            <div
              className="h-full rounded-full transition-all duration-75 bg-gradient-to-r from-[#30d158] via-[#0a84ff] to-amber-400"
              style={{ width: `${vuLevel}%` }}
            />
          </div>
          <span className="text-[11px] font-mono text-slate-400 w-9 text-right">{vuLevel}%</span>
        </div>

        {errorMsg && (
          <div className="apple-group-row bg-rose-500/10 text-rose-300 text-xs flex items-center gap-2">
            <AlertCircle className="w-4 h-4 shrink-0" />
            <span>{errorMsg}</span>
          </div>
        )}
      </div>

      {/* 2. Echo-Free Record & Playback Test Studio */}
      <div className="apple-group">
        <div className="apple-group-row flex flex-wrap items-center justify-between gap-3">
          <div className="flex items-center gap-2.5 min-w-0">
            <div className="w-8 h-8 rounded-lg bg-amber-500/15 text-amber-400 flex items-center justify-center shrink-0">
              <Headphones className="w-4 h-4" />
            </div>
            <div className="min-w-0">
              <div className="text-[13px] font-medium text-white">
                {isEn ? 'Quick Record & A/B Test (No Echo!)' : '录音试听测试台（零啸叫对比各音色）'}
              </div>
              <div className="text-[11px] text-slate-400 mt-0.5">
                {isEn
                  ? 'Record a 6s phrase once, then click any preset below to hear your own voice transformed instantly.'
                  : '先录一句 6 秒试音，再随便切换下方女声/萝莉/大叔/机器人，一键重放对比变声效果！'}
              </div>
            </div>
          </div>

          <div className="flex items-center gap-2 shrink-0">
            <button
              onClick={handleToggleRecordTest}
              className={`inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg text-xs font-medium border transition-all cursor-pointer ${
                isRecording
                  ? 'bg-rose-500/20 border-rose-400/50 text-rose-300 animate-pulse'
                  : 'bg-white/[0.06] hover:bg-white/[0.12] border-[var(--theme-border)] text-white'
              }`}
            >
              <Radio className="w-3.5 h-3.5" />
              <span>
                {isRecording
                  ? isEn
                    ? `Stop (${recordSec}s / 6s)`
                    : `停止录音 (${recordSec}s / 6s)`
                  : isEn
                  ? 'Record 6s Test'
                  : '录制试音 (6秒)'}
              </span>
            </button>

            <button
              onClick={() => setLoopSample((v) => !v)}
              className={`inline-flex items-center gap-1 px-2.5 py-1.5 rounded-lg border text-xs font-medium transition-colors cursor-pointer ${
                loopSample
                  ? 'bg-emerald-500/15 border-emerald-400/40 text-emerald-300'
                  : 'bg-white/[0.04] border-[var(--theme-border)] text-slate-400 hover:text-white'
              }`}
              title={isEn ? 'Loop playback while tuning sliders' : '循环播放试音，方便边听边实时微调下方旋钮'}
            >
              <RotateCcw className="w-3 h-3" />
              <span>{isEn ? 'Loop' : '循环调音'}</span>
            </button>

            <button
              onClick={handlePlaySample}
              disabled={!hasSample || isRecording}
              className="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg bg-[var(--theme-primary)] hover:opacity-90 disabled:opacity-35 text-white text-xs font-medium transition-all cursor-pointer"
            >
              {isPlayingSample ? <Square className="w-3 h-3 fill-current" /> : <Play className="w-3.5 h-3.5 fill-current" />}
              <span>
                {isPlayingSample
                  ? isEn
                    ? 'Stop Playback'
                    : '停止试听'
                  : isEn
                  ? 'Play with Effect'
                  : '播放变声效果'}
              </span>
            </button>
          </div>
        </div>
      </div>

      {/* 3. Voice Preset Grid */}
      <section className="space-y-2">
        <div className="px-1 text-[11px] font-semibold uppercase tracking-wider text-slate-400">
          {isEn ? 'Voice Presets' : '变声音色预设'}
        </div>
        <div className="grid grid-cols-2 sm:grid-cols-4 gap-2">
          {VOICE_PRESETS.map((preset) => {
            const active = preset.id === selectedId;
            return (
              <button
                key={preset.id}
                onClick={() => handleSelectPreset(preset)}
                className={`text-left p-3 rounded-xl border transition-all cursor-pointer ${
                  active
                    ? 'bg-[var(--theme-primary)]/16 border-[var(--theme-primary)]/50 shadow-sm'
                    : 'bg-white/[0.03] hover:bg-white/[0.06] border-[var(--theme-border)]'
                }`}
              >
                <div className="flex items-center justify-between mb-1">
                  <span className="text-lg leading-none">{preset.emoji}</span>
                  <span className="text-[10px] font-mono text-slate-400">
                    {preset.semitones > 0 ? `+${preset.semitones}` : preset.semitones}st
                  </span>
                </div>
                <div className={`text-[12px] font-semibold ${active ? 'text-white' : 'text-slate-200'}`}>
                  {isEn ? preset.nameEn : preset.nameZh}
                </div>
                <div className="text-[10px] text-slate-400 mt-0.5 line-clamp-1">
                  {isEn ? preset.descEn : preset.descZh}
                </div>
              </button>
            );
          })}
        </div>
      </section>

      {/* 4. Fine-Tuning Sliders & Device Routing */}
      <div className="apple-group">
        {/* Pitch Semitones Slider */}
        <div className="apple-group-row space-y-2">
          <div className="flex items-center justify-between text-xs">
            <span className="text-slate-200 font-medium">
              {isEn ? 'Vocal Pitch (Semitones)' : '声带音高 (半音 Pitch)'}
            </span>
            <div className="flex items-center gap-2">
              <span className="font-mono text-[var(--theme-primary)] font-semibold">
                {semitones > 0 ? `+${semitones.toFixed(1)}` : semitones.toFixed(1)} st
              </span>
              <button
                onClick={() => handleSemitonesChange(activePreset.semitones)}
                title={isEn ? 'Reset to preset default' : '还原预设音高'}
                className="p-1 rounded hover:bg-white/10 text-slate-400 hover:text-white cursor-pointer"
              >
                <RotateCcw className="w-3 h-3" />
              </button>
            </div>
          </div>
          <input
            type="range"
            min={-12}
            max={12}
            step={0.2}
            value={semitones}
            onChange={(e) => handleSemitonesChange(parseFloat(e.target.value))}
            className="w-full accent-[var(--theme-primary)] cursor-pointer"
          />
          <div className="flex justify-between text-[10px] text-slate-500 font-mono">
            <span>-12 st ({isEn ? 'Deep' : '低沉'})</span>
            <span>0 st ({isEn ? 'Original' : '原调'})</span>
            <span>+12 st ({isEn ? 'High' : '高音'})</span>
          </div>
        </div>

        {/* Independent Formant Shift Slider (Key to natural gender/age voice!) */}
        <div className="apple-group-row space-y-2">
          <div className="flex items-center justify-between text-xs">
            <div>
              <span className="text-slate-200 font-medium">
                {isEn ? 'Vocal Tract Formant (Gender / Age)' : '声道共振峰 (决定男女/年龄质感)'}
              </span>
            </div>
            <div className="flex items-center gap-2">
              <span className="font-mono text-emerald-400 font-semibold">
                {formant > 0 ? `+${formant.toFixed(1)}` : formant.toFixed(1)} st
              </span>
              <button
                onClick={() => handleFormantChange(activePreset.formantSemitones)}
                title={isEn ? 'Reset formant' : '还原预设共振峰'}
                className="p-1 rounded hover:bg-white/10 text-slate-400 hover:text-white cursor-pointer"
              >
                <RotateCcw className="w-3 h-3" />
              </button>
            </div>
          </div>
          <input
            type="range"
            min={-8}
            max={8}
            step={0.2}
            value={formant}
            onChange={(e) => handleFormantChange(parseFloat(e.target.value))}
            className="w-full accent-[#30d158] cursor-pointer"
          />
          <div className="flex justify-between text-[10px] text-slate-500 font-mono">
            <span>-8 st ({isEn ? 'Thicker / Masculine' : '厚重 / 大叔'})</span>
            <span>0 st ({isEn ? 'Preserve Own' : '保留原声道'})</span>
            <span>+8 st ({isEn ? 'Lighter / Feminine' : '轻盈 / 女生'})</span>
          </div>
        </div>

        {/* Low-Cut & Room Reverb Row */}
        <div className="apple-group-row grid grid-cols-1 sm:grid-cols-2 gap-4">
          <div className="space-y-1.5">
            <div className="flex items-center justify-between text-xs">
              <span className="text-slate-200 font-medium">
                {isEn ? 'Chest Low-Cut (High-Pass)' : '胸腔低频切除 (Low-Cut)'}
              </span>
              <span className="font-mono text-sky-400 font-semibold">{highpassHz} Hz</span>
            </div>
            <input
              type="range"
              min={50}
              max={280}
              step={5}
              value={highpassHz}
              onChange={(e) => handleHighpassChange(parseInt(e.target.value, 10))}
              className="w-full accent-sky-400 cursor-pointer"
            />
            <div className="flex justify-between text-[10px] text-slate-500">
              <span>50Hz ({isEn ? 'Full Bass' : '保留低音'})</span>
              <span>280Hz ({isEn ? 'Thin / Bright' : '去男声浑厚'})</span>
            </div>
          </div>

          <div className="space-y-1.5">
            <div className="flex items-center justify-between text-xs">
              <span className="text-slate-200 font-medium">
                {isEn ? 'Room Reverb (Natural Blend)' : '空间混响 (自然融合感)'}
              </span>
              <span className="font-mono text-purple-400 font-semibold">{reverbPct}%</span>
            </div>
            <input
              type="range"
              min={0}
              max={60}
              step={2}
              value={reverbPct}
              onChange={(e) => handleReverbChange(parseInt(e.target.value, 10))}
              className="w-full accent-purple-400 cursor-pointer"
            />
            <div className="flex justify-between text-[10px] text-slate-500">
              <span>0% ({isEn ? 'Dry' : '纯干声'})</span>
              <span>15% ({isEn ? 'Studio' : '自然推荐'})</span>
              <span>60% ({isEn ? 'Hall' : '大厅'})</span>
            </div>
          </div>
        </div>

        {/* 3-Band Graphic Vocal EQ (Bass / Mid / Treble) */}
        <div className="apple-group-row space-y-2.5">
          <div className="flex items-center justify-between">
            <span className="text-xs font-medium text-slate-200">
              {isEn ? '3-Band Vocal Equalizer (EQ)' : '三段人声均衡器 (Bass / Mid / Treble)'}
            </span>
            <button
              onClick={() => handleSelectPreset(activePreset)}
              className="text-[11px] text-slate-400 hover:text-white flex items-center gap-1 cursor-pointer"
            >
              <RotateCcw className="w-3 h-3" />
              <span>{isEn ? 'Reset All' : '还原当前预设'}</span>
            </button>
          </div>
          <div className="grid grid-cols-3 gap-3">
            <div className="space-y-1">
              <div className="flex justify-between text-[11px]">
                <span className="text-slate-400">{isEn ? 'Bass' : '低音'}</span>
                <span className="font-mono text-slate-200">{lowGain > 0 ? `+${lowGain}` : lowGain}dB</span>
              </div>
              <input
                type="range"
                min={-12}
                max={12}
                step={0.5}
                value={lowGain}
                onChange={(e) => handleEqChange(parseFloat(e.target.value), midGain, highGain)}
                className="w-full accent-amber-400 cursor-pointer"
              />
            </div>
            <div className="space-y-1">
              <div className="flex justify-between text-[11px]">
                <span className="text-slate-400">{isEn ? 'Mid' : '人声中频'}</span>
                <span className="font-mono text-slate-200">{midGain > 0 ? `+${midGain}` : midGain}dB</span>
              </div>
              <input
                type="range"
                min={-12}
                max={12}
                step={0.5}
                value={midGain}
                onChange={(e) => handleEqChange(lowGain, parseFloat(e.target.value), highGain)}
                className="w-full accent-emerald-400 cursor-pointer"
              />
            </div>
            <div className="space-y-1">
              <div className="flex justify-between text-[11px]">
                <span className="text-slate-400">{isEn ? 'Treble' : '高音气声'}</span>
                <span className="font-mono text-slate-200">{highGain > 0 ? `+${highGain}` : highGain}dB</span>
              </div>
              <input
                type="range"
                min={-12}
                max={12}
                step={0.5}
                value={highGain}
                onChange={(e) => handleEqChange(lowGain, midGain, parseFloat(e.target.value))}
                className="w-full accent-sky-400 cursor-pointer"
              />
            </div>
          </div>
        </div>

        {/* Volume Slider */}
        <div className="apple-group-row flex items-center justify-between gap-4">
          <span className="text-xs text-slate-200 font-medium shrink-0">
            {isEn ? 'Output Volume' : '输出音量'}
          </span>
          <input
            type="range"
            min={0}
            max={150}
            step={5}
            value={volume}
            onChange={(e) => handleVolumeChange(parseInt(e.target.value, 10))}
            className="flex-1 max-w-xs accent-[var(--theme-primary)] cursor-pointer"
          />
          <span className="text-xs font-mono text-slate-300 w-10 text-right">{volume}%</span>
        </div>

        {/* Input / Output Audio Device Routing */}
        <div className="apple-group-row space-y-2.5">
          <div className="flex items-center justify-between">
            <span className="text-xs font-medium text-slate-200">
              {isEn ? 'Audio Device Routing (Supports VB-Cable)' : '麦克风与输出设备（支持 VB-Cable 虚拟声卡）'}
            </span>
            <button
              onClick={refreshDevices}
              className="text-[11px] text-slate-400 hover:text-white flex items-center gap-1 cursor-pointer"
            >
              <RefreshCw className="w-3 h-3" />
              <span>{isEn ? 'Refresh' : '刷新设备'}</span>
            </button>
          </div>
          <div className="grid grid-cols-1 sm:grid-cols-2 gap-2.5">
            <div className="space-y-1">
              <label className="text-[10px] text-slate-400">{isEn ? 'Input Microphone' : '输入麦克风'}</label>
              <select
                value={selectedInput}
                onChange={(e) => setSelectedInput(e.target.value)}
                className="w-full px-2.5 py-1.5 rounded-lg surface-inset text-xs text-slate-200 focus:outline-none"
              >
                <option value="">{isEn ? 'System Default Mic' : '系统默认麦克风'}</option>
                {inputs.map((d) => (
                  <option key={d.deviceId} value={d.deviceId}>
                    {d.label}
                  </option>
                ))}
              </select>
            </div>
            <div className="space-y-1">
              <label className="text-[10px] text-slate-400">
                {isEn ? 'Output Device (Select CABLE Input for teammates)' : '输出设备（选 CABLE Input 即可发给队友）'}
              </label>
              <select
                value={selectedOutput}
                onChange={async (e) => {
                  const id = e.target.value;
                  setSelectedOutput(id);
                  await getEngine().setOutputDevice(id);
                }}
                className="w-full px-2.5 py-1.5 rounded-lg surface-inset text-xs text-slate-200 focus:outline-none"
              >
                <option value="">{isEn ? 'System Default Speaker' : '系统默认扬声器/耳机'}</option>
                {outputs.map((d) => (
                  <option key={d.deviceId} value={d.deviceId}>
                    {d.label}
                  </option>
                ))}
              </select>
            </div>
          </div>
          <p className="text-[10px] text-slate-500 leading-relaxed">
            {isEn
              ? 'Tip: Wear headphones when Live Monitor is on to avoid feedback. To speak to teammates in KOOK/YY/Discord, install free VB-Cable, pick "CABLE Input" here, and choose "CABLE Output" as your mic in voice chat.'
              : '提示：开启实时耳返请佩戴耳机防止啸叫；如需把变声发给开黑队友，安装免费 VB-Cable 后在此处输出选「CABLE Input」，并在 KOOK/YY/英雄联盟语音里把麦克风选为「CABLE Output」即可。'}
          </p>
        </div>
      </div>
    </div>
  );
}
