// Ultra-lean AI Voice Sidecar WebSocket Client (Zero WASM bloat in main binary)
// Routes: Mic -> Local AI Sidecar (/ws/convert) -> Go winmm.dll VB-Cable waveOut Bridge + Optional Headphone Monitor

export interface AudioDeviceOption {
  deviceId: string;
  label: string;
  kind: 'audioinput' | 'audiooutput';
}

export interface AIVoiceParams {
  refVoice: string;
  modelFile: string;
  pitchShift: number;
  diffusionSteps: number;
  latencyMode: 'ultra' | 'balanced' | 'stable';
  deviceMode: 'auto' | 'cuda' | 'cpu';
  noiseGateDb: number;
}

export class AIVoiceClient {
  private ctx: AudioContext | null = null;
  private micStream: MediaStream | null = null;
  private micSource: MediaStreamAudioSourceNode | null = null;
  private scriptNode: ScriptProcessorNode | null = null;
  private silentSink: GainNode | null = null;

  private aiSocket: WebSocket | null = null;
  private vbSocket: WebSocket | null = null;
  private vbBridgeUrl = '';
  private aiEndpointHttp = 'http://127.0.0.1:18990';

  private monitorEnabled = true;
  private outputGain = 1.0;
  private nextPlayTime = 0;
  private currentLevel = 0;
  private params: AIVoiceParams = {
    refVoice: '',
    modelFile: '',
    pitchShift: 0,
    diffusionSteps: 4,
    latencyMode: 'balanced',
    deviceMode: 'auto',
    noiseGateDb: -45,
  };

  private activeSoundboardSource: AudioBufferSourceNode | null = null;
  private soundboardCache = new Map<string, AudioBuffer>();

  private async ensureContext(): Promise<AudioContext> {
    if (!this.ctx) {
      const Ctor =
        window.AudioContext ||
        (window as unknown as { webkitAudioContext: typeof AudioContext }).webkitAudioContext;
      this.ctx = new Ctor({ latencyHint: 'interactive' });
    }
    if (this.ctx.state === 'suspended') {
      await this.ctx.resume();
    }
    return this.ctx;
  }

  configureEndpoints(aiEndpointHttp: string, vbBridgeUrl: string) {
    this.aiEndpointHttp = (aiEndpointHttp || 'http://127.0.0.1:18990').replace(/\/+$/, '');
    this.vbBridgeUrl = vbBridgeUrl || '';
  }

  setMonitorEnabled(enabled: boolean) {
    this.monitorEnabled = enabled;
  }

  setOutputGain(gain: number) {
    this.outputGain = Math.max(0, Math.min(2.0, gain));
  }

  updateParams(patch: Partial<AIVoiceParams>) {
    this.params = { ...this.params, ...patch };
    if (this.aiSocket && this.aiSocket.readyState === WebSocket.OPEN) {
      try {
        this.aiSocket.send(JSON.stringify(this.params));
      } catch {
        // ignore
      }
    }
  }

  getLevel(): number {
    return this.currentLevel;
  }

  private openVBSocket(sampleRate: number) {
    if (!this.vbBridgeUrl) return;
    if (
      this.vbSocket &&
      (this.vbSocket.readyState === WebSocket.OPEN || this.vbSocket.readyState === WebSocket.CONNECTING)
    ) {
      return;
    }
    try {
      this.vbSocket?.close();
    } catch {
      // ignore
    }
    const ws = new WebSocket(`${this.vbBridgeUrl}?rate=${Math.round(sampleRate)}`);
    ws.binaryType = 'arraybuffer';
    this.vbSocket = ws;
  }

  private playMonitorPCM(int16: Int16Array, sampleRate: number) {
    if (!this.ctx || !this.monitorEnabled || int16.length === 0) return;
    const buf = this.ctx.createBuffer(1, int16.length, sampleRate);
    const ch = buf.getChannelData(0);
    for (let i = 0; i < int16.length; i++) {
      ch[i] = (int16[i] / 32768) * this.outputGain;
    }
    const src = this.ctx.createBufferSource();
    src.buffer = buf;
    src.connect(this.ctx.destination);
    const now = this.ctx.currentTime;
    const maxLead = Math.max(1.8, buf.duration * 2.5);
    if (this.nextPlayTime < now || this.nextPlayTime > now + maxLead) {
      this.nextPlayTime = now + 0.03;
    }
    src.start(this.nextPlayTime);
    this.nextPlayTime += buf.duration;
  }

  async startLive(inputDeviceId?: string): Promise<void> {
    const ctx = await this.ensureContext();
    this.stopLive();

    const rate = Math.round(ctx.sampleRate || 48000);
    this.openVBSocket(rate);

    const wsBase = this.aiEndpointHttp.replace(/^http/i, 'ws');
    const aiWs = new WebSocket(`${wsBase}/ws/convert?rate=${rate}`);
    aiWs.binaryType = 'arraybuffer';
    aiWs.onopen = () => {
      try {
        aiWs.send(JSON.stringify(this.params));
      } catch {
        // ignore
      }
    };
    aiWs.onmessage = (ev) => {
      if (!(ev.data instanceof ArrayBuffer)) return;
      const in16 = new Int16Array(ev.data);
      // Apply output gain + soft limiter for virtual mic
      let outBuf: ArrayBuffer = ev.data;
      let peak = 0;
      if (Math.abs(this.outputGain - 1.0) > 0.02) {
        const scaled = new Int16Array(in16.length);
        for (let i = 0; i < in16.length; i++) {
          const s = Math.tanh((in16[i] / 32768) * this.outputGain * 1.4);
          const v = s < 0 ? s * 0x8000 : s * 0x7fff;
          scaled[i] = v;
          const a = Math.abs(s);
          if (a > peak) peak = a;
        }
        outBuf = scaled.buffer;
        this.playMonitorPCM(scaled, rate);
      } else {
        for (let i = 0; i < in16.length; i++) {
          const a = Math.abs(in16[i]) / 32768;
          if (a > peak) peak = a;
        }
        this.playMonitorPCM(in16, rate);
      }
      this.currentLevel = Math.min(100, Math.round(peak * 140));
      if (this.vbSocket && this.vbSocket.readyState === WebSocket.OPEN) {
        try {
          this.vbSocket.send(outBuf);
        } catch {
          // ignore
        }
      }
    };
    this.aiSocket = aiWs;

    this.micStream = await navigator.mediaDevices.getUserMedia({
      audio: {
        deviceId: inputDeviceId ? { exact: inputDeviceId } : undefined,
        echoCancellation: false,
        noiseSuppression: false,
        autoGainControl: false,
      },
    });
    this.micSource = ctx.createMediaStreamSource(this.micStream);
    this.scriptNode = ctx.createScriptProcessor(2048, 1, 1);
    this.scriptNode.onaudioprocess = (ev) => {
      const out = ev.outputBuffer.getChannelData(0);
      out.fill(0);
      if (!this.aiSocket || this.aiSocket.readyState !== WebSocket.OPEN) return;
      const input = ev.inputBuffer.getChannelData(0);
      const pcm = new Int16Array(input.length);
      for (let i = 0; i < input.length; i++) {
        let s = input[i];
        if (s > 1) s = 1;
        else if (s < -1) s = -1;
        pcm[i] = s < 0 ? s * 0x8000 : s * 0x7fff;
      }
      try {
        this.aiSocket.send(pcm.buffer);
      } catch {
        // ignore
      }
    };
    this.silentSink = ctx.createGain();
    this.silentSink.gain.value = 0;
    this.micSource.connect(this.scriptNode);
    this.scriptNode.connect(this.silentSink);
    this.silentSink.connect(ctx.destination);
  }

  stopLive() {
    this.currentLevel = 0;
    this.nextPlayTime = 0;
    if (this.scriptNode) {
      try {
        this.scriptNode.disconnect();
      } catch {
        // ignore
      }
      this.scriptNode = null;
    }
    if (this.silentSink) {
      try {
        this.silentSink.disconnect();
      } catch {
        // ignore
      }
      this.silentSink = null;
    }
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
    if (this.aiSocket) {
      try {
        this.aiSocket.close();
      } catch {
        // ignore
      }
      this.aiSocket = null;
    }
  }

  async playSoundboardClip(cacheKey: string, dataUrl: string, onEnded?: () => void): Promise<void> {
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
    const g = ctx.createGain();
    g.gain.value = this.outputGain;
    src.connect(g);
    g.connect(ctx.destination);
    src.onended = () => {
      if (this.activeSoundboardSource === src) this.activeSoundboardSource = null;
      onEnded?.();
    };
    this.activeSoundboardSource = src;
    src.start(0);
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

  async listInputDevices(): Promise<AudioDeviceOption[]> {
    if (!navigator.mediaDevices?.enumerateDevices) return [];
    let devices = await navigator.mediaDevices.enumerateDevices();
    const hasLabels = devices.some((d) => d.kind === 'audioinput' && d.label.trim().length > 0);
    if (!hasLabels && navigator.mediaDevices.getUserMedia) {
      try {
        const tmp = await navigator.mediaDevices.getUserMedia({ audio: true });
        tmp.getTracks().forEach((t) => t.stop());
        devices = await navigator.mediaDevices.enumerateDevices();
      } catch {
        // ignore
      }
    }
    return devices
      .filter((d) => d.kind === 'audioinput')
      .map((d, idx) => ({
        deviceId: d.deviceId,
        label: d.label || `Microphone ${idx + 1}`,
        kind: 'audioinput' as const,
      }));
  }

  destroy() {
    this.stopLive();
    this.stopSoundboard();
    if (this.vbSocket) {
      try {
        this.vbSocket.close();
      } catch {
        // ignore
      }
      this.vbSocket = null;
    }
    if (this.ctx) {
      this.ctx.close().catch(() => {});
      this.ctx = null;
    }
  }
}
