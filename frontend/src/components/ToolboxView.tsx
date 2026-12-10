import { useState, useEffect, useCallback } from 'react';
import {
  Lock,
  Clock,
  Braces,
  Globe,
  Sparkles,
  Copy,
  Check,
  RefreshCw,
  ExternalLink,
  Pause,
  Play,
  Trash2,
  KeyRound,
  Search,
  AlertCircle,
  CheckCircle2,
  ArrowRightLeft,
} from 'lucide-react';
import {
  WailsBridge,
  type ToolboxHashResult,
  type ToolboxIPLocationResult,
} from '../services/wailsBridge';
import type { Language } from '../i18n/translations';

type SubTool = 'crypto' | 'timestamp' | 'json' | 'ip' | 'misc';

interface ToolboxViewProps {
  lang: Language;
}

const IP138_TOKEN_KEY = 'lol_helper_ip138_token_v1';
const IP_HISTORY_KEY = 'lol_helper_ip_history_v1';

function pad2(n: number) {
  return String(n).padStart(2, '0');
}

function formatLocalDateTime(ms: number) {
  const d = new Date(ms);
  return `${d.getFullYear()}-${pad2(d.getMonth() + 1)}-${pad2(d.getDate())} ${pad2(d.getHours())}:${pad2(d.getMinutes())}:${pad2(d.getSeconds())}`;
}

function formatUTCDateTime(ms: number) {
  const d = new Date(ms);
  return `${d.getUTCFullYear()}-${pad2(d.getUTCMonth() + 1)}-${pad2(d.getUTCDate())} ${pad2(d.getUTCHours())}:${pad2(d.getUTCMinutes())}:${pad2(d.getUTCSeconds())} UTC`;
}

function formatRelativeTime(ms: number, isEn: boolean) {
  const diffSec = Math.round((ms - Date.now()) / 1000);
  const abs = Math.abs(diffSec);
  const suffix = diffSec >= 0 ? (isEn ? 'from now' : '后') : isEn ? 'ago' : '前';
  if (abs < 60) return isEn ? `${abs}s ${suffix}` : `${abs} 秒${suffix}`;
  if (abs < 3600) return isEn ? `${Math.floor(abs / 60)}m ${suffix}` : `${Math.floor(abs / 60)} 分钟${suffix}`;
  if (abs < 86400) return isEn ? `${Math.floor(abs / 3600)}h ${suffix}` : `${Math.floor(abs / 3600)} 小时${suffix}`;
  return isEn ? `${Math.floor(abs / 86400)}d ${suffix}` : `${Math.floor(abs / 86400)} 天${suffix}`;
}

function sortJsonKeys(val: unknown): unknown {
  if (Array.isArray(val)) return val.map(sortJsonKeys);
  if (val && typeof val === 'object') {
    const out: Record<string, unknown> = {};
    for (const k of Object.keys(val as Record<string, unknown>).sort()) {
      out[k] = sortJsonKeys((val as Record<string, unknown>)[k]);
    }
    return out;
  }
  return val;
}

function encodeBase64UTF8(str: string): string {
  const bytes = new TextEncoder().encode(str);
  let bin = '';
  bytes.forEach((b) => (bin += String.fromCharCode(b)));
  return btoa(bin);
}

function decodeBase64UTF8(b64: string): string {
  const bin = atob(b64.trim());
  const bytes = new Uint8Array(bin.length);
  for (let i = 0; i < bin.length; i++) bytes[i] = bin.charCodeAt(i);
  return new TextDecoder().decode(bytes);
}

function encodeUnicode(str: string): string {
  return Array.from(str)
    .map((ch) => {
      const code = ch.charCodeAt(0);
      return code > 127 ? '\\u' + code.toString(16).padStart(4, '0') : ch;
    })
    .join('');
}

function decodeUnicode(str: string): string {
  return str.replace(/\\u([0-9a-fA-F]{4})/g, (_, hex) => String.fromCharCode(parseInt(hex, 16)));
}

function decodeJwtPayload(token: string): { header: string; payload: string } | null {
  const parts = token.trim().split('.');
  if (parts.length < 2) return null;
  const decodePart = (p: string) => {
    const norm = p.replace(/-/g, '+').replace(/_/g, '/');
    const padded = norm + '='.repeat((4 - (norm.length % 4)) % 4);
    const jsonStr = decodeBase64UTF8(padded);
    return JSON.stringify(JSON.parse(jsonStr), null, 2);
  };
  return {
    header: decodePart(parts[0]),
    payload: decodePart(parts[1]),
  };
}

function genUUIDv4(): string {
  if (typeof crypto !== 'undefined' && typeof crypto.randomUUID === 'function') {
    return crypto.randomUUID();
  }
  return 'xxxxxxxx-xxxx-4xxx-yxxx-xxxxxxxxxxxx'.replace(/[xy]/g, (c) => {
    const r = (Math.random() * 16) | 0;
    const v = c === 'x' ? r : (r & 0x3) | 0x8;
    return v.toString(16);
  });
}

function genPassword(length: number, useUpper: boolean, useDigits: boolean, useSymbols: boolean): string {
  let pool = 'abcdefghijklmnopqrstuvwxyz';
  if (useUpper) pool += 'ABCDEFGHIJKLMNOPQRSTUVWXYZ';
  if (useDigits) pool += '0123456789';
  if (useSymbols) pool += '!@#$%^&*_-+=?';
  const arr = new Uint32Array(length);
  crypto.getRandomValues(arr);
  return Array.from(arr, (v) => pool[v % pool.length]).join('');
}

export function ToolboxView({ lang }: ToolboxViewProps) {
  const isEn = lang === 'en';
  const [subTab, setSubTab] = useState<SubTool>('crypto');
  const [copiedKey, setCopiedKey] = useState<string | null>(null);

  const copyText = useCallback(async (text: string, key: string) => {
    if (!text) return;
    try {
      await navigator.clipboard.writeText(text);
      setCopiedKey(key);
      window.setTimeout(() => setCopiedKey((prev) => (prev === key ? null : prev)), 1500);
    } catch {
      // ignore clipboard error
    }
  }, []);

  // --- 1. Crypto / Hash / Codec State ---
  const [hashInput, setHashInput] = useState('Hello GameHub v2.3.1');
  const [hmacKey, setHmacKey] = useState('');
  const [hashes, setHashes] = useState<ToolboxHashResult>({
    md5Lower32: '',
    md5Upper32: '',
    md5Lower16: '',
    md5Upper16: '',
    sha1: '',
    sha256: '',
    sha512: '',
    hmacSha256: '',
  });
  const [aesPass, setAesPass] = useState('');
  const [aesInput, setAesInput] = useState('');
  const [aesOutput, setAesOutput] = useState('');
  const [aesError, setAesError] = useState<string | null>(null);
  const [codecMode, setCodecMode] = useState<'base64' | 'url' | 'unicode' | 'jwt'>('base64');
  const [codecIn, setCodecIn] = useState('');
  const [codecOut, setCodecOut] = useState('');
  const [codecErr, setCodecErr] = useState<string | null>(null);

  useEffect(() => {
    let cancelled = false;
    WailsBridge.toolboxComputeHashes(hashInput, hmacKey)
      .then((res) => {
        if (!cancelled) setHashes(res);
      })
      .catch(() => {});
    return () => {
      cancelled = true;
    };
  }, [hashInput, hmacKey]);

  const handleAesEncrypt = async () => {
    setAesError(null);
    try {
      const res = await WailsBridge.toolboxAESEncrypt(aesInput, aesPass);
      setAesOutput(res);
    } catch (e: any) {
      setAesError(String(e?.message || e));
    }
  };

  const handleAesDecrypt = async () => {
    setAesError(null);
    try {
      const res = await WailsBridge.toolboxAESDecrypt(aesInput, aesPass);
      setAesOutput(res);
    } catch (e: any) {
      setAesError(String(e?.message || e));
    }
  };

  const runCodec = (dir: 'encode' | 'decode') => {
    setCodecErr(null);
    try {
      if (codecMode === 'base64') {
        setCodecOut(dir === 'encode' ? encodeBase64UTF8(codecIn) : decodeBase64UTF8(codecIn));
      } else if (codecMode === 'url') {
        setCodecOut(dir === 'encode' ? encodeURIComponent(codecIn) : decodeURIComponent(codecIn));
      } else if (codecMode === 'unicode') {
        setCodecOut(dir === 'encode' ? encodeUnicode(codecIn) : decodeUnicode(codecIn));
      } else if (codecMode === 'jwt') {
        const parsed = decodeJwtPayload(codecIn);
        if (!parsed) throw new Error(isEn ? 'Invalid JWT format' : '无效的 JWT Token 格式');
        setCodecOut(`// Header\n${parsed.header}\n\n// Payload\n${parsed.payload}`);
      }
    } catch (e: any) {
      setCodecErr(String(e?.message || e));
    }
  };

  // --- 2. Unix Timestamp State ---
  const [nowMs, setNowMs] = useState(() => Date.now());
  const [clockPaused, setClockPaused] = useState(false);
  const [tsInput, setTsInput] = useState(() => String(Math.floor(Date.now() / 1000)));
  const [dateInput, setDateInput] = useState(() => formatLocalDateTime(Date.now()));

  useEffect(() => {
    if (clockPaused || subTab !== 'timestamp') return;
    setNowMs(Date.now());
    const tmr = window.setInterval(() => setNowMs(Date.now()), 1000);
    return () => clearInterval(tmr);
  }, [clockPaused, subTab]);

  const parsedTsMs = (() => {
    const trimmed = tsInput.trim();
    if (!/^-?\d+$/.test(trimmed)) return null;
    const num = Number(trimmed);
    if (!Number.isFinite(num)) return null;
    // Auto-detect seconds (<= 10 digits) vs milliseconds (>= 11 digits)
    return Math.abs(num) < 1e11 ? num * 1000 : num;
  })();

  const parsedDateMs = (() => {
    const trimmed = dateInput.trim();
    if (!trimmed) return null;
    const normalized = trimmed.includes('T') ? trimmed : trimmed.replace(' ', 'T');
    const ms = Date.parse(normalized);
    return Number.isNaN(ms) ? null : ms;
  })();

  // --- 3. JSON Formatter State ---
  const [jsonText, setJsonText] = useState(
    '{"app":"GameHub","version":"2.3.1","tools":["MD5","Unix","JSON","IP138"],"ok":true}'
  );
  const [jsonIndent, setJsonIndent] = useState<2 | 4>(2);
  const [jsonStatus, setJsonStatus] = useState<{ ok: boolean; msg: string } | null>(null);

  const handleJsonAction = (action: 'format' | 'minify' | 'sort' | 'escape' | 'unescape') => {
    try {
      if (action === 'escape') {
        setJsonText(JSON.stringify(jsonText));
        setJsonStatus({ ok: true, msg: isEn ? 'Escaped as JSON string' : '已转义为 JSON 字符串' });
        return;
      }
      if (action === 'unescape') {
        const unescaped = JSON.parse(jsonText);
        if (typeof unescaped === 'string') {
          setJsonText(unescaped);
          setJsonStatus({ ok: true, msg: isEn ? 'Unescaped string' : '已去转义' });
        } else {
          setJsonText(JSON.stringify(unescaped, null, jsonIndent));
          setJsonStatus({ ok: true, msg: isEn ? 'Valid JSON' : 'JSON 合法' });
        }
        return;
      }
      const parsed = JSON.parse(jsonText);
      const target = action === 'sort' ? sortJsonKeys(parsed) : parsed;
      const out = action === 'minify' ? JSON.stringify(target) : JSON.stringify(target, null, jsonIndent);
      setJsonText(out);
      const keyCount =
        parsed && typeof parsed === 'object' && !Array.isArray(parsed)
          ? Object.keys(parsed).length
          : Array.isArray(parsed)
          ? parsed.length
          : 1;
      setJsonStatus({
        ok: true,
        msg: isEn
          ? `Valid JSON · ${keyCount} top-level items · ${new TextEncoder().encode(out).length} bytes`
          : `JSON 格式正确 · 顶层 ${keyCount} 项 · ${new TextEncoder().encode(out).length} 字节`,
      });
    } catch (e: any) {
      setJsonStatus({
        ok: false,
        msg: isEn ? `Syntax error: ${e?.message || e}` : `语法错误：${e?.message || e}`,
      });
    }
  };

  // --- 4. IP Geolocation State ---
  const [ipQuery, setIpQuery] = useState('');
  const [ip138Token, setIp138Token] = useState(() => {
    try {
      return localStorage.getItem(IP138_TOKEN_KEY) || '';
    } catch {
      return '';
    }
  });
  const [showTokenBox, setShowTokenBox] = useState(false);
  const [ipLoading, setIpLoading] = useState(false);
  const [ipResult, setIpResult] = useState<ToolboxIPLocationResult | null>(null);
  const [ipError, setIpError] = useState<string | null>(null);
  const [ipHistory, setIpHistory] = useState<ToolboxIPLocationResult[]>(() => {
    try {
      const raw = localStorage.getItem(IP_HISTORY_KEY);
      return raw ? JSON.parse(raw) : [];
    } catch {
      return [];
    }
  });

  const handleQueryIP = async (overrideQuery?: string) => {
    const q = overrideQuery !== undefined ? overrideQuery : ipQuery;
    if (overrideQuery !== undefined) setIpQuery(overrideQuery);
    setIpLoading(true);
    setIpError(null);
    try {
      const res = await WailsBridge.toolboxQueryIPLocation(q, ip138Token);
      setIpResult(res);
      setIpHistory((prev) => {
        const next = [res, ...prev.filter((item) => item.ip !== res.ip)].slice(0, 8);
        try {
          localStorage.setItem(IP_HISTORY_KEY, JSON.stringify(next));
        } catch {
          // ignore
        }
        return next;
      });
    } catch (e: any) {
      setIpError(String(e?.message || e));
    } finally {
      setIpLoading(false);
    }
  };

  // --- 5. Misc Generators (UUID / Password / Color) ---
  const [uuids, setUuids] = useState<string[]>(() => [genUUIDv4(), genUUIDv4(), genUUIDv4()]);
  const [pwdLen, setPwdLen] = useState(16);
  const [pwdUpper, setPwdUpper] = useState(true);
  const [pwdDigits, setPwdDigits] = useState(true);
  const [pwdSymbols, setPwdSymbols] = useState(true);
  const [passwordOut, setPasswordOut] = useState(() => genPassword(16, true, true, true));
  const [hexColor, setHexColor] = useState('#0a84ff');

  const rgbString = (() => {
    const clean = hexColor.replace('#', '').trim();
    if (!/^[0-9a-fA-F]{6}$/.test(clean)) return '无效 HEX';
    const r = parseInt(clean.slice(0, 2), 16);
    const g = parseInt(clean.slice(2, 4), 16);
    const b = parseInt(clean.slice(4, 6), 16);
    return `rgb(${r}, ${g}, ${b})`;
  })();

  const tabs: Array<{ id: SubTool; label: string; icon: React.ComponentType<{ className?: string }> }> = [
    { id: 'crypto', label: isEn ? 'Hash & Crypto' : 'MD5 / 加密编解码', icon: Lock },
    { id: 'timestamp', label: isEn ? 'Unix Time' : 'Unix 时间转换', icon: Clock },
    { id: 'json', label: isEn ? 'JSON Studio' : 'JSON 格式化', icon: Braces },
    { id: 'ip', label: isEn ? 'IP Lookup (IP138)' : 'IP 归属地 (IP138)', icon: Globe },
    { id: 'misc', label: isEn ? 'Generators' : 'UUID / 密码 / 颜色', icon: Sparkles },
  ];

  const CopyBtn = ({ text, id }: { text: string; id: string }) => (
    <button
      onClick={() => copyText(text, id)}
      disabled={!text}
      className="px-2 py-1 rounded-md bg-white/[0.06] hover:bg-white/[0.12] disabled:opacity-30 text-[10px] text-slate-300 hover:text-white flex items-center gap-1 shrink-0 cursor-pointer transition-colors"
    >
      {copiedKey === id ? <Check className="w-3 h-3 text-emerald-400" /> : <Copy className="w-3 h-3" />}
      <span>{copiedKey === id ? (isEn ? 'Copied' : '已复制') : isEn ? 'Copy' : '复制'}</span>
    </button>
  );

  return (
    <div className="space-y-4">
      {/* Sub-tool Segmented Switcher */}
      <div className="apple-segmented p-1 rounded-xl grid grid-cols-2 sm:grid-cols-5 gap-1">
        {tabs.map((item) => {
          const Icon = item.icon;
          const active = subTab === item.id;
          return (
            <button
              key={item.id}
              onClick={() => setSubTab(item.id)}
              className={`px-3 py-2 rounded-lg text-[11.5px] font-medium flex items-center justify-center gap-1.5 transition-all cursor-pointer ${
                active
                  ? 'bg-[var(--theme-primary)] text-white shadow-sm'
                  : 'text-slate-400 hover:text-white hover:bg-white/[0.05]'
              }`}
            >
              <Icon className="w-3.5 h-3.5 shrink-0" />
              <span className="truncate">{item.label}</span>
            </button>
          );
        })}
      </div>

      {/* 1. HASH & CRYPTO */}
      {subTab === 'crypto' && (
        <div className="space-y-4">
          <section className="apple-group">
            <div className="apple-group-row space-y-2.5">
              <div className="flex items-center justify-between">
                <span className="text-xs font-semibold text-white">
                  {isEn ? 'Hash Digest (MD5 / SHA-1 / SHA-256 / SHA-512 / HMAC)' : '实时摘要计算（MD5 / SHA-1 / SHA-256 / SHA-512 / HMAC）'}
                </span>
                <span className="text-[10px] font-mono text-slate-400">
                  {hashInput.length} chars · {new TextEncoder().encode(hashInput).length} bytes
                </span>
              </div>
              <textarea
                value={hashInput}
                onChange={(e) => setHashInput(e.target.value)}
                rows={3}
                placeholder={isEn ? 'Type or paste text to hash...' : '输入或粘贴要计算 MD5 / SHA 哈希的文本...'}
                className="w-full px-3 py-2 rounded-xl surface-inset text-xs font-mono text-slate-100 placeholder:text-slate-500 focus:outline-none resize-y"
              />
              <div className="flex items-center gap-2">
                <KeyRound className="w-3.5 h-3.5 text-slate-400 shrink-0" />
                <input
                  value={hmacKey}
                  onChange={(e) => setHmacKey(e.target.value)}
                  placeholder={isEn ? 'Optional HMAC-SHA256 secret key' : '可选：输入 HMAC-SHA256 密钥'}
                  className="flex-1 px-2.5 py-1.5 rounded-lg surface-inset text-xs font-mono text-slate-100 placeholder:text-slate-500 focus:outline-none"
                />
              </div>

              <div className="space-y-1.5 pt-1">
                {[
                  { id: 'md5l32', label: 'MD5 (32位小写)', val: hashes.md5Lower32 },
                  { id: 'md5u32', label: 'MD5 (32位大写)', val: hashes.md5Upper32 },
                  { id: 'md5l16', label: 'MD5 (16位小写)', val: hashes.md5Lower16 },
                  { id: 'md5u16', label: 'MD5 (16位大写)', val: hashes.md5Upper16 },
                  { id: 'sha1', label: 'SHA-1', val: hashes.sha1 },
                  { id: 'sha256', label: 'SHA-256', val: hashes.sha256 },
                  { id: 'sha512', label: 'SHA-512', val: hashes.sha512 },
                  ...(hmacKey ? [{ id: 'hmac', label: 'HMAC-SHA256', val: hashes.hmacSha256 }] : []),
                ].map((row) => (
                  <div
                    key={row.id}
                    className="flex items-center gap-2 px-2.5 py-1.5 rounded-lg bg-white/[0.03] border border-white/[0.05]"
                  >
                    <span className="text-[11px] font-medium text-slate-400 w-28 shrink-0">{row.label}</span>
                    <code className="flex-1 text-[11px] font-mono text-emerald-300 break-all select-all">
                      {row.val || '—'}
                    </code>
                    <CopyBtn text={row.val} id={row.id} />
                  </div>
                ))}
              </div>
            </div>
          </section>

          {/* AES-256-GCM */}
          <section className="apple-group">
            <div className="apple-group-row space-y-2.5">
              <div className="text-xs font-semibold text-white">
                {isEn ? 'AES-256-GCM Encrypt / Decrypt' : 'AES-256-GCM 对称加解密'}
              </div>
              <div className="flex flex-wrap items-center gap-2">
                <input
                  value={aesPass}
                  onChange={(e) => setAesPass(e.target.value)}
                  placeholder={isEn ? 'Secret passphrase' : '输入加解密口令 / 密钥'}
                  className="flex-1 min-w-[180px] px-2.5 py-1.5 rounded-lg surface-inset text-xs font-mono text-slate-100 placeholder:text-slate-500 focus:outline-none"
                />
                <button
                  onClick={handleAesEncrypt}
                  className="px-3 py-1.5 rounded-lg bg-[var(--theme-primary)] hover:brightness-110 text-white text-xs font-medium cursor-pointer"
                >
                  {isEn ? 'Encrypt' : '加密'}
                </button>
                <button
                  onClick={handleAesDecrypt}
                  className="px-3 py-1.5 rounded-lg bg-white/[0.08] hover:bg-white/[0.14] text-slate-100 text-xs font-medium cursor-pointer"
                >
                  {isEn ? 'Decrypt' : '解密'}
                </button>
              </div>
              <div className="grid grid-cols-1 md:grid-cols-2 gap-2.5">
                <textarea
                  value={aesInput}
                  onChange={(e) => setAesInput(e.target.value)}
                  rows={3}
                  placeholder={isEn ? 'Plaintext or Base64 ciphertext...' : '输入明文（加密）或 Base64 密文（解密）...'}
                  className="w-full px-3 py-2 rounded-xl surface-inset text-xs font-mono text-slate-100 placeholder:text-slate-500 focus:outline-none resize-y"
                />
                <div className="relative">
                  <textarea
                    value={aesOutput}
                    readOnly
                    rows={3}
                    placeholder={isEn ? 'Result...' : '加解密结果...'}
                    className="w-full px-3 py-2 rounded-xl surface-inset text-xs font-mono text-sky-300 placeholder:text-slate-500 focus:outline-none resize-y"
                  />
                  {aesOutput && (
                    <div className="absolute top-2 right-2">
                      <CopyBtn text={aesOutput} id="aesOut" />
                    </div>
                  )}
                </div>
              </div>
              {aesError && (
                <div className="text-[11px] text-rose-400 flex items-center gap-1.5">
                  <AlertCircle className="w-3.5 h-3.5 shrink-0" />
                  <span>{aesError}</span>
                </div>
              )}
            </div>
          </section>

          {/* Base64 / URL / Unicode / JWT */}
          <section className="apple-group">
            <div className="apple-group-row space-y-2.5">
              <div className="flex flex-wrap items-center justify-between gap-2">
                <span className="text-xs font-semibold text-white">
                  {isEn ? 'Quick Codec (Base64 / URL / Unicode / JWT)' : '常用编解码（Base64 / URL / Unicode / JWT 解析）'}
                </span>
                <div className="flex items-center gap-1">
                  {(['base64', 'url', 'unicode', 'jwt'] as const).map((m) => (
                    <button
                      key={m}
                      onClick={() => {
                        setCodecMode(m);
                        setCodecErr(null);
                      }}
                      className={`px-2.5 py-1 rounded-md text-[11px] font-medium uppercase cursor-pointer transition-colors ${
                        codecMode === m
                          ? 'bg-[var(--theme-primary)] text-white'
                          : 'bg-white/[0.05] text-slate-400 hover:text-white'
                      }`}
                    >
                      {m}
                    </button>
                  ))}
                </div>
              </div>
              <div className="grid grid-cols-1 md:grid-cols-2 gap-2.5">
                <textarea
                  value={codecIn}
                  onChange={(e) => setCodecIn(e.target.value)}
                  rows={3}
                  placeholder={
                    codecMode === 'jwt'
                      ? 'eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...'
                      : isEn
                      ? 'Input text...'
                      : '输入原文或待解码字符串...'
                  }
                  className="w-full px-3 py-2 rounded-xl surface-inset text-xs font-mono text-slate-100 placeholder:text-slate-500 focus:outline-none resize-y"
                />
                <div className="relative">
                  <textarea
                    value={codecOut}
                    readOnly
                    rows={3}
                    placeholder={isEn ? 'Output...' : '转换结果...'}
                    className="w-full px-3 py-2 rounded-xl surface-inset text-xs font-mono text-amber-300 placeholder:text-slate-500 focus:outline-none resize-y"
                  />
                  {codecOut && (
                    <div className="absolute top-2 right-2">
                      <CopyBtn text={codecOut} id="codecOut" />
                    </div>
                  )}
                </div>
              </div>
              <div className="flex flex-wrap items-center gap-2">
                {codecMode !== 'jwt' && (
                  <button
                    onClick={() => runCodec('encode')}
                    className="px-3 py-1.5 rounded-lg bg-[var(--theme-primary)] hover:brightness-110 text-white text-xs font-medium cursor-pointer"
                  >
                    {isEn ? 'Encode' : '编码'}
                  </button>
                )}
                <button
                  onClick={() => runCodec('decode')}
                  className="px-3 py-1.5 rounded-lg bg-white/[0.08] hover:bg-white/[0.14] text-slate-100 text-xs font-medium cursor-pointer"
                >
                  {codecMode === 'jwt' ? (isEn ? 'Decode JWT' : '解析 JWT') : isEn ? 'Decode' : '解码'}
                </button>
                <button
                  onClick={() => {
                    setCodecIn(codecOut);
                    setCodecOut('');
                  }}
                  disabled={!codecOut}
                  className="px-2.5 py-1.5 rounded-lg bg-white/[0.05] hover:bg-white/[0.1] disabled:opacity-40 text-slate-300 text-xs flex items-center gap-1 cursor-pointer"
                >
                  <ArrowRightLeft className="w-3 h-3" />
                  <span>{isEn ? 'Swap' : '结果送回输入'}</span>
                </button>
              </div>
              {codecErr && (
                <div className="text-[11px] text-rose-400 flex items-center gap-1.5">
                  <AlertCircle className="w-3.5 h-3.5 shrink-0" />
                  <span>{codecErr}</span>
                </div>
              )}
            </div>
          </section>
        </div>
      )}

      {/* 2. UNIX TIMESTAMP */}
      {subTab === 'timestamp' && (
        <div className="space-y-4">
          <section className="apple-group">
            <div className="apple-group-row space-y-3">
              <div className="flex items-center justify-between">
                <span className="text-xs font-semibold text-white">
                  {isEn ? 'Live Current Unix Timestamp' : '当前实时 Unix 时间戳'}
                </span>
                <button
                  onClick={() => setClockPaused((p) => !p)}
                  className="px-2.5 py-1 rounded-lg bg-white/[0.06] hover:bg-white/[0.12] text-[11px] text-slate-200 flex items-center gap-1 cursor-pointer"
                >
                  {clockPaused ? <Play className="w-3 h-3 text-emerald-400" /> : <Pause className="w-3 h-3 text-amber-400" />}
                  <span>{clockPaused ? (isEn ? 'Resume' : '继续') : isEn ? 'Pause' : '暂停'}</span>
                </button>
              </div>

              <div className="grid grid-cols-1 sm:grid-cols-3 gap-2.5">
                <div className="p-3 rounded-xl bg-white/[0.03] border border-white/[0.06] flex items-center justify-between gap-2">
                  <div>
                    <div className="text-[10px] text-slate-400">{isEn ? 'Seconds (10-digit)' : '秒级时间戳 (10位)'}</div>
                    <div className="text-base font-mono font-bold text-emerald-300">{Math.floor(nowMs / 1000)}</div>
                  </div>
                  <CopyBtn text={String(Math.floor(nowMs / 1000))} id="nowSec" />
                </div>
                <div className="p-3 rounded-xl bg-white/[0.03] border border-white/[0.06] flex items-center justify-between gap-2">
                  <div>
                    <div className="text-[10px] text-slate-400">{isEn ? 'Milliseconds (13-digit)' : '毫秒级时间戳 (13位)'}</div>
                    <div className="text-base font-mono font-bold text-sky-300">{nowMs}</div>
                  </div>
                  <CopyBtn text={String(nowMs)} id="nowMs" />
                </div>
                <div className="p-3 rounded-xl bg-white/[0.03] border border-white/[0.06] flex items-center justify-between gap-2">
                  <div className="min-w-0">
                    <div className="text-[10px] text-slate-400">{isEn ? 'Local Time' : '本地北京时间'}</div>
                    <div className="text-xs font-mono font-semibold text-white truncate">{formatLocalDateTime(nowMs)}</div>
                  </div>
                  <CopyBtn text={formatLocalDateTime(nowMs)} id="nowLocal" />
                </div>
              </div>
            </div>
          </section>

          <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
            {/* Timestamp -> Date */}
            <section className="apple-group">
              <div className="apple-group-row space-y-2.5">
                <div className="text-xs font-semibold text-white">
                  {isEn ? 'Timestamp → Date String' : '时间戳 → 日期时间（自动识别秒 / 毫秒）'}
                </div>
                <div className="flex gap-2">
                  <input
                    value={tsInput}
                    onChange={(e) => setTsInput(e.target.value)}
                    placeholder="1700000000"
                    className="flex-1 px-3 py-1.5 rounded-lg surface-inset text-xs font-mono text-slate-100 focus:outline-none"
                  />
                  <button
                    onClick={() => setTsInput(String(Math.floor(Date.now() / 1000)))}
                    className="px-2.5 py-1.5 rounded-lg bg-white/[0.07] hover:bg-white/[0.12] text-[11px] text-slate-200 cursor-pointer"
                  >
                    {isEn ? 'Now' : '填入此刻'}
                  </button>
                </div>
                <div className="flex flex-wrap gap-1.5 text-[10px]">
                  {[
                    { label: isEn ? 'Today 00:00' : '今日零点', fn: () => Math.floor(new Date().setHours(0, 0, 0, 0) / 1000) },
                    { label: isEn ? '-1 Day' : '24小时前', fn: () => Math.floor(Date.now() / 1000) - 86400 },
                    { label: isEn ? '-7 Days' : '7天前', fn: () => Math.floor(Date.now() / 1000) - 86400 * 7 },
                    { label: isEn ? '+30 Days' : '30天后', fn: () => Math.floor(Date.now() / 1000) + 86400 * 30 },
                  ].map((q) => (
                    <button
                      key={q.label}
                      onClick={() => setTsInput(String(q.fn()))}
                      className="px-2 py-0.5 rounded bg-white/[0.05] hover:bg-white/[0.1] text-slate-300 cursor-pointer"
                    >
                      {q.label}
                    </button>
                  ))}
                </div>
                {parsedTsMs !== null ? (
                  <div className="space-y-1.5 pt-1 text-xs font-mono">
                    <div className="flex items-center justify-between px-2.5 py-1.5 rounded-lg bg-white/[0.03]">
                      <span className="text-slate-400">本地：</span>
                      <span className="text-emerald-300">{formatLocalDateTime(parsedTsMs)}</span>
                      <CopyBtn text={formatLocalDateTime(parsedTsMs)} id="tsLocal" />
                    </div>
                    <div className="flex items-center justify-between px-2.5 py-1.5 rounded-lg bg-white/[0.03]">
                      <span className="text-slate-400">UTC：</span>
                      <span className="text-sky-300">{formatUTCDateTime(parsedTsMs)}</span>
                      <CopyBtn text={formatUTCDateTime(parsedTsMs)} id="tsUtc" />
                    </div>
                    <div className="flex items-center justify-between px-2.5 py-1.5 rounded-lg bg-white/[0.03]">
                      <span className="text-slate-400">ISO：</span>
                      <span className="text-slate-200 truncate">{new Date(parsedTsMs).toISOString()}</span>
                      <CopyBtn text={new Date(parsedTsMs).toISOString()} id="tsIso" />
                    </div>
                    <div className="text-[11px] text-amber-300/90 pl-1">
                      {isEn ? 'Relative: ' : '相对当前：'}
                      {formatRelativeTime(parsedTsMs, isEn)}
                    </div>
                  </div>
                ) : (
                  <div className="text-[11px] text-rose-400">{isEn ? 'Invalid timestamp' : '请输入有效的整数时间戳'}</div>
                )}
              </div>
            </section>

            {/* Date -> Timestamp */}
            <section className="apple-group">
              <div className="apple-group-row space-y-2.5">
                <div className="text-xs font-semibold text-white">
                  {isEn ? 'Date String → Timestamp' : '日期时间 → Unix 时间戳'}
                </div>
                <div className="flex gap-2">
                  <input
                    value={dateInput}
                    onChange={(e) => setDateInput(e.target.value)}
                    placeholder="2026-12-06 23:59:59"
                    className="flex-1 px-3 py-1.5 rounded-lg surface-inset text-xs font-mono text-slate-100 focus:outline-none"
                  />
                  <button
                    onClick={() => setDateInput(formatLocalDateTime(Date.now()))}
                    className="px-2.5 py-1.5 rounded-lg bg-white/[0.07] hover:bg-white/[0.12] text-[11px] text-slate-200 cursor-pointer"
                  >
                    {isEn ? 'Now' : '此刻'}
                  </button>
                </div>
                {parsedDateMs !== null ? (
                  <div className="space-y-1.5 pt-1 text-xs font-mono">
                    <div className="flex items-center justify-between px-2.5 py-1.5 rounded-lg bg-white/[0.03]">
                      <span className="text-slate-400">{isEn ? 'Seconds:' : '秒 (s)：'}</span>
                      <span className="text-emerald-300 font-bold">{Math.floor(parsedDateMs / 1000)}</span>
                      <CopyBtn text={String(Math.floor(parsedDateMs / 1000))} id="d2s" />
                    </div>
                    <div className="flex items-center justify-between px-2.5 py-1.5 rounded-lg bg-white/[0.03]">
                      <span className="text-slate-400">{isEn ? 'Millis:' : '毫秒 (ms)：'}</span>
                      <span className="text-sky-300 font-bold">{parsedDateMs}</span>
                      <CopyBtn text={String(parsedDateMs)} id="d2ms" />
                    </div>
                  </div>
                ) : (
                  <div className="text-[11px] text-rose-400">
                    {isEn ? 'Format: YYYY-MM-DD HH:mm:ss' : '格式示例：2026-12-06 23:59:59'}
                  </div>
                )}
              </div>
            </section>
          </div>
        </div>
      )}

      {/* 3. JSON STUDIO */}
      {subTab === 'json' && (
        <section className="apple-group">
          <div className="apple-group-row space-y-3">
            <div className="flex flex-wrap items-center justify-between gap-2">
              <div className="flex flex-wrap items-center gap-1.5">
                <button
                  onClick={() => handleJsonAction('format')}
                  className="px-3 py-1.5 rounded-lg bg-[var(--theme-primary)] hover:brightness-110 text-white text-xs font-medium cursor-pointer"
                >
                  {isEn ? 'Beautify' : '格式化美化'}
                </button>
                <button
                  onClick={() => handleJsonAction('minify')}
                  className="px-2.5 py-1.5 rounded-lg bg-white/[0.08] hover:bg-white/[0.14] text-slate-100 text-xs cursor-pointer"
                >
                  {isEn ? 'Minify' : '压缩成一行'}
                </button>
                <button
                  onClick={() => handleJsonAction('sort')}
                  className="px-2.5 py-1.5 rounded-lg bg-white/[0.08] hover:bg-white/[0.14] text-slate-100 text-xs cursor-pointer"
                >
                  {isEn ? 'Sort Keys' : '按 Key 排序'}
                </button>
                <button
                  onClick={() => handleJsonAction('escape')}
                  className="px-2.5 py-1.5 rounded-lg bg-white/[0.06] hover:bg-white/[0.12] text-slate-300 text-xs cursor-pointer"
                >
                  {isEn ? 'Escape' : '转义'}
                </button>
                <button
                  onClick={() => handleJsonAction('unescape')}
                  className="px-2.5 py-1.5 rounded-lg bg-white/[0.06] hover:bg-white/[0.12] text-slate-300 text-xs cursor-pointer"
                >
                  {isEn ? 'Unescape' : '去转义'}
                </button>
              </div>
              <div className="flex items-center gap-1.5">
                <button
                  onClick={() => setJsonIndent((i) => (i === 2 ? 4 : 2))}
                  className="px-2 py-1 rounded-md bg-white/[0.05] text-[11px] font-mono text-slate-300 cursor-pointer"
                >
                  {jsonIndent} spaces
                </button>
                <CopyBtn text={jsonText} id="jsonCopy" />
                <button
                  onClick={() => {
                    setJsonText('');
                    setJsonStatus(null);
                  }}
                  className="p-1.5 rounded-md bg-white/[0.05] hover:bg-rose-500/20 text-slate-400 hover:text-rose-300 cursor-pointer"
                  title={isEn ? 'Clear' : '清空'}
                >
                  <Trash2 className="w-3.5 h-3.5" />
                </button>
              </div>
            </div>

            <textarea
              value={jsonText}
              onChange={(e) => setJsonText(e.target.value)}
              rows={14}
              spellCheck={false}
              placeholder='{"key": "value"}'
              className="w-full px-3.5 py-3 rounded-xl surface-inset text-xs font-mono leading-relaxed text-emerald-200 placeholder:text-slate-500 focus:outline-none resize-y"
            />

            {jsonStatus && (
              <div
                className={`px-3 py-2 rounded-lg text-xs flex items-center gap-2 ${
                  jsonStatus.ok
                    ? 'bg-emerald-500/10 border border-emerald-500/30 text-emerald-300'
                    : 'bg-rose-500/10 border border-rose-500/30 text-rose-300'
                }`}
              >
                {jsonStatus.ok ? <CheckCircle2 className="w-4 h-4 shrink-0" /> : <AlertCircle className="w-4 h-4 shrink-0" />}
                <span className="font-mono">{jsonStatus.msg}</span>
              </div>
            )}
          </div>
        </section>
      )}

      {/* 4. IP GEOLOCATION (IP138) */}
      {subTab === 'ip' && (
        <div className="space-y-4">
          <section className="apple-group">
            <div className="apple-group-row space-y-3">
              <div className="flex flex-wrap items-center justify-between gap-2">
                <div>
                  <div className="text-xs font-semibold text-white">
                    {isEn ? 'IP & Domain Geolocation Lookup (IP138 Supported)' : 'IP / 域名归属地查询（支持 IP138 接口 & 本机公网 IP）'}
                  </div>
                  <div className="text-[11px] text-slate-400 mt-0.5">
                    {isEn
                      ? 'Leave blank to query your own public IP. Supports IPv4, domains, and optional official IP138 API token.'
                      : '留空直接查本机公网 IP，也支持输入任意 IPv4 或域名（自动 DNS 解析）'}
                  </div>
                </div>
                <button
                  onClick={() => setShowTokenBox((v) => !v)}
                  className="text-[11px] text-slate-400 hover:text-white underline cursor-pointer"
                >
                  {showTokenBox ? (isEn ? 'Hide IP138 Token' : '收起 IP138 Token') : isEn ? 'IP138 API Token (Optional)' : '配置 IP138 官方 Token（可选）'}
                </button>
              </div>

              {showTokenBox && (
                <div className="flex items-center gap-2 p-2.5 rounded-lg bg-white/[0.03] border border-white/[0.08]">
                  <KeyRound className="w-3.5 h-3.5 text-amber-400 shrink-0" />
                  <input
                    value={ip138Token}
                    onChange={(e) => {
                      setIp138Token(e.target.value);
                      try {
                        localStorage.setItem(IP138_TOKEN_KEY, e.target.value);
                      } catch {
                        // ignore
                      }
                    }}
                    placeholder={isEn ? 'Optional api.ip138.com token (saved locally)' : '填入你的 api.ip138.com Token（留空自动使用内置国内高速库）'}
                    className="flex-1 bg-transparent text-xs font-mono text-slate-100 placeholder:text-slate-500 focus:outline-none"
                  />
                </div>
              )}

              <div className="flex flex-wrap gap-2">
                <input
                  value={ipQuery}
                  onChange={(e) => setIpQuery(e.target.value)}
                  onKeyDown={(e) => {
                    if (e.key === 'Enter') handleQueryIP();
                  }}
                  placeholder={isEn ? 'Enter IP or domain (e.g. 114.114.114.114 or baidu.com)' : '输入 IP 或域名（如 114.114.114.114 / baidu.com），留空查本机'}
                  className="flex-1 min-w-[220px] px-3 py-2 rounded-xl surface-inset text-xs font-mono text-slate-100 placeholder:text-slate-500 focus:outline-none"
                />
                <button
                  disabled={ipLoading}
                  onClick={() => handleQueryIP()}
                  className="px-4 py-2 rounded-xl bg-[var(--theme-primary)] hover:brightness-110 disabled:opacity-50 text-white text-xs font-semibold flex items-center gap-1.5 cursor-pointer"
                >
                  {ipLoading ? <RefreshCw className="w-3.5 h-3.5 animate-spin" /> : <Search className="w-3.5 h-3.5" />}
                  <span>{isEn ? 'Lookup' : '查询归属地'}</span>
                </button>
                <button
                  disabled={ipLoading}
                  onClick={() => handleQueryIP('')}
                  className="px-3 py-2 rounded-xl bg-white/[0.08] hover:bg-white/[0.14] disabled:opacity-50 text-slate-100 text-xs font-medium cursor-pointer"
                >
                  {isEn ? 'My Public IP' : '查本机公网 IP'}
                </button>
              </div>

              <div className="flex flex-wrap items-center gap-1.5 text-[10px]">
                <span className="text-slate-500">{isEn ? 'Quick test:' : '常用测试：'}</span>
                {['114.114.114.114', '223.5.5.5', '119.29.29.29', '8.8.8.8', 'baidu.com'].map((preset) => (
                  <button
                    key={preset}
                    onClick={() => handleQueryIP(preset)}
                    className="px-2 py-0.5 rounded bg-white/[0.05] hover:bg-white/[0.12] font-mono text-slate-300 cursor-pointer"
                  >
                    {preset}
                  </button>
                ))}
              </div>

              {ipError && (
                <div className="px-3 py-2 rounded-lg bg-rose-500/10 border border-rose-500/30 text-xs text-rose-300 flex items-center gap-2">
                  <AlertCircle className="w-4 h-4 shrink-0" />
                  <span>{ipError}</span>
                </div>
              )}

              {ipResult && (
                <div className="p-3.5 rounded-xl bg-emerald-500/[0.06] border border-emerald-500/25 space-y-2.5">
                  <div className="flex flex-wrap items-center justify-between gap-2">
                    <div className="flex items-center gap-2">
                      <span className="text-lg font-mono font-bold text-white select-all">{ipResult.ip}</span>
                      {ipResult.resolvedFrom && (
                        <span className="text-[11px] font-mono text-slate-400">({ipResult.resolvedFrom})</span>
                      )}
                      <CopyBtn text={ipResult.ip} id="ipRes" />
                    </div>
                    <div className="flex items-center gap-2">
                      <span className="text-[10px] px-2 py-0.5 rounded-full bg-white/[0.07] text-slate-300">
                        {ipResult.source}
                      </span>
                      {ipResult.ip138Url && (
                        <button
                          onClick={() => WailsBridge.openBrowser(ipResult.ip138Url)}
                          className="text-[11px] text-sky-300 hover:text-sky-200 flex items-center gap-1 cursor-pointer"
                        >
                          <ExternalLink className="w-3 h-3" />
                          <span>IP138 详情</span>
                        </button>
                      )}
                    </div>
                  </div>
                  <div className="grid grid-cols-2 sm:grid-cols-4 gap-2 text-xs">
                    <div className="p-2 rounded-lg bg-black/20">
                      <div className="text-[10px] text-slate-400">{isEn ? 'Country' : '国家 / 地区'}</div>
                      <div className="text-slate-100 font-medium mt-0.5">{ipResult.country || '—'}</div>
                    </div>
                    <div className="p-2 rounded-lg bg-black/20">
                      <div className="text-[10px] text-slate-400">{isEn ? 'Province' : '省份'}</div>
                      <div className="text-slate-100 font-medium mt-0.5">{ipResult.province || '—'}</div>
                    </div>
                    <div className="p-2 rounded-lg bg-black/20">
                      <div className="text-[10px] text-slate-400">{isEn ? 'City' : '城市'}</div>
                      <div className="text-slate-100 font-medium mt-0.5">{ipResult.city || '—'}</div>
                    </div>
                    <div className="p-2 rounded-lg bg-black/20">
                      <div className="text-[10px] text-slate-400">{isEn ? 'ISP' : '运营商'}</div>
                      <div className="text-emerald-300 font-medium mt-0.5">{ipResult.isp || '—'}</div>
                    </div>
                  </div>
                  <div className="text-xs text-slate-200 flex items-center justify-between pt-1 border-t border-white/[0.06]">
                    <span>
                      {isEn ? 'Full Location: ' : '完整归属地：'}
                      <strong className="text-white">{ipResult.fullAddr || '—'}</strong>
                    </span>
                    <CopyBtn text={`${ipResult.ip} ${ipResult.fullAddr}`} id="ipFull" />
                  </div>
                </div>
              )}
            </div>
          </section>

          {ipHistory.length > 0 && (
            <section className="apple-group">
              <div className="apple-group-row space-y-2">
                <div className="flex items-center justify-between">
                  <span className="text-[11px] font-semibold text-slate-400">
                    {isEn ? 'Recent Lookups' : '最近查询记录'}
                  </span>
                  <button
                    onClick={() => {
                      setIpHistory([]);
                      localStorage.removeItem(IP_HISTORY_KEY);
                    }}
                    className="text-[10px] text-slate-500 hover:text-rose-300 cursor-pointer"
                  >
                    {isEn ? 'Clear' : '清空记录'}
                  </button>
                </div>
                <div className="space-y-1">
                  {ipHistory.map((h) => (
                    <button
                      key={h.ip}
                      onClick={() => {
                        setIpQuery(h.ip);
                        setIpResult(h);
                      }}
                      className="w-full text-left px-2.5 py-1.5 rounded-lg bg-white/[0.02] hover:bg-white/[0.06] flex items-center justify-between gap-2 text-xs cursor-pointer transition-colors"
                    >
                      <span className="font-mono text-sky-300">{h.ip}</span>
                      <span className="text-slate-300 truncate">{h.fullAddr}</span>
                    </button>
                  ))}
                </div>
              </div>
            </section>
          )}
        </div>
      )}

      {/* 5. MISC GENERATORS */}
      {subTab === 'misc' && (
        <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
          {/* UUID Generator */}
          <section className="apple-group">
            <div className="apple-group-row space-y-2.5">
              <div className="flex items-center justify-between">
                <span className="text-xs font-semibold text-white">UUID v4 生成器</span>
                <div className="flex gap-1.5">
                  {[1, 5, 10].map((cnt) => (
                    <button
                      key={cnt}
                      onClick={() => setUuids(Array.from({ length: cnt }, () => genUUIDv4()))}
                      className="px-2 py-1 rounded-md bg-white/[0.07] hover:bg-white/[0.14] text-[11px] text-slate-200 cursor-pointer"
                    >
                      生成 {cnt} 个
                    </button>
                  ))}
                </div>
              </div>
              <div className="space-y-1.5">
                {uuids.map((u, idx) => (
                  <div key={idx} className="flex items-center justify-between gap-2 px-2.5 py-1.5 rounded-lg bg-white/[0.03]">
                    <code className="text-[11px] font-mono text-emerald-300 select-all">{u}</code>
                    <CopyBtn text={u} id={`uuid-${idx}`} />
                  </div>
                ))}
              </div>
              <CopyBtn text={uuids.join('\n')} id="uuidAll" />
            </div>
          </section>

          {/* Random Password & Color */}
          <div className="space-y-4">
            <section className="apple-group">
              <div className="apple-group-row space-y-2.5">
                <div className="flex items-center justify-between">
                  <span className="text-xs font-semibold text-white">
                    {isEn ? 'Strong Password Generator' : '高强度随机密码生成'}
                  </span>
                  <button
                    onClick={() => setPasswordOut(genPassword(pwdLen, pwdUpper, pwdDigits, pwdSymbols))}
                    className="px-2.5 py-1 rounded-md bg-[var(--theme-primary)] text-white text-[11px] font-medium cursor-pointer"
                  >
                    {isEn ? 'Generate' : '重新生成'}
                  </button>
                </div>
                <div className="flex items-center justify-between gap-2 px-3 py-2 rounded-xl bg-white/[0.04] border border-white/[0.08]">
                  <code className="text-xs font-mono text-amber-300 break-all select-all">{passwordOut}</code>
                  <CopyBtn text={passwordOut} id="pwdOut" />
                </div>
                <div className="flex flex-wrap items-center gap-3 text-[11px] text-slate-300">
                  <label className="flex items-center gap-1.5">
                    <span>{isEn ? 'Len:' : '长度:'} {pwdLen}</span>
                    <input
                      type="range"
                      min={8}
                      max={32}
                      value={pwdLen}
                      onChange={(e) => {
                        const v = Number(e.target.value);
                        setPwdLen(v);
                        setPasswordOut(genPassword(v, pwdUpper, pwdDigits, pwdSymbols));
                      }}
                      className="w-20 accent-[var(--theme-primary)]"
                    />
                  </label>
                  <label className="flex items-center gap-1 cursor-pointer">
                    <input type="checkbox" checked={pwdUpper} onChange={(e) => setPwdUpper(e.target.checked)} />
                    <span>A-Z</span>
                  </label>
                  <label className="flex items-center gap-1 cursor-pointer">
                    <input type="checkbox" checked={pwdDigits} onChange={(e) => setPwdDigits(e.target.checked)} />
                    <span>0-9</span>
                  </label>
                  <label className="flex items-center gap-1 cursor-pointer">
                    <input type="checkbox" checked={pwdSymbols} onChange={(e) => setPwdSymbols(e.target.checked)} />
                    <span>!@#</span>
                  </label>
                </div>
              </div>
            </section>

            <section className="apple-group">
              <div className="apple-group-row space-y-2">
                <div className="text-xs font-semibold text-white">
                  {isEn ? 'HEX ↔ RGB Color Picker' : 'HEX / RGB 颜色预览'}
                </div>
                <div className="flex items-center gap-2.5">
                  <input
                    type="color"
                    value={/^#[0-9a-fA-F]{6}$/.test(hexColor) ? hexColor : '#0a84ff'}
                    onChange={(e) => setHexColor(e.target.value)}
                    className="w-9 h-9 rounded-lg border border-white/15 bg-transparent cursor-pointer"
                  />
                  <input
                    value={hexColor}
                    onChange={(e) => setHexColor(e.target.value)}
                    className="w-28 px-2.5 py-1.5 rounded-lg surface-inset text-xs font-mono text-slate-100 focus:outline-none"
                  />
                  <code className="flex-1 text-xs font-mono text-sky-300">{rgbString}</code>
                  <CopyBtn text={rgbString} id="rgbOut" />
                </div>
              </div>
            </section>
          </div>
        </div>
      )}
    </div>
  );
}
