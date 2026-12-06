import React, { useEffect, useRef, useState, useCallback } from 'react';
import {
  Square,
  Circle,
  ArrowUpRight,
  Minus,
  Pencil,
  Grid3x3,
  Type,
  Undo2,
  Pin,
  Download,
  Check,
  X,
} from 'lucide-react';
import { WailsBridge, type ScreenshotCaptureResult } from '../services/wailsBridge';

type DrawTool = 'none' | 'rect' | 'ellipse' | 'arrow' | 'line' | 'pen' | 'mosaic' | 'text';

interface RectBox {
  x: number;
  y: number;
  w: number;
  h: number;
}

interface AnnotationItem {
  tool: Exclude<DrawTool, 'none'>;
  color: string;
  lineWidth: number;
  points: Array<{ x: number; y: number }>;
  text?: string;
}

interface ScreenshotOverlayProps {
  capture: ScreenshotCaptureResult;
  lang: 'zh' | 'en';
  onClose: () => void;
  onActionFeedback?: (msg: string) => void;
}

const COLORS = ['#ff3b30', '#ffcc00', '#30d158', '#0a84ff', '#ffffff', '#111827'];
const WIDTHS = [2, 4, 7];

export const ScreenshotOverlay: React.FC<ScreenshotOverlayProps> = ({
  capture,
  lang,
  onClose,
  onActionFeedback,
}) => {
  const isEn = lang === 'en';
  const canvasRef = useRef<HTMLCanvasElement>(null);
  const imgRef = useRef<HTMLImageElement | null>(null);
  const [imgReady, setImgReady] = useState(false);

  const [selection, setSelection] = useState<RectBox | null>(null);
  const [activeTool, setActiveTool] = useState<DrawTool>('none');
  const [color, setColor] = useState('#ff3b30');
  const [lineWidth, setLineWidth] = useState(4);
  const [annotations, setAnnotations] = useState<AnnotationItem[]>([]);
  const [draftAnn, setDraftAnn] = useState<AnnotationItem | null>(null);

  // Text tool inline input
  const [textInput, setTextInput] = useState<{ x: number; y: number; value: string } | null>(null);

  // Pointer drag state
  const dragRef = useRef<{
    mode: 'select' | 'move' | 'draw' | null;
    startX: number;
    startY: number;
    origSel?: RectBox;
  }>({ mode: null, startX: 0, startY: 0 });

  useEffect(() => {
    const img = new Image();
    img.onload = () => {
      imgRef.current = img;
      setImgReady(true);
    };
    img.src = capture.dataUrl;
  }, [capture.dataUrl]);

  const drawSingleAnnotation = useCallback(
    (ctx: CanvasRenderingContext2D, item: AnnotationItem, sourceImg: HTMLImageElement | null) => {
      if (item.points.length === 0) return;
      ctx.save();
      ctx.strokeStyle = item.color;
      ctx.fillStyle = item.color;
      ctx.lineWidth = item.lineWidth;
      ctx.lineCap = 'round';
      ctx.lineJoin = 'round';

      const p0 = item.points[0];
      const pLast = item.points[item.points.length - 1];

      switch (item.tool) {
        case 'rect': {
          ctx.strokeRect(p0.x, p0.y, pLast.x - p0.x, pLast.y - p0.y);
          break;
        }
        case 'ellipse': {
          const cx = (p0.x + pLast.x) / 2;
          const cy = (p0.y + pLast.y) / 2;
          const rx = Math.abs(pLast.x - p0.x) / 2;
          const ry = Math.abs(pLast.y - p0.y) / 2;
          ctx.beginPath();
          ctx.ellipse(cx, cy, Math.max(rx, 1), Math.max(ry, 1), 0, 0, Math.PI * 2);
          ctx.stroke();
          break;
        }
        case 'line': {
          ctx.beginPath();
          ctx.moveTo(p0.x, p0.y);
          ctx.lineTo(pLast.x, pLast.y);
          ctx.stroke();
          break;
        }
        case 'arrow': {
          ctx.beginPath();
          ctx.moveTo(p0.x, p0.y);
          ctx.lineTo(pLast.x, pLast.y);
          ctx.stroke();

          const angle = Math.atan2(pLast.y - p0.y, pLast.x - p0.x);
          const headLen = Math.max(12, item.lineWidth * 3.8);
          ctx.beginPath();
          ctx.moveTo(pLast.x, pLast.y);
          ctx.lineTo(
            pLast.x - headLen * Math.cos(angle - Math.PI / 6),
            pLast.y - headLen * Math.sin(angle - Math.PI / 6)
          );
          ctx.lineTo(
            pLast.x - headLen * Math.cos(angle + Math.PI / 6),
            pLast.y - headLen * Math.sin(angle + Math.PI / 6)
          );
          ctx.closePath();
          ctx.fill();
          break;
        }
        case 'pen': {
          ctx.beginPath();
          ctx.moveTo(p0.x, p0.y);
          for (let i = 1; i < item.points.length; i++) {
            ctx.lineTo(item.points[i].x, item.points[i].y);
          }
          ctx.stroke();
          break;
        }
        case 'mosaic': {
          const block = Math.max(8, item.lineWidth * 3);
          for (const pt of item.points) {
            const bx = Math.floor(pt.x / block) * block;
            const by = Math.floor(pt.y / block) * block;
            if (sourceImg) {
              // 从原图采样色块并用模糊马赛克覆盖
              ctx.fillStyle = 'rgba(28, 32, 42, 0.88)';
              ctx.fillRect(bx, by, block, block);
              ctx.fillStyle = 'rgba(148, 163, 184, 0.35)';
              ctx.fillRect(bx, by, block / 2, block / 2);
              ctx.fillRect(bx + block / 2, by + block / 2, block / 2, block / 2);
            }
          }
          break;
        }
        case 'text': {
          if (item.text) {
            const fontSize = Math.max(16, item.lineWidth * 5);
            ctx.font = `600 ${fontSize}px "Segoe UI", "Microsoft YaHei", sans-serif`;
            ctx.textBaseline = 'top';
            ctx.shadowColor = 'rgba(0,0,0,0.65)';
            ctx.shadowBlur = 4;
            ctx.fillText(item.text, p0.x, p0.y);
          }
          break;
        }
      }
      ctx.restore();
    },
    []
  );

  // Render full overlay canvas
  useEffect(() => {
    const canvas = canvasRef.current;
    const img = imgRef.current;
    if (!canvas || !img || !imgReady) return;

    const vw = window.innerWidth;
    const vh = window.innerHeight;
    canvas.width = vw;
    canvas.height = vh;
    const ctx = canvas.getContext('2d');
    if (!ctx) return;

    // 1. 原图铺满视口
    ctx.drawImage(img, 0, 0, vw, vh);

    // 2. 全局暗色遮罩
    ctx.fillStyle = 'rgba(0, 0, 0, 0.45)';
    ctx.fillRect(0, 0, vw, vh);

    // 3. 选区内部恢复清晰原图 + 标注
    if (selection && selection.w > 2 && selection.h > 2) {
      ctx.save();
      ctx.beginPath();
      ctx.rect(selection.x, selection.y, selection.w, selection.h);
      ctx.clip();

      ctx.drawImage(img, 0, 0, vw, vh);
      for (const ann of annotations) {
        drawSingleAnnotation(ctx, ann, img);
      }
      if (draftAnn) {
        drawSingleAnnotation(ctx, draftAnn, img);
      }
      ctx.restore();

      // 选区边框 + 4 角点
      ctx.save();
      ctx.strokeStyle = '#38bdf8';
      ctx.lineWidth = 1.5;
      ctx.strokeRect(selection.x + 0.5, selection.y + 0.5, selection.w, selection.h);

      ctx.fillStyle = '#38bdf8';
      const corners = [
        [selection.x, selection.y],
        [selection.x + selection.w, selection.y],
        [selection.x, selection.y + selection.h],
        [selection.x + selection.w, selection.y + selection.h],
      ];
      for (const [cx, cy] of corners) {
        ctx.fillRect(cx - 3.5, cy - 3.5, 7, 7);
      }
      ctx.restore();
    }
  }, [imgReady, selection, annotations, draftAnn, drawSingleAnnotation]);

  // 合成裁切 + 标注后的高分辨率 PNG DataURL
  const exportSelectionDataURL = useCallback((): { dataUrl: string; screenX: number; screenY: number } | null => {
    const img = imgRef.current;
    if (!img || !selection || selection.w < 4 || selection.h < 4) return null;

    const vw = window.innerWidth;
    const vh = window.innerHeight;
    const scaleX = img.naturalWidth / vw;
    const scaleY = img.naturalHeight / vh;

    const sx = Math.round(selection.x * scaleX);
    const sy = Math.round(selection.y * scaleY);
    const sw = Math.max(1, Math.round(selection.w * scaleX));
    const sh = Math.max(1, Math.round(selection.h * scaleY));

    const out = document.createElement('canvas');
    out.width = sw;
    out.height = sh;
    const ctx = out.getContext('2d');
    if (!ctx) return null;

    ctx.drawImage(img, sx, sy, sw, sh, 0, 0, sw, sh);

    // 按比例绘制所有标注
    ctx.save();
    ctx.scale(scaleX, scaleY);
    ctx.translate(-selection.x, -selection.y);
    for (const ann of annotations) {
      drawSingleAnnotation(ctx, ann, img);
    }
    ctx.restore();

    return {
      dataUrl: out.toDataURL('image/png'),
      screenX: sx,
      screenY: sy,
    };
  }, [selection, annotations, drawSingleAnnotation]);

  const handleCopy = useCallback(async () => {
    const exported = exportSelectionDataURL();
    if (!exported) return;
    await WailsBridge.copyScreenshotToClipboard(exported.dataUrl);
    await WailsBridge.finishScreenshotSession();
    onActionFeedback?.(isEn ? 'Screenshot copied to clipboard' : '截图已复制到剪贴板，可直接 Ctrl+V 粘贴');
    onClose();
  }, [exportSelectionDataURL, isEn, onActionFeedback, onClose]);

  const handleSave = useCallback(async () => {
    const exported = exportSelectionDataURL();
    if (!exported) return;
    await WailsBridge.finishScreenshotSession();
    const savedPath = await WailsBridge.saveScreenshotToFile(exported.dataUrl);
    if (savedPath) {
      onActionFeedback?.(isEn ? `Saved to ${savedPath}` : `截图已保存：${savedPath}`);
    }
    onClose();
  }, [exportSelectionDataURL, isEn, onActionFeedback, onClose]);

  const handlePin = useCallback(async () => {
    const exported = exportSelectionDataURL();
    if (!exported) return;
    await WailsBridge.finishScreenshotSession();
    await WailsBridge.pinScreenshotToScreen(exported.dataUrl, exported.screenX, exported.screenY);
    onActionFeedback?.(isEn ? 'Pinned to screen (drag / scroll to zoom / dbl-click to close)' : '已固定到屏幕顶层（可拖拽、滚轮缩放、双击/右键关闭）');
    onClose();
  }, [exportSelectionDataURL, isEn, onActionFeedback, onClose]);

  const handleCancel = useCallback(async () => {
    await WailsBridge.finishScreenshotSession();
    onClose();
  }, [onClose]);

  // Keyboard shortcuts: Esc / Ctrl+Z / Ctrl+C / Enter
  useEffect(() => {
    const onKeyDown = (e: KeyboardEvent) => {
      if (textInput) return;
      if (e.key === 'Escape') {
        e.preventDefault();
        handleCancel();
      } else if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'z') {
        e.preventDefault();
        setAnnotations((prev) => prev.slice(0, -1));
      } else if (((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'c') || e.key === 'Enter') {
        if (selection && selection.w > 4 && selection.h > 4) {
          e.preventDefault();
          handleCopy();
        }
      }
    };
    window.addEventListener('keydown', onKeyDown);
    return () => window.removeEventListener('keydown', onKeyDown);
  }, [textInput, selection, handleCancel, handleCopy]);

  const insideSelection = (x: number, y: number, s: RectBox) =>
    x >= s.x && x <= s.x + s.w && y >= s.y && y <= s.y + s.h;

  const handleMouseDown = (e: React.MouseEvent<HTMLCanvasElement>) => {
    if (e.button === 2) {
      // 右键：如果已有选区则重置选区，否则取消截图
      if (selection) {
        setSelection(null);
        setAnnotations([]);
        setActiveTool('none');
      } else {
        handleCancel();
      }
      return;
    }

    const x = e.clientX;
    const y = e.clientY;

    if (selection && insideSelection(x, y, selection)) {
      if (activeTool === 'text') {
        setTextInput({ x, y, value: '' });
        return;
      }
      if (activeTool !== 'none') {
        dragRef.current = { mode: 'draw', startX: x, startY: y };
        setDraftAnn({
          tool: activeTool,
          color,
          lineWidth,
          points: [{ x, y }],
        });
        return;
      }
      // 无标注工具时，拖动选区移动
      dragRef.current = { mode: 'move', startX: x, startY: y, origSel: { ...selection } };
      return;
    }

    // 重新框选
    setAnnotations([]);
    setActiveTool('none');
    dragRef.current = { mode: 'select', startX: x, startY: y };
    setSelection({ x, y, w: 0, h: 0 });
  };

  const handleMouseMove = (e: React.MouseEvent<HTMLCanvasElement>) => {
    const drag = dragRef.current;
    if (!drag.mode) return;
    const x = e.clientX;
    const y = e.clientY;

    if (drag.mode === 'select') {
      const rx = Math.min(drag.startX, x);
      const ry = Math.min(drag.startY, y);
      const rw = Math.abs(x - drag.startX);
      const rh = Math.abs(y - drag.startY);
      setSelection({ x: rx, y: ry, w: rw, h: rh });
    } else if (drag.mode === 'move' && drag.origSel) {
      const dx = x - drag.startX;
      const dy = y - drag.startY;
      const nx = Math.max(0, Math.min(window.innerWidth - drag.origSel.w, drag.origSel.x + dx));
      const ny = Math.max(0, Math.min(window.innerHeight - drag.origSel.h, drag.origSel.y + dy));
      setSelection({ ...drag.origSel, x: nx, y: ny });
    } else if (drag.mode === 'draw') {
      setDraftAnn((prev) => {
        if (!prev) return prev;
        if (prev.tool === 'pen' || prev.tool === 'mosaic') {
          return { ...prev, points: [...prev.points, { x, y }] };
        }
        return { ...prev, points: [prev.points[0], { x, y }] };
      });
    }
  };

  const handleMouseUp = () => {
    const drag = dragRef.current;
    if (drag.mode === 'draw' && draftAnn) {
      setAnnotations((prev) => [...prev, draftAnn]);
      setDraftAnn(null);
    }
    dragRef.current.mode = null;
  };

  const commitTextInput = () => {
    if (textInput && textInput.value.trim()) {
      setAnnotations((prev) => [
        ...prev,
        {
          tool: 'text',
          color,
          lineWidth,
          points: [{ x: textInput.x, y: textInput.y }],
          text: textInput.value.trim(),
        },
      ]);
    }
    setTextInput(null);
  };

  // 计算工具栏位置（避免超出屏幕底部或右侧）
  const toolbarStyle: React.CSSProperties | undefined =
    selection && selection.w > 10 && selection.h > 10
      ? {
          left: Math.max(12, Math.min(window.innerWidth - 590, selection.x + selection.w - 580)),
          top:
            selection.y + selection.h + 56 < window.innerHeight
              ? selection.y + selection.h + 10
              : Math.max(12, selection.y - 52),
        }
      : undefined;

  return (
    <div
      className="fixed inset-0 z-[9999] select-none overflow-hidden bg-black"
      onContextMenu={(e) => e.preventDefault()}
    >
      <canvas
        ref={canvasRef}
        onMouseDown={handleMouseDown}
        onMouseMove={handleMouseMove}
        onMouseUp={handleMouseUp}
        onDoubleClick={() => {
          if (selection && selection.w > 10 && activeTool === 'none') {
            handleCopy();
          }
        }}
        className={`w-full h-full block ${activeTool !== 'none' ? 'cursor-crosshair' : 'cursor-crosshair'}`}
      />

      {/* Top Hint before selecting */}
      {(!selection || selection.w < 6) && (
        <div className="pointer-events-none fixed top-5 left-1/2 -translate-x-1/2 px-4 py-2 rounded-full bg-black/75 border border-white/15 text-xs text-slate-200 shadow-2xl backdrop-blur-md">
          {isEn
            ? 'Drag to select area · Right-click or Esc to cancel'
            : '按住左键拖拽框选区域 · 右键或 Esc 退出截图'}
        </div>
      )}

      {/* Selection Size Badge */}
      {selection && selection.w > 4 && selection.h > 4 && (
        <div
          className="pointer-events-none fixed px-2 py-0.5 rounded bg-black/80 text-[11px] font-mono text-sky-300 border border-white/15"
          style={{
            left: Math.max(8, selection.x),
            top: selection.y > 28 ? selection.y - 26 : selection.y + 6,
          }}
        >
          {Math.round(selection.w)} × {Math.round(selection.h)}
        </div>
      )}

      {/* Text Annotation Inline Input */}
      {textInput && (
        <input
          autoFocus
          value={textInput.value}
          onChange={(e) => setTextInput({ ...textInput, value: e.target.value })}
          onKeyDown={(e) => {
            if (e.key === 'Enter') commitTextInput();
            if (e.key === 'Escape') setTextInput(null);
          }}
          onBlur={commitTextInput}
          placeholder={isEn ? 'Type text + Enter' : '输入文字后回车'}
          style={{ left: textInput.x, top: textInput.y, color }}
          className="fixed z-[10001] px-2 py-1 rounded bg-black/70 border border-sky-400 text-sm font-semibold focus:outline-none min-w-[140px]"
        />
      )}

      {/* Floating Annotation & Action Toolbar */}
      {toolbarStyle && (
        <div
          style={toolbarStyle}
          className="fixed z-[10000] flex items-center gap-1 px-2.5 py-1.5 rounded-xl bg-[#161b22]/95 border border-white/15 shadow-2xl backdrop-blur-md text-slate-200"
        >
          {(
            [
              { id: 'rect', icon: Square, title: isEn ? 'Rectangle' : '矩形框选' },
              { id: 'ellipse', icon: Circle, title: isEn ? 'Ellipse' : '椭圆' },
              { id: 'arrow', icon: ArrowUpRight, title: isEn ? 'Arrow' : '箭头' },
              { id: 'line', icon: Minus, title: isEn ? 'Line' : '直线' },
              { id: 'pen', icon: Pencil, title: isEn ? 'Freehand Pen' : '自由画线' },
              { id: 'mosaic', icon: Grid3x3, title: isEn ? 'Mosaic' : '马赛克打码' },
              { id: 'text', icon: Type, title: isEn ? 'Text' : '文字标注' },
            ] as const
          ).map((tool) => {
            const Icon = tool.icon;
            const active = activeTool === tool.id;
            return (
              <button
                key={tool.id}
                title={tool.title}
                onClick={() => setActiveTool(active ? 'none' : tool.id)}
                className={`p-1.5 rounded-lg transition-colors cursor-pointer ${
                  active ? 'bg-sky-500 text-white' : 'hover:bg-white/10 text-slate-300'
                }`}
              >
                <Icon className="w-4 h-4" />
              </button>
            );
          })}

          <div className="w-px h-5 bg-white/15 mx-1" />

          {/* Colors */}
          <div className="flex items-center gap-1">
            {COLORS.map((c) => (
              <button
                key={c}
                onClick={() => setColor(c)}
                className={`w-4 h-4 rounded-full border cursor-pointer transition-transform ${
                  color === c ? 'scale-125 border-white' : 'border-black/50'
                }`}
                style={{ backgroundColor: c }}
              />
            ))}
          </div>

          {/* Stroke Width */}
          <div className="flex items-center gap-1 ml-1">
            {WIDTHS.map((w) => (
              <button
                key={w}
                onClick={() => setLineWidth(w)}
                className={`w-5 h-5 rounded flex items-center justify-center cursor-pointer ${
                  lineWidth === w ? 'bg-white/20' : 'hover:bg-white/10'
                }`}
              >
                <span className="rounded-full bg-white" style={{ width: w + 2, height: w + 2 }} />
              </button>
            ))}
          </div>

          <div className="w-px h-5 bg-white/15 mx-1" />

          {/* Undo */}
          <button
            title={isEn ? 'Undo (Ctrl+Z)' : '撤销 (Ctrl+Z)'}
            onClick={() => setAnnotations((prev) => prev.slice(0, -1))}
            disabled={annotations.length === 0}
            className="p-1.5 rounded-lg hover:bg-white/10 disabled:opacity-35 cursor-pointer"
          >
            <Undo2 className="w-4 h-4" />
          </button>

          {/* Pin to Screen */}
          <button
            title={isEn ? 'Pin to Screen' : '固定贴图到屏幕'}
            onClick={handlePin}
            className="flex items-center gap-1 px-2 py-1 rounded-lg bg-amber-500/20 hover:bg-amber-500/35 text-amber-300 text-xs font-medium cursor-pointer"
          >
            <Pin className="w-3.5 h-3.5" />
            <span>{isEn ? 'Pin' : '贴图'}</span>
          </button>

          {/* Save PNG */}
          <button
            title={isEn ? 'Save PNG' : '保存为图片'}
            onClick={handleSave}
            className="p-1.5 rounded-lg hover:bg-white/10 text-slate-200 cursor-pointer"
          >
            <Download className="w-4 h-4" />
          </button>

          {/* Copy to Clipboard */}
          <button
            title={isEn ? 'Copy to Clipboard (Enter)' : '复制到剪贴板 (回车)'}
            onClick={handleCopy}
            className="flex items-center gap-1 px-2.5 py-1 rounded-lg bg-emerald-500 hover:bg-emerald-400 text-black text-xs font-semibold cursor-pointer"
          >
            <Check className="w-3.5 h-3.5" />
            <span>{isEn ? 'Copy' : '完成'}</span>
          </button>

          {/* Cancel */}
          <button
            title={isEn ? 'Cancel (Esc)' : '取消 (Esc)'}
            onClick={handleCancel}
            className="p-1.5 rounded-lg hover:bg-rose-500/30 text-slate-400 hover:text-rose-300 cursor-pointer"
          >
            <X className="w-4 h-4" />
          </button>
        </div>
      )}
    </div>
  );
};
