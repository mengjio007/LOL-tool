import React, { useEffect, useState } from 'react';
import {
  Camera,
  Pin,
  Keyboard,
  CheckCircle2,
  AlertTriangle,
  Trash2,
  Sparkles,
} from 'lucide-react';
import {
  WailsBridge,
  type ScreenshotConfig,
  type ScreenshotHotkeyStatus,
} from '../../services/wailsBridge';

interface ScreenshotToolViewProps {
  lang: 'zh' | 'en';
  config: ScreenshotConfig;
  hotkeyStatus: ScreenshotHotkeyStatus;
  onStartCapture: () => void;
  onUpdateConfig: (patch: Partial<ScreenshotConfig>) => void;
  onHotkeyStatusChange: (st: ScreenshotHotkeyStatus) => void;
}

const PRESET_HOTKEYS = ['Alt+A', 'Alt+S', 'Alt+Q', 'Ctrl+Shift+A', 'F1', 'F2'];

export const ScreenshotToolView: React.FC<ScreenshotToolViewProps> = ({
  lang,
  config,
  hotkeyStatus,
  onStartCapture,
  onUpdateConfig,
  onHotkeyStatusChange,
}) => {
  const isEn = lang === 'en';
  const [hotkeyInput, setHotkeyInput] = useState(config.hotkey || 'Alt+A');
  const [pinnedCount, setPinnedCount] = useState(0);

  const refreshPinnedCount = () => {
    WailsBridge.getPinnedScreenshotCount().then(setPinnedCount);
  };

  useEffect(() => {
    setHotkeyInput(config.hotkey || 'Alt+A');
    refreshPinnedCount();
    const timer = setInterval(refreshPinnedCount, 2500);
    return () => clearInterval(timer);
  }, [config.hotkey]);

  const applyHotkey = async (enabled: boolean, combo: string) => {
    const clean = combo.trim() || 'Alt+A';
    setHotkeyInput(clean);
    onUpdateConfig({ enabled, hotkey: clean });
    const st = await WailsBridge.updateScreenshotHotkey(enabled, clean);
    onHotkeyStatusChange(st);
  };

  const handleCloseAllPins = async () => {
    await WailsBridge.closeAllPinnedScreenshots();
    setTimeout(refreshPinnedCount, 200);
  };

  return (
    <div className="space-y-4 apple-fade-in">
      {/* Hero Action Card */}
      <div className="apple-card p-5 flex flex-col md:flex-row md:items-center md:justify-between gap-4">
        <div className="space-y-1.5">
          <div className="flex items-center gap-2">
            <Camera className="w-5 h-5 text-[var(--theme-primary)]" />
            <h2 className="text-base font-bold text-white">
              {isEn ? 'Global Screenshot & Screen Pin' : '全局快捷截图与屏幕贴图'}
            </h2>
          </div>
          <p className="text-xs text-slate-400">
            {isEn
              ? 'Capture screen, annotate with rectangles/arrows/pen/mosaic/text, copy to clipboard, or pin floating images on top of any game.'
              : '支持框选、矩形、椭圆、箭头、直线、自由画笔、马赛克打码、文字标注、复制到剪贴板以及多张窗口置顶贴图。'}
          </p>
        </div>

        <button
          onClick={onStartCapture}
          className="flex items-center justify-center gap-2 px-5 py-2.5 rounded-xl bg-[var(--theme-primary)] hover:brightness-110 text-white text-xs font-semibold shadow-lg cursor-pointer shrink-0"
        >
          <Camera className="w-4 h-4" />
          <span>{isEn ? 'Capture Now' : `立即截图 (${hotkeyStatus.hotkey || 'Alt+A'})`}</span>
        </button>
      </div>

      {/* Hotkey Status & Configuration */}
      <div className="apple-card p-4 space-y-3.5">
        <div className="flex items-center justify-between">
          <div className="text-xs font-semibold text-white flex items-center gap-2">
            <Keyboard className="w-4 h-4 text-sky-400" />
            <span>{isEn ? 'Global Hotkey (Silent fallback on conflict)' : '全局快捷键（与其他软件冲突时自动静默失效）'}</span>
          </div>
          <label className="flex items-center gap-2 text-xs text-slate-300 cursor-pointer">
            <input
              type="checkbox"
              checked={Boolean(config.enabled)}
              onChange={(e) => applyHotkey(e.target.checked, hotkeyInput)}
              className="accent-[var(--theme-primary)] w-4 h-4 cursor-pointer"
            />
            <span>{isEn ? 'Enable Hotkey' : '启用快捷键'}</span>
          </label>
        </div>

        {/* Status Banner */}
        <div
          className={`p-3 rounded-xl border text-xs flex items-center gap-2.5 ${
            hotkeyStatus.registered
              ? 'bg-emerald-500/12 border-emerald-500/30 text-emerald-300'
              : hotkeyStatus.conflict
              ? 'bg-amber-500/12 border-amber-500/30 text-amber-300'
              : 'bg-white/[0.04] border-white/10 text-slate-400'
          }`}
        >
          {hotkeyStatus.registered ? (
            <CheckCircle2 className="w-4 h-4 shrink-0" />
          ) : (
            <AlertTriangle className="w-4 h-4 shrink-0" />
          )}
          <span>
            {hotkeyStatus.message ||
              (hotkeyStatus.registered
                ? `全局快捷键 ${hotkeyStatus.hotkey} 已生效`
                : '尚未注册全局快捷键')}
          </span>
        </div>

        {/* Presets + Custom Input */}
        <div className="flex flex-wrap items-center gap-2">
          {PRESET_HOTKEYS.map((preset) => (
            <button
              key={preset}
              onClick={() => applyHotkey(true, preset)}
              className={`px-2.5 py-1 rounded-lg text-xs font-mono border cursor-pointer transition-colors ${
                hotkeyInput.toUpperCase() === preset.toUpperCase()
                  ? 'bg-[var(--theme-primary)]/20 border-[var(--theme-primary)] text-white'
                  : 'bg-white/[0.04] border-white/10 text-slate-300 hover:bg-white/[0.08]'
              }`}
            >
              {preset}
            </button>
          ))}
          <div className="flex items-center gap-1.5 ml-auto">
            <input
              value={hotkeyInput}
              onChange={(e) => setHotkeyInput(e.target.value)}
              placeholder="Alt+A"
              className="w-28 px-2.5 py-1 rounded-lg bg-black/30 border border-white/10 text-xs font-mono text-white"
            />
            <button
              onClick={() => applyHotkey(config.enabled, hotkeyInput)}
              className="px-3 py-1 rounded-lg bg-white/10 hover:bg-white/15 text-xs text-white cursor-pointer"
            >
              {isEn ? 'Apply' : '应用'}
            </button>
          </div>
        </div>

        <label className="flex items-center justify-between p-3 rounded-xl surface-inset border border-white/10 cursor-pointer">
          <div>
            <div className="text-xs font-medium text-white">
              {isEn ? 'Hide assistant window before capture' : '截图时自动隐藏助手主窗口'}
            </div>
            <div className="text-[11px] text-slate-400">
              {isEn ? 'Prevents capturing the assistant window itself' : '开启后不会把助手本身截进画面里'}
            </div>
          </div>
          <input
            type="checkbox"
            checked={config.hideWindowOnCapture !== false}
            onChange={(e) => onUpdateConfig({ hideWindowOnCapture: e.target.checked })}
            className="accent-[var(--theme-primary)] w-4 h-4 cursor-pointer"
          />
        </label>
      </div>

      {/* Screen Pin Manager Card */}
      <div className="apple-card p-4 flex items-center justify-between gap-4">
        <div className="space-y-1">
          <div className="text-xs font-semibold text-white flex items-center gap-2">
            <Pin className="w-4 h-4 text-amber-400" />
            <span>{isEn ? 'Floating Pinned Screenshots' : '屏幕置顶贴图管理'}</span>
            <span className="px-2 py-0.5 rounded-full text-[10px] font-mono bg-amber-500/15 text-amber-300">
              {pinnedCount} {isEn ? 'active' : '张钉在屏幕上'}
            </span>
          </div>
          <p className="text-[11px] text-slate-400 flex items-center gap-1.5">
            <Sparkles className="w-3 h-3 text-sky-400 shrink-0" />
            <span>
              {isEn
                ? 'Drag pinned images freely, scroll mouse wheel to resize, double-click / right-click / Esc to close.'
                : '贴图支持左键任意拖动、滚轮自由缩放大小、双击 / 右键 / Esc 快速关闭，可同时钉多张攻略或点位图。'}
            </span>
          </p>
        </div>

        <button
          onClick={handleCloseAllPins}
          disabled={pinnedCount === 0}
          className="flex items-center gap-1.5 px-3 py-1.5 rounded-lg bg-rose-500/15 hover:bg-rose-500/25 border border-rose-500/30 text-rose-300 text-xs font-medium cursor-pointer disabled:opacity-40 shrink-0"
        >
          <Trash2 className="w-3.5 h-3.5" />
          <span>{isEn ? 'Close All Pins' : '关闭全部贴图'}</span>
        </button>
      </div>
    </div>
  );
};
