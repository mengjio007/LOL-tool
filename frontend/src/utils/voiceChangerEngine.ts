// Studio-grade Real-Time Voice Changer Engine powered by Signalsmith Stretch (C++ WASM Spectral Phase Vocoder)
// Separates vocal cord Pitch (semitones) and vocal tract Formant (formantSemitones) for natural gender/age shifting.

import SignalsmithStretch, { type SignalsmithStretchNode } from 'signalsmith-stretch';

export type VoicePresetId =
  | 'original'
  | 'female'
  | 'sweet'
  | 'loli'
  | 'uncle'
  | 'monster'
  | 'robot'
  | 'radio';

export interface VoicePreset {
  id: VoicePresetId;
  nameZh: string;
  nameEn: string;
  descZh: string;
  descEn: string;
  emoji: string;
  semitones: number; // -12 ~ +12 (vocal pitch)
  formantSemitones: number; // -8 ~ +8 (vocal tract resonance)
  highpassHz: number; // removes male chest rumble for female voices
  lowGain: number; // dB
  midFreq: number; // Hz
  midGain: number; // dB
  highGain: number; // dB
  robotHz: number; // 0 = off
  radioMode: boolean;
}

export const VOICE_PRESETS: VoicePreset[] = [
  {
    id: 'original',
    nameZh: '原声直出',
    nameEn: 'Original',
    descZh: '48kHz 原声直出，用于 A/B 对比',
    descEn: '48kHz clean pass-through for comparison',
    emoji: '🎤',
    semitones: 0,
    formantSemitones: 0,
    highpassHz: 70,
    lowGain: 0,
    midFreq: 2000,
    midGain: 0,
    highGain: 0,
    robotHz: 0,
    radioMode: false,
  },
  {
    id: 'female',
    nameZh: '自然女声',
    nameEn: 'Natural Female',
    descZh: 'MorphVOX 风格声学配比 + 切胸腔低频',
    descEn: 'Balanced pitch & vocal tract shift + clean low-cut',
    emoji: '👩',
    semitones: 6.5,
    formantSemitones: 3.6,
    highpassHz: 135,
    lowGain: -3,
    midFreq: 3000,
    midGain: 1.0,
    highGain: 2.0,
    robotHz: 0,
    radioMode: false,
  },
  {
    id: 'sweet',
    nameZh: '清甜少女',
    nameEn: 'Sweet Girl',
    descZh: '轻盈清亮少女音色，柔顺不刺耳',
    descEn: 'Light bright youthful female timbre',
    emoji: '🌸',
    semitones: 8.0,
    formantSemitones: 4.4,
    highpassHz: 155,
    lowGain: -4,
    midFreq: 3200,
    midGain: 1.5,
    highGain: 2.5,
    robotHz: 0,
    radioMode: false,
  },
  {
    id: 'loli',
    nameZh: '元气萝莉',
    nameEn: 'Cute High',
    descZh: '高音调 + 幼态短声道共振',
    descEn: 'Higher pitch + bright cute resonance',
    emoji: '🎀',
    semitones: 9.8,
    formantSemitones: 5.2,
    highpassHz: 175,
    lowGain: -5,
    midFreq: 3500,
    midGain: 2.0,
    highGain: 3.0,
    robotHz: 0,
    radioMode: false,
  },
  {
    id: 'uncle',
    nameZh: '磁性大叔',
    nameEn: 'Deep Uncle',
    descZh: '自然浑厚男低音 + 温暖胸腔共鸣',
    descEn: 'Warm natural deep baritone voice',
    emoji: '🧔',
    semitones: -4.0,
    formantSemitones: -2.5,
    highpassHz: 65,
    lowGain: 3.5,
    midFreq: 950,
    midGain: 0.5,
    highGain: -1.5,
    robotHz: 0,
    radioMode: false,
  },
  {
    id: 'monster',
    nameZh: '暗裔恶魔',
    nameEn: 'Darkin Demon',
    descZh: '超低频声道 + 暗黑低吼共鸣',
    descEn: 'Ultra-deep vocal tract + dark growl',
    emoji: '👹',
    semitones: -7.5,
    formantSemitones: -4.5,
    highpassHz: 60,
    lowGain: 6.0,
    midFreq: 650,
    midGain: 1.5,
    highGain: -3.5,
    robotHz: 18,
    radioMode: false,
  },
  {
    id: 'robot',
    nameZh: '赛博机器人',
    nameEn: 'Cyber Robot',
    descZh: '环形调制金属电子音色',
    descEn: 'Ring-modulated metallic synth voice',
    emoji: '🤖',
    semitones: 0,
    formantSemitones: -1.5,
    highpassHz: 100,
    lowGain: -2,
    midFreq: 1600,
    midGain: 4.5,
    highGain: 2.0,
    robotHz: 46,
    radioMode: false,
  },
  {
    id: 'radio',
    nameZh: '战术对讲机',
    nameEn: 'Tactical Radio',
    descZh: '特战无线电频段带通滤波',
    descEn: 'Bandpass walkie-talkie comms filter',
    emoji: '📻',
    semitones: 0.4,
    formantSemitones: 0.4,
    highpassHz: 300,
    lowGain: -10,
    midFreq: 1500,
    midGain: 6.0,
    highGain: -8,
    robotHz: 0,
    radioMode: true,
  },
];

export interface AudioDeviceOption {
  deviceId: string;
  label: string;
  kind: 'audioinput' | 'audiooutput';
}

// Inline AudioWorkletProcessor that taps processed mono audio into 20ms Int16 PCM packets for Go winmm.dll waveOut
const PCM_TAP_WORKLET_CODE = `
class PcmTapProcessor extends AudioWorkletProcessor {
  constructor() {
    super();
    this.chunkSize = 960; // ~20ms at 48kHz
    this.buf = new Int16Array(this.chunkSize);
    this.offset = 0;
  }
  process(inputs) {
    const input = inputs[0]?.[0];
    if (!input) return true;
    for (let i = 0; i < input.length; i++) {
      let s = input[i];
      if (s > 1) s = 1;
      else if (s < -1) s = -1;
      this.buf[this.offset++] = s < 0 ? s * 0x8000 : s * 0x7fff;
      if (this.offset >= this.chunkSize) {
        const out = this.buf.slice(0);
        this.port.postMessage(out.buffer, [out.buffer]);
        this.offset = 0;
      }
    }
    return true;
  }
}
registerProcessor('pcm-tap-processor', PcmTapProcessor);
`;

export class VoiceChangerEngine {
  private ctx: AudioContext | null = null;
  private micStream: MediaStream | null = null;
  private micSource: MediaStreamAudioSourceNode | null = null;

  // Studio DSP Chain nodes
  private inputBus: GainNode | null = null;
  private highpass: BiquadFilterNode | null = null;
  private stretchNode: SignalsmithStretchNode | null = null;
  private lowShelf: BiquadFilterNode | null = null;
  private midPeak: BiquadFilterNode | null = null;
  private highShelf: BiquadFilterNode | null = null;
  private radioBandpass: BiquadFilterNode | null = null;
  private robotGain: GainNode | null = null;
  private robotOsc: OscillatorNode | null = null;
  private robotDepth: GainNode | null = null;
  private reverbConvolver: ConvolverNode | null = null;
  private reverbDry: GainNode | null = null;
  private reverbWet: GainNode | null = null;
  private reverbSum: GainNode | null = null;
  private compressor: DynamicsCompressorNode | null = null;
  private masterGain: GainNode | null = null;
  private analyser: AnalyserNode | null = null;
  private monitorGain: GainNode | null = null;
  private pcmTapNode: AudioWorkletNode | null = null;
  private pcmTapLoaded = false;
  private vbSocket: WebSocket | null = null;
  private vbBridgeUrl = '';
  private vbBridgeEnabled = false;
  private monitorEnabled = true;

  // Playback test clip & soundboard state
  private activeClipSource: AudioBufferSourceNode | null = null;
  private activeSoundboardSource: AudioBufferSourceNode | null = null;
  private soundboardCache = new Map<string, AudioBuffer>();
  private recordedBuffer: AudioBuffer | null = null;

  // Current parameters
  private currentPreset: VoicePreset = VOICE_PRESETS[1]; // default natural female
  private semitonesOverride: number | null = null;
  private formantOverride: number | null = null;
  private highpassOverride: number | null = null;
  private lowGainOverride: number | null = null;
  private midGainOverride: number | null = null;
  private highGainOverride: number | null = null;
  private reverbMix = 0.12; // subtle 12% room ambience makes shifted vocals sound much more natural
  private volume = 0.95;

  async ensureContext(): Promise<AudioContext> {
    if (!this.ctx) {
      const Ctor =
        window.AudioContext ||
        (window as unknown as { webkitAudioContext: typeof AudioContext }).webkitAudioContext;
      this.ctx = new Ctor({ latencyHint: 'interactive' });
    }
    if (this.ctx.state === 'suspended') {
      await this.ctx.resume();
    }
    if (!this.inputBus) {
      await this.buildChain();
    }
    return this.ctx;
  }

  private async buildChain() {
    if (!this.ctx) return;
    const ctx = this.ctx;

    this.inputBus = ctx.createGain();
    this.highpass = ctx.createBiquadFilter();
    this.highpass.type = 'highpass';
    this.highpass.frequency.value = 80;

    // Studio-grade C++/WASM Spectral Phase Vocoder (Signalsmith Stretch)
    this.stretchNode = await SignalsmithStretch(ctx, {
      numberOfInputs: 1,
      numberOfOutputs: 1,
      outputChannelCount: [1],
    });
    // Use full default 120ms spectral window for clean, warble-free vocal quality
    this.stretchNode.configure({
      blockMs: 0,
      preset: 'default',
      splitComputation: true,
    });
    this.stretchNode.start();

    this.lowShelf = ctx.createBiquadFilter();
    this.lowShelf.type = 'lowshelf';
    this.lowShelf.frequency.value = 240;

    this.midPeak = ctx.createBiquadFilter();
    this.midPeak.type = 'peaking';
    this.midPeak.Q.value = 1.0;

    this.highShelf = ctx.createBiquadFilter();
    this.highShelf.type = 'highshelf';
    this.highShelf.frequency.value = 3600;

    this.radioBandpass = ctx.createBiquadFilter();
    this.radioBandpass.type = 'allpass';

    // Ring modulator for robot/demon
    this.robotGain = ctx.createGain();
    this.robotGain.gain.value = 1.0;
    this.robotOsc = ctx.createOscillator();
    this.robotOsc.type = 'sine';
    this.robotOsc.frequency.value = 46;
    this.robotDepth = ctx.createGain();
    this.robotDepth.gain.value = 0;
    this.robotOsc.connect(this.robotDepth);
    this.robotDepth.connect(this.robotGain.gain);
    this.robotOsc.start();

    // Synthesized smooth room reverb impulse response (no external asset files)
    const irLen = Math.floor(ctx.sampleRate * 0.75);
    const irBuf = ctx.createBuffer(2, irLen, ctx.sampleRate);
    for (let ch = 0; ch < 2; ch++) {
      const data = irBuf.getChannelData(ch);
      for (let i = 0; i < irLen; i++) {
        const decay = Math.pow(1 - i / irLen, 3.2);
        data[i] = (Math.random() * 2 - 1) * decay * 0.45;
      }
    }
    this.reverbConvolver = ctx.createConvolver();
    this.reverbConvolver.buffer = irBuf;
    this.reverbDry = ctx.createGain();
    this.reverbDry.gain.value = 1 - this.reverbMix * 0.5;
    this.reverbWet = ctx.createGain();
    this.reverbWet.gain.value = this.reverbMix;
    this.reverbSum = ctx.createGain();

    // Gentle broadcast vocal compressor for smooth loudness
    this.compressor = ctx.createDynamicsCompressor();
    this.compressor.threshold.value = -20;
    this.compressor.knee.value = 18;
    this.compressor.ratio.value = 3.5;
    this.compressor.attack.value = 0.008;
    this.compressor.release.value = 0.14;

    this.masterGain = ctx.createGain();
    this.masterGain.gain.value = this.volume;

    this.analyser = ctx.createAnalyser();
    this.analyser.fftSize = 256;

    // Dedicated headphone monitor gain -> native system default speaker/headphones
    this.monitorGain = ctx.createGain();
    this.monitorGain.gain.value = this.monitorEnabled ? 1.0 : 0.0;

    // Wire DSP graph
    this.inputBus.connect(this.highpass);
    this.highpass.connect(this.stretchNode);
    this.stretchNode.connect(this.lowShelf);
    this.lowShelf.connect(this.midPeak);
    this.midPeak.connect(this.highShelf);
    this.highShelf.connect(this.radioBandpass);
    this.radioBandpass.connect(this.robotGain);

    // Parallel Dry/Wet Room Reverb
    this.robotGain.connect(this.reverbDry);
    this.robotGain.connect(this.reverbConvolver);
    this.reverbConvolver.connect(this.reverbWet);
    this.reverbDry.connect(this.reverbSum);
    this.reverbWet.connect(this.reverbSum);

    this.reverbSum.connect(this.compressor);
    this.compressor.connect(this.masterGain);
    this.masterGain.connect(this.analyser);

    // 1. Headphone monitor directly to system default speaker (Realtek / headphones)
    this.analyser.connect(this.monitorGain);
    this.monitorGain.connect(ctx.destination);

    // 2. Native Windows winmm.dll PCM tap -> streams directly into VB-Cable CABLE Input (bypasses WebView2 setSinkId!)
    if (ctx.audioWorklet) {
      if (!this.pcmTapLoaded) {
        const blob = new Blob([PCM_TAP_WORKLET_CODE], { type: 'application/javascript' });
        const url = URL.createObjectURL(blob);
        try {
          await ctx.audioWorklet.addModule(url);
          this.pcmTapLoaded = true;
        } finally {
          URL.revokeObjectURL(url);
        }
      }
      if (this.pcmTapLoaded) {
        // Must have numberOfOutputs: 1 and connect to a 0-gain sink -> ctx.destination,
        // otherwise Chromium's pull-based Web Audio graph never invokes process()!
        this.pcmTapNode = new AudioWorkletNode(ctx, 'pcm-tap-processor', {
          numberOfInputs: 1,
          numberOfOutputs: 1,
          outputChannelCount: [1],
        });
        this.pcmTapNode.port.onmessage = (ev) => {
          if (this.vbBridgeEnabled && this.vbSocket && this.vbSocket.readyState === WebSocket.OPEN) {
            this.vbSocket.send(ev.data);
          }
        };
        const silentSink = ctx.createGain();
        silentSink.gain.value = 0;
        this.analyser.connect(this.pcmTapNode);
        this.pcmTapNode.connect(silentSink);
        silentSink.connect(ctx.destination);
      }
    }

    this.applyDSPParams();
    this.syncOutputRouting();
    if (this.vbBridgeEnabled && this.vbBridgeUrl) {
      this.openVBSocket();
    }
  }

  setPreset(preset: VoicePreset) {
    this.currentPreset = preset;
    this.semitonesOverride = null;
    this.formantOverride = null;
    this.highpassOverride = null;
    this.lowGainOverride = null;
    this.midGainOverride = null;
    this.highGainOverride = null;
    this.applyDSPParams();
  }

  setSemitones(semitones: number) {
    this.semitonesOverride = Math.max(-12, Math.min(12, semitones));
    this.applyDSPParams();
  }

  setFormantSemitones(formant: number) {
    this.formantOverride = Math.max(-8, Math.min(8, formant));
    this.applyDSPParams();
  }

  setHighpassHz(hz: number) {
    this.highpassOverride = Math.max(50, Math.min(350, hz));
    this.applyDSPParams();
  }

  setEqGains(low: number, mid: number, high: number) {
    this.lowGainOverride = Math.max(-12, Math.min(12, low));
    this.midGainOverride = Math.max(-12, Math.min(12, mid));
    this.highGainOverride = Math.max(-12, Math.min(12, high));
    this.applyDSPParams();
  }

  setReverbMix(mix: number) {
    this.reverbMix = Math.max(0, Math.min(0.6, mix));
    this.applyDSPParams();
  }

  setVolume(vol: number) {
    this.volume = Math.max(0, Math.min(1.5, vol));
    if (this.masterGain && this.ctx) {
      this.masterGain.gain.setTargetAtTime(this.volume, this.ctx.currentTime, 0.02);
    }
  }

  private openVBSocket() {
    this.closeVBSocket();
    if (!this.vbBridgeUrl || !this.ctx) return;
    const rate = Math.round(this.ctx.sampleRate || 48000);
    const ws = new WebSocket(`${this.vbBridgeUrl}?rate=${rate}`);
    ws.binaryType = 'arraybuffer';
    this.vbSocket = ws;
  }

  private closeVBSocket() {
    if (this.vbSocket) {
      try {
        this.vbSocket.close();
      } catch {
        // ignore
      }
      this.vbSocket = null;
    }
  }

  async configureVBCableBridge(enabled: boolean, wsUrl: string): Promise<void> {
    this.vbBridgeEnabled = enabled;
    this.vbBridgeUrl = wsUrl;
    if (enabled && wsUrl) {
      if (this.ctx) {
        this.openVBSocket();
      }
    } else {
      this.closeVBSocket();
    }
    this.syncOutputRouting();
  }

  private syncOutputRouting() {
    if (this.monitorGain && this.ctx) {
      this.monitorGain.gain.setTargetAtTime(this.monitorEnabled ? 1.0 : 0.0, this.ctx.currentTime, 0.015);
    }
  }

  async setOutputDevice(_deviceId: string): Promise<boolean> {
    this.syncOutputRouting();
    return true;
  }

  private applyDSPParams() {
    if (!this.ctx) return;
    const now = this.ctx.currentTime;
    const p = this.currentPreset;
    const semitones = this.semitonesOverride ?? p.semitones;
    const formantSemitones = this.formantOverride ?? p.formantSemitones;

    if (this.stretchNode) {
      this.stretchNode.schedule({
        output: now,
        active: true,
        semitones,
        formantSemitones,
        formantCompensation: true,
        formantBaseHz: 0, // Auto pitch-tracking (prevents hollow comb-filtering)
        tonalityHz: 8000,
      });
    }

    this.highpass?.frequency.setTargetAtTime(this.highpassOverride ?? p.highpassHz, now, 0.02);
    this.lowShelf?.gain.setTargetAtTime(this.lowGainOverride ?? p.lowGain, now, 0.02);
    this.midPeak?.frequency.setTargetAtTime(p.midFreq, now, 0.02);
    this.midPeak?.gain.setTargetAtTime(this.midGainOverride ?? p.midGain, now, 0.02);
    this.highShelf?.gain.setTargetAtTime(this.highGainOverride ?? p.highGain, now, 0.02);
    this.reverbDry?.gain.setTargetAtTime(1 - this.reverbMix * 0.45, now, 0.02);
    this.reverbWet?.gain.setTargetAtTime(this.reverbMix, now, 0.02);

    if (this.radioBandpass) {
      if (p.radioMode) {
        this.radioBandpass.type = 'bandpass';
        this.radioBandpass.frequency.setTargetAtTime(1450, now, 0.02);
        this.radioBandpass.Q.setTargetAtTime(1.4, now, 0.02);
      } else {
        this.radioBandpass.type = 'allpass';
      }
    }

    if (this.robotOsc && this.robotDepth && this.robotGain) {
      if (p.robotHz > 0) {
        this.robotOsc.frequency.setTargetAtTime(p.robotHz, now, 0.02);
        this.robotGain.gain.setTargetAtTime(0.65, now, 0.02);
        this.robotDepth.gain.setTargetAtTime(0.65, now, 0.02);
      } else {
        this.robotGain.gain.setTargetAtTime(1.0, now, 0.02);
        this.robotDepth.gain.setTargetAtTime(0, now, 0.02);
      }
    }
  }

  async startLive(inputDeviceId?: string, monitorOutput = true): Promise<void> {
    const ctx = await this.ensureContext();
    this.stopLive();

    const constraints: MediaStreamConstraints = {
      audio: {
        deviceId: inputDeviceId ? { exact: inputDeviceId } : undefined,
        // Disable Chromium telephone-grade AGC/AEC so Signalsmith Stretch receives full 48kHz studio vocal clarity
        echoCancellation: false,
        noiseSuppression: false,
        autoGainControl: false,
      },
    };
    this.micStream = await navigator.mediaDevices.getUserMedia(constraints);
    this.micSource = ctx.createMediaStreamSource(this.micStream);
    if (this.inputBus) {
      this.micSource.connect(this.inputBus);
    }
    this.monitorEnabled = monitorOutput;
    this.syncOutputRouting();
    if (this.vbBridgeEnabled && this.vbBridgeUrl && (!this.vbSocket || this.vbSocket.readyState !== WebSocket.OPEN)) {
      this.openVBSocket();
    }
  }

  setMonitorMuted(muted: boolean) {
    this.monitorEnabled = !muted;
    this.syncOutputRouting();
  }

  stopLive() {
    if (this.micSource) {
      try {
        this.micSource.disconnect();
      } catch {
        // ignore
      }
      this.micSource = null;
    }
    if (this.micStream) {
      this.micStream.getTracks().forEach((t) => t.stop());
      this.micStream = null;
    }
  }

  async recordSample(inputDeviceId: string | undefined, maxMs = 6000): Promise<{ stop: () => Promise<boolean> }> {
    await this.ensureContext();
    const stream = await navigator.mediaDevices.getUserMedia({
      audio: {
        deviceId: inputDeviceId ? { exact: inputDeviceId } : undefined,
        echoCancellation: false,
        noiseSuppression: false,
        autoGainControl: false,
      },
    });
    const chunks: Blob[] = [];
    const recorder = new MediaRecorder(stream);
    recorder.ondataavailable = (e) => {
      if (e.data.size > 0) chunks.push(e.data);
    };

    let stopped = false;
    const stopFn = () =>
      new Promise<boolean>((resolve) => {
        if (stopped) {
          resolve(Boolean(this.recordedBuffer));
          return;
        }
        stopped = true;
        recorder.onstop = async () => {
          stream.getTracks().forEach((t) => t.stop());
          try {
            const blob = new Blob(chunks, { type: recorder.mimeType || 'audio/webm' });
            const arr = await blob.arrayBuffer();
            const ctx = await this.ensureContext();
            this.recordedBuffer = await ctx.decodeAudioData(arr);
            resolve(true);
          } catch {
            resolve(false);
          }
        };
        try {
          recorder.stop();
        } catch {
          stream.getTracks().forEach((t) => t.stop());
          resolve(false);
        }
      });

    recorder.start();
    const autoTimer = window.setTimeout(() => {
      stopFn();
    }, maxMs);

    return {
      stop: async () => {
        clearTimeout(autoTimer);
        return stopFn();
      },
    };
  }

  hasRecordedSample(): boolean {
    return this.recordedBuffer !== null;
  }

  async playRecordedSample(onEnded?: () => void, loop = false): Promise<void> {
    if (!this.recordedBuffer) return;
    const ctx = await this.ensureContext();
    this.stopRecordedSample();

    const src = ctx.createBufferSource();
    src.buffer = this.recordedBuffer;
    src.loop = loop;
    if (this.inputBus) {
      src.connect(this.inputBus);
    }
    this.syncOutputRouting();
    if (this.vbBridgeEnabled && this.vbBridgeUrl && (!this.vbSocket || this.vbSocket.readyState !== WebSocket.OPEN)) {
      this.openVBSocket();
    }
    src.onended = () => {
      if (this.activeClipSource === src) {
        this.activeClipSource = null;
      }
      onEnded?.();
    };
    this.activeClipSource = src;
    src.start(0);
  }

  stopRecordedSample() {
    if (this.activeClipSource) {
      try {
        this.activeClipSource.stop();
        this.activeClipSource.disconnect();
      } catch {
        // ignore
      }
      this.activeClipSource = null;
    }
  }

  stopSoundboard() {
    if (this.activeSoundboardSource) {
      try {
        this.activeSoundboardSource.stop();
        this.activeSoundboardSource.disconnect();
      } catch {
        // ignore
      }
      this.activeSoundboardSource = null;
    }
  }

  async playSoundboardClip(
    cacheKey: string,
    dataUrl: string,
    applyVoiceFx = false,
    onEnded?: () => void
  ): Promise<void> {
    const ctx = await this.ensureContext();
    this.stopSoundboard();

    let buf = this.soundboardCache.get(cacheKey);
    if (!buf) {
      const resp = await fetch(dataUrl);
      const arr = await resp.arrayBuffer();
      buf = await ctx.decodeAudioData(arr);
      this.soundboardCache.set(cacheKey, buf);
    }

    const src = ctx.createBufferSource();
    src.buffer = buf;
    if (applyVoiceFx && this.inputBus) {
      src.connect(this.inputBus);
    } else if (this.masterGain) {
      src.connect(this.masterGain);
    }

    this.syncOutputRouting();
    if (this.vbBridgeEnabled && this.vbBridgeUrl && (!this.vbSocket || this.vbSocket.readyState !== WebSocket.OPEN)) {
      this.openVBSocket();
    }

    src.onended = () => {
      if (this.activeSoundboardSource === src) {
        this.activeSoundboardSource = null;
      }
      onEnded?.();
    };
    this.activeSoundboardSource = src;
    src.start(0);
  }

  // Built-in zero-copyright meme SFX routed through the same output bus (hearable by teammates via VB-Cable!)
  async playBuiltInMeme(kind: 'question' | 'airhorn' | 'sad' | 'alert' | 'cheer' | 'bonk'): Promise<void> {
    const ctx = await this.ensureContext();
    if (!this.masterGain) return;
    this.syncOutputRouting();
    if (this.vbBridgeEnabled && this.vbBridgeUrl && (!this.vbSocket || this.vbSocket.readyState !== WebSocket.OPEN)) {
      this.openVBSocket();
    }

    const now = ctx.currentTime;
    const tone = (
      freqStart: number,
      freqEnd: number,
      offset: number,
      dur: number,
      type: OscillatorType,
      vol = 0.28
    ) => {
      const osc = ctx.createOscillator();
      const g = ctx.createGain();
      osc.type = type;
      osc.frequency.setValueAtTime(freqStart, now + offset);
      if (freqEnd !== freqStart) {
        osc.frequency.exponentialRampToValueAtTime(Math.max(40, freqEnd), now + offset + dur);
      }
      g.gain.setValueAtTime(0.001, now + offset);
      g.gain.exponentialRampToValueAtTime(vol, now + offset + 0.015);
      g.gain.exponentialRampToValueAtTime(0.001, now + offset + dur);
      osc.connect(g);
      g.connect(this.masterGain!);
      osc.start(now + offset);
      osc.stop(now + offset + dur + 0.02);
    };

    switch (kind) {
      case 'question':
        tone(620, 960, 0, 0.14, 'triangle', 0.3);
        tone(960, 740, 0.14, 0.16, 'sine', 0.26);
        break;
      case 'airhorn':
        [0, 0.14, 0.28].forEach((off, idx) => {
          const d = idx === 2 ? 0.55 : 0.12;
          tone(392, 392, off, d, 'sawtooth', 0.18);
          tone(493.88, 493.88, off, d, 'sawtooth', 0.14);
          tone(587.33, 587.33, off, d, 'sawtooth', 0.12);
        });
        break;
      case 'sad':
        tone(311.13, 305, 0, 0.26, 'sawtooth', 0.22);
        tone(293.66, 288, 0.28, 0.26, 'sawtooth', 0.22);
        tone(277.18, 272, 0.56, 0.26, 'sawtooth', 0.22);
        tone(261.63, 238, 0.84, 0.62, 'sawtooth', 0.24);
        break;
      case 'alert':
        tone(680, 1180, 0, 0.22, 'square', 0.16);
        tone(1180, 680, 0.22, 0.22, 'square', 0.16);
        tone(680, 1180, 0.44, 0.22, 'square', 0.16);
        break;
      case 'cheer':
        [523.25, 659.25, 783.99, 1046.5].forEach((f, i) => {
          tone(f, f, i * 0.08, i === 3 ? 0.45 : 0.14, 'triangle', 0.24);
        });
        break;
      case 'bonk':
        tone(520, 140, 0, 0.16, 'sine', 0.38);
        tone(240, 90, 0.02, 0.12, 'triangle', 0.28);
        break;
    }
  }

  getLevel(): number {
    if (!this.analyser) return 0;
    const data = new Uint8Array(this.analyser.frequencyBinCount);
    this.analyser.getByteTimeDomainData(data);
    let sum = 0;
    for (let i = 0; i < data.length; i++) {
      const v = (data[i] - 128) / 128;
      sum += v * v;
    }
    const rms = Math.sqrt(sum / data.length);
    return Math.min(100, Math.round(rms * 280));
  }

  async listAudioDevices(unlockLabels = false): Promise<{ inputs: AudioDeviceOption[]; outputs: AudioDeviceOption[] }> {
    if (!navigator.mediaDevices?.enumerateDevices) {
      return { inputs: [], outputs: [] };
    }
    let devices = await navigator.mediaDevices.enumerateDevices();
    const hasLabels = devices.some((d) => (d.kind === 'audioinput' || d.kind === 'audiooutput') && d.label.trim().length > 0);
    if (!hasLabels && unlockLabels && navigator.mediaDevices.getUserMedia) {
      try {
        const tmpStream = await navigator.mediaDevices.getUserMedia({ audio: true });
        tmpStream.getTracks().forEach((t) => t.stop());
        devices = await navigator.mediaDevices.enumerateDevices();
      } catch {
        // Permission denied or no mic; keep fallback labels
      }
    }
    const inputs: AudioDeviceOption[] = [];
    const outputs: AudioDeviceOption[] = [];
    devices.forEach((d, idx) => {
      if (d.kind === 'audioinput') {
        inputs.push({
          deviceId: d.deviceId,
          label: d.label || `Microphone ${idx + 1}`,
          kind: 'audioinput',
        });
      } else if (d.kind === 'audiooutput') {
        outputs.push({
          deviceId: d.deviceId,
          label: d.label || `Speaker ${idx + 1}`,
          kind: 'audiooutput',
        });
      }
    });
    return { inputs, outputs };
  }

  destroy() {
    this.stopLive();
    this.stopRecordedSample();
    this.stopSoundboard();
    this.closeVBSocket();
    if (this.robotOsc) {
      try {
        this.robotOsc.stop();
      } catch {
        // ignore
      }
    }
    if (this.ctx) {
      this.ctx.close().catch(() => {});
      this.ctx = null;
    }
  }
}
