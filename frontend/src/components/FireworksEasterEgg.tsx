import { useEffect, useRef } from 'react';
import { Sparkles, X } from 'lucide-react';
import type { Language } from '../i18n/translations';
import { playGameEventSound } from '../utils/soundEngine';

interface FireworksEasterEggProps {
  isOpen: boolean;
  lang: Language;
  onClose: () => void;
}

interface Particle {
  x: number;
  y: number;
  vx: number;
  vy: number;
  alpha: number;
  decay: number;
  color: string;
  size: number;
  gravity: number;
}

interface Rocket {
  x: number;
  y: number;
  vx: number;
  vy: number;
  targetY: number;
  color: string;
}

const PALETTE = [
  '#38bdf8', // Sky
  '#0a84ff', // Apple Blue
  '#ffd60a', // Gold
  '#ff375f', // Rose
  '#30d158', // Emerald
  '#bf5af2', // Violet
  '#ff9f0a', // Amber
  '#64d2ff', // Ice
];

export function FireworksEasterEgg({ isOpen, lang, onClose }: FireworksEasterEggProps) {
  const isEn = lang === 'en';
  const canvasRef = useRef<HTMLCanvasElement>(null);

  useEffect(() => {
    if (!isOpen) return;
    playGameEventSound('penta_kill', 65);

    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape') {
        e.stopPropagation();
        onClose();
      }
    };
    window.addEventListener('keydown', onKey, true);
    return () => window.removeEventListener('keydown', onKey, true);
  }, [isOpen, onClose]);

  useEffect(() => {
    if (!isOpen) return;
    const canvas = canvasRef.current;
    if (!canvas) return;
    const ctx = canvas.getContext('2d');
    if (!ctx) return;

    let rafId = 0;
    const dpr = Math.min(window.devicePixelRatio || 1, 2);

    const resize = () => {
      canvas.width = window.innerWidth * dpr;
      canvas.height = window.innerHeight * dpr;
      canvas.style.width = `${window.innerWidth}px`;
      canvas.style.height = `${window.innerHeight}px`;
      ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
    };
    resize();
    window.addEventListener('resize', resize);

    const rockets: Rocket[] = [];
    const particles: Particle[] = [];

    const burst = (x: number, y: number, primaryColor: string) => {
      const count = 58 + Math.floor(Math.random() * 28);
      const secondaryColor = PALETTE[Math.floor(Math.random() * PALETTE.length)];
      for (let i = 0; i < count; i++) {
        const angle = (Math.PI * 2 * i) / count + (Math.random() - 0.5) * 0.14;
        const speed = 1.8 + Math.random() * 5.8;
        particles.push({
          x,
          y,
          vx: Math.cos(angle) * speed,
          vy: Math.sin(angle) * speed,
          alpha: 1,
          decay: 0.011 + Math.random() * 0.012,
          color: i % 3 === 0 ? secondaryColor : primaryColor,
          size: 1.8 + Math.random() * 2.2,
          gravity: 0.055 + Math.random() * 0.025,
        });
      }
      // Inner sparkle ring
      for (let i = 0; i < 16; i++) {
        const angle = (Math.PI * 2 * i) / 16;
        particles.push({
          x,
          y,
          vx: Math.cos(angle) * 2.2,
          vy: Math.sin(angle) * 2.2,
          alpha: 1,
          decay: 0.022,
          color: '#ffffff',
          size: 1.5,
          gravity: 0.03,
        });
      }
    };

    const launchRocket = (targetX?: number, targetY?: number) => {
      const w = window.innerWidth;
      const h = window.innerHeight;
      const x = targetX ?? w * (0.15 + Math.random() * 0.7);
      const ty = targetY ?? h * (0.14 + Math.random() * 0.36);
      const startX = targetX !== undefined ? targetX + (Math.random() - 0.5) * 60 : x + (Math.random() - 0.5) * 120;
      const dx = x - startX;
      const dy = ty - h;
      const frames = 26 + Math.random() * 12;
      rockets.push({
        x: startX,
        y: h + 8,
        vx: dx / frames,
        vy: dy / frames,
        targetY: ty,
        color: PALETTE[Math.floor(Math.random() * PALETTE.length)],
      });
    };

    // Initial celebratory salvo!
    launchRocket(window.innerWidth * 0.28, window.innerHeight * 0.28);
    launchRocket(window.innerWidth * 0.5, window.innerHeight * 0.22);
    launchRocket(window.innerWidth * 0.72, window.innerHeight * 0.28);

    const autoTimer = window.setInterval(() => {
      launchRocket();
      if (Math.random() > 0.45) launchRocket();
    }, 620);

    const handleClick = (e: MouseEvent) => {
      launchRocket(e.clientX, Math.min(e.clientY, window.innerHeight * 0.72));
    };
    canvas.addEventListener('click', handleClick);

    const tick = () => {
      const w = window.innerWidth;
      const h = window.innerHeight;
      ctx.globalCompositeOperation = 'source-over';
      ctx.fillStyle = 'rgba(7, 9, 15, 0.22)';
      ctx.fillRect(0, 0, w, h);

      ctx.globalCompositeOperation = 'lighter';

      // Update rockets
      for (let i = rockets.length - 1; i >= 0; i--) {
        const r = rockets[i];
        r.x += r.vx;
        r.y += r.vy;

        ctx.beginPath();
        ctx.arc(r.x, r.y, 2.6, 0, Math.PI * 2);
        ctx.fillStyle = '#ffffff';
        ctx.fill();

        ctx.beginPath();
        ctx.moveTo(r.x, r.y);
        ctx.lineTo(r.x - r.vx * 2.5, r.y - r.vy * 2.5);
        ctx.strokeStyle = r.color;
        ctx.lineWidth = 2;
        ctx.stroke();

        if (r.y <= r.targetY) {
          burst(r.x, r.y, r.color);
          rockets.splice(i, 1);
        }
      }

      // Update particles
      for (let i = particles.length - 1; i >= 0; i--) {
        const p = particles[i];
        p.vx *= 0.985;
        p.vy = p.vy * 0.985 + p.gravity;
        p.x += p.vx;
        p.y += p.vy;
        p.alpha -= p.decay;

        if (p.alpha <= 0.02) {
          particles.splice(i, 1);
          continue;
        }

        ctx.save();
        ctx.globalAlpha = Math.max(0, p.alpha);
        ctx.beginPath();
        ctx.arc(p.x, p.y, p.size, 0, Math.PI * 2);
        ctx.fillStyle = p.color;
        ctx.fill();
        ctx.restore();
      }

      rafId = requestAnimationFrame(tick);
    };
    rafId = requestAnimationFrame(tick);

    return () => {
      cancelAnimationFrame(rafId);
      clearInterval(autoTimer);
      window.removeEventListener('resize', resize);
      canvas.removeEventListener('click', handleClick);
    };
  }, [isOpen]);

  if (!isOpen) return null;

  return (
    <div className="fixed inset-0 z-[10010] bg-[#07090f]/85 backdrop-blur-sm animate-in fade-in duration-200 select-none">
      <canvas ref={canvasRef} className="block w-full h-full cursor-crosshair" />

      {/* Center Celebratory Glass Card */}
      <div className="pointer-events-none fixed inset-0 flex flex-col items-center justify-center p-6">
        <div className="pointer-events-auto px-7 py-5 rounded-3xl bg-black/45 border border-white/15 backdrop-blur-xl shadow-2xl text-center space-y-2.5 max-w-md animate-in zoom-in-95 duration-300">
          <div className="w-11 h-11 rounded-2xl bg-gradient-to-br from-amber-400/25 to-rose-500/25 border border-amber-300/35 text-amber-300 flex items-center justify-center mx-auto">
            <Sparkles className="w-5 h-5" />
          </div>
          <div className="text-lg font-bold tracking-tight bg-gradient-to-r from-amber-200 via-white to-sky-300 bg-clip-text text-transparent">
            {isEn ? 'Secret Unlocked · GLHF!' : '隐藏彩蛋解锁 · 把把五杀连胜！'}
          </div>
          <p className="text-xs text-slate-300 leading-relaxed">
            {isEn
              ? 'Click anywhere in the sky to launch more fireworks. Wish you smooth games and zero tilt!'
              : '点击夜空任意位置都能手动放礼花 ✨ 祝你把把顺手本命、队友全员通天代！'}
          </p>
          <div className="pt-1.5">
            <button
              onClick={onClose}
              className="inline-flex items-center gap-1.5 px-4 py-1.5 rounded-full bg-white/10 hover:bg-white/20 border border-white/15 text-xs font-medium text-white transition-colors cursor-pointer"
            >
              <X className="w-3.5 h-3.5" />
              <span>{isEn ? 'Close (Esc)' : '收起礼花 (Esc)'}</span>
            </button>
          </div>
        </div>
      </div>
    </div>
  );
}
