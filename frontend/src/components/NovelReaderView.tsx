import { useState, useEffect, useRef, useCallback, useMemo } from 'react';
import {
  BookOpen,
  Search,
  Database,
  Plus,
  Trash2,
  RefreshCw,
  ChevronLeft,
  ChevronRight,
  List,
  Settings2,
  ArrowLeft,
  ArrowRightLeft,
  FileText,
  CheckCircle2,
  AlertCircle,
  Loader2,
  Bookmark,
  Link2,
  Upload,
  X,
  ArrowUpDown,
} from 'lucide-react';
import {
  WailsBridge,
  type NovelBookSource,
  type NovelAggregatedBook,
  type NovelShelfBook,
  type NovelChapterItem,
  type NovelChapterContent,
  type NovelBookSourceHit,
} from '../services/wailsBridge';
import type { Language } from '../i18n/translations';

interface NovelReaderViewProps {
  lang: Language;
}

type SubTab = 'shelf' | 'search' | 'sources';
type PaperTheme = 'parchment' | 'eyecare' | 'pure' | 'night';
type FontPreset = 'serif' | 'sans' | 'kaiti';

interface ReaderPrefs {
  paper: PaperTheme;
  font: FontPreset;
  fontSize: number;
  lineHeight: number;
  pageWidth: number;
}

const PREFS_KEY = 'lol_helper_novel_prefs_v1';

const DEFAULT_PREFS: ReaderPrefs = {
  paper: 'parchment',
  font: 'serif',
  fontSize: 18,
  lineHeight: 1.9,
  pageWidth: 780,
};

const PAPER_STYLES: Record<
  PaperTheme,
  { label: string; outer: string; card: string; text: string; muted: string; border: string; swatch: string }
> = {
  parchment: {
    label: '起点羊皮纸',
    outer: '#ebe2ce',
    card: '#f8f2e4',
    text: '#2b2318',
    muted: '#7c6b53',
    border: '#e2d5b8',
    swatch: '#f4ecd8',
  },
  eyecare: {
    label: '护眼豆沙绿',
    outer: '#d5e5cf',
    card: '#e7f2e3',
    text: '#1f2e1f',
    muted: '#577256',
    border: '#c7dcc0',
    swatch: '#dcebd6',
  },
  pure: {
    label: '极简纯白',
    outer: '#eef2f6',
    card: '#ffffff',
    text: '#1e293b',
    muted: '#64748b',
    border: '#e2e8f0',
    swatch: '#ffffff',
  },
  night: {
    label: '深夜墨水',
    outer: '#111318',
    card: '#1a1d24',
    text: '#cbd5e1',
    muted: '#7c8698',
    border: 'rgba(255,255,255,0.08)',
    swatch: '#1a1d24',
  },
};

const FONT_FAMILIES: Record<FontPreset, { label: string; css: string }> = {
  serif: {
    label: '宋体 (起点风)',
    css: '"Source Han Serif SC", "Noto Serif SC", "Songti SC", "SimSun", Georgia, serif',
  },
  sans: {
    label: '微软雅黑',
    css: '"PingFang SC", "Microsoft YaHei UI", "Microsoft YaHei", sans-serif',
  },
  kaiti: {
    label: '楷体书韵',
    css: '"KaiTi", "STKaiti", "Kaiti SC", serif',
  },
};

const COVER_GRADIENTS = [
  'from-amber-700 via-orange-800 to-stone-900',
  'from-sky-700 via-blue-800 to-slate-900',
  'from-emerald-700 via-teal-800 to-slate-900',
  'from-rose-700 via-red-800 to-stone-900',
  'from-indigo-700 via-violet-800 to-slate-900',
];

function coverGradientFor(name: string): string {
  let hash = 0;
  for (let i = 0; i < name.length; i++) {
    hash = (hash * 31 + name.charCodeAt(i)) >>> 0;
  }
  return COVER_GRADIENTS[hash % COVER_GRADIENTS.length];
}

function loadPrefs(): ReaderPrefs {
  try {
    const raw = localStorage.getItem(PREFS_KEY);
    if (raw) {
      return { ...DEFAULT_PREFS, ...JSON.parse(raw) };
    }
  } catch {
    // ignore
  }
  return DEFAULT_PREFS;
}

export function NovelReaderView({ lang }: NovelReaderViewProps) {
  const isEn = lang === 'en';
  const [subTab, setSubTab] = useState<SubTab>('shelf');
  const [shelf, setShelf] = useState<NovelShelfBook[]>([]);
  const [sources, setSources] = useState<NovelBookSource[]>([]);
  const [searchQuery, setSearchQuery] = useState('');
  const [searchResults, setSearchResults] = useState<NovelAggregatedBook[]>([]);
  const [isSearching, setIsSearching] = useState(false);
  const [isTestingSources, setIsTestingSources] = useState(false);

  // Source import & list filter
  const [showImportPanel, setShowImportPanel] = useState(false);
  const [importUrl, setImportUrl] = useState('');
  const [importJson, setImportJson] = useState('');
  const [sourceFilter, setSourceFilter] = useState('');
  const [sourceLimit, setSourceLimit] = useState(80);
  const [notice, setNotice] = useState<{ kind: 'ok' | 'err'; text: string } | null>(null);

  // Active reading session
  const [readingBook, setReadingBook] = useState<NovelShelfBook | null>(null);
  const [toc, setToc] = useState<NovelChapterItem[]>([]);
  const [chapterIdx, setChapterIdx] = useState(0);
  const [chapterData, setChapterData] = useState<NovelChapterContent | null>(null);
  const [isLoadingChapter, setIsLoadingChapter] = useState(false);
  const [isLoadingToc, setIsLoadingToc] = useState(false);
  const [showTocDrawer, setShowTocDrawer] = useState(false);
  const [tocFilter, setTocFilter] = useState('');
  const [tocReversed, setTocReversed] = useState(false);
  const [showSettingsPop, setShowSettingsPop] = useState(false);
  const [showSourceSwitcher, setShowSourceSwitcher] = useState(false);
  const [isRefreshingSources, setIsRefreshingSources] = useState(false);

  const [prefs, setPrefs] = useState<ReaderPrefs>(() => loadPrefs());
  const readerScrollRef = useRef<HTMLDivElement>(null);
  const chapterCacheRef = useRef<Map<string, NovelChapterContent>>(new Map());

  const updatePrefs = (patch: Partial<ReaderPrefs>) => {
    setPrefs((prev) => {
      const next = { ...prev, ...patch };
      try {
        localStorage.setItem(PREFS_KEY, JSON.stringify(next));
      } catch {
        // ignore
      }
      return next;
    });
  };

  const flashNotice = (kind: 'ok' | 'err', text: string) => {
    setNotice({ kind, text });
    window.setTimeout(() => {
      setNotice((cur) => (cur?.text === text ? null : cur));
    }, 4000);
  };

  const refreshData = useCallback(async () => {
    try {
      const [sList, bList] = await Promise.all([
        WailsBridge.novelListSources(),
        WailsBridge.novelListShelf(),
      ]);
      setSources(Array.isArray(sList) ? sList : []);
      setShelf(Array.isArray(bList) ? bList : []);
    } catch {
      // ignore
    }
  }, []);

  useEffect(() => {
    refreshData();
  }, [refreshData]);

  const inShelfMap = useMemo(() => {
    const m = new Map<string, NovelShelfBook>();
    for (const b of shelf) {
      m.set(b.id, b);
      m.set(b.name, b);
    }
    return m;
  }, [shelf]);

  const handleSearch = async (overrideQuery?: string) => {
    const q = (overrideQuery ?? searchQuery).trim();
    if (!q) return;
    if (overrideQuery !== undefined) setSearchQuery(overrideQuery);
    setSubTab('search');
    setIsSearching(true);
    setNotice(null);
    try {
      const res = await WailsBridge.novelSearch(q);
      setSearchResults(Array.isArray(res) ? res : []);
      if (!res || res.length === 0) {
        flashNotice('err', '未搜到匹配书籍，可尝试换个关键词或导入更多 Legado 书源');
      }
    } catch (e: any) {
      flashNotice('err', String(e?.message || e));
    } finally {
      setIsSearching(false);
    }
  };

  const loadChapter = useCallback(
    async (book: NovelShelfBook, list: NovelChapterItem[], idx: number) => {
      if (idx < 0 || idx >= list.length) return;
      const item = list[idx];
      setChapterIdx(idx);
      setShowTocDrawer(false);

      const cacheKey = `${book.sourceId}|${item.url}`;
      const cached = chapterCacheRef.current.get(cacheKey);
      if (cached) {
        setChapterData(cached);
        readerScrollRef.current?.scrollTo({ top: 0, behavior: 'auto' });
      } else {
        setIsLoadingChapter(true);
        try {
          const data = await WailsBridge.novelGetChapterContent(book.sourceId, item.url, item.title);
          chapterCacheRef.current.set(cacheKey, data);
          setChapterData(data);
          readerScrollRef.current?.scrollTo({ top: 0, behavior: 'auto' });
        } catch (e: any) {
          setChapterData({
            title: item.title,
            paragraphs: [`加载本章正文失败：${String(e?.message || e)}`, '可尝试点击右上角「换源」切换到其他备用书源。'],
            wordCount: 0,
            sourceName: book.sourceName,
          });
        } finally {
          setIsLoadingChapter(false);
        }
      }

      // Persist reading progress if book is already on shelf
      const updatedBook: NovelShelfBook = {
        ...book,
        chapterIndex: idx,
        chapterTitle: item.title,
        totalChapters: list.length,
        updatedAt: Date.now(),
      };
      setReadingBook(updatedBook);
      if (inShelfMap.has(book.id)) {
        WailsBridge.novelSaveShelfBook(updatedBook).then(refreshData).catch(() => {});
      }

      // Silent prefetch of next chapter for zero-wait Qidian page turn
      if (idx + 1 < list.length) {
        const nextItem = list[idx + 1];
        const nextKey = `${book.sourceId}|${nextItem.url}`;
        if (!chapterCacheRef.current.has(nextKey)) {
          WailsBridge.novelGetChapterContent(book.sourceId, nextItem.url, nextItem.title)
            .then((nextData) => {
              if (nextData && nextData.paragraphs.length > 0) {
                chapterCacheRef.current.set(nextKey, nextData);
              }
            })
            .catch(() => {});
        }
      }
    },
    [inShelfMap, refreshData]
  );

  const openBookForReading = async (book: NovelShelfBook) => {
    setReadingBook(book);
    setToc([]);
    setChapterData(null);
    setIsLoadingToc(true);
    try {
      const chapters = await WailsBridge.novelGetToc(book.sourceId, book.bookUrl);
      setToc(chapters);
      if (chapters.length > 0) {
        const startIdx = Math.max(0, Math.min(book.chapterIndex || 0, chapters.length - 1));
        await loadChapter(book, chapters, startIdx);
      } else {
        setChapterData({
          title: book.name,
          paragraphs: ['当前书源未解析到章节目录，请点击右上角「换源」尝试其他书源。'],
          wordCount: 0,
          sourceName: book.sourceName,
        });
      }
    } catch (e: any) {
      setChapterData({
        title: book.name,
        paragraphs: [`获取目录失败：${String(e?.message || e)}`],
        wordCount: 0,
        sourceName: book.sourceName,
      });
    } finally {
      setIsLoadingToc(false);
    }
  };

  const openAggregatedBook = async (agg: NovelAggregatedBook, hitIndex = 0) => {
    const hit = agg.sources[hitIndex] || agg.sources[0];
    if (!hit) return;
    const existing = inShelfMap.get(agg.key) || inShelfMap.get(agg.name);
    const shelfBook: NovelShelfBook = existing
      ? {
          ...existing,
          sources: agg.sources,
          sourceId: hit.sourceId,
          sourceName: hit.sourceName,
          bookUrl: hit.bookUrl,
        }
      : {
          id: agg.key,
          name: agg.name,
          author: agg.author || '未知作者',
          coverUrl: agg.coverUrl,
          intro: agg.intro,
          kind: agg.kind,
          lastChapter: agg.lastChapter,
          sourceId: hit.sourceId,
          sourceName: hit.sourceName,
          bookUrl: hit.bookUrl,
          sources: agg.sources,
          isLocal: false,
          chapterIndex: 0,
          chapterTitle: '',
          totalChapters: 0,
          scrollPercent: 0,
          updatedAt: Date.now(),
        };
    await openBookForReading(shelfBook);
  };

  const handleSwitchSource = async (hit: NovelBookSourceHit) => {
    if (!readingBook) return;
    setShowSourceSwitcher(false);
    const curTitle = toc[chapterIdx]?.title || readingBook.chapterTitle || '';
    const switched: NovelShelfBook = {
      ...readingBook,
      sourceId: hit.sourceId,
      sourceName: hit.sourceName,
      bookUrl: hit.bookUrl,
    };
    setReadingBook(switched);
    setIsLoadingToc(true);
    try {
      const chapters = await WailsBridge.novelGetToc(hit.sourceId, hit.bookUrl);
      setToc(chapters);
      // Fuzzy align chapter index by title, else keep same index clamped
      let targetIdx = Math.min(chapterIdx, Math.max(0, chapters.length - 1));
      if (curTitle && chapters.length > 0) {
        const cleanCur = curTitle.replace(/\s+/g, '');
        const exact = chapters.findIndex((c) => c.title.replace(/\s+/g, '') === cleanCur);
        if (exact >= 0) {
          targetIdx = exact;
        } else {
          const partial = chapters.findIndex(
            (c) => cleanCur.includes(c.title.replace(/\s+/g, '')) || c.title.replace(/\s+/g, '').includes(cleanCur)
          );
          if (partial >= 0) targetIdx = partial;
        }
      }
      if (chapters.length > 0) {
        await loadChapter(switched, chapters, targetIdx);
      }
    } finally {
      setIsLoadingToc(false);
    }
  };

  const handleResearchSourcesForBook = async () => {
    if (!readingBook || readingBook.isLocal) return;
    setIsRefreshingSources(true);
    try {
      const res = await WailsBridge.novelSearch(readingBook.name);
      const normName = readingBook.name.replace(/[《》\s]/g, '').toLowerCase();
      const matched = res.find((b) => b.name.replace(/[《》\s]/g, '').toLowerCase() === normName) || res[0];
      if (matched && matched.sources.length > 0) {
        const merged = [...(readingBook.sources || [])];
        for (const hit of matched.sources) {
          if (!merged.some((x) => x.sourceId === hit.sourceId)) {
            merged.push(hit);
          }
        }
        const updated = { ...readingBook, sources: merged };
        setReadingBook(updated);
        if (inShelfMap.has(updated.id)) {
          await WailsBridge.novelSaveShelfBook(updated);
          await refreshData();
        }
      }
    } finally {
      setIsRefreshingSources(false);
    }
  };

  const handleAddToShelf = async (book: NovelShelfBook) => {
    await WailsBridge.novelSaveShelfBook(book);
    await refreshData();
    flashNotice('ok', `已将《${book.name}》加入书架`);
  };

  const handleImportLocalTXT = async () => {
    try {
      const book = await WailsBridge.novelImportLocalTXT();
      if (book) {
        await refreshData();
        flashNotice('ok', `已导入本地小说《${book.name}》（共 ${book.totalChapters} 章）`);
      }
    } catch (e: any) {
      flashNotice('err', String(e?.message || e));
    }
  };

  // Keyboard navigation while reading (Left/Right for chapter, Esc for drawers)
  useEffect(() => {
    if (!readingBook) return;
    const onKey = (e: KeyboardEvent) => {
      if (e.target instanceof HTMLInputElement || e.target instanceof HTMLTextAreaElement) return;
      if (e.key === 'ArrowLeft' && chapterIdx > 0) {
        e.preventDefault();
        loadChapter(readingBook, toc, chapterIdx - 1);
      } else if (e.key === 'ArrowRight' && chapterIdx + 1 < toc.length) {
        e.preventDefault();
        loadChapter(readingBook, toc, chapterIdx + 1);
      } else if (e.key === 'Escape') {
        setShowTocDrawer(false);
        setShowSettingsPop(false);
        setShowSourceSwitcher(false);
      }
    };
    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  }, [readingBook, chapterIdx, toc, loadChapter]);

  const displayedToc = useMemo(() => {
    const q = tocFilter.trim().toLowerCase();
    const base = q ? toc.filter((c) => c.title.toLowerCase().includes(q)) : toc;
    return tocReversed ? [...base].reverse() : base;
  }, [toc, tocFilter, tocReversed]);

  // =========================================================================
  // VIEW A: QIDIAN-STYLE IMMERSIVE READING CANVAS
  // =========================================================================
  if (readingBook) {
    const paper = PAPER_STYLES[prefs.paper];
    const font = FONT_FAMILIES[prefs.font];
    const isSaved = inShelfMap.has(readingBook.id);

    return (
      <div
        className="rounded-2xl overflow-hidden border flex flex-col relative transition-colors duration-200"
        style={{
          backgroundColor: paper.outer,
          borderColor: paper.border,
          minHeight: 'calc(100vh - 135px)',
          maxHeight: 'calc(100vh - 135px)',
        }}
      >
        {/* Qidian-style Sticky Top Reading Bar */}
        <div
          className="h-12 px-4 flex items-center justify-between gap-3 border-b shrink-0 z-20"
          style={{
            backgroundColor: paper.card,
            borderColor: paper.border,
            color: paper.text,
          }}
        >
          <div className="flex items-center gap-2.5 min-w-0">
            <button
              onClick={() => {
                setReadingBook(null);
                setShowTocDrawer(false);
                setShowSettingsPop(false);
                setShowSourceSwitcher(false);
              }}
              className="px-2.5 py-1 rounded-lg text-xs font-medium flex items-center gap-1 cursor-pointer transition-opacity hover:opacity-80"
              style={{ border: `1px solid ${paper.border}`, color: paper.text }}
            >
              <ArrowLeft className="w-3.5 h-3.5" />
              <span>返回</span>
            </button>
            <div className="min-w-0">
              <div className="text-xs font-bold truncate" style={{ color: paper.text }}>
                《{readingBook.name}》
              </div>
              <div className="text-[10.5px] truncate" style={{ color: paper.muted }}>
                {readingBook.author} · 来源：{readingBook.sourceName}
              </div>
            </div>
          </div>

          <div className="flex items-center gap-1.5 shrink-0">
            {!isSaved && (
              <button
                onClick={() => handleAddToShelf(readingBook)}
                className="px-2.5 py-1 rounded-lg text-[11px] font-semibold flex items-center gap-1 cursor-pointer bg-amber-600 text-white hover:brightness-110"
              >
                <Bookmark className="w-3 h-3" />
                <span>加入书架</span>
              </button>
            )}
            {!readingBook.isLocal && (
              <button
                onClick={() => {
                  setShowSourceSwitcher((v) => !v);
                  setShowSettingsPop(false);
                }}
                className="px-2.5 py-1 rounded-lg text-[11px] font-medium flex items-center gap-1 cursor-pointer"
                style={{ border: `1px solid ${paper.border}`, color: paper.text }}
              >
                <ArrowRightLeft className="w-3 h-3" />
                <span>换源 ({Math.max(1, readingBook.sources?.length || 1)})</span>
              </button>
            )}
            <button
              onClick={() => {
                setShowTocDrawer((v) => !v);
                setShowSettingsPop(false);
              }}
              className="px-2.5 py-1 rounded-lg text-[11px] font-medium flex items-center gap-1 cursor-pointer"
              style={{ border: `1px solid ${paper.border}`, color: paper.text }}
            >
              <List className="w-3.5 h-3.5" />
              <span>目录 ({toc.length})</span>
            </button>
            <button
              onClick={() => {
                setShowSettingsPop((v) => !v);
                setShowTocDrawer(false);
              }}
              className="px-2.5 py-1 rounded-lg text-[11px] font-medium flex items-center gap-1 cursor-pointer"
              style={{ border: `1px solid ${paper.border}`, color: paper.text }}
            >
              <Settings2 className="w-3.5 h-3.5" />
              <span>排版</span>
            </button>
          </div>
        </div>

        {/* Typography & Paper Popover (Qidian Reading Settings) */}
        {showSettingsPop && (
          <div
            className="absolute right-4 top-14 w-72 rounded-xl p-4 shadow-2xl border z-30 space-y-3.5"
            style={{ backgroundColor: paper.card, borderColor: paper.border, color: paper.text }}
          >
            <div className="flex items-center justify-between">
              <span className="text-xs font-bold">阅读排版设置</span>
              <button onClick={() => setShowSettingsPop(false)} className="cursor-pointer opacity-70 hover:opacity-100">
                <X className="w-3.5 h-3.5" />
              </button>
            </div>

            {/* Paper Theme */}
            <div className="space-y-1.5">
              <div className="text-[11px]" style={{ color: paper.muted }}>纸张底色</div>
              <div className="grid grid-cols-4 gap-2">
                {(Object.keys(PAPER_STYLES) as PaperTheme[]).map((k) => {
                  const st = PAPER_STYLES[k];
                  const active = prefs.paper === k;
                  return (
                    <button
                      key={k}
                      onClick={() => updatePrefs({ paper: k })}
                      className="flex flex-col items-center gap-1 cursor-pointer"
                    >
                      <span
                        className="w-8 h-8 rounded-full border-2 transition-transform"
                        style={{
                          backgroundColor: st.swatch,
                          borderColor: active ? '#d97706' : st.border,
                          transform: active ? 'scale(1.08)' : 'none',
                        }}
                      />
                      <span className="text-[10px]" style={{ color: active ? '#d97706' : paper.muted }}>
                        {st.label.slice(0, 3)}
                      </span>
                    </button>
                  );
                })}
              </div>
            </div>

            {/* Font Family */}
            <div className="space-y-1.5">
              <div className="text-[11px]" style={{ color: paper.muted }}>正文字体</div>
              <div className="grid grid-cols-3 gap-1.5">
                {(Object.keys(FONT_FAMILIES) as FontPreset[]).map((fk) => (
                  <button
                    key={fk}
                    onClick={() => updatePrefs({ font: fk })}
                    className="py-1.5 rounded-lg text-[11px] cursor-pointer"
                    style={{
                      border: `1px solid ${prefs.font === fk ? '#d97706' : paper.border}`,
                      color: prefs.font === fk ? '#d97706' : paper.text,
                      fontWeight: prefs.font === fk ? 600 : 400,
                    }}
                  >
                    {FONT_FAMILIES[fk].label.split(' ')[0]}
                  </button>
                ))}
              </div>
            </div>

            {/* Font Size */}
            <div className="flex items-center justify-between">
              <span className="text-[11px]" style={{ color: paper.muted }}>字号</span>
              <div className="flex items-center gap-2">
                <button
                  onClick={() => updatePrefs({ fontSize: Math.max(14, prefs.fontSize - 1) })}
                  className="px-2.5 py-1 rounded-md text-xs cursor-pointer"
                  style={{ border: `1px solid ${paper.border}` }}
                >
                  A-
                </button>
                <span className="text-xs font-mono w-7 text-center">{prefs.fontSize}</span>
                <button
                  onClick={() => updatePrefs({ fontSize: Math.min(28, prefs.fontSize + 1) })}
                  className="px-2.5 py-1 rounded-md text-xs cursor-pointer"
                  style={{ border: `1px solid ${paper.border}` }}
                >
                  A+
                </button>
              </div>
            </div>

            {/* Line Height & Width */}
            <div className="flex items-center justify-between">
              <span className="text-[11px]" style={{ color: paper.muted }}>行距</span>
              <div className="flex gap-1.5">
                {[1.7, 1.9, 2.15].map((lh) => (
                  <button
                    key={lh}
                    onClick={() => updatePrefs({ lineHeight: lh })}
                    className="px-2 py-0.5 rounded text-[11px] font-mono cursor-pointer"
                    style={{
                      border: `1px solid ${prefs.lineHeight === lh ? '#d97706' : paper.border}`,
                      color: prefs.lineHeight === lh ? '#d97706' : paper.text,
                    }}
                  >
                    {lh}x
                  </button>
                ))}
              </div>
            </div>

            <div className="flex items-center justify-between">
              <span className="text-[11px]" style={{ color: paper.muted }}>页面宽度</span>
              <div className="flex gap-1.5">
                {[
                  { label: '标准', val: 780 },
                  { label: '宽屏', val: 940 },
                ].map((w) => (
                  <button
                    key={w.val}
                    onClick={() => updatePrefs({ pageWidth: w.val })}
                    className="px-2.5 py-0.5 rounded text-[11px] cursor-pointer"
                    style={{
                      border: `1px solid ${prefs.pageWidth === w.val ? '#d97706' : paper.border}`,
                      color: prefs.pageWidth === w.val ? '#d97706' : paper.text,
                    }}
                  >
                    {w.label}
                  </button>
                ))}
              </div>
            </div>
          </div>
        )}

        {/* Source Switcher Popover (always available for online books + live re-search) */}
        {showSourceSwitcher && !readingBook.isLocal && (
          <div
            className="absolute right-4 top-14 w-80 rounded-xl p-3.5 shadow-2xl border z-30 space-y-2.5"
            style={{ backgroundColor: paper.card, borderColor: paper.border, color: paper.text }}
          >
            <div className="flex items-center justify-between pb-1.5 border-b" style={{ borderColor: paper.border }}>
              <span className="text-xs font-bold">切换书源（自动对齐章节进度）</span>
              <div className="flex items-center gap-1.5">
                <button
                  disabled={isRefreshingSources}
                  onClick={handleResearchSourcesForBook}
                  className="px-2 py-0.5 rounded text-[10.5px] flex items-center gap-1 cursor-pointer hover:opacity-80 disabled:opacity-50"
                  style={{ border: `1px solid ${paper.border}`, color: paper.text }}
                  title="重新并发搜索所有已启用书源"
                >
                  <RefreshCw className={`w-3 h-3 ${isRefreshingSources ? 'animate-spin' : ''}`} />
                  <span>{isRefreshingSources ? '搜源中...' : '搜更多源'}</span>
                </button>
                <button onClick={() => setShowSourceSwitcher(false)} className="cursor-pointer opacity-70">
                  <X className="w-3.5 h-3.5" />
                </button>
              </div>
            </div>
            <div className="max-h-64 overflow-y-auto space-y-1.5">
              {(readingBook.sources && readingBook.sources.length > 0
                ? readingBook.sources
                : [
                    {
                      sourceId: readingBook.sourceId,
                      sourceName: readingBook.sourceName,
                      bookUrl: readingBook.bookUrl,
                      lastChapter: readingBook.lastChapter,
                      latencyMs: 0,
                    },
                  ]
              ).map((hit) => {
                const active = hit.sourceId === readingBook.sourceId;
                return (
                  <button
                    key={hit.sourceId}
                    onClick={() => handleSwitchSource(hit)}
                    className="w-full text-left p-2 rounded-lg text-xs transition-opacity hover:opacity-90 cursor-pointer flex items-center justify-between gap-2"
                    style={{
                      border: `1px solid ${active ? '#d97706' : paper.border}`,
                      backgroundColor: active ? 'rgba(217,119,6,0.1)' : 'transparent',
                    }}
                  >
                    <div className="min-w-0">
                      <div className="font-semibold truncate">{hit.sourceName}</div>
                      {hit.lastChapter && (
                        <div className="text-[10.5px] truncate" style={{ color: paper.muted }}>
                          {hit.lastChapter}
                        </div>
                      )}
                    </div>
                    <span className="text-[10px] font-mono shrink-0" style={{ color: active ? '#d97706' : paper.muted }}>
                      {active ? '当前' : hit.latencyMs > 0 ? `${hit.latencyMs}ms` : '切换'}
                    </span>
                  </button>
                );
              })}
            </div>
            {(readingBook.sources?.length || 1) <= 1 && (
              <div className="text-[10.5px] leading-relaxed pt-1 border-t" style={{ borderColor: paper.border, color: paper.muted }}>
                当前仅命中 1 个书源。前往「书源管理」导入更多 Legado 书源后，点上方「搜更多源」即可在此一键切换！
              </div>
            )}
          </div>
        )}

        {/* TOC Slide-Over Drawer */}
        {showTocDrawer && (
          <div className="absolute inset-y-12 left-0 w-80 max-w-[85%] z-30 shadow-2xl border-r flex flex-col"
            style={{ backgroundColor: paper.card, borderColor: paper.border, color: paper.text }}
          >
            <div className="p-3 border-b space-y-2" style={{ borderColor: paper.border }}>
              <div className="flex items-center justify-between">
                <span className="text-xs font-bold">目录 · 共 {toc.length} 章</span>
                <div className="flex items-center gap-1.5">
                  <button
                    onClick={() => setTocReversed((v) => !v)}
                    className="p-1 rounded cursor-pointer opacity-75 hover:opacity-100"
                    title="正序/倒序"
                  >
                    <ArrowUpDown className="w-3.5 h-3.5" />
                  </button>
                  <button onClick={() => setShowTocDrawer(false)} className="p-1 rounded cursor-pointer opacity-75 hover:opacity-100">
                    <X className="w-3.5 h-3.5" />
                  </button>
                </div>
              </div>
              <input
                value={tocFilter}
                onChange={(e) => setTocFilter(e.target.value)}
                placeholder="筛选章节名..."
                className="w-full px-2.5 py-1.5 rounded-lg text-xs focus:outline-none"
                style={{ backgroundColor: paper.outer, color: paper.text, border: `1px solid ${paper.border}` }}
              />
            </div>
            <div className="flex-1 overflow-y-auto divide-y" style={{ borderColor: paper.border }}>
              {displayedToc.map((ch) => {
                const active = ch.index === chapterIdx;
                return (
                  <button
                    key={ch.index}
                    onClick={() => loadChapter(readingBook, toc, ch.index)}
                    className="w-full text-left px-3.5 py-2.5 text-xs truncate cursor-pointer transition-colors"
                    style={{
                      color: active ? '#d97706' : paper.text,
                      fontWeight: active ? 700 : 400,
                      backgroundColor: active ? 'rgba(217,119,6,0.08)' : 'transparent',
                    }}
                  >
                    {ch.title}
                  </button>
                );
              })}
            </div>
          </div>
        )}

        {/* Main Centered Qidian Paper Scroll Canvas */}
        <div ref={readerScrollRef} className="flex-1 overflow-y-auto px-3 sm:px-6 py-5">
          <article
            className="mx-auto rounded-xl border px-6 sm:px-14 py-9 sm:py-12 shadow-sm transition-all"
            style={{
              maxWidth: `${prefs.pageWidth}px`,
              backgroundColor: paper.card,
              borderColor: paper.border,
              color: paper.text,
              fontFamily: font.css,
            }}
          >
            {isLoadingToc || isLoadingChapter ? (
              <div className="py-24 flex flex-col items-center justify-center gap-3" style={{ color: paper.muted }}>
                <Loader2 className="w-6 h-6 animate-spin" />
                <span className="text-xs font-sans">
                  {isLoadingToc ? '正在拉取章节目录...' : '正在加载本章正文...'}
                </span>
              </div>
            ) : chapterData ? (
              <>
                <header className="pb-6 mb-7 border-b" style={{ borderColor: paper.border }}>
                  <h1 className="text-2xl sm:text-[26px] font-bold tracking-tight leading-snug">
                    {chapterData.title}
                  </h1>
                  <div className="mt-2.5 flex flex-wrap items-center gap-3 text-xs font-sans" style={{ color: paper.muted }}>
                    <span>书名：{readingBook.name}</span>
                    <span>作者：{readingBook.author}</span>
                    {chapterData.wordCount > 0 && <span>本章约 {chapterData.wordCount} 字</span>}
                    <span>进度：{chapterIdx + 1} / {Math.max(1, toc.length)}</span>
                  </div>
                </header>

                <div
                  className="space-y-4 select-text"
                  style={{
                    fontSize: `${prefs.fontSize}px`,
                    lineHeight: prefs.lineHeight,
                  }}
                >
                  {chapterData.paragraphs.map((p, i) => (
                    <p key={i} style={{ textIndent: '2em' }}>
                      {p}
                    </p>
                  ))}
                </div>

                {/* Bottom Qidian Chapter Footer Navigation */}
                <footer
                  className="mt-12 pt-6 border-t flex items-center justify-between gap-3 font-sans"
                  style={{ borderColor: paper.border }}
                >
                  <button
                    disabled={chapterIdx <= 0}
                    onClick={() => loadChapter(readingBook, toc, chapterIdx - 1)}
                    className="flex-1 py-2.5 rounded-xl text-xs font-medium flex items-center justify-center gap-1.5 cursor-pointer disabled:opacity-35 transition-opacity hover:opacity-80"
                    style={{ border: `1px solid ${paper.border}`, color: paper.text }}
                  >
                    <ChevronLeft className="w-4 h-4" />
                    <span>上一章 (←)</span>
                  </button>
                  <button
                    onClick={() => setShowTocDrawer(true)}
                    className="px-5 py-2.5 rounded-xl text-xs font-medium cursor-pointer transition-opacity hover:opacity-80"
                    style={{ border: `1px solid ${paper.border}`, color: paper.text }}
                  >
                    目录
                  </button>
                  <button
                    disabled={chapterIdx + 1 >= toc.length}
                    onClick={() => loadChapter(readingBook, toc, chapterIdx + 1)}
                    className="flex-1 py-2.5 rounded-xl text-xs font-semibold flex items-center justify-center gap-1.5 cursor-pointer disabled:opacity-35 transition-opacity hover:opacity-90"
                    style={{ backgroundColor: '#d97706', color: '#ffffff' }}
                  >
                    <span>下一章 (→)</span>
                    <ChevronRight className="w-4 h-4" />
                  </button>
                </footer>
              </>
            ) : null}
          </article>
        </div>
      </div>
    );
  }

  // =========================================================================
  // VIEW B: BOOKSHELF / AGGREGATED SEARCH / BOOK SOURCE MANAGER
  // =========================================================================
  const enabledCount = sources.filter((s) => s.enabled).length;

  return (
    <div className="space-y-4">
      {/* Top Header Bar (Matches App Apple-Card & Segmented Style) */}
      <div className="apple-card p-4 space-y-3">
        <div className="flex flex-wrap items-center justify-between gap-3">
          <div className="flex items-center gap-3 min-w-0">
            <div className="w-10 h-10 rounded-xl bg-amber-500/15 text-amber-400 border border-amber-500/30 flex items-center justify-center shrink-0">
              <BookOpen className="w-5 h-5" />
            </div>
            <div className="min-w-0">
              <div className="text-sm font-semibold text-white flex flex-wrap items-center gap-2">
                <span>{isEn ? 'Novel Reader (Legado Compatible)' : '小说阅读器（兼容 Legado 3.0 书源）'}</span>
                <span className="text-[10px] px-2 py-0.5 rounded-full bg-white/[0.06] text-slate-300 font-mono">
                  {shelf.length} 本在架 · {enabledCount}/{sources.length} 书源启用
                </span>
              </div>
              <div className="text-[11px] text-slate-400 mt-0.5">
                多书源并发聚合去重 · 一键换源对齐进度 · 起点风护眼排版 · 支持本地 TXT 智能分章
              </div>
            </div>
          </div>

          <div className="flex items-center gap-2 shrink-0">
            <div className="apple-segmented inline-flex text-xs">
              {[
                { id: 'shelf' as SubTab, label: '我的书架', icon: BookOpen },
                { id: 'search' as SubTab, label: '聚合搜书', icon: Search },
                { id: 'sources' as SubTab, label: '书源管理', icon: Database },
              ].map((t) => {
                const Icon = t.icon;
                const active = subTab === t.id;
                return (
                  <button
                    key={t.id}
                    onClick={() => setSubTab(t.id)}
                    className={`px-3 py-1.5 rounded-lg flex items-center gap-1.5 cursor-pointer transition-all ${
                      active
                        ? 'bg-[var(--theme-primary)] text-white font-semibold'
                        : 'text-slate-400 hover:text-white'
                    }`}
                  >
                    <Icon className="w-3.5 h-3.5" />
                    <span>{t.label}</span>
                  </button>
                );
              })}
            </div>

            <button
              onClick={handleImportLocalTXT}
              className="px-3 py-1.5 rounded-lg bg-white/[0.06] hover:bg-white/[0.12] border border-white/10 text-xs text-slate-200 flex items-center gap-1.5 cursor-pointer"
              title="导入本地 .txt 小说"
            >
              <FileText className="w-3.5 h-3.5 text-amber-400" />
              <span>导入 TXT</span>
            </button>
          </div>
        </div>

        {/* Inline Quick Search Bar (always accessible from Shelf & Search) */}
        {subTab !== 'sources' && (
          <div className="flex flex-wrap items-center gap-2">
            <div className="flex-1 min-w-[220px] relative">
              <Search className="w-3.5 h-3.5 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2" />
              <input
                value={searchQuery}
                onChange={(e) => setSearchQuery(e.target.value)}
                onKeyDown={(e) => {
                  if (e.key === 'Enter') handleSearch();
                }}
                placeholder="输入书名或作者，多书源并发聚合搜索（内置公版演示可搜：三国演义 / 西游记 / 红楼梦）"
                className="w-full pl-9 pr-3 py-2 rounded-xl surface-inset text-xs text-slate-100 placeholder:text-slate-500 focus:outline-none"
              />
            </div>
            <button
              disabled={isSearching || !searchQuery.trim()}
              onClick={() => handleSearch()}
              className="px-4 py-2 rounded-xl bg-[var(--theme-primary)] hover:brightness-110 disabled:opacity-50 text-white text-xs font-semibold flex items-center gap-1.5 cursor-pointer"
            >
              {isSearching ? <Loader2 className="w-3.5 h-3.5 animate-spin" /> : <Search className="w-3.5 h-3.5" />}
              <span>{isSearching ? '并发搜书中...' : '聚合搜书'}</span>
            </button>
          </div>
        )}

        {notice && (
          <div
            className={`px-3 py-2 rounded-lg border text-xs flex items-center gap-2 ${
              notice.kind === 'ok'
                ? 'bg-emerald-500/12 border-emerald-500/30 text-emerald-300'
                : 'bg-rose-500/12 border-rose-500/30 text-rose-300'
            }`}
          >
            {notice.kind === 'ok' ? (
              <CheckCircle2 className="w-3.5 h-3.5 shrink-0" />
            ) : (
              <AlertCircle className="w-3.5 h-3.5 shrink-0" />
            )}
            <span>{notice.text}</span>
          </div>
        )}
      </div>

      {/* TAB 1: BOOKSHELF */}
      {subTab === 'shelf' && (
        <section className="apple-group">
          <div className="apple-group-row space-y-3">
            {shelf.length === 0 ? (
              <div className="py-10 text-center space-y-3">
                <div className="text-sm font-semibold text-white">书架还是空的，来挑一本开始阅读吧</div>
                <p className="text-xs text-slate-400 max-w-md mx-auto">
                  支持导入标准「阅读 Legado 3.0」JSON 书源，也内置了公版名著演示源，并支持直接导入本地 .txt 小说。
                </p>
                <div className="flex flex-wrap items-center justify-center gap-2 pt-1">
                  {['三国演义', '西游记', '红楼梦', '水浒传'].map((demo) => (
                    <button
                      key={demo}
                      onClick={() => handleSearch(demo)}
                      className="px-3 py-1.5 rounded-lg bg-white/[0.06] hover:bg-white/[0.12] border border-white/10 text-xs text-slate-200 cursor-pointer"
                    >
                      试搜《{demo}》
                    </button>
                  ))}
                  <button
                    onClick={handleImportLocalTXT}
                    className="px-3 py-1.5 rounded-lg bg-[var(--theme-primary)] text-white text-xs font-medium cursor-pointer"
                  >
                    + 导入本地 TXT
                  </button>
                </div>
              </div>
            ) : (
              <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-3">
                {shelf.map((book) => (
                  <div
                    key={book.id}
                    onClick={() => openBookForReading(book)}
                    className="p-3 rounded-xl border border-white/10 bg-white/[0.03] hover:bg-white/[0.06] transition-all flex gap-3 cursor-pointer group"
                  >
                    {/* Book Cover / Classic Spine */}
                    <div
                      className={`w-16 h-22 rounded-lg shrink-0 overflow-hidden border border-white/15 bg-gradient-to-br ${coverGradientFor(book.name)} flex flex-col justify-between p-2 shadow-sm`}
                    >
                      {book.coverUrl ? (
                        <img src={book.coverUrl} alt={book.name} className="w-full h-full object-cover rounded" />
                      ) : (
                        <>
                          <div className="text-[11px] font-bold text-white leading-tight line-clamp-3">
                            {book.name}
                          </div>
                          <div className="text-[9px] text-white/75 truncate">{book.author}</div>
                        </>
                      )}
                    </div>

                    <div className="flex-1 min-w-0 flex flex-col justify-between">
                      <div>
                        <div className="flex items-start justify-between gap-1">
                          <div className="text-[13px] font-semibold text-white truncate">{book.name}</div>
                          <button
                            onClick={async (e) => {
                              e.stopPropagation();
                              await WailsBridge.novelRemoveShelfBook(book.id);
                              await refreshData();
                            }}
                            className="p-1 rounded text-slate-500 hover:text-rose-400 opacity-0 group-hover:opacity-100 cursor-pointer shrink-0"
                            title="移出书架"
                          >
                            <Trash2 className="w-3.5 h-3.5" />
                          </button>
                        </div>
                        <div className="text-[11px] text-slate-400 truncate mt-0.5">
                          {book.author} · {book.sourceName}
                        </div>
                        <div className="text-[11px] text-amber-400/90 truncate mt-1">
                          读至：{book.chapterTitle || '第一章'}
                        </div>
                      </div>

                      <div className="flex items-center justify-between pt-1.5 text-[10px] text-slate-400 font-mono">
                        <span>
                          {book.totalChapters > 0
                            ? `${book.chapterIndex + 1} / ${book.totalChapters} 章`
                            : '点击开始阅读'}
                        </span>
                        <span className="text-[var(--theme-primary)] font-sans font-medium">继续阅读 →</span>
                      </div>
                    </div>
                  </div>
                ))}
              </div>
            )}
          </div>
        </section>
      )}

      {/* TAB 2: AGGREGATED MULTI-SOURCE SEARCH */}
      {subTab === 'search' && (
        <section className="apple-group">
          <div className="apple-group-row space-y-3">
            {searchResults.length === 0 && !isSearching ? (
              <div className="py-10 text-center space-y-3">
                <div className="text-xs text-slate-400">
                  输入书名点击「聚合搜书」，多个书源的同名结果将自动去重合并并支持一键换源。
                </div>
                <div className="flex flex-wrap justify-center gap-2">
                  {['三国演义', '西游记', '红楼梦', '水浒传', '封神演义', '聊斋志异'].map((kw) => (
                    <button
                      key={kw}
                      onClick={() => handleSearch(kw)}
                      className="px-3 py-1 rounded-full bg-white/[0.05] hover:bg-white/[0.1] border border-white/10 text-xs text-slate-300 cursor-pointer"
                    >
                      {kw}
                    </button>
                  ))}
                </div>
              </div>
            ) : (
              <div className="space-y-2.5">
                {searchResults.map((agg) => {
                  const saved = inShelfMap.has(agg.key) || inShelfMap.has(agg.name);
                  return (
                    <div
                      key={agg.key}
                      className="p-3.5 rounded-xl border border-white/10 bg-white/[0.03] hover:bg-white/[0.05] transition-all flex gap-3.5"
                    >
                      <div
                        className={`w-16 h-22 rounded-lg shrink-0 overflow-hidden border border-white/15 bg-gradient-to-br ${coverGradientFor(agg.name)} flex flex-col justify-between p-2`}
                      >
                        {agg.coverUrl ? (
                          <img src={agg.coverUrl} alt={agg.name} className="w-full h-full object-cover rounded" />
                        ) : (
                          <>
                            <div className="text-[11px] font-bold text-white leading-tight line-clamp-3">{agg.name}</div>
                            <div className="text-[9px] text-white/75 truncate">{agg.author}</div>
                          </>
                        )}
                      </div>

                      <div className="flex-1 min-w-0 flex flex-col justify-between gap-1.5">
                        <div>
                          <div className="flex flex-wrap items-center justify-between gap-2">
                            <div className="flex items-center gap-2 min-w-0">
                              <span className="text-sm font-bold text-white truncate">{agg.name}</span>
                              {agg.kind && (
                                <span className="text-[10px] px-1.5 py-0.5 rounded bg-amber-500/15 text-amber-300 shrink-0">
                                  {agg.kind}
                                </span>
                              )}
                              <span className="text-[10px] px-1.5 py-0.5 rounded bg-emerald-500/15 text-emerald-300 font-mono shrink-0">
                                已聚合 {agg.sourceCount} 源
                              </span>
                            </div>
                            <div className="flex items-center gap-1.5 shrink-0">
                              {!saved && (
                                <button
                                  onClick={() => {
                                    const first = agg.sources[0];
                                    if (!first) return;
                                    handleAddToShelf({
                                      id: agg.key,
                                      name: agg.name,
                                      author: agg.author || '未知作者',
                                      coverUrl: agg.coverUrl,
                                      intro: agg.intro,
                                      kind: agg.kind,
                                      lastChapter: agg.lastChapter,
                                      sourceId: first.sourceId,
                                      sourceName: first.sourceName,
                                      bookUrl: first.bookUrl,
                                      sources: agg.sources,
                                      isLocal: false,
                                      chapterIndex: 0,
                                      chapterTitle: '',
                                      totalChapters: 0,
                                      scrollPercent: 0,
                                      updatedAt: Date.now(),
                                    });
                                  }}
                                  className="px-2.5 py-1 rounded-lg bg-white/[0.06] hover:bg-white/[0.12] text-[11px] text-slate-200 cursor-pointer"
                                >
                                  + 书架
                                </button>
                              )}
                              <button
                                onClick={() => openAggregatedBook(agg, 0)}
                                className="px-3 py-1 rounded-lg bg-[var(--theme-primary)] hover:brightness-110 text-white text-[11px] font-semibold cursor-pointer"
                              >
                                立即阅读
                              </button>
                            </div>
                          </div>
                          <div className="text-[11px] text-slate-400 mt-0.5">
                            {agg.author || '未知作者'}
                            {agg.lastChapter ? ` · 最新：${agg.lastChapter}` : ''}
                          </div>
                          {agg.intro && (
                            <p className="text-xs text-slate-300/90 line-clamp-2 mt-1 leading-relaxed">{agg.intro}</p>
                          )}
                        </div>
                      </div>
                    </div>
                  );
                })}
              </div>
            )}
          </div>
        </section>
      )}

      {/* TAB 3: LEGADO 3.0 BOOK SOURCE MANAGER */}
      {subTab === 'sources' && (
        <section className="apple-group">
          <div className="apple-group-row space-y-3">
            <div className="flex flex-wrap items-center justify-between gap-2">
              <div className="text-xs text-slate-300">
                完全兼容手机「阅读 Legado 3.0」JSON 书源格式，支持订阅链接、粘贴 JSON 或导入本地 `.json` 文件。
              </div>
              <div className="flex flex-wrap items-center gap-2">
                <button
                  disabled={isTestingSources}
                  onClick={async () => {
                    setIsTestingSources(true);
                    try {
                      const res = await WailsBridge.novelTestSources();
                      await refreshData();
                      const okCount = res.filter((r) => r.ok).length;
                      flashNotice('ok', `书源测活完成：${okCount} / ${res.length} 可用`);
                    } finally {
                      setIsTestingSources(false);
                    }
                  }}
                  className="px-2.5 py-1.5 rounded-lg bg-white/[0.06] hover:bg-white/[0.12] text-xs text-slate-200 flex items-center gap-1 cursor-pointer"
                >
                  <RefreshCw className={`w-3.5 h-3.5 ${isTestingSources ? 'animate-spin' : ''}`} />
                  <span>一键测活</span>
                </button>
                <button
                  onClick={async () => {
                    try {
                      const n = await WailsBridge.novelImportLocalSourcesFile();
                      if (n > 0) {
                        await refreshData();
                        flashNotice('ok', `成功导入 ${n} 个 Legado 书源`);
                      }
                    } catch (e: any) {
                      flashNotice('err', String(e?.message || e));
                    }
                  }}
                  className="px-2.5 py-1.5 rounded-lg bg-white/[0.06] hover:bg-white/[0.12] text-xs text-slate-200 flex items-center gap-1 cursor-pointer"
                >
                  <Upload className="w-3.5 h-3.5" />
                  <span>导入 JSON 文件</span>
                </button>
                <button
                  onClick={() => setShowImportPanel((v) => !v)}
                  className="px-3 py-1.5 rounded-lg bg-[var(--theme-primary)] hover:brightness-110 text-white text-xs font-medium flex items-center gap-1 cursor-pointer"
                >
                  <Plus className="w-3.5 h-3.5" />
                  <span>网络 / 粘贴导入</span>
                </button>
              </div>
            </div>

            {showImportPanel && (
              <div className="p-3.5 rounded-xl surface-inset space-y-2.5">
                <div className="flex gap-2">
                  <div className="flex-1 relative">
                    <Link2 className="w-3.5 h-3.5 text-slate-400 absolute left-3 top-1/2 -translate-y-1/2" />
                    <input
                      value={importUrl}
                      onChange={(e) => setImportUrl(e.target.value)}
                      placeholder="填入 Legado 3.0 书源订阅链接 (https://.../sources.json)"
                      className="w-full pl-8 pr-3 py-1.5 rounded-lg text-xs font-mono focus:outline-none"
                    />
                  </div>
                  <button
                    onClick={async () => {
                      if (!importUrl.trim()) return;
                      try {
                        const n = await WailsBridge.novelImportSourcesURL(importUrl.trim());
                        await refreshData();
                        setImportUrl('');
                        flashNotice('ok', `网络导入成功：新增/更新 ${n} 个书源`);
                      } catch (e: any) {
                        flashNotice('err', String(e?.message || e));
                      }
                    }}
                    className="px-3 py-1.5 rounded-lg bg-[var(--theme-primary)] text-white text-xs font-medium cursor-pointer shrink-0"
                  >
                    拉取订阅
                  </button>
                </div>

                <textarea
                  rows={4}
                  value={importJson}
                  onChange={(e) => setImportJson(e.target.value)}
                  placeholder="或者直接粘贴 Legado 3.0 书源 JSON 数组（[{ &quot;bookSourceName&quot;: ..., &quot;bookSourceUrl&quot;: ... }]）"
                  className="w-full p-2.5 rounded-lg text-xs font-mono focus:outline-none"
                />
                <div className="flex justify-end">
                  <button
                    onClick={async () => {
                      if (!importJson.trim()) return;
                      try {
                        const n = await WailsBridge.novelImportSourcesJSON(importJson);
                        await refreshData();
                        setImportJson('');
                        flashNotice('ok', `粘贴导入成功：新增/更新 ${n} 个书源`);
                      } catch (e: any) {
                        flashNotice('err', `JSON 格式无效: ${String(e?.message || e)}`);
                      }
                    }}
                    className="px-3 py-1.5 rounded-lg bg-emerald-600 hover:brightness-110 text-white text-xs font-medium cursor-pointer"
                  >
                    解析并导入 JSON
                  </button>
                </div>
              </div>
            )}

            <div className="flex flex-wrap items-center gap-2">
              <input
                value={sourceFilter}
                onChange={(e) => {
                  setSourceFilter(e.target.value);
                  setSourceLimit(80);
                }}
                placeholder={`筛选书源名称或网址（共 ${sources.length} 个，已启用 ${enabledCount} 个）...`}
                className="flex-1 min-w-[200px] px-3 py-1.5 rounded-lg surface-inset text-xs focus:outline-none"
              />
              {sources.length > 1 && (
                <button
                  onClick={async () => {
                    await WailsBridge.novelClearCustomSources();
                    await refreshData();
                    flashNotice('ok', '已清空全部自定义书源（保留官方公版演示源）');
                  }}
                  className="px-2.5 py-1.5 rounded-lg bg-rose-500/10 hover:bg-rose-500/20 text-xs text-rose-300 cursor-pointer shrink-0"
                >
                  清空自定义源
                </button>
              )}
            </div>

            {(() => {
              const q = sourceFilter.trim().toLowerCase();
              const filteredSources = q
                ? sources.filter(
                    (s) =>
                      s.bookSourceName.toLowerCase().includes(q) ||
                      s.bookSourceUrl.toLowerCase().includes(q) ||
                      (s.bookSourceGroup || '').toLowerCase().includes(q)
                  )
                : sources;
              const visibleSources = filteredSources.slice(0, sourceLimit);
              return (
                <>
                  <div className="divide-y divide-white/[0.06]">
                    {visibleSources.map((src) => (
                      <div key={src.id} className="py-2.5 flex items-center justify-between gap-3">
                        <div className="min-w-0 flex items-center gap-2.5">
                          <span
                            className={`w-2 h-2 rounded-full shrink-0 ${
                              src.lastStatus === 'ok'
                                ? 'bg-emerald-400'
                                : src.lastStatus === 'error'
                                ? 'bg-rose-400'
                                : 'bg-slate-500'
                            }`}
                          />
                          <div className="min-w-0">
                            <div className="text-xs font-semibold text-white flex items-center gap-1.5">
                              <span className="truncate">{src.bookSourceName}</span>
                              {src.bookSourceGroup && (
                                <span className="text-[10px] px-1.5 py-0.5 rounded bg-white/[0.06] text-slate-400 font-normal shrink-0">
                                  {src.bookSourceGroup}
                                </span>
                              )}
                              {src.lastLatencyMs ? (
                                <span className="text-[10px] font-mono text-slate-400 shrink-0">{src.lastLatencyMs}ms</span>
                              ) : null}
                            </div>
                            <div className="text-[10.5px] text-slate-500 font-mono truncate">{src.bookSourceUrl}</div>
                          </div>
                        </div>

                        <div className="flex items-center gap-2 shrink-0">
                          <label className="inline-flex items-center gap-1.5 text-[11px] text-slate-300 cursor-pointer">
                            <input
                              type="checkbox"
                              checked={src.enabled}
                              onChange={async (e) => {
                                await WailsBridge.novelToggleSource(src.id, e.target.checked);
                                await refreshData();
                              }}
                            />
                            <span>{src.enabled ? '启用' : '停用'}</span>
                          </label>
                          {!src.isBuiltIn && (
                            <button
                              onClick={async () => {
                                await WailsBridge.novelDeleteSource(src.id);
                                await refreshData();
                              }}
                              className="p-1 rounded text-slate-500 hover:text-rose-400 cursor-pointer"
                              title="删除书源"
                            >
                              <Trash2 className="w-3.5 h-3.5" />
                            </button>
                          )}
                        </div>
                      </div>
                    ))}
                  </div>
                  {filteredSources.length > sourceLimit && (
                    <div className="pt-2 text-center">
                      <button
                        onClick={() => setSourceLimit((n) => n + 100)}
                        className="px-4 py-1.5 rounded-lg bg-white/[0.06] hover:bg-white/[0.12] text-xs text-slate-300 cursor-pointer"
                      >
                        加载更多（剩余 {filteredSources.length - sourceLimit} 个书源）
                      </button>
                    </div>
                  )}
                </>
              );
            })()}
          </div>
        </section>
      )}
    </div>
  );
}
