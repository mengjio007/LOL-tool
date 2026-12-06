import React, { useEffect, useState } from 'react';
import {
  Package,
  Plus,
  FolderOpen,
  RefreshCw,
  Trash2,
  Save,
  RotateCcw,
  ExternalLink,
  Archive,
  FileText,
  Sliders,
  CheckCircle2,
  AlertCircle,
  Search,
} from 'lucide-react';
import {
  WailsBridge,
  type SingleplayerGame,
  type GameMod,
  type GameSaveSnapshot,
} from '../../services/wailsBridge';

export type SingleplayerSubTab = 'mods' | 'saves' | 'notes';

interface SingleplayerHubViewProps {
  lang: 'zh' | 'en';
  subTab: SingleplayerSubTab;
  onChangeSubTab: (tab: SingleplayerSubTab) => void;
}

const MOD_CATEGORIES = [
  { id: 'gameplay', zh: '玩法机制', en: 'Gameplay' },
  { id: 'visual', zh: '画质外观', en: 'Visual' },
  { id: 'ui', zh: '界面 UI', en: 'UI' },
  { id: 'patch', zh: '修复前置', en: 'Patch/Core' },
  { id: 'audio', zh: '音效配音', en: 'Audio' },
  { id: 'other', zh: '其他', en: 'Other' },
];

export const SingleplayerHubView: React.FC<SingleplayerHubViewProps> = ({
  lang,
  subTab,
  onChangeSubTab,
}) => {
  const isEn = lang === 'en';
  const [games, setGames] = useState<SingleplayerGame[]>([]);
  const [selectedGameId, setSelectedGameId] = useState<number>(0);
  const [mods, setMods] = useState<GameMod[]>([]);
  const [saves, setSaves] = useState<GameSaveSnapshot[]>([]);
  const [modSearch, setModSearch] = useState('');
  const [toast, setToast] = useState<{ type: 'ok' | 'err'; text: string } | null>(null);

  // Add Game Modal
  const [showAddGame, setShowAddGame] = useState(false);
  const [newGameForm, setNewGameForm] = useState({
    name: '',
    exeName: '',
    modDir: '',
    saveDir: '',
    coverColor: '#6366f1',
  });

  // Add Mod Form
  const [showAddMod, setShowAddMod] = useState(false);
  const [modForm, setModForm] = useState({
    name: '',
    version: '1.0',
    category: 'gameplay',
    sourceUrl: '',
    dependencies: '',
    notes: '',
  });

  // Create Save Snapshot Form
  const [saveName, setSaveName] = useState('');
  const [saveNote, setSaveNote] = useState('');
  const [busy, setBusy] = useState(false);

  // Editable game settings (paths + notes)
  const [editGame, setEditGame] = useState<SingleplayerGame | null>(null);

  const showToast = (type: 'ok' | 'err', text: string) => {
    setToast({ type, text });
    setTimeout(() => setToast(null), 3200);
  };

  const loadGames = async (preferredId?: number) => {
    const list = await WailsBridge.getSingleplayerGames();
    setGames(list);
    if (list.length > 0) {
      const target = preferredId
        ? list.find((g) => g.id === preferredId) || list[0]
        : list.find((g) => g.id === selectedGameId) || list[0];
      setSelectedGameId(target.id);
      setEditGame({ ...target });
    } else {
      setSelectedGameId(0);
      setEditGame(null);
    }
  };

  const loadGameDetails = async (gameId: number) => {
    if (!gameId) return;
    const [mList, sList] = await Promise.all([
      WailsBridge.getGameMods(gameId),
      WailsBridge.getGameSaves(gameId),
    ]);
    setMods(mList);
    setSaves(sList);
  };

  useEffect(() => {
    loadGames();
  }, []);

  useEffect(() => {
    if (selectedGameId > 0) {
      const found = games.find((g) => g.id === selectedGameId);
      if (found) setEditGame({ ...found });
      loadGameDetails(selectedGameId);
    }
  }, [selectedGameId]);

  const currentGame = games.find((g) => g.id === selectedGameId) || null;

  const handleAddGame = async () => {
    if (!newGameForm.name.trim()) return;
    try {
      const created = await WailsBridge.saveSingleplayerGame({
        id: 0,
        name: newGameForm.name.trim(),
        slug: '',
        installDir: '',
        modDir: newGameForm.modDir.trim(),
        saveDir: newGameForm.saveDir.trim(),
        exeName: newGameForm.exeName.trim(),
        notes: '',
        coverColor: newGameForm.coverColor,
      });
      setShowAddGame(false);
      setNewGameForm({ name: '', exeName: '', modDir: '', saveDir: '', coverColor: '#6366f1' });
      await loadGames(created.id);
      showToast('ok', isEn ? 'Game added to library' : `已添加游戏：${created.name}`);
    } catch (e: any) {
      showToast('err', String(e?.message || e));
    }
  };

  const handleDeleteGame = async (id: number) => {
    try {
      await WailsBridge.deleteSingleplayerGame(id);
      await loadGames();
      showToast('ok', isEn ? 'Game removed' : '已移除该游戏记录');
    } catch (e: any) {
      showToast('err', String(e?.message || e));
    }
  };

  const handleSaveGameInfo = async () => {
    if (!editGame) return;
    try {
      const updated = await WailsBridge.saveSingleplayerGame(editGame);
      setGames((prev) => prev.map((g) => (g.id === updated.id ? updated : g)));
      setEditGame({ ...updated });
      showToast('ok', isEn ? 'Game profile saved' : '游戏配置与笔记已保存');
    } catch (e: any) {
      showToast('err', String(e?.message || e));
    }
  };

  const handlePickDir = async (field: 'modDir' | 'saveDir' | 'installDir') => {
    const picked = await WailsBridge.selectGameDirectory(
      field === 'modDir' ? '选择 Mod 目录' : field === 'saveDir' ? '选择存档目录' : '选择游戏安装目录'
    );
    if (picked && editGame) {
      const next = { ...editGame, [field]: picked };
      setEditGame(next);
      const updated = await WailsBridge.saveSingleplayerGame(next);
      setGames((prev) => prev.map((g) => (g.id === updated.id ? updated : g)));
      showToast('ok', isEn ? 'Directory updated' : '目录路径已更新并保存');
    }
  };

  const handleScanMods = async () => {
    if (!currentGame) return;
    setBusy(true);
    try {
      const count = await WailsBridge.scanGameModsFromDir(currentGame.id);
      await loadGameDetails(currentGame.id);
      showToast('ok', isEn ? `Imported ${count} mods` : `扫描完成，新导入 ${count} 个 Mod`);
    } catch (e: any) {
      showToast('err', String(e?.message || e));
    } finally {
      setBusy(false);
    }
  };

  const handleAddMod = async () => {
    if (!currentGame || !modForm.name.trim()) return;
    try {
      await WailsBridge.saveGameMod({
        id: 0,
        gameId: currentGame.id,
        name: modForm.name.trim(),
        version: modForm.version.trim() || '1.0',
        category: modForm.category,
        sourceUrl: modForm.sourceUrl.trim(),
        filePath: '',
        enabled: true,
        dependencies: modForm.dependencies.trim(),
        notes: modForm.notes.trim(),
      });
      setShowAddMod(false);
      setModForm({ name: '', version: '1.0', category: 'gameplay', sourceUrl: '', dependencies: '', notes: '' });
      await loadGameDetails(currentGame.id);
      showToast('ok', isEn ? 'Mod recorded' : 'Mod 已记录到账本');
    } catch (e: any) {
      showToast('err', String(e?.message || e));
    }
  };

  const handleToggleMod = async (mod: GameMod) => {
    try {
      const updated = await WailsBridge.toggleGameMod(mod.id, !mod.enabled);
      setMods((prev) => prev.map((m) => (m.id === updated.id ? updated : m)));
      showToast(
        'ok',
        updated.enabled
          ? isEn
            ? `Enabled ${updated.name}`
            : `已启用 ${updated.name}`
          : isEn
          ? `Disabled ${updated.name}`
          : `已禁用 ${updated.name}`
      );
    } catch (e: any) {
      showToast('err', String(e?.message || e));
    }
  };

  const handleDeleteMod = async (modId: number) => {
    await WailsBridge.deleteGameMod(modId);
    setMods((prev) => prev.filter((m) => m.id !== modId));
  };

  const handleCreateSave = async () => {
    if (!currentGame) return;
    setBusy(true);
    try {
      await WailsBridge.createGameSaveSnapshot(currentGame.id, saveName.trim(), saveNote.trim());
      setSaveName('');
      setSaveNote('');
      await loadGameDetails(currentGame.id);
      showToast('ok', isEn ? 'Save snapshot created' : '存档 ZIP 快照已创建');
    } catch (e: any) {
      showToast('err', String(e?.message || e));
    } finally {
      setBusy(false);
    }
  };

  const handleRestoreSave = async (snap: GameSaveSnapshot) => {
    setBusy(true);
    try {
      await WailsBridge.restoreGameSaveSnapshot(snap.id);
      if (currentGame) await loadGameDetails(currentGame.id);
      showToast('ok', isEn ? 'Save restored (auto-backup created)' : `已回档至「${snap.name}」（已自动生成回档前保护备份）`);
    } catch (e: any) {
      showToast('err', String(e?.message || e));
    } finally {
      setBusy(false);
    }
  };

  const handleDeleteSave = async (saveId: number) => {
    await WailsBridge.deleteGameSaveSnapshot(saveId);
    setSaves((prev) => prev.filter((s) => s.id !== saveId));
  };

  const filteredMods = mods.filter(
    (m) =>
      !modSearch.trim() ||
      m.name.toLowerCase().includes(modSearch.toLowerCase()) ||
      m.notes.toLowerCase().includes(modSearch.toLowerCase()) ||
      m.category.toLowerCase().includes(modSearch.toLowerCase())
  );

  const formatBytes = (b: number) => {
    if (b < 1024) return `${b} B`;
    if (b < 1024 * 1024) return `${(b / 1024).toFixed(1)} KB`;
    return `${(b / (1024 * 1024)).toFixed(2)} MB`;
  };

  return (
    <div className="space-y-4 apple-fade-in">
      {toast && (
        <div
          className={`px-3.5 py-2 rounded-xl text-xs font-medium flex items-center gap-2 border ${
            toast.type === 'ok'
              ? 'bg-emerald-500/15 border-emerald-500/30 text-emerald-300'
              : 'bg-rose-500/15 border-rose-500/30 text-rose-300'
          }`}
        >
          {toast.type === 'ok' ? <CheckCircle2 className="w-4 h-4" /> : <AlertCircle className="w-4 h-4" />}
          <span>{toast.text}</span>
        </div>
      )}

      {/* Top Game Selector Bar */}
      <div className="apple-card p-3.5 space-y-3">
        <div className="flex items-center justify-between gap-2">
          <div className="flex items-center gap-2 text-xs font-semibold text-slate-300">
            <Package className="w-4 h-4 text-[var(--theme-primary)]" />
            <span>{isEn ? 'Singleplayer Library' : '我的单机游戏库'}</span>
          </div>
          <button
            onClick={() => setShowAddGame((v) => !v)}
            className="flex items-center gap-1 px-2.5 py-1 rounded-lg bg-[var(--theme-primary)]/20 hover:bg-[var(--theme-primary)]/30 text-[var(--theme-primary)] text-xs font-medium transition-colors cursor-pointer"
          >
            <Plus className="w-3.5 h-3.5" />
            <span>{isEn ? 'Add Game' : '添加单机游戏'}</span>
          </button>
        </div>

        <div className="flex flex-wrap gap-2">
          {games.map((g) => {
            const active = g.id === selectedGameId;
            return (
              <button
                key={g.id}
                onClick={() => setSelectedGameId(g.id)}
                className={`flex items-center gap-2 px-3 py-1.5 rounded-xl text-xs font-medium border transition-all cursor-pointer ${
                  active
                    ? 'bg-white/15 border-[var(--theme-primary)] text-white shadow-sm'
                    : 'bg-white/[0.04] border-white/10 text-slate-300 hover:bg-white/[0.08]'
                }`}
              >
                <span className="w-2.5 h-2.5 rounded-full shrink-0" style={{ backgroundColor: g.coverColor || '#6366f1' }} />
                <span>{g.name}</span>
              </button>
            );
          })}
        </div>

        {showAddGame && (
          <div className="p-3 rounded-xl surface-inset border border-white/10 grid grid-cols-1 md:grid-cols-2 gap-2.5">
            <input
              value={newGameForm.name}
              onChange={(e) => setNewGameForm({ ...newGameForm, name: e.target.value })}
              placeholder={isEn ? 'Game name (e.g. Skyrim SE)' : '游戏名称（如：上古卷轴 5）'}
              className="px-3 py-1.5 rounded-lg bg-black/30 border border-white/10 text-xs text-white focus:outline-none focus:border-[var(--theme-primary)]"
            />
            <input
              value={newGameForm.exeName}
              onChange={(e) => setNewGameForm({ ...newGameForm, exeName: e.target.value })}
              placeholder={isEn ? 'Process exe (optional, e.g. SkyrimSE.exe)' : '进程名（选填，用于状态监听）'}
              className="px-3 py-1.5 rounded-lg bg-black/30 border border-white/10 text-xs text-white focus:outline-none focus:border-[var(--theme-primary)]"
            />
            <div className="md:col-span-2 flex justify-end gap-2">
              <button
                onClick={() => setShowAddGame(false)}
                className="px-3 py-1 rounded-lg text-xs text-slate-400 hover:text-white cursor-pointer"
              >
                {isEn ? 'Cancel' : '取消'}
              </button>
              <button
                onClick={handleAddGame}
                className="px-3 py-1 rounded-lg bg-[var(--theme-primary)] text-white text-xs font-medium cursor-pointer"
              >
                {isEn ? 'Create' : '确认添加'}
              </button>
            </div>
          </div>
        )}
      </div>

      {/* Sub-navigation Pill */}
      {currentGame && (
        <div className="flex items-center justify-between gap-3">
          <div className="flex items-center gap-1.5 p-1 rounded-xl surface-inset">
            {(
              [
                { id: 'mods', label: isEn ? `Mods (${mods.length})` : `Mod 账本 (${mods.length})`, icon: Sliders },
                { id: 'saves', label: isEn ? `Saves (${saves.length})` : `存档快照 (${saves.length})`, icon: Archive },
                { id: 'notes', label: isEn ? 'Notes & Paths' : '笔记与目录', icon: FileText },
              ] as const
            ).map((tab) => {
              const Icon = tab.icon;
              const active = subTab === tab.id;
              return (
                <button
                  key={tab.id}
                  onClick={() => onChangeSubTab(tab.id)}
                  className={`flex items-center gap-1.5 px-3 py-1.5 rounded-lg text-xs font-medium transition-colors cursor-pointer ${
                    active ? 'bg-[var(--theme-primary)] text-white' : 'text-slate-400 hover:text-white'
                  }`}
                >
                  <Icon className="w-3.5 h-3.5" />
                  <span>{tab.label}</span>
                </button>
              );
            })}
          </div>

          <div className="text-[11px] text-slate-400 font-mono truncate">
            {currentGame.exeName ? `EXE: ${currentGame.exeName}` : ''}
          </div>
        </div>
      )}

      {/* SubTab 1: Mods Ledger & Toggle */}
      {currentGame && subTab === 'mods' && (
        <div className="apple-card p-4 space-y-3.5">
          <div className="flex flex-wrap items-center justify-between gap-2">
            <div className="relative flex-1 min-w-[180px]">
              <Search className="w-3.5 h-3.5 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2" />
              <input
                value={modSearch}
                onChange={(e) => setModSearch(e.target.value)}
                placeholder={isEn ? 'Search mods or notes...' : '搜索 Mod 名称、分类或备注...'}
                className="w-full pl-8 pr-3 py-1.5 rounded-lg bg-black/25 border border-white/10 text-xs text-white focus:outline-none focus:border-[var(--theme-primary)]"
              />
            </div>

            <div className="flex items-center gap-2">
              <button
                onClick={handleScanMods}
                disabled={busy}
                className="flex items-center gap-1.5 px-3 py-1.5 rounded-lg bg-white/[0.06] hover:bg-white/[0.12] border border-white/10 text-xs text-slate-200 cursor-pointer disabled:opacity-50"
              >
                <RefreshCw className={`w-3.5 h-3.5 ${busy ? 'animate-spin' : ''}`} />
                <span>{isEn ? 'Scan Mod Folder' : '扫描目录导入'}</span>
              </button>
              <button
                onClick={() => setShowAddMod((v) => !v)}
                className="flex items-center gap-1.5 px-3 py-1.5 rounded-lg bg-[var(--theme-primary)] text-white text-xs font-medium cursor-pointer"
              >
                <Plus className="w-3.5 h-3.5" />
                <span>{isEn ? 'Record Mod' : '记一笔 Mod'}</span>
              </button>
            </div>
          </div>

          {showAddMod && (
            <div className="p-3.5 rounded-xl surface-inset border border-white/10 grid grid-cols-1 md:grid-cols-3 gap-2.5">
              <input
                value={modForm.name}
                onChange={(e) => setModForm({ ...modForm, name: e.target.value })}
                placeholder={isEn ? 'Mod name *' : 'Mod 名称 *'}
                className="px-3 py-1.5 rounded-lg bg-black/30 border border-white/10 text-xs text-white"
              />
              <input
                value={modForm.version}
                onChange={(e) => setModForm({ ...modForm, version: e.target.value })}
                placeholder={isEn ? 'Version (e.g. 2.1)' : '版本号 (如 2.1)'}
                className="px-3 py-1.5 rounded-lg bg-black/30 border border-white/10 text-xs text-white"
              />
              <select
                value={modForm.category}
                onChange={(e) => setModForm({ ...modForm, category: e.target.value })}
                className="px-3 py-1.5 rounded-lg bg-black/40 border border-white/10 text-xs text-white"
              >
                {MOD_CATEGORIES.map((c) => (
                  <option key={c.id} value={c.id}>
                    {isEn ? c.en : c.zh}
                  </option>
                ))}
              </select>
              <input
                value={modForm.sourceUrl}
                onChange={(e) => setModForm({ ...modForm, sourceUrl: e.target.value })}
                placeholder={isEn ? 'Nexus / Source URL (optional)' : '来源链接（如 NexusMods，选填）'}
                className="px-3 py-1.5 rounded-lg bg-black/30 border border-white/10 text-xs text-white"
              />
              <input
                value={modForm.dependencies}
                onChange={(e) => setModForm({ ...modForm, dependencies: e.target.value })}
                placeholder={isEn ? 'Dependencies (e.g. CET, RED4ext)' : '前置依赖（如 CET、SMAPI）'}
                className="px-3 py-1.5 rounded-lg bg-black/30 border border-white/10 text-xs text-white"
              />
              <input
                value={modForm.notes}
                onChange={(e) => setModForm({ ...modForm, notes: e.target.value })}
                placeholder={isEn ? 'Conflict / install notes' : '冲突提示或安装备注'}
                className="px-3 py-1.5 rounded-lg bg-black/30 border border-white/10 text-xs text-white"
              />
              <div className="md:col-span-3 flex justify-end gap-2">
                <button onClick={() => setShowAddMod(false)} className="px-3 py-1 text-xs text-slate-400 cursor-pointer">
                  {isEn ? 'Cancel' : '取消'}
                </button>
                <button onClick={handleAddMod} className="px-3 py-1 rounded-lg bg-[var(--theme-primary)] text-white text-xs font-medium cursor-pointer">
                  {isEn ? 'Save Mod' : '保存记录'}
                </button>
              </div>
            </div>
          )}

          {filteredMods.length === 0 ? (
            <div className="py-10 text-center text-xs text-slate-500">
              {isEn
                ? 'No mods yet. Set Mod Folder in "Notes & Paths" to auto-scan, or click "Record Mod" to track manually.'
                : '暂无 Mod 记录。可先在「笔记与目录」设置 Mod 文件夹后点击「扫描目录导入」，或直接手动「记一笔 Mod」。'}
            </div>
          ) : (
            <div className="space-y-2">
              {filteredMods.map((mod) => (
                <div
                  key={mod.id}
                  className={`p-3 rounded-xl border flex items-center justify-between gap-3 transition-colors ${
                    mod.enabled
                      ? 'bg-white/[0.04] border-white/10'
                      : 'bg-black/20 border-white/5 opacity-60'
                  }`}
                >
                  <div className="min-w-0 flex-1 space-y-1">
                    <div className="flex items-center gap-2 flex-wrap">
                      <span className="text-xs font-semibold text-white">{mod.name}</span>
                      <span className="px-1.5 py-0.5 rounded text-[10px] font-mono bg-white/10 text-slate-300">
                        v{mod.version}
                      </span>
                      <span className="px-1.5 py-0.5 rounded text-[10px] bg-[var(--theme-primary)]/15 text-[var(--theme-primary)]">
                        {MOD_CATEGORIES.find((c) => c.id === mod.category)?.[isEn ? 'en' : 'zh'] || mod.category}
                      </span>
                      {mod.filePath && (
                        <span className="text-[10px] text-emerald-400/90 font-mono">
                          {isEn ? 'File Linked' : '已关联本地文件'}
                        </span>
                      )}
                    </div>
                    {(mod.dependencies || mod.notes) && (
                      <div className="text-[11px] text-slate-400 flex flex-wrap gap-3">
                        {mod.dependencies && <span>前置: {mod.dependencies}</span>}
                        {mod.notes && <span>备注: {mod.notes}</span>}
                      </div>
                    )}
                  </div>

                  <div className="flex items-center gap-2 shrink-0">
                    {mod.sourceUrl && (
                      <a
                        href={mod.sourceUrl}
                        target="_blank"
                        rel="noreferrer"
                        className="p-1.5 rounded-lg hover:bg-white/10 text-slate-400 hover:text-white"
                        title={mod.sourceUrl}
                      >
                        <ExternalLink className="w-3.5 h-3.5" />
                      </a>
                    )}
                    <button
                      onClick={() => handleToggleMod(mod)}
                      className={`px-2.5 py-1 rounded-lg text-[11px] font-medium cursor-pointer transition-colors ${
                        mod.enabled
                          ? 'bg-emerald-500/20 text-emerald-300 border border-emerald-500/30 hover:bg-emerald-500/30'
                          : 'bg-slate-700/60 text-slate-300 border border-white/10 hover:bg-slate-700'
                      }`}
                    >
                      {mod.enabled ? (isEn ? 'Enabled' : '已启用') : isEn ? 'Disabled' : '已禁用'}
                    </button>
                    <button
                      onClick={() => handleDeleteMod(mod.id)}
                      className="p-1.5 rounded-lg hover:bg-rose-500/20 text-slate-400 hover:text-rose-300 cursor-pointer"
                      title={isEn ? 'Remove from ledger' : '移除记录'}
                    >
                      <Trash2 className="w-3.5 h-3.5" />
                    </button>
                  </div>
                </div>
              ))}
            </div>
          )}
        </div>
      )}

      {/* SubTab 2: Save Snapshots */}
      {currentGame && subTab === 'saves' && (
        <div className="apple-card p-4 space-y-4">
          <div className="p-3.5 rounded-xl surface-inset border border-white/10 space-y-2.5">
            <div className="flex items-center justify-between">
              <span className="text-xs font-semibold text-white">
                {isEn ? 'Create New Save Snapshot (ZIP)' : '创建当前存档快照（ZIP 打包）'}
              </span>
              {currentGame.saveDir ? (
                <button
                  onClick={() => WailsBridge.openDirectoryInExplorer(currentGame.saveDir)}
                  className="text-[11px] text-[var(--theme-primary)] hover:underline cursor-pointer flex items-center gap-1"
                >
                  <FolderOpen className="w-3 h-3" />
                  <span>{isEn ? 'Open Save Dir' : '打开存档目录'}</span>
                </button>
              ) : (
                <button
                  onClick={() => onChangeSubTab('notes')}
                  className="text-[11px] text-amber-400 hover:underline cursor-pointer"
                >
                  {isEn ? 'Configure save path first →' : '请先去设置存档目录 →'}
                </button>
              )}
            </div>
            <div className="grid grid-cols-1 md:grid-cols-3 gap-2">
              <input
                value={saveName}
                onChange={(e) => setSaveName(e.target.value)}
                placeholder={isEn ? 'Snapshot name (e.g. Before Final Boss)' : '快照名称（如：打大圣残躯前）'}
                className="px-3 py-1.5 rounded-lg bg-black/30 border border-white/10 text-xs text-white"
              />
              <input
                value={saveNote}
                onChange={(e) => setSaveNote(e.target.value)}
                placeholder={isEn ? 'Optional note (ending branch, level...)' : '备注（剧情分支/等级/装备）'}
                className="px-3 py-1.5 rounded-lg bg-black/30 border border-white/10 text-xs text-white"
              />
              <button
                onClick={handleCreateSave}
                disabled={busy || !currentGame.saveDir}
                className="flex items-center justify-center gap-1.5 px-3 py-1.5 rounded-lg bg-[var(--theme-primary)] text-white text-xs font-medium cursor-pointer disabled:opacity-40"
              >
                <Archive className="w-3.5 h-3.5" />
                <span>{isEn ? 'Backup Now' : '立即备份存档'}</span>
              </button>
            </div>
          </div>

          {saves.length === 0 ? (
            <div className="py-8 text-center text-xs text-slate-500">
              {isEn ? 'No save snapshots yet.' : '暂无存档快照。设置好存档目录后，可在关键剧情或打 Boss 前一键备份。'}
            </div>
          ) : (
            <div className="space-y-2">
              {saves.map((sv) => (
                <div
                  key={sv.id}
                  className="p-3 rounded-xl bg-white/[0.04] border border-white/10 flex items-center justify-between gap-3"
                >
                  <div className="min-w-0">
                    <div className="flex items-center gap-2">
                      <span className="text-xs font-semibold text-white">{sv.name}</span>
                      <span className="text-[10px] font-mono text-slate-400">{formatBytes(sv.sizeBytes)}</span>
                    </div>
                    <div className="text-[11px] text-slate-400 mt-0.5">
                      {sv.note ? `${sv.note} · ` : ''}
                      {new Date(sv.createdAt).toLocaleString()}
                    </div>
                  </div>
                  <div className="flex items-center gap-2 shrink-0">
                    <button
                      onClick={() => handleRestoreSave(sv)}
                      disabled={busy}
                      className="flex items-center gap-1 px-2.5 py-1 rounded-lg bg-amber-500/20 hover:bg-amber-500/30 border border-amber-500/30 text-amber-300 text-xs font-medium cursor-pointer"
                    >
                      <RotateCcw className="w-3 h-3" />
                      <span>{isEn ? 'Restore' : '一键回档'}</span>
                    </button>
                    <button
                      onClick={() => handleDeleteSave(sv.id)}
                      className="p-1.5 rounded-lg hover:bg-rose-500/20 text-slate-400 hover:text-rose-300 cursor-pointer"
                    >
                      <Trash2 className="w-3.5 h-3.5" />
                    </button>
                  </div>
                </div>
              ))}
            </div>
          )}
        </div>
      )}

      {/* SubTab 3: Notes & Paths */}
      {editGame && subTab === 'notes' && (
        <div className="apple-card p-4 space-y-4">
          <div className="grid grid-cols-1 md:grid-cols-2 gap-3">
            <div className="space-y-1">
              <label className="text-[11px] text-slate-400">{isEn ? 'Game Name' : '游戏名称'}</label>
              <input
                value={editGame.name}
                onChange={(e) => setEditGame({ ...editGame, name: e.target.value })}
                className="w-full px-3 py-1.5 rounded-lg bg-black/30 border border-white/10 text-xs text-white"
              />
            </div>
            <div className="space-y-1">
              <label className="text-[11px] text-slate-400">{isEn ? 'Process Exe Name (for Watcher)' : '进程文件名（用于自动感知运行状态）'}</label>
              <input
                value={editGame.exeName}
                onChange={(e) => setEditGame({ ...editGame, exeName: e.target.value })}
                placeholder="e.g. Cyberpunk2077.exe"
                className="w-full px-3 py-1.5 rounded-lg bg-black/30 border border-white/10 text-xs text-white font-mono"
              />
            </div>

            <div className="md:col-span-2 space-y-1">
              <label className="text-[11px] text-slate-400">{isEn ? 'Mod Directory' : 'Mod 文件夹路径'}</label>
              <div className="flex gap-2">
                <input
                  value={editGame.modDir}
                  onChange={(e) => setEditGame({ ...editGame, modDir: e.target.value })}
                  placeholder="D:\Games\...\Mods"
                  className="flex-1 px-3 py-1.5 rounded-lg bg-black/30 border border-white/10 text-xs text-white font-mono"
                />
                <button
                  onClick={() => handlePickDir('modDir')}
                  className="px-3 py-1.5 rounded-lg bg-white/10 hover:bg-white/15 text-xs text-white cursor-pointer"
                >
                  {isEn ? 'Browse' : '选择目录'}
                </button>
                {editGame.modDir && (
                  <button
                    onClick={() => WailsBridge.openDirectoryInExplorer(editGame.modDir)}
                    className="p-1.5 rounded-lg bg-white/10 hover:bg-white/15 text-slate-200 cursor-pointer"
                    title={isEn ? 'Open in Explorer' : '打开目录'}
                  >
                    <FolderOpen className="w-4 h-4" />
                  </button>
                )}
              </div>
            </div>

            <div className="md:col-span-2 space-y-1">
              <label className="text-[11px] text-slate-400">{isEn ? 'Save Directory' : '存档文件夹路径'}</label>
              <div className="flex gap-2">
                <input
                  value={editGame.saveDir}
                  onChange={(e) => setEditGame({ ...editGame, saveDir: e.target.value })}
                  placeholder="C:\Users\...\SavedGames"
                  className="flex-1 px-3 py-1.5 rounded-lg bg-black/30 border border-white/10 text-xs text-white font-mono"
                />
                <button
                  onClick={() => handlePickDir('saveDir')}
                  className="px-3 py-1.5 rounded-lg bg-white/10 hover:bg-white/15 text-xs text-white cursor-pointer"
                >
                  {isEn ? 'Browse' : '选择目录'}
                </button>
                {editGame.saveDir && (
                  <button
                    onClick={() => WailsBridge.openDirectoryInExplorer(editGame.saveDir)}
                    className="p-1.5 rounded-lg bg-white/10 hover:bg-white/15 text-slate-200 cursor-pointer"
                  >
                    <FolderOpen className="w-4 h-4" />
                  </button>
                )}
              </div>
            </div>

            <div className="md:col-span-2 space-y-1">
              <label className="text-[11px] text-slate-400">{isEn ? 'Play Notes / Guides / Console Commands' : '游玩笔记 / 支线清单 / 常用控制台代码'}</label>
              <textarea
                rows={6}
                value={editGame.notes}
                onChange={(e) => setEditGame({ ...editGame, notes: e.target.value })}
                placeholder={isEn ? 'Write build ideas, mod load order, quest notes...' : '记录配装思路、Mod 加载顺序、全收集进度或控制台命令...'}
                className="w-full px-3 py-2 rounded-xl bg-black/30 border border-white/10 text-xs text-white leading-relaxed focus:outline-none focus:border-[var(--theme-primary)]"
              />
            </div>
          </div>

          <div className="flex items-center justify-between pt-2 border-t border-white/10">
            <button
              onClick={() => handleDeleteGame(editGame.id)}
              className="flex items-center gap-1.5 px-3 py-1.5 rounded-lg bg-rose-500/15 hover:bg-rose-500/25 text-rose-300 text-xs cursor-pointer"
            >
              <Trash2 className="w-3.5 h-3.5" />
              <span>{isEn ? 'Delete Game' : '删除此游戏'}</span>
            </button>
            <button
              onClick={handleSaveGameInfo}
              className="flex items-center gap-1.5 px-4 py-1.5 rounded-lg bg-[var(--theme-primary)] text-white text-xs font-medium cursor-pointer"
            >
              <Save className="w-3.5 h-3.5" />
              <span>{isEn ? 'Save Changes' : '保存配置与笔记'}</span>
            </button>
          </div>
        </div>
      )}
    </div>
  );
};
