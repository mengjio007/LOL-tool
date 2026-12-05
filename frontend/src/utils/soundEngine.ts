// Synthesized Web Audio API sound effects for live in-game highlights & funny alerts (zero external assets)

let sharedCtx: AudioContext | null = null;

function getAudioContext(): AudioContext | null {
  if (typeof window === 'undefined') return null;
  const Ctor = window.AudioContext || (window as unknown as { webkitAudioContext?: typeof AudioContext }).webkitAudioContext;
  if (!Ctor) return null;
  if (!sharedCtx) {
    sharedCtx = new Ctor();
  }
  if (sharedCtx.state === 'suspended') {
    sharedCtx.resume().catch(() => {});
  }
  return sharedCtx;
}

function playTone(
  ctx: AudioContext,
  freq: number,
  startOffset: number,
  duration: number,
  gainValue: number,
  type: OscillatorType = 'triangle'
) {
  const now = ctx.currentTime + startOffset;
  const osc = ctx.createOscillator();
  const gain = ctx.createGain();
  osc.type = type;
  osc.frequency.setValueAtTime(freq, now);

  gain.gain.setValueAtTime(0.0001, now);
  gain.gain.exponentialRampToValueAtTime(Math.max(0.001, gainValue), now + 0.02);
  gain.gain.exponentialRampToValueAtTime(0.0001, now + duration);

  osc.connect(gain);
  gain.connect(ctx.destination);
  osc.start(now);
  osc.stop(now + duration + 0.02);
}

export function playGameEventSound(eventType: string, volumePercent = 70) {
  const ctx = getAudioContext();
  if (!ctx) return;
  const vol = Math.max(0.05, Math.min(1, volumePercent / 100)) * 0.25;

  switch (eventType) {
    case 'first_blood':
      playTone(ctx, 523.25, 0, 0.14, vol, 'triangle');
      playTone(ctx, 659.25, 0.11, 0.16, vol, 'triangle');
      playTone(ctx, 783.99, 0.22, 0.30, vol, 'triangle');
      break;
    case 'triple_kill':
      playTone(ctx, 523.25, 0, 0.12, vol, 'sawtooth');
      playTone(ctx, 659.25, 0.10, 0.12, vol, 'sawtooth');
      playTone(ctx, 783.99, 0.20, 0.14, vol, 'sawtooth');
      playTone(ctx, 1046.5, 0.32, 0.35, vol, 'triangle');
      break;
    case 'quadra_kill':
    case 'penta_kill':
      [523.25, 659.25, 783.99, 1046.5, 1318.5].forEach((f, i) => {
        playTone(ctx, f, i * 0.09, i === 4 ? 0.55 : 0.16, vol, i === 4 ? 'triangle' : 'sawtooth');
      });
      break;
    case 'objective_steal':
      playTone(ctx, 440, 0, 0.12, vol, 'triangle');
      playTone(ctx, 880, 0.10, 0.35, vol, 'triangle');
      break;
    case 'death_streak':
      // Playful descending "wah-wah-wah" reminder
      playTone(ctx, 311.13, 0, 0.22, vol, 'sawtooth');
      playTone(ctx, 293.66, 0.24, 0.22, vol, 'sawtooth');
      playTone(ctx, 277.18, 0.48, 0.22, vol, 'sawtooth');
      playTone(ctx, 261.63, 0.72, 0.48, vol, 'sawtooth');
      break;
    default:
      playTone(ctx, 659.25, 0, 0.18, vol, 'sine');
      break;
  }
}

// Apple Messages-style crisp, warm dual-note incoming chat chime
export function playChatNotificationSound(volumePercent = 75) {
  const ctx = getAudioContext();
  if (!ctx) return;
  const vol = Math.max(0.05, Math.min(1, volumePercent / 100)) * 0.22;
  // Soft two-step glass chime (A5 -> E6) with subtle harmonic shimmer
  playTone(ctx, 880.0, 0, 0.14, vol, 'sine');
  playTone(ctx, 1318.51, 0.085, 0.24, vol * 0.9, 'sine');
  playTone(ctx, 1760.0, 0.085, 0.16, vol * 0.25, 'triangle');
}
