import { useState, useEffect, useRef } from 'react';
import { Terminal, BookOpen, CornerDownLeft } from 'lucide-react';
import type {
  Config,
  ServiceStatus,
  ArticleMeta,
  ArticleDetail,
} from '../services/wailsBridge';
import { WailsBridge, defaultAramBenchConfig } from '../services/wailsBridge';
import type { Language } from '../i18n/translations';
import { playChatNotificationSound, playGameEventSound } from '../utils/soundEngine';
import { ArticleReaderModal } from './ArticleReaderModal';
import { FireworksEasterEgg } from './FireworksEasterEgg';

interface CommandConsoleViewProps {
  lang: Language;
  appVersion: string;
  config: Config;
  status: ServiceStatus;
  onUpdateConfig: (newCfg: Partial<Config>) => void;
  onChangeLang: (lang: Language) => void;
  onCheckUpdate: () => void;
  onSimulateDeath: (sec: number) => void;
}

type LineKind = 'cmd' | 'info' | 'ok' | 'warn' | 'err' | 'muted' | 'articles';

interface ConsoleEntry {
  id: number;
  kind: LineKind;
  text?: string;
  articles?: ArticleMeta[];
}

const KNOWN_COMMANDS = [
  'help',
  'articles',
  'ls',
  'read',
  'status',
  'whoami',
  'today',
  'search',
  'report',
  'friends',
  'msg',
  'invite',
  'ping',
  'health',
  'aram',
  'queue',
  'sound',
  'death',
  'shutdown',
  'theme',
  'lang',
  'notes',
  'logs',
  'version',
  'history',
  'clear',
];

const VALID_THEMES = ['titanium', 'azure', 'iris', 'slate-white', 'hextech', 'aurora', 'arcane', 'crimson'] as const;

export function CommandConsoleView({
  lang,
  appVersion,
  config,
  status,
  onUpdateConfig,
  onChangeLang,
  onCheckUpdate,
  onSimulateDeath,
}: CommandConsoleViewProps) {
  const isEn = lang === 'en';
  const [entries, setEntries] = useState<ConsoleEntry[]>(() => [
    {
      id: 1,
      kind: 'ok',
      text: isEn
        ? `LOL Helper Internal Console (${appVersion}) — Type "help" for commands, or "articles" to browse GitCode articles.`
        : `LOL Helper 内部控制台 (${appVersion}) — 输入 "help" 查看全部指令，输入 "articles" 浏览 GitCode 隐藏文章库。`,
    },
  ]);
  const [input, setInput] = useState('');
  const [cmdHistory, setCmdHistory] = useState<string[]>([]);
  const [historyIdx, setHistoryIdx] = useState<number>(-1);
  const [isRunning, setIsRunning] = useState(false);
  const [activeArticle, setActiveArticle] = useState<ArticleDetail | null>(null);
  const [isRefreshingArticle, setIsRefreshingArticle] = useState(false);
  const [showFireworks, setShowFireworks] = useState(false);

  const nextIdRef = useRef(2);
  const bottomRef = useRef<HTMLDivElement>(null);
  const inputRef = useRef<HTMLInputElement>(null);

  useEffect(() => {
    bottomRef.current?.scrollIntoView({ behavior: 'smooth' });
  }, [entries]);

  const append = (kind: LineKind, text?: string, articles?: ArticleMeta[]) => {
    setEntries((prev) => [...prev, { id: nextIdRef.current++, kind, text, articles }]);
  };

  const openArticleByQuery = async (idOrNum: string, forceRefresh = false) => {
    append('muted', isEn ? `Fetching article "${idOrNum}" from GitCode...` : `正在从 GitCode 拉取文章 "${idOrNum}"...`);
    try {
      const detail = await WailsBridge.getRemoteArticle(idOrNum, forceRefresh);
      if (!detail) {
        append('err', isEn ? 'Article not found.' : '未找到对应文章');
        return;
      }
      setActiveArticle(detail);
      append('ok', isEn ? `Opened reader: ${detail.meta.title}` : `已打开文章阅读器：${detail.meta.title}`);
    } catch (err: any) {
      append('err', String(err?.message || err || (isEn ? 'Failed to fetch article' : '拉取文章失败')));
    }
  };

  const runCommand = async (rawLine: string) => {
    const trimmed = rawLine.trim();
    if (!trimmed) return;

    append('cmd', trimmed);
    setCmdHistory((prev) => [trimmed, ...prev.filter((c) => c !== trimmed)].slice(0, 50));
    setHistoryIdx(-1);
    setInput('');
    setIsRunning(true);

    const parts = trimmed.split(/\s+/);
    const cmd = parts[0].toLowerCase();
    const args = parts.slice(1);
    const rest = args.join(' ');

    try {
      switch (cmd) {
        case 'clear':
        case 'cls': {
          setEntries([]);
          break;
        }

        case 'help': {
          const helpText = isEn
            ? [
                'Available Internal Commands:',
                '  articles [refresh] | ls      List remote Markdown articles from GitCode',
                '  read <num|id>                Open Markdown Article Reader (console-only)',
                '  status | whoami              Client connection, LCU port, phase & summoner',
                '  today                        Today match summary & anti-tilt streak',
                '  search <Name#Tag>            Look up player horse rating & KDA',
                '  report [summary|streaks|full] Generate & copy match report',
                '  friends [online]             List League friends',
                '  msg <friend> <message>       Send a direct message to a friend',
                '  invite <friend>              Invite friend to your current lobby',
                '  aram list|add <hero>|rm <h>  Manage ARAM auto-swap favorites',
                '  queue start|stop             Start or stop smart matchmaking',
                '  ping | health                Check CPU, RAM & network latency',
                '  sound <chat|penta|first_blood|steal|death>  Preview chime/SFX',
                '  death test [sec]             Preview death video overlay',
                '  shutdown cancel              Cancel post-match auto-shutdown',
                '  theme <name>                 Switch theme (titanium/azure/iris/hextech/...)',
                '  lang <zh|en>                 Switch interface language',
                '  notes                        List saved player notes from SQLite',
                '  logs [count]                 Show recent activity logs',
                '  version [check]              Show app version or check updates',
                '  history | clear              Show command history or clear screen',
              ].join('\n')
            : [
                '可用内部命令列表（支持 Tab 补全 / ↑↓ 翻历史）：',
                '  articles [refresh] / ls      从 GitCode 拉取最新文章目录（可点击直接阅读）',
                '  read <编号或id>              打开隐藏 Markdown 文章阅读器（如 read 1）',
                '  status / whoami              查看客户端连接状态、LCU 端口、游戏阶段与召唤师',
                '  today                        查看今日战绩汇总与防上头状态',
                '  search <昵称#标签>           查询任意玩家战力评级与 KDA',
                '  report [summary|streaks|full] 生成当前对局战报并复制到剪贴板',
                '  friends [online]             列出全部或在线好友',
                '  msg <好友名> <消息内容>      在控制台直接给好友发私聊消息',
                '  invite <好友名>              邀请好友进入当前组队房间',
                '  aram list / add <英雄> / rm <英雄>  管理大乱斗秒抢本命池',
                '  queue start / stop           开启或停止智能排队',
                '  ping / health                立刻执行 CPU、内存与网络延迟体检',
                '  sound <chat|penta|first_blood|steal|death>  试听提示音或局内音效',
                '  death test [秒数]            触发死亡视频弹窗测试预览',
                '  shutdown cancel              取消赛后自动关机倒计时',
                '  theme <名称>                 秒切主题 (titanium/azure/iris/hextech/aurora/arcane/crimson)',
                '  lang <zh|en>                 切换中/英文界面',
                '  notes                        查看 SQLite 本地保存的玩家备注/黑名单',
                '  logs [条数]                  查看最近 N 条后台运行日志（默认 12）',
                '  version [check]              查看版本或检查更新',
                '  history / clear              查看命令历史 / 清屏',
              ].join('\n');
          append('info', helpText);
          break;
        }

        case 'history': {
          if (cmdHistory.length === 0) {
            append('muted', isEn ? 'No command history yet.' : '暂无历史命令');
          } else {
            append(
              'info',
              cmdHistory
                .slice(0, 20)
                .map((h, i) => `  ${i + 1}. ${h}`)
                .join('\n')
            );
          }
          break;
        }

        case 'version': {
          append('ok', `LOL Helper ${appVersion} · Go + Wails v2 + React 19`);
          if (args[0]?.toLowerCase() === 'check') {
            append('muted', isEn ? 'Checking GitCode/GitHub releases...' : '正在检查最新发行版...');
            onCheckUpdate();
          }
          break;
        }

        case 'status':
        case 'whoami': {
          if (!status.connected) {
            append('warn', isEn ? 'League Client: Disconnected' : '英雄联盟客户端：未连接');
          } else {
            const name = status.summoner?.displayName || status.summoner?.gameName || 'Unknown';
            const lv = status.summoner?.summonerLevel || 0;
            append(
              'ok',
              isEn
                ? `Connected · Port ${status.port} · Phase: ${status.phase} · Summoner: ${name} (Lv.${lv})`
                : `已连接 · 端口 ${status.port} · 阶段: ${status.phase} · 召唤师: ${name} (Lv.${lv})`
            );
          }
          break;
        }

        case 'articles':
        case 'ls': {
          const force = args[0]?.toLowerCase() === 'refresh';
          append('muted', isEn ? 'Loading articles from GitCode (mengjio007/lol-tool)...' : '正在从 GitCode (mengjio007/lol-tool) 拉取文章目录...');
          const list = await WailsBridge.listRemoteArticles(force);
          if (!list || list.length === 0) {
            append('warn', isEn ? 'No articles found in repository.' : '仓库中暂无文章');
          } else {
            append('articles', undefined, list);
            append('muted', isEn ? 'Tip: Type "read 1" or click any article above to open the reader.' : '提示：输入 "read 1" 或直接点击上方文章卡片即可打开阅读器。');
          }
          break;
        }

        case 'read': {
          if (!rest) {
            append('warn', isEn ? 'Usage: read <number or id>  (run "articles" first)' : '用法：read <编号或id>（先输入 articles 查看编号）');
          } else {
            await openArticleByQuery(rest, false);
          }
          break;
        }

        case 'today': {
          const st = await WailsBridge.getTodayStats();
          if (!st || st.games === 0) {
            append('muted', isEn ? 'No matches recorded today yet.' : '今日暂无对局记录');
          } else {
            const streak =
              st.currentStreak > 0
                ? (isEn ? `+${st.currentStreak} win streak` : `${st.currentStreak}连胜`)
                : st.currentStreak < 0
                ? (isEn ? `${-st.currentStreak} loss streak` : `${-st.currentStreak}连败`)
                : '-';
            append(
              'ok',
              isEn
                ? `Today (${st.date}): ${st.wins}W ${st.losses}L (${st.winRate.toFixed(0)}%) · Avg KDA ${st.avgKda.toFixed(1)} · Streak: ${streak}`
                : `今日战绩 (${st.date})：${st.wins}胜 ${st.losses}负（胜率 ${st.winRate.toFixed(0)}%）· 均 KDA ${st.avgKda.toFixed(1)} · 状态：${streak}`
            );
          }
          break;
        }

        case 'search': {
          if (!rest) {
            append('warn', isEn ? 'Usage: search <Name#Tag>' : '用法：search <召唤师昵称#标签>');
          } else {
            append('muted', isEn ? `Querying ${rest}...` : `正在查询 ${rest}...`);
            const p = await WailsBridge.searchPlayerAnalysis(rest);
            if (!p) {
              append('err', isEn ? 'Player not found.' : '未查到该召唤师信息');
            } else {
              append(
                'ok',
                `${p.summonerName} · ${p.horseRank} ${p.horseName} · ${p.winRate.toFixed(0)}% (${p.wins}W/${p.losses}L) · KDA ${p.kda.toFixed(2)}${p.horseTag ? ` · ${p.horseTag}` : ''}`
              );
            }
          }
          break;
        }

        case 'report': {
          const mode = (args[0] || 'full').toLowerCase();
          const txt = await WailsBridge.generateHorseReportWithMode(mode);
          if (txt) {
            await navigator.clipboard.writeText(txt).catch(() => {});
            append('ok', txt);
            append('muted', isEn ? '(Copied to clipboard)' : '（已自动复制到剪贴板）');
          } else {
            append('warn', isEn ? 'No active match analysis data.' : '当前暂无对局战力数据');
          }
          break;
        }

        case 'friends': {
          const list = await WailsBridge.getFriends();
          const onlineOnly = args[0]?.toLowerCase() === 'online';
          const filtered = onlineOnly ? list.filter((f) => f.availability !== 'offline') : list;
          if (filtered.length === 0) {
            append('muted', isEn ? 'No matching friends.' : '暂无符合条件的好友');
          } else {
            const lines = filtered.slice(0, 25).map((f) => `  [${f.availability}] ${f.gameName || f.name}${f.gameTag ? '#' + f.gameTag : ''}`);
            append('info', lines.join('\n') + (filtered.length > 25 ? `\n  ... (+${filtered.length - 25})` : ''));
          }
          break;
        }

        case 'msg': {
          if (args.length < 2) {
            append('warn', isEn ? 'Usage: msg <friendName> <message>' : '用法：msg <好友昵称> <消息内容>');
          } else {
            const targetName = args[0].toLowerCase();
            const body = args.slice(1).join(' ');
            const list = await WailsBridge.getFriends();
            const matched = list.find(
              (f) => (f.gameName || '').toLowerCase().includes(targetName) || (f.name || '').toLowerCase().includes(targetName)
            );
            if (!matched) {
              append('err', isEn ? `Friend "${args[0]}" not found.` : `未找到好友 "${args[0]}"`);
            } else {
              await WailsBridge.sendFriendMessage(matched.pid, body);
              append('ok', isEn ? `Sent to ${matched.gameName || matched.name}: ${body}` : `已发送给 ${matched.gameName || matched.name}：${body}`);
            }
          }
          break;
        }

        case 'invite': {
          if (!rest) {
            append('warn', isEn ? 'Usage: invite <friendName>' : '用法：invite <好友昵称>');
          } else if (status.phase !== 'Lobby') {
            append('warn', isEn ? 'You are not in a lobby yet — create a lobby in the client first.' : '你当前不在组队房间内，请先在客户端创建房间后再邀请');
          } else {
            const targetName = rest.toLowerCase();
            const list = await WailsBridge.getFriends();
            const matched = list.find(
              (f) => (f.gameName || '').toLowerCase().includes(targetName) || (f.name || '').toLowerCase().includes(targetName)
            );
            if (!matched || !matched.summonerId) {
              append('err', isEn ? `Friend "${rest}" not found.` : `未找到好友 "${rest}"`);
            } else {
              await WailsBridge.inviteFriendToLobby(matched.summonerId);
              append('ok', isEn ? `Invited ${matched.gameName || matched.name} to lobby.` : `已邀请 ${matched.gameName || matched.name} 进入房间`);
            }
          }
          break;
        }

        case 'aram': {
          const sub = (args[0] || 'list').toLowerCase();
          const allChamps = await WailsBridge.getChampionOptions();
          const favs = config.aramBench?.favoriteChampions || [];
          if (sub === 'list') {
            if (favs.length === 0) {
              append('muted', isEn ? 'ARAM favorites list is empty.' : '大乱斗本命池为空');
            } else {
              const lines = favs.map((id, i) => {
                const c = allChamps.find((x) => x.id === id);
                return `  #${i + 1} ${c ? c.name : id}`;
              });
              append('info', lines.join('\n'));
            }
          } else if (sub === 'add' && args.length >= 2) {
            const q = args.slice(1).join(' ').toLowerCase();
            const found = allChamps.find((c) => c.name.toLowerCase().includes(q) || String(c.id) === q);
            if (!found) {
              append('err', isEn ? `Champion "${args.slice(1).join(' ')}" not found.` : `未找到英雄 "${args.slice(1).join(' ')}"`);
            } else if (favs.includes(found.id)) {
              append('warn', isEn ? `${found.name} is already in favorites.` : `${found.name} 已在本命池中`);
            } else {
              onUpdateConfig({
                aramBench: {
                  ...(config.aramBench || defaultAramBenchConfig),
                  enabled: true,
                  favoriteChampions: [...favs, found.id],
                },
              });
              append('ok', isEn ? `Added ${found.name} (#${favs.length + 1})` : `已添加 ${found.name} 至本命池 (#${favs.length + 1})`);
            }
          } else if (sub === 'rm' && args.length >= 2) {
            const q = args.slice(1).join(' ').toLowerCase();
            const found = allChamps.find((c) => favs.includes(c.id) && (c.name.toLowerCase().includes(q) || String(c.id) === q));
            if (!found) {
              append('err', isEn ? 'Champion not in favorites.' : '本命池中未找到该英雄');
            } else {
              onUpdateConfig({
                aramBench: {
                  ...(config.aramBench || defaultAramBenchConfig),
                  favoriteChampions: favs.filter((id) => id !== found.id),
                },
              });
              append('ok', isEn ? `Removed ${found.name}` : `已移出 ${found.name}`);
            }
          } else {
            append('warn', isEn ? 'Usage: aram list | aram add <hero> | aram rm <hero>' : '用法：aram list / aram add <英雄名> / aram rm <英雄名>');
          }
          break;
        }

        case 'queue': {
          const sub = (args[0] || '').toLowerCase();
          if (sub === 'start') {
            await WailsBridge.startMatchmaking();
            append('ok', isEn ? 'Matchmaking started.' : '已发起寻找对局');
          } else if (sub === 'stop') {
            await WailsBridge.stopMatchmaking();
            append('ok', isEn ? 'Matchmaking stopped.' : '已取消匹配排队');
          } else {
            append('warn', isEn ? 'Usage: queue start | queue stop' : '用法：queue start / queue stop');
          }
          break;
        }

        case 'ping':
        case 'health': {
          append('muted', isEn ? 'Probing CPU, RAM & network...' : '正在检测 CPU、内存与网络延迟...');
          const h = await WailsBridge.getSystemHealth();
          if (!h) {
            append('err', isEn ? 'Health probe unavailable.' : '体检接口暂不可用');
          } else {
            append(
              'ok',
              `CPU ${h.cpuPercent.toFixed(0)}% · RAM ${h.memUsedGb.toFixed(1)}/${h.memTotalGb.toFixed(0)} GB (${h.memPercent.toFixed(0)}%) · Ping ${h.pingMs}ms ±${h.jitterMs}ms [${h.networkStatus}]`
            );
          }
          break;
        }

        case 'sound': {
          const kind = (args[0] || 'chat').toLowerCase();
          if (kind === 'chat') {
            playChatNotificationSound(config.friendChat?.volume ?? 75);
            append('ok', isEn ? 'Played chat notification chime.' : '已试听好友消息提示音');
          } else {
            const map: Record<string, string> = {
              first_blood: 'first_blood',
              triple: 'triple_kill',
              quadra: 'quadra_kill',
              penta: 'penta_kill',
              steal: 'objective_steal',
              death: 'death_streak',
            };
            const ev = map[kind] || kind;
            playGameEventSound(ev, config.soundPack?.volume ?? 75);
            append('ok', isEn ? `Played SFX: ${ev}` : `已试听音效：${ev}`);
          }
          break;
        }

        case 'death': {
          if (args[0]?.toLowerCase() === 'test') {
            const sec = Math.max(5, Math.min(60, parseInt(args[1] || '15', 10) || 15));
            onSimulateDeath(sec);
            append('ok', isEn ? `Triggered ${sec}s death video preview.` : `已触发 ${sec} 秒死亡视频预览`);
          } else {
            append('warn', isEn ? 'Usage: death test [seconds]' : '用法：death test [秒数]');
          }
          break;
        }

        case 'shutdown': {
          if (args[0]?.toLowerCase() === 'cancel') {
            await WailsBridge.cancelScheduledShutdown();
            append('ok', isEn ? 'Scheduled shutdown cancelled.' : '已取消自动关机倒计时');
          } else {
            append('warn', isEn ? 'Usage: shutdown cancel' : '用法：shutdown cancel');
          }
          break;
        }

        case 'theme': {
          const target = (args[0] || '').toLowerCase() as (typeof VALID_THEMES)[number];
          if (VALID_THEMES.includes(target)) {
            onUpdateConfig({ theme: target });
            append('ok', isEn ? `Theme switched to "${target}".` : `主题已切换为 "${target}"`);
          } else {
            append('warn', `${isEn ? 'Available themes' : '可用主题'}: ${VALID_THEMES.join(', ')}`);
          }
          break;
        }

        case 'lang': {
          const target = (args[0] || '').toLowerCase();
          if (target === 'zh' || target === 'en') {
            onChangeLang(target);
            append('ok', target === 'en' ? 'Language switched to English.' : '界面语言已切换为简体中文');
          } else {
            append('warn', 'Usage: lang zh | lang en');
          }
          break;
        }

        case 'notes': {
          const notes = await WailsBridge.getPlayerNotes();
          if (!notes || notes.length === 0) {
            append('muted', isEn ? 'No saved player notes.' : '暂无本地玩家备注');
          } else {
            append('info', notes.map((n) => `  [${n.tag}] ${n.summonerName}${n.note ? ' — ' + n.note : ''}`).join('\n'));
          }
          break;
        }

        case 'logs': {
          const count = Math.max(1, Math.min(50, parseInt(args[0] || '12', 10) || 12));
          const logs = await WailsBridge.getLogs();
          const slice = logs.slice(-count);
          if (slice.length === 0) {
            append('muted', isEn ? 'No logs yet.' : '暂无日志');
          } else {
            append('info', slice.map((l) => `  ${l.time} [${l.level.toUpperCase()}] ${l.message}`).join('\n'));
          }
          break;
        }

        // Secret undocumented Easter Egg & internal novel-source commands (hidden from help & autocomplete)
        case 'novel':
        case 'booksource': {
          const sub = (args[0] || 'sync').toLowerCase();
          if (sub === 'sync' || sub === 'import') {
            const urlArg = args[1] || '';
            append(
              'muted',
              urlArg
                ? `正在拉取外部 Legado 书源：${urlArg} ...`
                : '正在同步内部 GitCode 书源清单 (novel/sources.json)...'
            );
            const count = await WailsBridge.novelImportSourcesURL(urlArg);
            append('ok', `✅ 同步完成！共导入/更新 ${count} 个书源，切到「小说阅读」即可并发搜书。`);
          } else if (sub === 'test') {
            append('muted', '正在并发测活当前书源库...');
            const res = await WailsBridge.novelTestSources();
            if (!res || res.length === 0) {
              append('warn', '当前书源库为空');
            } else {
              const lines = res.map(
                (r) => `  ${r.ok ? '✅' : '❌'} ${r.sourceName.padEnd(18, ' ')} ${r.latencyMs}ms · ${r.detail}`
              );
              append('info', lines.join('\n'));
            }
          } else if (sub === 'clear') {
            await WailsBridge.novelClearCustomSources();
            append('ok', '已清空全部自定义书源（保留官方公版演示源）。');
          } else {
            append('info', '隐藏指令用法：\n  novel sync [自定义JSON链接]\n  novel import <Legado JSON链接>\n  novel test\n  novel clear');
          }
          break;
        }

        case 'fireworks':
        case 'yanhua':
        case 'lihua':
        case '烟花':
        case '礼花':
        case 'ggwp':
        case 'pentakill': {
          setShowFireworks(true);
          append('ok', isEn ? '✨ Secret fireworks launched! Click anywhere to fire more.' : '✨ 隐藏礼花已升空！点击夜空任意位置可继续放烟花~');
          break;
        }

        default: {
          append('err', isEn ? `Unknown command: "${cmd}". Type "help" for a list of commands.` : `未知命令："${cmd}"，输入 "help" 查看全部可用指令`);
        }
      }
    } catch (err: any) {
      append('err', String(err?.message || err || (isEn ? 'Command execution failed' : '命令执行失败')));
    } finally {
      setIsRunning(false);
      setTimeout(() => inputRef.current?.focus(), 20);
    }
  };

  const handleKeyDown = (e: React.KeyboardEvent<HTMLInputElement>) => {
    if (e.key === 'Enter' && !isRunning) {
      e.preventDefault();
      runCommand(input);
    } else if (e.key === 'ArrowUp') {
      e.preventDefault();
      if (cmdHistory.length === 0) return;
      const next = Math.min(cmdHistory.length - 1, historyIdx + 1);
      setHistoryIdx(next);
      setInput(cmdHistory[next]);
    } else if (e.key === 'ArrowDown') {
      e.preventDefault();
      if (historyIdx <= 0) {
        setHistoryIdx(-1);
        setInput('');
      } else {
        const next = historyIdx - 1;
        setHistoryIdx(next);
        setInput(cmdHistory[next]);
      }
    } else if (e.key === 'Tab') {
      e.preventDefault();
      const q = input.trim().toLowerCase();
      if (!q || q.includes(' ')) return;
      const match = KNOWN_COMMANDS.find((c) => c.startsWith(q));
      if (match) setInput(match + ' ');
    } else if (e.ctrlKey && e.key.toLowerCase() === 'l') {
      e.preventDefault();
      setEntries([]);
    }
  };

  return (
    <div className="space-y-3 h-full flex flex-col">
      {/* Quick Command Chips */}
      <div className="flex flex-wrap items-center justify-between gap-2">
        <div className="flex items-center gap-1.5 text-xs text-slate-400">
          <Terminal className="w-3.5 h-3.5 text-[var(--theme-primary)]" />
          <span>{isEn ? 'Internal Command Shell (Safe Whitelist Only)' : '内部专属控制台（仅执行安全白名单指令）'}</span>
        </div>
        <div className="flex flex-wrap items-center gap-1.5">
          {['help', 'articles', 'status', 'today', 'ping'].map((quick) => (
            <button
              key={quick}
              onClick={() => runCommand(quick)}
              disabled={isRunning}
              className="px-2 py-0.5 rounded-md bg-white/[0.05] hover:bg-[var(--theme-primary)]/20 border border-[var(--theme-border)] hover:border-[var(--theme-primary)]/40 text-[11px] font-mono text-slate-300 hover:text-white transition-colors cursor-pointer"
            >
              {quick}
            </button>
          ))}
        </div>
      </div>

      {/* macOS Terminal Window */}
      <div
        className="flex-1 min-h-[360px] max-h-[430px] rounded-xl bg-[#0c0e14] border border-white/10 shadow-inner flex flex-col overflow-hidden"
        onClick={() => inputRef.current?.focus()}
      >
        {/* Terminal Title Bar */}
        <div className="h-8 px-3 border-b border-white/[0.07] bg-white/[0.03] flex items-center justify-between shrink-0">
          <div className="flex items-center gap-1.5">
            <span className="w-2.5 h-2.5 rounded-full bg-[#ff5f57]/85" />
            <span className="w-2.5 h-2.5 rounded-full bg-[#febc2e]/85" />
            <span className="w-2.5 h-2.5 rounded-full bg-[#28c840]/85" />
          </div>
          <span className="text-[11px] font-mono text-slate-400">lolsh — {appVersion}</span>
          <span className="text-[10px] font-mono text-slate-500">Tab · ↑↓</span>
        </div>

        {/* Scrollable Output */}
        <div className="flex-1 min-h-0 overflow-y-auto p-3.5 font-mono text-[12px] space-y-2 leading-relaxed">
          {entries.map((entry) => {
            if (entry.kind === 'cmd') {
              return (
                <div key={entry.id} className="flex items-center gap-2 text-white">
                  <span className="text-[#30d158] font-semibold shrink-0">lolsh &gt;</span>
                  <span>{entry.text}</span>
                </div>
              );
            }
            if (entry.kind === 'articles' && entry.articles) {
              return (
                <div key={entry.id} className="space-y-1.5 py-1">
                  {entry.articles.map((art, idx) => (
                    <button
                      key={art.id}
                      onClick={(e) => {
                        e.stopPropagation();
                        openArticleByQuery(art.id, false);
                      }}
                      className="w-full text-left px-3 py-2 rounded-lg bg-white/[0.04] hover:bg-[var(--theme-primary)]/15 border border-white/[0.07] hover:border-[var(--theme-primary)]/40 transition-colors cursor-pointer group"
                    >
                      <div className="flex items-center justify-between gap-2">
                        <div className="flex items-center gap-2 min-w-0">
                          <span className="text-[11px] text-[#30d158] font-bold">[{idx + 1}]</span>
                          <BookOpen className="w-3.5 h-3.5 text-[var(--theme-primary)] shrink-0" />
                          <span className="text-white font-sans font-medium text-[12px] truncate group-hover:text-[var(--theme-primary)]">
                            {art.title}
                          </span>
                        </div>
                        <div className="flex items-center gap-2 shrink-0 text-[10px] text-slate-500">
                          {art.tag && <span className="px-1.5 py-0.2 rounded bg-white/[0.06] text-slate-300">{art.tag}</span>}
                          <span>{art.date}</span>
                        </div>
                      </div>
                      {art.summary && (
                        <div className="text-[11px] font-sans text-slate-400 mt-1 pl-6 line-clamp-1">{art.summary}</div>
                      )}
                    </button>
                  ))}
                </div>
              );
            }
            const colorClass =
              entry.kind === 'ok'
                ? 'text-emerald-300'
                : entry.kind === 'warn'
                ? 'text-amber-300'
                : entry.kind === 'err'
                ? 'text-rose-400'
                : entry.kind === 'muted'
                ? 'text-slate-500'
                : 'text-slate-200';
            return (
              <pre key={entry.id} className={`whitespace-pre-wrap break-words font-mono text-[12px] ${colorClass}`}>
                {entry.text}
              </pre>
            );
          })}
          <div ref={bottomRef} />
        </div>

        {/* Prompt Input */}
        <div className="px-3.5 py-2.5 border-t border-white/[0.08] bg-white/[0.02] flex items-center gap-2 shrink-0">
          <span className="text-[#30d158] font-mono text-[12px] font-semibold shrink-0">lolsh &gt;</span>
          <input
            ref={inputRef}
            type="text"
            value={input}
            onChange={(e) => setInput(e.target.value)}
            onKeyDown={handleKeyDown}
            disabled={isRunning}
            autoFocus
            placeholder={isEn ? 'Type a command (e.g. help, articles, read 1)...' : '输入指令（如 help、articles、read 1）...'}
            className="flex-1 bg-transparent font-mono text-[12px] text-white placeholder:text-slate-600 focus:outline-none"
          />
          <button
            onClick={() => runCommand(input)}
            disabled={isRunning || !input.trim()}
            className="px-2 py-1 rounded-md bg-white/[0.06] hover:bg-white/[0.12] disabled:opacity-35 text-slate-300 flex items-center gap-1 text-[10px] font-mono cursor-pointer transition-colors"
          >
            <CornerDownLeft className="w-3 h-3" />
          </button>
        </div>
      </div>

      {/* Console-Only Markdown Article Reader */}
      <ArticleReaderModal
        article={activeArticle}
        lang={lang}
        isLoading={isRefreshingArticle}
        onClose={() => setActiveArticle(null)}
        onRefresh={
          activeArticle
            ? async () => {
                setIsRefreshingArticle(true);
                try {
                  const refreshed = await WailsBridge.getRemoteArticle(activeArticle.meta.id, true);
                  if (refreshed) setActiveArticle(refreshed);
                } finally {
                  setIsRefreshingArticle(false);
                }
              }
            : undefined
        }
      />
      {/* Secret Easter Egg Fireworks Canvas */}
      <FireworksEasterEgg
        isOpen={showFireworks}
        lang={lang}
        onClose={() => setShowFireworks(false)}
      />
    </div>
  );
}
