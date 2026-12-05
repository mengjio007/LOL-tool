// Real-time DSP Voice Changer Engine using Web Audio API (Hann-windowed granular pitch shifter + EQ/FX)
// Zero external dependencies, <35ms latency, supports live mic + recorded clip A/B testing + setSinkId output routing.

export type VoicePresetId =
  | 'original'
  | 'female'
  | 'loli'
  | 'uncle'
  | 'monster'
  | 'chipmunk'
  | 'robot'
  | 'radio';

export interface VoicePreset {
  id: VoicePresetId;
  nameZh: string;
  nameEn: string;
  descZh: string;
  descEn: string;
  emoji: string;
  pitch: number; // 0.5 ~ 2.0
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
    descZh: '不做变声处理，用于对比原声',
    descEn: 'Clean pass-through for comparison',
    emoji: '🎤',
    pitch: 1.0,
    lowGain: 0,
    midFreq: 1800,
    midGain: 0,
    highGain: 0,
    robotHz: 0,
    radioMode: false,
  },
  {
    id: 'female',
    nameZh: '清甜女声',
    nameEn: 'Female',
    descZh: '柔和升调 + 提亮人声高频共振',
    descEn: 'Smooth pitch up + airy vocal brightness',
    emoji: '👩',
    pitch: 1.32,
    lowGain: -7,
    midFreq: 2600,
    midGain: 4.5,
    highGain: 5,
    robotHz: 0,
    radioMode: false,
  },
  {
    id: 'loli',
    nameZh: '元气萝莉',
    nameEn: 'Cute High',
    descZh: '更高音调 + 清脆童声质感',
    descEn: 'Higher pitch + crisp bright timbre',
    emoji: '🎀',
    pitch: 1.56,
    lowGain: -10,
    midFreq: 3200,
    midGain: 6,
    highGain: 6,
    robotHz: 0,
    radioMode: false,
  },
  {
    id: 'uncle',
    nameZh: '磁性大叔',
    nameEn: 'Deep Uncle',
    descZh: '浑厚降调 + 低频胸腔共鸣',
    descEn: 'Lower pitch + warm chest resonance',
    emoji: '🧔',
    pitch: 0.77,
    lowGain: 7,
    midFreq: 900,
    midGain: 2,
    highGain: -4,
    robotHz: 0,
    radioMode: false,
  },
  {
    id: 'monster',
    nameZh: '暗裔恶魔',
    nameEn: 'Darkin Demon',
    descZh: '超低音调 + 暗黑低吼共振',
    descEn: 'Ultra-deep pitch + subtle dark growl',
    emoji: '👹',
    pitch: 0.62,
    lowGain: 10,
    midFreq: 600,
    midGain: 3,
    highGain: -6,
    robotHz: 24,
    radioMode: false,
  },
  {
    id: 'chipmunk',
    nameZh: '卡通花栗鼠',
    nameEn: 'Chipmunk',
    descZh: '极速高音整活，开黑爆笑专用',
    descEn: 'Ultra-high cartoon pitch for laughs',
    emoji: '🐿️',
    pitch: 1.85,
    lowGain: -12,
    midFreq: 3400,
    midGain: 5,
    highGain: 7,
    robotHz: 0,
    radioMode: false,
  },
  {
    id: 'robot',
    nameZh: '赛博机器人',
    nameEn: 'Cyber Robot',
    descZh: '环形调制金属电子音色',
    descEn: 'Ring-modulated metallic synth voice',
    emoji: '🤖',
    pitch: 1.0,
    lowGain: -3,
    midFreq: 1600,
    midGain: 7,
    highGain: 3,
    robotHz: 48,
    radioMode: false,
  },
  {
    id: 'radio',
    nameZh: '战术对讲机',
    nameEn: 'Tactical Radio',
    descZh: '特战无线电频段压缩滤波',
    descEn: 'Bandpass walkie-talkie comms filter',
    emoji: '📻',
    pitch: 1.02,
    lowGain: -12,
    midFreq: 1500,
    midGain: 8,
    highGain: -10,
    robotHz: 0,
    radioMode: true,
  },
];

// Inline AudioWorkletProcessor: dual-tap Hann-windowed granular pitch shifter (smooth, click-free)
const PITCH_WORKLET_CODE = `
class GranularPitchProcessor extends AudioWorkletProcessor {
  static get parameterDescriptors() {
    return [{ name: 'pitch', defaultValue: 1.0, minValue: 0.5, maxValue: 2.0, automationRate: 'k-rate' }];
  }
  constructor() {
    super();
    this.bufSize = 8192;
    this.mask = this.bufSize - 1;
    this.buf = new Float32Array(this.bufSize);
    this.writeIdx = 0;
    this.grainSize = 2048;
    this.phase = 0;
  }
  readInterp(delaySamples) {
    const pos = this.writeIdx - delaySamples;
    const i0 = Math.floor(pos);
    const frac = pos - i0;
    const s0 = this.buf[i0 & this.mask];
    const s1 = this.buf[(i0 + 1) & this.mask];
    return s0 + (s1 - s0) * frac;
  }
  process(inputs, outputs, parameters) {
    const input = inputs[0]?.[0];
    const output = outputs[0]?.[0];
    if (!output) return true;
    if (!input) {
      output.fill(0);
      return true;
    }
    const pitch = parameters.pitch[0] ?? 1.0;
    const nearOne = Math.abs(pitch - 1.0) < 0.01;
    const step = (1.0 - pitch) / this.grainSize;

    for (let i = 0; i < output.length; i++) {
      this.buf[this.writeIdx & this.mask] = input[i];
      if (nearOne) {
        output[i] = input[i];
      } else {
        this.phase += step;
        if (this.phase >= 1.0) this.phase -= 1.0;
        if (this.phase < 0.0) this.phase += 1.0;

        const p1 = this.phase;
        let p2 = p1 + 0.5;
        if (p2 >= 1.0) p2 -= 1.0;

        const w1 = 0.5 * (1.0 - Math.cos(2.0 * Math.PI * p1));
        const w2 = 0.5 * (1.0 - Math.cos(2.0 * Math.PI * p2));

        const d1 = 64 + p1 * this.grainSize;
        const d2 = 64 + p2 * this.grainSize;

        output[i] = this.readInterp(d1) * w1 + this.readInterp(d2) * w2;
      }
      this.writeIdx = (this.writeIdx + 1) & this.mask;
    }
    return true;
  }
}
registerProcessor('granular-pitch-processor', GranularPitchProcessor);
`;

export interface AudioDeviceOption {
  deviceId: string;
  label: string;
  kind: 'audioinput' | 'audiooutput';
}

export class VoiceChangerEngine {
  private ctx: AudioContext | null = null;
  private workletLoaded = false;
  private micStream: MediaStream | null = null;
  private micSource: MediaStreamAudioSourceNode | null = null;

  // DSP Chain nodes
  private inputBus: GainNode | null = null;
  private highpass: BiquadFilterNode | null = null;
  private pitchNode: AudioWorkletNode | null = null;
  private lowShelf: BiquadFilterNode | null = null;
  private midPeak: BiquadFilterNode | null = null;
  private highShelf: BiquadFilterNode | null = null;
  private radioBandpass: BiquadFilterNode | null = null;
  private robotGain: GainNode | null = null;
  private robotOsc: OscillatorNode | null = null;
  private robotDepth: GainNode | null = null;
  private masterGain: GainNode | null = null;
  private analyser: AnalyserNode | null = null;
  private destNode: MediaStreamAudioDestinationNode | null = null;
  private audioEl: HTMLAudioElement | null = null;

  // Playback test clip state
  private activeClipSource: AudioBufferSourceNode | null = null;
  private recordedBuffer: AudioBuffer | null = null;

  // Current parameters
  private currentPreset: VoicePreset = VOICE_PRESETS[1]; // default female
  private pitchOverride: number | null = null;
  private volume = 0.95;
  private outputDeviceId = '';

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
    if (!this.workletLoaded && this.ctx.audioWorklet) {
      const blob = new Blob([PITCH_WORKLET_CODE], { type: 'application/javascript' });
      const url = URL.createObjectURL(blob);
      try {
        await this.ctx.audioWorklet.addModule(url);
        this.workletLoaded = true;
      } finally {
        URL.revokeObjectURL(url);
      }
    }
    if (!this.inputBus) {
      this.buildChain();
    }
    return this.ctx;
  }

  private buildChain() {
    if (!this.ctx) return;
    const ctx = this.ctx;

    this.inputBus = ctx.createGain();
    this.highpass = ctx.createBiquadFilter();
    this.highpass.type = 'highpass';
    this.highpass.frequency.value = 85;

    if (this.workletLoaded) {
      this.pitchNode = new AudioWorkletNode(ctx, 'granular-pitch-processor', {
        numberOfInputs: 1,
        numberOfOutputs: 1,
        outputChannelCount: [1],
      });
    }

    this.lowShelf = ctx.createBiquadFilter();
    this.lowShelf.type = 'lowshelf';
    this.lowShelf.frequency.value = 260;

    this.midPeak = ctx.createBiquadFilter();
    this.midPeak.type = 'peaking';
    this.midPeak.Q.value = 1.1;

    this.highShelf = ctx.createBiquadFilter();
    this.highShelf.type = 'highshelf';
    this.highShelf.frequency.value = 3400;

    this.radioBandpass = ctx.createBiquadFilter();
    this.radioBandpass.type = 'allpass';

    // Ring modulator for robot/demon
    this.robotGain = ctx.createGain();
    this.robotGain.gain.value = 1.0;
    this.robotOsc = ctx.createOscillator();
    this.robotOsc.type = 'sine';
    this.robotOsc.frequency.value = 48;
    this.robotDepth = ctx.createGain();
    this.robotDepth.gain.value = 0; // 0 = bypassed
    this.robotOsc.connect(this.robotDepth);
    this.robotDepth.connect(this.robotGain.gain);
    this.robotOsc.start();

    this.masterGain = ctx.createGain();
    this.masterGain.gain.value = this.volume;

    this.analyser = ctx.createAnalyser();
    this.analyser.fftSize = 256;

    this.destNode = ctx.createMediaStreamDestination();

    // Wire DSP graph
    this.inputBus.connect(this.highpass);
    if (this.pitchNode) {
      this.highpass.connect(this.pitchNode);
      this.pitchNode.connect(this.lowShelf);
    } else {
      this.highpass.connect(this.lowShelf);
    }
    this.lowShelf.connect(this.midPeak);
    this.midPeak.connect(this.highShelf);
    this.highShelf.connect(this.radioBandpass);
    this.radioBandpass.connect(this.robotGain);
    this.robotGain.connect(this.masterGain);
    this.masterGain.connect(this.analyser);
    this.analyser.connect(this.destNode);

    // Output element (allows setSinkId routing to VB-Cable or speakers)
    if (!this.audioEl) {
      this.audioEl = document.createElement('audio');
      this.audioEl.autoplay = true;
      this.audioEl.srcObject = this.destNode.stream;
    }

    this.applyDSPParams();
  }

  setPreset(preset: VoicePreset) {
    this.currentPreset = preset;
    this.pitchOverride = null;
    this.applyDSPParams();
  }

  setPitch(pitch: number) {
    this.pitchOverride = Math.max(0.5, Math.min(2.0, pitch));
    this.applyDSPParams();
  }

  setVolume(vol: number) {
    this.volume = Math.max(0, Math.min(1.5, vol));
    if (this.masterGain && this.ctx) {
      this.masterGain.gain.setTargetAtTime(this.volume, this.ctx.currentTime, 0.02);
    }
  }

  async setOutputDevice(deviceId: string) {
    this.outputDeviceId = deviceId;
    if (this.audioEl && typeof (this.audioEl as any).setSinkId === 'function') {
      try {
        await (this.audioEl as any).setSinkId(deviceId || '');
      } catch {
        // Fallback to default device
      }
    }
  }

  private applyDSPParams() {
    if (!this.ctx) return;
    const now = this.ctx.currentTime;
    const p = this.currentPreset;
    const pitch = this.pitchOverride ?? p.pitch;

    if (this.pitchNode) {
      const param = this.pitchNode.parameters.get('pitch');
      param?.setTargetAtTime(pitch, now, 0.02);
    }
    this.lowShelf?.gain.setTargetAtTime(p.lowGain, now, 0.02);
    this.midPeak?.frequency.setTargetAtTime(p.midFreq, now, 0.02);
    this.midPeak?.gain.setTargetAtTime(p.midGain, now, 0.02);
    this.highShelf?.gain.setTargetAtTime(p.highGain, now, 0.02);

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
        echoCancellation: true,
        noiseSuppression: true,
        autoGainControl: true,
      },
    };
    this.micStream = await navigator.mediaDevices.getUserMedia(constraints);
    this.micSource = ctx.createMediaStreamSource(this.micStream);
    if (this.inputBus) {
      this.micSource.connect(this.inputBus);
    }
    if (this.audioEl) {
      this.audioEl.muted = !monitorOutput;
      if (this.outputDeviceId) {
        await this.setOutputDevice(this.outputDeviceId);
      }
      await this.audioEl.play().catch(() => {});
    }
  }

  setMonitorMuted(muted: boolean) {
    if (this.audioEl) {
      this.audioEl.muted = muted;
    }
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

  // Record a short dry voice sample (for echo-free preset A/B testing!)
  async recordSample(inputDeviceId: string | undefined, maxMs = 6000): Promise<{ stop: () => Promise<boolean> }> {
    await this.ensureContext();
    const stream = await navigator.mediaDevices.getUserMedia({
      audio: {
        deviceId: inputDeviceId ? { exact: inputDeviceId } : undefined,
        echoCancellation: true,
        noiseSuppression: true,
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

  async playRecordedSample(onEnded?: () => void): Promise<void> {
    if (!this.recordedBuffer) return;
    const ctx = await this.ensureContext();
    this.stopRecordedSample();

    const src = ctx.createBufferSource();
    src.buffer = this.recordedBuffer;
    if (this.inputBus) {
      src.connect(this.inputBus);
    }
    if (this.audioEl) {
      this.audioEl.muted = false;
      if (this.outputDeviceId) {
        await this.setOutputDevice(this.outputDeviceId);
      }
      await this.audioEl.play().catch(() => {});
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

  // Returns normalized audio level 0..100 for live VU meter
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

  async listAudioDevices(): Promise<{ inputs: AudioDeviceOption[]; outputs: AudioDeviceOption[] }> {
    if (!navigator.mediaDevices?.enumerateDevices) {
      return { inputs: [], outputs: [] };
    }
    const devices = await navigator.mediaDevices.enumerateDevices();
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
