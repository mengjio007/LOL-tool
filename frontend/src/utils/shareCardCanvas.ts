import type { MatchAnalysisResult, PlayerAnalysis } from '../services/wailsBridge';
import type { Language } from '../i18n/translations';

function drawRoundedRect(
  ctx: CanvasRenderingContext2D,
  x: number,
  y: number,
  w: number,
  h: number,
  r: number
) {
  ctx.beginPath();
  ctx.moveTo(x + r, y);
  ctx.arcTo(x + w, y, x + w, y + h, r);
  ctx.arcTo(x + w, y + h, x, y + h, r);
  ctx.arcTo(x, y + h, x, y, r);
  ctx.arcTo(x, y, x + w, y, r);
  ctx.closePath();
}

function getTierPalette(tier: string): { bg: string; fg: string; label: string } {
  switch (tier) {
    case 's_plus':
      return { bg: 'rgba(245, 158, 11, 0.22)', fg: '#fcd34d', label: 'S+' };
    case 's':
    case 'top':
      return { bg: 'rgba(48, 209, 88, 0.20)', fg: '#6ee7b7', label: 'S' };
    case 'a':
    case 'mid':
      return { bg: 'rgba(10, 132, 255, 0.20)', fg: '#7dd3fc', label: 'A' };
    case 'b':
      return { bg: 'rgba(148, 163, 184, 0.20)', fg: '#cbd5e1', label: 'B' };
    case 'c':
    case 'bottom':
      return { bg: 'rgba(249, 115, 22, 0.22)', fg: '#fdba74', label: 'C' };
    default:
      return { bg: 'rgba(255, 69, 58, 0.24)', fg: '#fda4af', label: 'D' };
  }
}

function drawPlayerRow(
  ctx: CanvasRenderingContext2D,
  p: PlayerAnalysis,
  x: number,
  y: number,
  w: number,
  isEn: boolean
) {
  const h = 64;
  drawRoundedRect(ctx, x, y, w, h, 12);
  ctx.fillStyle = '#242830';
  ctx.fill();
  ctx.strokeStyle = 'rgba(255, 255, 255, 0.08)';
  ctx.lineWidth = 1;
  ctx.stroke();

  const pal = getTierPalette(p.horseTier);
  // Tier Pill
  drawRoundedRect(ctx, x + 12, y + 14, 42, 36, 9);
  ctx.fillStyle = pal.bg;
  ctx.fill();
  ctx.fillStyle = pal.fg;
  ctx.font = '700 15px -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif';
  ctx.textAlign = 'center';
  ctx.textBaseline = 'middle';
  ctx.fillText(pal.label, x + 33, y + 32);

  // Name + Premade
  ctx.textAlign = 'left';
  ctx.textBaseline = 'top';
  const cleanName = (p.summonerName || (isEn ? 'Unknown' : '未知玩家')).split('#')[0];
  ctx.fillStyle = '#f8fafc';
  ctx.font = '600 14px -apple-system, BlinkMacSystemFont, "Segoe UI", "Microsoft YaHei", sans-serif';
  const displayName = cleanName.length > 14 ? cleanName.slice(0, 14) + '…' : cleanName;
  ctx.fillText(displayName, x + 66, y + 13);

  // Subtitle: HorseName + Premade + Streak
  const subParts: string[] = [];
  if (p.horseName) subParts.push(p.horseName);
  if (p.premadeGroup && (p.premadeSize ?? 0) >= 2) {
    subParts.push(isEn ? `Squad ${p.premadeGroup}` : `车队${p.premadeGroup}`);
  }
  if ((p.streak ?? 0) >= 3) {
    subParts.push(isEn ? `${p.streak}W Streak` : `${p.streak}连胜`);
  } else if (p.isTilted || (p.streak ?? 0) <= -3) {
    subParts.push(isEn ? 'Tilted' : '连败红温');
  }
  ctx.fillStyle = '#94a3b8';
  ctx.font = '400 11px -apple-system, BlinkMacSystemFont, "Segoe UI", "Microsoft YaHei", sans-serif';
  ctx.fillText(subParts.join(' · '), x + 66, y + 36);

  // Right metrics: WinRate + KDA + Score
  ctx.textAlign = 'right';
  const wr = `${(p.winRate ?? 0).toFixed(0)}%`;
  ctx.fillStyle = (p.winRate ?? 0) >= 55 ? '#6ee7b7' : (p.winRate ?? 0) <= 40 ? '#fda4af' : '#e2e8f0';
  ctx.font = '700 14px "JetBrains Mono", Consolas, monospace';
  ctx.fillText(wr, x + w - 14, y + 13);

  ctx.fillStyle = '#94a3b8';
  ctx.font = '500 11px "JetBrains Mono", Consolas, monospace';
  ctx.fillText(
    `KDA ${(p.kda ?? 0).toFixed(1)} · ${p.score ?? 500}`,
    x + w - 14,
    y + 36
  );
}

export async function generateAndCopyShareCard(
  analysis: MatchAnalysisResult,
  lang: Language,
  appVersion: string
): Promise<'copied' | 'downloaded'> {
  const isEn = lang === 'en';
  const hasRed = analysis.redTeam.length > 0;
  const maxRows = Math.max(analysis.blueTeam.length, analysis.redTeam.length, 1);

  const width = hasRed ? 820 : 440;
  const headerH = 74;
  const colHeaderH = 26;
  const rowH = 74;
  const footerH = 40;
  const height = headerH + colHeaderH + maxRows * rowH + footerH + 16;

  const dpr = 2;
  const canvas = document.createElement('canvas');
  canvas.width = width * dpr;
  canvas.height = height * dpr;
  const ctx = canvas.getContext('2d');
  if (!ctx) throw new Error('Canvas unavailable');
  ctx.scale(dpr, dpr);

  // Background
  ctx.fillStyle = '#16191e';
  ctx.fillRect(0, 0, width, height);

  // Outer card frame
  drawRoundedRect(ctx, 12, 12, width - 24, height - 24, 18);
  ctx.fillStyle = '#1c1f24';
  ctx.fill();
  ctx.strokeStyle = 'rgba(255, 255, 255, 0.09)';
  ctx.lineWidth = 1;
  ctx.stroke();

  // Header
  ctx.fillStyle = '#f8fafc';
  ctx.font = '700 18px -apple-system, BlinkMacSystemFont, "Segoe UI", "Microsoft YaHei", sans-serif';
  ctx.textAlign = 'left';
  ctx.textBaseline = 'top';
  ctx.fillText(isEn ? 'LOL Assistant · Match Radar' : 'LOL 智能助手 · 对局战力雷达', 32, 30);

  ctx.fillStyle = '#64748b';
  ctx.font = '500 11px "JetBrains Mono", Consolas, monospace';
  ctx.textAlign = 'right';
  const dateStr = new Date().toLocaleString(isEn ? 'en-US' : 'zh-CN', { hour12: false });
  ctx.fillText(`${analysis.phase || 'Match'} · ${dateStr}`, width - 32, 35);

  // Team Columns
  const colW = hasRed ? (width - 64 - 16) / 2 : width - 64;
  const topY = headerH + 8;

  // Blue Team Header
  ctx.textAlign = 'left';
  ctx.fillStyle = '#38bdf8';
  ctx.font = '700 12px -apple-system, BlinkMacSystemFont, "Segoe UI", "Microsoft YaHei", sans-serif';
  ctx.fillText(isEn ? `Allies (${analysis.blueTeam.length})` : `我方阵营 (${analysis.blueTeam.length})`, 32, topY);

  analysis.blueTeam.forEach((p, idx) => {
    drawPlayerRow(ctx, p, 32, topY + colHeaderH + idx * rowH, colW, isEn);
  });

  // Red Team Header & Rows
  if (hasRed) {
    const rightX = 32 + colW + 16;
    ctx.textAlign = 'left';
    ctx.fillStyle = '#fb7185';
    ctx.font = '700 12px -apple-system, BlinkMacSystemFont, "Segoe UI", "Microsoft YaHei", sans-serif';
    ctx.fillText(isEn ? `Enemies (${analysis.redTeam.length})` : `敌方阵营 (${analysis.redTeam.length})`, rightX, topY);

    analysis.redTeam.forEach((p, idx) => {
      drawPlayerRow(ctx, p, rightX, topY + colHeaderH + idx * rowH, colW, isEn);
    });
  }

  // Footer Watermark
  ctx.textAlign = 'center';
  ctx.fillStyle = '#64748b';
  ctx.font = '500 11px "JetBrains Mono", Consolas, monospace';
  ctx.fillText(`LOL-tool ${appVersion} · Zero-Injection Desktop Companion`, width / 2, height - 34);

  const blob = await new Promise<Blob | null>((resolve) => canvas.toBlob(resolve, 'image/png'));
  if (!blob) throw new Error('Failed to render PNG');

  try {
    if (navigator.clipboard && typeof ClipboardItem !== 'undefined') {
      await navigator.clipboard.write([new ClipboardItem({ 'image/png': blob })]);
      return 'copied';
    }
  } catch {
    // Fallback to download
  }

  const url = URL.createObjectURL(blob);
  const a = document.createElement('a');
  a.href = url;
  a.download = `lol-radar-${Date.now()}.png`;
  document.body.appendChild(a);
  a.click();
  document.body.removeChild(a);
  setTimeout(() => URL.revokeObjectURL(url), 1000);
  return 'downloaded';
}
