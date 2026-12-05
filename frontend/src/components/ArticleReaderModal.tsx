import { useEffect, type ReactNode } from 'react';
import { X, RefreshCw, BookOpen, Calendar, User, Tag, ExternalLink } from 'lucide-react';
import type { ArticleDetail } from '../services/wailsBridge';
import { WailsBridge } from '../services/wailsBridge';
import type { Language } from '../i18n/translations';

interface ArticleReaderModalProps {
  article: ArticleDetail | null;
  lang: Language;
  isLoading?: boolean;
  onClose: () => void;
  onRefresh?: () => void;
}

function renderInline(text: string): ReactNode[] {
  const nodes: ReactNode[] = [];
  const tokenRe = /(\*\*[^*]+\*\*|`[^`]+`|\[[^\]]+\]\([^)]+\)|https?:\/\/[^\s)]+)/g;
  let lastIndex = 0;
  let match: RegExpExecArray | null;
  let keyIdx = 0;

  while ((match = tokenRe.exec(text)) !== null) {
    if (match.index > lastIndex) {
      nodes.push(text.slice(lastIndex, match.index));
    }
    const token = match[0];
    if (token.startsWith('**') && token.endsWith('**')) {
      nodes.push(
        <strong key={keyIdx++} className="font-semibold text-white">
          {token.slice(2, -2)}
        </strong>
      );
    } else if (token.startsWith('`') && token.endsWith('`')) {
      nodes.push(
        <code
          key={keyIdx++}
          className="px-1.5 py-0.5 rounded bg-white/[0.08] border border-[var(--theme-border)] font-mono text-[12px] text-[var(--theme-primary)]"
        >
          {token.slice(1, -1)}
        </code>
      );
    } else if (token.startsWith('[')) {
      const m = /^\[([^\]]+)\]\(([^)]+)\)$/.exec(token);
      if (m) {
        const [, label, href] = m;
        nodes.push(
          <button
            key={keyIdx++}
            onClick={() => WailsBridge.openBrowser(href)}
            className="inline-flex items-center gap-0.5 text-[var(--theme-primary)] hover:underline cursor-pointer"
          >
            <span>{label}</span>
            <ExternalLink className="w-3 h-3 inline" />
          </button>
        );
      }
    } else if (token.startsWith('http://') || token.startsWith('https://')) {
      nodes.push(
        <button
          key={keyIdx++}
          onClick={() => WailsBridge.openBrowser(token)}
          className="text-[var(--theme-primary)] hover:underline break-all cursor-pointer"
        >
          {token}
        </button>
      );
    }
    lastIndex = match.index + token.length;
  }

  if (lastIndex < text.length) {
    nodes.push(text.slice(lastIndex));
  }
  return nodes;
}

function MarkdownBody({ content }: { content: string }) {
  const lines = content.replace(/\r\n/g, '\n').split('\n');
  const blocks: ReactNode[] = [];
  let i = 0;

  while (i < lines.length) {
    const line = lines[i];

    // Fenced code block
    if (line.trim().startsWith('```')) {
      const codeLines: string[] = [];
      i++;
      while (i < lines.length && !lines[i].trim().startsWith('```')) {
        codeLines.push(lines[i]);
        i++;
      }
      blocks.push(
        <pre
          key={blocks.length}
          className="my-3 p-3.5 rounded-xl bg-black/45 border border-[var(--theme-border)] overflow-x-auto text-xs font-mono text-emerald-300 leading-relaxed"
        >
          <code>{codeLines.join('\n')}</code>
        </pre>
      );
      i++;
      continue;
    }

    // Image line ![alt](url)
    const imgMatch = /^!\[([^\]]*)\]\(([^)]+)\)$/.exec(line.trim());
    if (imgMatch) {
      blocks.push(
        <figure key={blocks.length} className="my-4">
          <img
            src={imgMatch[2]}
            alt={imgMatch[1]}
            className="max-w-full rounded-xl border border-[var(--theme-border)] shadow-md mx-auto"
          />
          {imgMatch[1] && (
            <figcaption className="text-center text-[11px] text-slate-500 mt-1.5">{imgMatch[1]}</figcaption>
          )}
        </figure>
      );
      i++;
      continue;
    }

    // Headings
    if (line.startsWith('### ')) {
      blocks.push(
        <h3 key={blocks.length} className="text-[14px] font-semibold text-white mt-5 mb-2">
          {renderInline(line.slice(4))}
        </h3>
      );
      i++;
      continue;
    }
    if (line.startsWith('## ')) {
      blocks.push(
        <h2
          key={blocks.length}
          className="text-[16px] font-bold text-white mt-6 mb-2.5 pb-1.5 border-b border-[var(--theme-border)]"
        >
          {renderInline(line.slice(3))}
        </h2>
      );
      i++;
      continue;
    }
    if (line.startsWith('# ')) {
      blocks.push(
        <h1 key={blocks.length} className="text-[20px] font-bold text-white mt-2 mb-3 tracking-tight">
          {renderInline(line.slice(2))}
        </h1>
      );
      i++;
      continue;
    }

    // Blockquote
    if (line.startsWith('> ')) {
      const quoteLines: string[] = [];
      while (i < lines.length && lines[i].startsWith('> ')) {
        quoteLines.push(lines[i].slice(2));
        i++;
      }
      blocks.push(
        <blockquote
          key={blocks.length}
          className="my-3 pl-3.5 pr-3 py-2.5 rounded-r-xl border-l-[3px] border-[var(--theme-primary)] bg-[var(--theme-primary)]/10 text-xs text-slate-200 leading-relaxed space-y-1"
        >
          {quoteLines.map((ql, idx) => (
            <p key={idx}>{renderInline(ql)}</p>
          ))}
        </blockquote>
      );
      continue;
    }

    // Horizontal rule
    if (/^[-*_]{3,}$/.test(line.trim())) {
      blocks.push(<hr key={blocks.length} className="my-4 border-[var(--theme-border)]" />);
      i++;
      continue;
    }

    // Unordered list
    if (/^[-*+]\s+/.test(line.trim())) {
      const items: string[] = [];
      while (i < lines.length && /^[-*+]\s+/.test(lines[i].trim())) {
        items.push(lines[i].trim().replace(/^[-*+]\s+/, ''));
        i++;
      }
      blocks.push(
        <ul key={blocks.length} className="my-2.5 space-y-1.5 pl-4 list-disc text-[13px] text-slate-200 leading-relaxed">
          {items.map((it, idx) => (
            <li key={idx}>{renderInline(it)}</li>
          ))}
        </ul>
      );
      continue;
    }

    // Ordered list
    if (/^\d+\.\s+/.test(line.trim())) {
      const items: string[] = [];
      while (i < lines.length && /^\d+\.\s+/.test(lines[i].trim())) {
        items.push(lines[i].trim().replace(/^\d+\.\s+/, ''));
        i++;
      }
      blocks.push(
        <ol key={blocks.length} className="my-2.5 space-y-1.5 pl-5 list-decimal text-[13px] text-slate-200 leading-relaxed">
          {items.map((it, idx) => (
            <li key={idx}>{renderInline(it)}</li>
          ))}
        </ol>
      );
      continue;
    }

    // Blank line
    if (!line.trim()) {
      i++;
      continue;
    }

    // Regular paragraph
    blocks.push(
      <p key={blocks.length} className="my-2 text-[13px] text-slate-200 leading-[1.75]">
        {renderInline(line)}
      </p>
    );
    i++;
  }

  return <div>{blocks}</div>;
}

export function ArticleReaderModal({
  article,
  lang,
  isLoading,
  onClose,
  onRefresh,
}: ArticleReaderModalProps) {
  const isEn = lang === 'en';

  useEffect(() => {
    if (!article) return;
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape') {
        e.stopPropagation();
        onClose();
      }
    };
    window.addEventListener('keydown', onKey, true);
    return () => window.removeEventListener('keydown', onKey, true);
  }, [article, onClose]);

  if (!article) return null;

  return (
    <div
      className="fixed inset-0 z-[10002] flex items-center justify-center bg-black/70 backdrop-blur-md p-5 animate-in fade-in duration-150"
      onClick={onClose}
    >
      <div
        className="w-full max-w-2xl max-h-[82vh] flex flex-col rounded-2xl bg-[var(--theme-bg)] border border-[var(--theme-border)] shadow-2xl overflow-hidden"
        onClick={(e) => e.stopPropagation()}
      >
        {/* Apple Reader Header */}
        <div className="px-5 py-3.5 border-b border-[var(--theme-border)] flex items-center justify-between gap-3 bg-black/20 shrink-0">
          <div className="flex items-center gap-2.5 min-w-0">
            <div className="w-8 h-8 rounded-xl bg-[var(--theme-primary)]/15 text-[var(--theme-primary)] flex items-center justify-center shrink-0">
              <BookOpen className="w-4 h-4" />
            </div>
            <div className="min-w-0">
              <div className="text-[13px] font-semibold text-white truncate">{article.meta.title}</div>
              <div className="flex items-center gap-2.5 text-[10px] text-slate-400 mt-0.5">
                {article.meta.tag && (
                  <span className="inline-flex items-center gap-1 px-1.5 py-0.2 rounded bg-[var(--theme-primary)]/15 text-[var(--theme-primary)] font-medium">
                    <Tag className="w-2.5 h-2.5" />
                    {article.meta.tag}
                  </span>
                )}
                {article.meta.date && (
                  <span className="inline-flex items-center gap-1">
                    <Calendar className="w-2.5 h-2.5" />
                    {article.meta.date}
                  </span>
                )}
                {article.meta.author && (
                  <span className="inline-flex items-center gap-1">
                    <User className="w-2.5 h-2.5" />
                    {article.meta.author}
                  </span>
                )}
              </div>
            </div>
          </div>

          <div className="flex items-center gap-1.5 shrink-0">
            {onRefresh && (
              <button
                onClick={onRefresh}
                disabled={isLoading}
                title={isEn ? 'Refresh from GitCode' : '从 GitCode 强制刷新'}
                className="w-7 h-7 rounded-lg bg-white/[0.05] hover:bg-white/[0.1] border border-[var(--theme-border)] text-slate-400 hover:text-white flex items-center justify-center transition-colors cursor-pointer disabled:opacity-40"
              >
                <RefreshCw className={`w-3.5 h-3.5 ${isLoading ? 'animate-spin' : ''}`} />
              </button>
            )}
            <button
              onClick={onClose}
              className="w-7 h-7 rounded-lg bg-white/[0.05] hover:bg-rose-500/20 border border-[var(--theme-border)] text-slate-400 hover:text-rose-300 flex items-center justify-center transition-colors cursor-pointer"
            >
              <X className="w-4 h-4" />
            </button>
          </div>
        </div>

        {/* Markdown Body */}
        <div className="flex-1 min-h-0 overflow-y-auto px-6 py-5">
          <MarkdownBody content={article.content} />
        </div>

        {/* Minimal Footer */}
        <div className="px-5 py-2 border-t border-[var(--theme-border)] bg-black/15 flex items-center justify-between text-[10px] text-slate-500 shrink-0">
          <span>GitCode · mengjio007/lol-tool · articles/{article.meta.file}</span>
          <span>{isEn ? 'Press Esc to return to Console' : '按 Esc 返回控制台'}</span>
        </div>
      </div>
    </div>
  );
}
