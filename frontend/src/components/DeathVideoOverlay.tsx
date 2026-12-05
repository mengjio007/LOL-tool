import { useEffect, useState, useRef, useCallback } from 'react';
import {
  Skull,
  X,
  Volume2,
  VolumeX,
  Sparkles,
  FolderOpen,
  Globe,
  RotateCw,
} from 'lucide-react';
import type { DeathInfo, DeathVideoConfig } from '../services/wailsBridge';
import { WailsBridge } from '../services/wailsBridge';
import type { Language } from '../i18n/translations';

interface DeathVideoOverlayProps {
  deathInfo: DeathInfo | null;
  config: DeathVideoConfig;
  activePlatformKey?: string;
  lang?: Language;
  onClose: () => void;
  onUpdateFolder?: (folder: string) => void;
}

export function DeathVideoOverlay({
  deathInfo,
  config,
  activePlatformKey,
  lang = 'zh',
  onClose,
  onUpdateFolder,
}: DeathVideoOverlayProps) {
  const isEn = lang === 'en';
  const initialSec = Math.max(1, Math.ceil(deathInfo?.respawnTimer || 20));
  const [remainingTime, setRemainingTime] = useState<number>(initialSec);
  const [initialTime, setInitialTime] = useState<number>(initialSec);
  const [videoUrl, setVideoUrl] = useState<string>('');
  const [isLoadingVideo, setIsLoadingVideo] = useState(false);
  const [videoError, setVideoError] = useState<string | null>(null);
  const [isMuted, setIsMuted] = useState(false);
  const [volume, setVolume] = useState(config.volume ?? 40);
  const videoRef = useRef<HTMLVideoElement | null>(null);

  const handleSafeClose = useCallback(() => {
    if (videoRef.current) {
      videoRef.current.pause();
      videoRef.current.currentTime = 0;
      videoRef.current.muted = true;
    }
    WailsBridge.closeWebVideoWindow();
    onClose();
  }, [onClose]);

  // Escape key closes overlay cleanly
  useEffect(() => {
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape') {
        handleSafeClose();
      }
    };
    window.addEventListener('keydown', onKeyDown);
    return () => window.removeEventListener('keydown', onKeyDown);
  }, [handleSafeClose]);

  // Sync live respawn timer updates
  useEffect(() => {
    if (deathInfo?.respawnTimer && deathInfo.respawnTimer > 0) {
      const next = Math.ceil(deathInfo.respawnTimer);
      setRemainingTime(next);
      setInitialTime((prev) => (next > prev ? next : prev));
    }
  }, [deathInfo?.respawnTimer]);

  // Countdown interval
  useEffect(() => {
    const timer = setInterval(() => {
      setRemainingTime((prev) => {
        if (prev <= 1) {
          clearInterval(timer);
          return 0;
        }
        return prev - 1;
      });
    }, 1000);
    return () => clearInterval(timer);
  }, []);

  // Auto-close on test respawn reaching 0
  useEffect(() => {
    if (remainingTime === 0 && deathInfo?.isTest && config.autoCloseOnRespawn) {
      handleSafeClose();
    }
  }, [remainingTime, deathInfo?.isTest, config.autoCloseOnRespawn, handleSafeClose]);

  const loadNextVideo = useCallback(async () => {
    if (config.source !== 'local') return;
    if (!config.localFolder) {
      setVideoError(
        isEn
          ? 'No local video folder selected yet. Pick a folder to play instantly.'
          : '尚未选择本地视频文件夹，请选择后即可秒级播放'
      );
      return;
    }
    setIsLoadingVideo(true);
    setVideoError(null);
    try {
      const streamUrl = await WailsBridge.getRandomVideoURL(config.localFolder);
      if (streamUrl) {
        setVideoUrl(streamUrl);
      } else {
        setVideoError(
          isEn
            ? 'No playable videos (.mp4 / .webm) found in this folder.'
            : '文件夹中未找到可播放视频 (.mp4 / .webm)'
        );
      }
    } catch (err: any) {
      setVideoError(err?.message || (isEn ? 'Failed to load local video' : '读取本地视频失败'));
    } finally {
      setIsLoadingVideo(false);
    }
  }, [config.source, config.localFolder, isEn]);

  useEffect(() => {
    loadNextVideo();
  }, [loadNextVideo]);

  // Single owner of web video window lifecycle
  useEffect(() => {
    if (config.source === 'douyin') {
      WailsBridge.openWebVideoWindow(activePlatformKey);
    }
    return () => {
      if (config.source === 'douyin') {
        WailsBridge.closeWebVideoWindow();
      }
    };
  }, [config.source, activePlatformKey]);

  useEffect(() => {
    if (videoRef.current) {
      videoRef.current.volume = isMuted ? 0 : volume / 100;
    }
  }, [volume, isMuted, videoUrl]);

  const handlePickFolder = async () => {
    try {
      const folder = await WailsBridge.selectDirectory();
      if (folder && onUpdateFolder) {
        onUpdateFolder(folder);
      }
    } catch {
      // user cancelled
    }
  };

  const progressPercent = Math.max(
    0,
    Math.min(100, (remainingTime / Math.max(1, initialTime)) * 100)
  );

  return (
    <div className="fixed inset-0 z-[9999] bg-black/65 backdrop-blur-md flex items-center justify-center p-4 apple-fade-in">
      <div className="relative w-full max-w-[460px] rounded-2xl bg-[var(--theme-dropdown-bg)] border border-[var(--theme-border)] shadow-[0_24px_64px_rgba(0,0,0,0.65)] overflow-hidden flex flex-col">
        {/* Header */}
        <div className="px-4 py-3 border-b border-[var(--theme-border)] flex items-center justify-between bg-black/15">
          <div className="flex items-center gap-2.5">
            <div className="w-8 h-8 rounded-xl bg-rose-500/15 border border-rose-500/25 flex items-center justify-center text-rose-400">
              <Skull className="w-4 h-4" />
            </div>
            <div>
              <div className="text-[13px] font-semibold text-white flex items-center gap-2">
                <span>{isEn ? 'Death Break' : '阵亡休息区'}</span>
                <span className="text-[11px] font-mono px-1.5 py-0.5 rounded-md bg-white/8 text-slate-300">
                  {deathInfo?.championName || 'Champion'}
                </span>
              </div>
              <div className="text-[11px] text-slate-400 font-mono mt-0.5">
                {isEn ? 'Respawn in ' : '复活倒计时 '}
                <span className="text-amber-300 font-semibold">{remainingTime}s</span>
              </div>
            </div>
          </div>

          <div className="flex items-center gap-1.5">
            <button
              onClick={() => setIsMuted(!isMuted)}
              className="w-7 h-7 rounded-lg bg-white/6 hover:bg-white/12 text-slate-300 hover:text-white flex items-center justify-center transition-colors cursor-pointer"
              title={isMuted ? (isEn ? 'Unmute' : '取消静音') : (isEn ? 'Mute' : '静音')}
            >
              {isMuted ? <VolumeX className="w-3.5 h-3.5 text-rose-400" /> : <Volume2 className="w-3.5 h-3.5 text-emerald-400" />}
            </button>

            {config.source === 'local' && (
              <button
                onClick={loadNextVideo}
                disabled={isLoadingVideo}
                className="w-7 h-7 rounded-lg bg-white/6 hover:bg-white/12 text-slate-300 hover:text-white flex items-center justify-center transition-colors cursor-pointer"
                title={isEn ? 'Next Video' : '换一个视频'}
              >
                <RotateCw className={`w-3.5 h-3.5 ${isLoadingVideo ? 'animate-spin' : ''}`} />
              </button>
            )}

            <button
              onClick={handleSafeClose}
              className="w-7 h-7 rounded-lg bg-white/6 hover:bg-rose-500/25 text-slate-300 hover:text-rose-200 flex items-center justify-center transition-colors cursor-pointer"
              title={isEn ? 'Close (Esc)' : '立即关闭 (Esc)'}
            >
              <X className="w-3.5 h-3.5" />
            </button>
          </div>
        </div>

        {/* Smooth Progress Bar */}
        <div className="w-full bg-white/5 h-1 overflow-hidden">
          <div
            className="h-full bg-[var(--theme-primary)] transition-all duration-1000 ease-linear"
            style={{ width: `${progressPercent}%` }}
          />
        </div>

        {/* Media Viewport */}
        <div className="relative bg-black/90 aspect-video w-full flex items-center justify-center overflow-hidden">
          {config.source === 'local' ? (
            videoUrl && !videoError ? (
              <video
                ref={videoRef}
                src={videoUrl}
                autoPlay
                loop
                playsInline
                controls={false}
                onEnded={loadNextVideo}
                className="w-full h-full object-contain"
              />
            ) : (
              <div className="p-6 text-center space-y-3">
                <div className="w-11 h-11 rounded-2xl bg-white/6 border border-white/10 flex items-center justify-center mx-auto text-slate-300">
                  <FolderOpen className="w-5 h-5" />
                </div>
                <div className="text-xs text-slate-300 max-w-xs mx-auto leading-relaxed">
                  {videoError ||
                    (isEn
                      ? 'Select a local folder containing .mp4 or .webm clips.'
                      : '尚未配置本地视频文件夹，请选择包含 .mp4 / .webm 的目录')}
                </div>
                <button
                  onClick={handlePickFolder}
                  className="px-4 py-1.5 rounded-lg bg-[var(--theme-primary)] text-white text-xs font-medium hover:brightness-110 transition-all cursor-pointer"
                >
                  {isEn ? 'Choose Video Folder' : '选择本地视频目录'}
                </button>
              </div>
            )
          ) : (
            <div className="p-6 text-center space-y-3.5 flex flex-col items-center justify-center">
              <div className="w-12 h-12 rounded-2xl bg-[var(--theme-primary)]/15 border border-[var(--theme-primary)]/30 flex items-center justify-center text-[var(--theme-primary)]">
                <Globe className="w-6 h-6" />
              </div>
              <div className="space-y-1">
                <div className="text-[13px] font-semibold text-white">
                  {isEn ? 'Web Video Window Active' : '在线视频小窗正在独立播放'}
                </div>
                <p className="text-xs text-slate-400 leading-relaxed max-w-[300px]">
                  {isEn
                    ? 'A standalone floating player has opened (SQLite-isolated session) and will auto-close on respawn.'
                    : '已在桌面弹出独立置顶播放窗（SQLite 隔离保存登录态），复活时将自动关闭。'}
                </p>
              </div>
              <div className="flex items-center gap-2 pt-1">
                <button
                  onClick={() => WailsBridge.openWebVideoWindow(activePlatformKey)}
                  className="px-3.5 py-1.5 rounded-lg bg-[var(--theme-primary)] text-white text-xs font-medium flex items-center gap-1.5 hover:brightness-110 transition-all cursor-pointer"
                >
                  <RotateCw className="w-3.5 h-3.5" />
                  <span>{isEn ? 'Reopen Window' : '重新唤起小窗'}</span>
                </button>
                <button
                  onClick={() => WailsBridge.closeWebVideoWindow()}
                  className="px-3.5 py-1.5 rounded-lg bg-white/8 hover:bg-white/14 text-slate-200 text-xs font-medium transition-colors cursor-pointer"
                >
                  {isEn ? 'Close Window' : '关闭小窗'}
                </button>
              </div>
            </div>
          )}
        </div>

        {/* Footer Controls */}
        <div className="px-4 py-2.5 border-t border-[var(--theme-border)] flex items-center justify-between text-[11px] text-slate-400 bg-black/20">
          <div className="flex items-center gap-2">
            <span>{isEn ? 'Volume' : '音量'}</span>
            <input
              type="range"
              min="0"
              max="100"
              value={isMuted ? 0 : volume}
              onChange={(e) => {
                setVolume(Number(e.target.value));
                if (isMuted) setIsMuted(false);
              }}
              className="w-20 h-1 accent-[var(--theme-primary)] cursor-pointer"
            />
            <span className="font-mono text-[10px] w-8">{isMuted ? (isEn ? 'Muted' : '静音') : `${volume}%`}</span>
          </div>

          <div className="flex items-center gap-2.5">
            <span className="text-[10px] text-emerald-400 flex items-center gap-1">
              <Sparkles className="w-3 h-3" />
              <span>{isEn ? 'Auto-close' : '复活自动关闭'}</span>
            </span>
            <button
              onClick={handleSafeClose}
              className="px-2.5 py-1 rounded-lg bg-white/8 hover:bg-white/15 text-slate-200 text-[11px] font-medium transition-colors cursor-pointer"
            >
              {isEn ? 'Back to Game' : '返回游戏'}
            </button>
          </div>
        </div>
      </div>
    </div>
  );
}
