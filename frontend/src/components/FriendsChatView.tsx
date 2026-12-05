import { useState, useEffect, useRef } from 'react';
import {
  Search,
  Send,
  RefreshCw,
  UserPlus,
  MessageSquare,
  Swords,
  Check,
  AlertCircle,
  Volume2,
  VolumeX,
  Power,
} from 'lucide-react';
import type { FriendInfo, ChatMessage } from '../services/wailsBridge';
import { WailsBridge } from '../services/wailsBridge';
import type { Language } from '../i18n/translations';
import { playChatNotificationSound } from '../utils/soundEngine';

interface FriendsChatViewProps {
  lang: Language;
  clientConnected: boolean;
  currentPhase: string;
  chatEnabled: boolean;
  soundEnabled: boolean;
  onToggleChatEnabled: (enabled: boolean) => void;
  onToggleSoundEnabled: (enabled: boolean) => void;
  friends: FriendInfo[];
  unreadByPid: Record<string, number>;
  selectedPid: string | null;
  onSelectFriend: (pid: string) => void;
  onRefreshFriends: () => void;
  reportText?: string;
}

const AVATAR_GRADIENTS = [
  'from-sky-500/80 to-blue-600/80',
  'from-emerald-500/80 to-teal-600/80',
  'from-indigo-500/80 to-violet-600/80',
  'from-amber-500/80 to-orange-600/80',
  'from-rose-500/80 to-pink-600/80',
  'from-cyan-500/80 to-sky-600/80',
];

function getAvatarGradient(name: string): string {
  let hash = 0;
  for (let i = 0; i < name.length; i++) {
    hash = (hash * 31 + name.charCodeAt(i)) | 0;
  }
  return AVATAR_GRADIENTS[Math.abs(hash) % AVATAR_GRADIENTS.length];
}

function getPresenceMeta(avail: string, gameStatus: string, isEn: boolean) {
  switch (avail?.toLowerCase()) {
    case 'chat':
      return {
        dot: 'bg-[#30d158]',
        label:
          gameStatus === 'hosting_ARAM' || gameStatus === 'lobby'
            ? (isEn ? 'In Lobby' : '组队房间中')
            : (isEn ? 'Online' : '在线'),
      };
    case 'dnd':
      return {
        dot: 'bg-[#0a84ff]',
        label:
          gameStatus === 'championSelect'
            ? (isEn ? 'Champ Select' : '选人中')
            : (isEn ? 'In Game' : '对局中'),
      };
    case 'away':
      return { dot: 'bg-[#ffd60a]', label: isEn ? 'Away' : '离开' };
    case 'mobile':
      return { dot: 'bg-[#64d2ff]', label: isEn ? 'Mobile' : '掌盟在线' };
    default:
      return { dot: 'bg-slate-500', label: isEn ? 'Offline' : '离线' };
  }
}

function formatMessageTime(ts: string): string {
  if (!ts) return '';
  const d = new Date(ts);
  if (Number.isNaN(d.getTime())) return '';
  return d.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit', hour12: false });
}

function barePid(pid: string): string {
  return (pid || '').split('/')[0].toLowerCase();
}

function localPidPart(pid: string): string {
  const b = barePid(pid);
  const at = b.indexOf('@');
  return at > 0 ? b.slice(0, at) : b;
}

function messageBelongsToFriend(msg: ChatMessage, friend: FriendInfo | null, selectedPid: string): boolean {
  const targetPid = barePid(selectedPid);
  const targetLocal = localPidPart(selectedPid);
  const convPid = barePid(msg.conversationId);
  const fromPid = barePid(msg.fromPid);

  if (convPid && (convPid === targetPid || localPidPart(convPid) === targetLocal)) return true;
  if (fromPid && (fromPid === targetPid || localPidPart(fromPid) === targetLocal)) return true;
  if (friend) {
    if (friend.summonerId && msg.fromSummonerId && friend.summonerId === msg.fromSummonerId) return true;
    if (friend.puuid) {
      const puuidLower = friend.puuid.toLowerCase();
      if (convPid.includes(puuidLower) || fromPid.includes(puuidLower)) return true;
    }
  }
  return false;
}

function mergeChatMessages(prev: ChatMessage[], incoming: ChatMessage[]): ChatMessage[] {
  if (!incoming || incoming.length === 0) return prev;
  const result = [...prev];
  for (const m of incoming) {
    const exists = result.some((x) =>
      (m.id && x.id && x.id === m.id) ||
      (!m.id && x.body === m.body && x.timestamp === m.timestamp && x.isSelf === m.isSelf)
    );
    if (!exists) {
      result.push(m);
    }
  }
  return result;
}

export function FriendsChatView({
  lang,
  clientConnected,
  currentPhase,
  chatEnabled,
  soundEnabled,
  onToggleChatEnabled,
  onToggleSoundEnabled,
  friends,
  unreadByPid,
  selectedPid,
  onSelectFriend,
  onRefreshFriends,
  reportText,
}: FriendsChatViewProps) {
  const isEn = lang === 'en';
  const [searchQuery, setSearchQuery] = useState('');
  const [onlineOnly, setOnlineOnly] = useState(false);
  const [messages, setMessages] = useState<ChatMessage[]>([]);
  const [isLoadingMsgs, setIsLoadingMsgs] = useState(false);
  const [draft, setDraft] = useState('');
  const [isSending, setIsSending] = useState(false);
  const [actionFeedback, setActionFeedback] = useState<{ type: 'ok' | 'hint' | 'err'; text: string } | null>(null);
  const messagesEndRef = useRef<HTMLDivElement>(null);

  const selectedFriend = friends.find((f) => f.pid === selectedPid) || null;

  // Load messages when selecting a friend + lightweight 2.5s live sync fallback
  useEffect(() => {
    if (!chatEnabled || !selectedPid || !clientConnected) {
      setMessages([]);
      return;
    }
    let cancelled = false;
    setIsLoadingMsgs(true);
    WailsBridge.getFriendMessages(selectedPid)
      .then((list) => {
        if (!cancelled) setMessages(list);
      })
      .finally(() => {
        if (!cancelled) setIsLoadingMsgs(false);
      });

    const pollTimer = setInterval(() => {
      WailsBridge.getFriendMessages(selectedPid)
        .then((list) => {
          if (!cancelled && list.length > 0) {
            setMessages((prev) => {
              const merged = mergeChatMessages(prev, list);
              if (merged.length > prev.length) {
                const newlyAdded = merged.slice(prev.length);
                if (soundEnabled && newlyAdded.some((m) => !m.isSelf)) {
                  playChatNotificationSound(75);
                }
                return merged;
              }
              return prev;
            });
          }
        })
        .catch(() => {});
    }, 2500);

    return () => {
      cancelled = true;
      clearInterval(pollTimer);
    };
  }, [chatEnabled, selectedPid, clientConnected, soundEnabled]);

  // Listen for real-time incoming messages belonging to active conversation
  useEffect(() => {
    if (!chatEnabled || !selectedPid) return;
    const unsub = WailsBridge.onFriendChatMessage((msg) => {
      if (messageBelongsToFriend(msg, selectedFriend, selectedPid)) {
        setMessages((prev) => mergeChatMessages(prev, [msg]));
      }
    });
    return unsub;
  }, [chatEnabled, selectedPid, selectedFriend]);

  // Smooth auto-scroll on new messages
  useEffect(() => {
    messagesEndRef.current?.scrollIntoView({ behavior: 'smooth' });
  }, [messages]);

  const showTempFeedback = (type: 'ok' | 'hint' | 'err', text: string) => {
    setActionFeedback({ type, text });
    setTimeout(() => setActionFeedback(null), 2800);
  };

  const handleSend = async (customText?: string) => {
    if (!selectedFriend || !clientConnected) return;
    const body = (customText ?? draft).trim();
    if (!body) return;
    setIsSending(true);
    if (!customText) setDraft('');
    try {
      const sent = await WailsBridge.sendFriendMessage(selectedFriend.pid, body);
      if (sent) {
        setMessages((prev) => {
          if (sent.id && prev.some((m) => m.id === sent.id)) return prev;
          return [...prev, sent];
        });
      }
      if (customText) {
        showTempFeedback('ok', isEn ? 'Report sent!' : '已发送当前战报');
      }
    } catch {
      if (!customText) setDraft(body);
      showTempFeedback('err', isEn ? 'Failed to send message. Please try again.' : '消息发送失败，请稍后重试');
    } finally {
      setIsSending(false);
    }
  };

  const handleInvite = async () => {
    if (!selectedFriend) return;
    if (currentPhase !== 'Lobby') {
      showTempFeedback(
        'hint',
        isEn
          ? 'You are not in a lobby yet — create or join a party lobby in the client first.'
          : '你当前不在组队房间内，请先在客户端创建一个房间后再邀请好友'
      );
      return;
    }
    try {
      await WailsBridge.inviteFriendToLobby(selectedFriend.summonerId);
      showTempFeedback('ok', isEn ? 'Lobby invite sent' : '已发送组队邀请');
    } catch (err: any) {
      const code = String(err?.message || err || '');
      if (code.includes('NOT_IN_LOBBY')) {
        showTempFeedback(
          'hint',
          isEn
            ? 'You are not in a lobby yet — create or join a party lobby in the client first.'
            : '你当前不在组队房间内，请先在客户端创建一个房间后再邀请好友'
        );
      } else if (code.includes('NO_INVITE_PERMISSION')) {
        showTempFeedback(
          'hint',
          isEn ? 'You do not have invite permission in this lobby.' : '你当前没有该房间的邀请权限'
        );
      } else {
        showTempFeedback('hint', isEn ? 'Unable to invite right now. Make sure you are in a lobby.' : '暂时无法发送邀请，请确认已在组队房间内');
      }
    }
  };

  const filteredFriends = friends.filter((f) => {
    if (onlineOnly && f.availability === 'offline') return false;
    if (!searchQuery.trim()) return true;
    const q = searchQuery.trim().toLowerCase();
    return (
      (f.gameName || '').toLowerCase().includes(q) ||
      (f.name || '').toLowerCase().includes(q) ||
      (f.gameTag || '').toLowerCase().includes(q)
    );
  });

  const onlineCount = friends.filter((f) => f.availability !== 'offline').length;

  if (!chatEnabled) {
    return (
      <div className="apple-group p-10 text-center space-y-4">
        <div className="w-14 h-14 rounded-2xl bg-[var(--theme-primary)]/12 text-[var(--theme-primary)] flex items-center justify-center mx-auto border border-[var(--theme-primary)]/20">
          <MessageSquare className="w-7 h-7" />
        </div>
        <div className="space-y-1.5">
          <div className="text-[15px] font-semibold text-white">
            {isEn ? 'In-App Friend Chat is Off' : '应用内好友聊天未开启'}
          </div>
          <p className="text-xs text-slate-400 max-w-md mx-auto leading-relaxed">
            {isEn
              ? 'Turn this on when you want to chat with League friends directly inside this app with Apple Messages UI and incoming chime sounds. While off, no messages or unread badges will interrupt you.'
              : '开启后可在本应用内优雅收发英雄联盟好友消息，并支持清脆的新消息提示音；关闭时完全静默，不统计未读、不响铃，随时可一键切换。'}
          </p>
        </div>
        <button
          onClick={() => onToggleChatEnabled(true)}
          className="inline-flex items-center gap-2 px-5 py-2.5 rounded-xl bg-[var(--theme-primary)] hover:opacity-90 text-white text-xs font-semibold shadow-sm transition-all cursor-pointer"
        >
          <Power className="w-3.5 h-3.5" />
          {isEn ? 'Enable In-App Chat' : '开启应用内好友聊天'}
        </button>
      </div>
    );
  }

  if (!clientConnected) {
    return (
      <div className="space-y-3">
        <div className="apple-group px-4 py-2.5 flex items-center justify-between">
          <div className="flex items-center gap-2 text-xs text-slate-300">
            <span className="w-2 h-2 rounded-full bg-[#30d158]" />
            <span className="font-medium">{isEn ? 'In-App Chat Enabled' : '应用内聊天已开启'}</span>
          </div>
          <button
            onClick={() => onToggleChatEnabled(false)}
            className="px-2.5 py-1 rounded-lg bg-white/[0.05] hover:bg-white/[0.1] border border-[var(--theme-border)] text-[11px] text-slate-300 hover:text-white transition-colors cursor-pointer"
          >
            {isEn ? 'Turn Off' : '关闭聊天'}
          </button>
        </div>
        <div className="apple-group p-10 text-center space-y-3">
          <div className="w-12 h-12 rounded-2xl bg-[var(--theme-primary)]/12 text-[var(--theme-primary)] flex items-center justify-center mx-auto">
            <MessageSquare className="w-6 h-6" />
          </div>
          <div className="text-[14px] font-semibold text-white">
            {isEn ? 'League Client Not Connected' : '尚未连接到英雄联盟客户端'}
          </div>
          <p className="text-xs text-slate-400 max-w-sm mx-auto leading-relaxed">
            {isEn
              ? 'Launch League of Legends to sync your friend list and chat directly here without opening the native client chat box.'
              : '启动英雄联盟客户端后，将自动同步你的好友列表与实时消息，无需切回原版客户端即可优雅聊天。'}
          </p>
        </div>
      </div>
    );
  }

  return (
    <div className="space-y-2.5">
      {/* Compact macOS Control Strip: Enable/Disable Chat + Incoming Sound Toggle */}
      <div className="apple-group px-3.5 py-2 flex items-center justify-between gap-3">
        <div className="flex items-center gap-2.5">
          <span className="w-2 h-2 rounded-full bg-[#30d158] shadow-[0_0_6px_rgba(48,209,88,0.6)]" />
          <span className="text-xs font-medium text-white">
            {isEn ? 'In-App Messages Active' : '应用内好友聊天已开启'}
          </span>
          <span className="text-[11px] text-slate-500 hidden sm:inline">
            {isEn ? '· Live sync with League Client' : '· 与客户端好友消息实时同步'}
          </span>
        </div>

        <div className="flex items-center gap-2">
          <button
            onClick={() => {
              const next = !soundEnabled;
              onToggleSoundEnabled(next);
              if (next) playChatNotificationSound(75);
            }}
            className={`inline-flex items-center gap-1.5 px-2.5 py-1 rounded-lg border text-[11px] font-medium transition-colors cursor-pointer ${
              soundEnabled
                ? 'bg-[var(--theme-primary)]/15 border-[var(--theme-primary)]/35 text-[var(--theme-primary)]'
                : 'bg-white/[0.04] border-[var(--theme-border)] text-slate-400 hover:text-white'
            }`}
            title={isEn ? 'Toggle incoming message chime' : '开关新消息提示音'}
          >
            {soundEnabled ? <Volume2 className="w-3.5 h-3.5" /> : <VolumeX className="w-3.5 h-3.5" />}
            <span>{soundEnabled ? (isEn ? 'Sound On' : '提示音已开') : (isEn ? 'Muted' : '已静音')}</span>
          </button>

          <button
            onClick={() => onToggleChatEnabled(false)}
            className="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-lg bg-white/[0.05] hover:bg-rose-500/15 border border-[var(--theme-border)] hover:border-rose-500/30 text-[11px] font-medium text-slate-300 hover:text-rose-300 transition-colors cursor-pointer"
            title={isEn ? 'Disable in-app chat' : '关闭应用内好友聊天'}
          >
            <Power className="w-3 h-3" />
            <span>{isEn ? 'Turn Off' : '关闭聊天'}</span>
          </button>
        </div>
      </div>

      <div className="apple-group flex h-[calc(100vh-178px)] min-h-[420px]">
      {/* Left Pane: Friend List (macOS Messages Sidebar) */}
      <div className="w-[244px] shrink-0 border-r border-[var(--theme-border)] flex flex-col bg-black/10">
        {/* Search & Filter Header */}
        <div className="p-3 border-b border-[var(--theme-border)] space-y-2">
          <div className="flex items-center gap-1.5">
            <div className="relative flex-1">
              <Search className="w-3.5 h-3.5 text-slate-400 absolute left-2.5 top-1/2 -translate-y-1/2 pointer-events-none" />
              <input
                type="text"
                value={searchQuery}
                onChange={(e) => setSearchQuery(e.target.value)}
                placeholder={isEn ? 'Search friends...' : '搜索好友昵称...'}
                className="w-full pl-8 pr-2.5 py-1.5 rounded-lg surface-inset text-xs text-slate-100 placeholder:text-slate-500 focus:outline-none focus:border-[var(--theme-border-highlight)]"
              />
            </div>
            <button
              onClick={onRefreshFriends}
              title={isEn ? 'Refresh friends' : '刷新好友列表'}
              className="w-7 h-7 rounded-lg bg-white/[0.05] hover:bg-white/[0.1] border border-[var(--theme-border)] text-slate-400 hover:text-white flex items-center justify-center transition-colors cursor-pointer shrink-0"
            >
              <RefreshCw className="w-3.5 h-3.5" />
            </button>
          </div>

          <div className="grid grid-cols-2 gap-1 apple-segmented text-[11px]">
            <button
              onClick={() => setOnlineOnly(false)}
              className={`py-1 rounded-lg font-medium transition-all cursor-pointer ${
                !onlineOnly ? 'bg-[var(--theme-primary)] text-white' : 'text-slate-400 hover:text-white'
              }`}
            >
              {isEn ? `All (${friends.length})` : `全部 (${friends.length})`}
            </button>
            <button
              onClick={() => setOnlineOnly(true)}
              className={`py-1 rounded-lg font-medium transition-all cursor-pointer ${
                onlineOnly ? 'bg-[var(--theme-primary)] text-white' : 'text-slate-400 hover:text-white'
              }`}
            >
              {isEn ? `Online (${onlineCount})` : `在线 (${onlineCount})`}
            </button>
          </div>
        </div>

        {/* Scrollable Friends */}
        <div className="flex-1 min-h-0 overflow-y-auto p-1.5 space-y-0.5">
          {filteredFriends.length === 0 ? (
            <div className="text-center py-10 text-xs text-slate-500">
              {isEn ? 'No matching friends' : '未找到匹配的好友'}
            </div>
          ) : (
            filteredFriends.map((f) => {
              const isSelected = f.pid === selectedPid;
              const unread = unreadByPid[f.pid] || 0;
              const presence = getPresenceMeta(f.availability, f.gameStatus, isEn);
              const initial = (f.gameName || f.name || '?').slice(0, 1).toUpperCase();
              return (
                <button
                  key={f.pid}
                  onClick={() => onSelectFriend(f.pid)}
                  className={`w-full px-2.5 py-2 rounded-xl flex items-center gap-2.5 text-left transition-colors cursor-pointer ${
                    isSelected
                      ? 'bg-[var(--theme-primary)] text-white shadow-sm'
                      : 'hover:bg-white/[0.06] text-slate-200'
                  }`}
                >
                  <div className="relative shrink-0">
                    <div
                      className={`w-9 h-9 rounded-full bg-gradient-to-br ${getAvatarGradient(
                        f.gameName || f.name
                      )} flex items-center justify-center text-xs font-bold text-white shadow-sm ${
                        f.availability === 'offline' ? 'opacity-50 grayscale' : ''
                      }`}
                    >
                      {initial}
                    </div>
                    <span
                      className={`absolute -bottom-0.5 -right-0.5 w-2.5 h-2.5 rounded-full border-2 border-[#1c1f24] ${presence.dot}`}
                    />
                  </div>

                  <div className="min-w-0 flex-1">
                    <div className="flex items-center justify-between gap-1">
                      <span className={`text-[12.5px] font-semibold truncate ${f.availability === 'offline' && !isSelected ? 'text-slate-400' : ''}`}>
                        {f.gameName || f.name}
                      </span>
                      {unread > 0 && !isSelected && (
                        <span className="px-1.5 py-0.2 rounded-full bg-[#0a84ff] text-white text-[10px] font-bold shrink-0">
                          {unread}
                        </span>
                      )}
                    </div>
                    <div className={`text-[10.5px] truncate mt-0.5 ${isSelected ? 'text-white/80' : 'text-slate-400'}`}>
                      {f.statusMessage || presence.label}
                    </div>
                  </div>
                </button>
              );
            })
          )}
        </div>
      </div>

      {/* Right Pane: Active Conversation */}
      <div className="flex-1 min-w-0 flex flex-col">
        {!selectedFriend ? (
          <div className="flex-1 flex flex-col items-center justify-center p-8 text-center space-y-2.5">
            <div className="w-12 h-12 rounded-2xl bg-white/[0.05] border border-[var(--theme-border)] flex items-center justify-center text-slate-400">
              <MessageSquare className="w-5 h-5" />
            </div>
            <div className="text-[13px] font-semibold text-slate-200">
              {isEn ? 'Select a friend to start chatting' : '从左侧选择一位好友开始聊天'}
            </div>
            <div className="text-xs text-slate-400 max-w-xs">
              {isEn
                ? 'Messages sync in real time with the League client. You can also invite friends to your lobby or share your match radar report.'
                : '消息与英雄联盟客户端实时双向同步，支持一键拉好友进组队房间或直接私发对局战报。'}
            </div>
          </div>
        ) : (
          <>
            {/* Conversation Header */}
            <div className="h-14 px-4 border-b border-[var(--theme-border)] flex items-center justify-between gap-3 shrink-0 bg-black/5">
              <div className="flex items-center gap-2.5 min-w-0">
                <div
                  className={`w-8 h-8 rounded-full bg-gradient-to-br ${getAvatarGradient(
                    selectedFriend.gameName || selectedFriend.name
                  )} flex items-center justify-center text-xs font-bold text-white shrink-0`}
                >
                  {(selectedFriend.gameName || selectedFriend.name || '?').slice(0, 1).toUpperCase()}
                </div>
                <div className="min-w-0">
                  <div className="text-[13px] font-semibold text-white flex items-center gap-1.5 truncate">
                    <span className="truncate">{selectedFriend.gameName || selectedFriend.name}</span>
                    {selectedFriend.gameTag && (
                      <span className="text-[11px] font-mono text-slate-400 font-normal">
                        #{selectedFriend.gameTag}
                      </span>
                    )}
                  </div>
                  <div className="text-[10.5px] text-slate-400 flex items-center gap-1.5">
                    <span
                      className={`w-1.5 h-1.5 rounded-full ${
                        getPresenceMeta(selectedFriend.availability, selectedFriend.gameStatus, isEn).dot
                      }`}
                    />
                    <span>
                      {getPresenceMeta(selectedFriend.availability, selectedFriend.gameStatus, isEn).label}
                    </span>
                  </div>
                </div>
              </div>

              <div className="flex items-center gap-1.5 shrink-0">
                {reportText && (
                  <button
                    onClick={() => handleSend(reportText)}
                    disabled={isSending}
                    className="px-2.5 py-1.5 rounded-lg bg-white/[0.06] hover:bg-white/[0.12] border border-[var(--theme-border)] text-[11px] font-medium text-slate-200 flex items-center gap-1.5 transition-colors cursor-pointer disabled:opacity-50"
                  >
                    <Swords className="w-3.5 h-3.5 text-amber-400" />
                    <span>{isEn ? 'Send Report' : '发当前战报'}</span>
                  </button>
                )}
                {selectedFriend.summonerId > 0 && (
                  <button
                    onClick={handleInvite}
                    className="px-2.5 py-1.5 rounded-lg bg-white/[0.06] hover:bg-white/[0.12] border border-[var(--theme-border)] text-[11px] font-medium text-slate-200 flex items-center gap-1.5 transition-colors cursor-pointer"
                  >
                    <UserPlus className="w-3.5 h-3.5 text-[var(--theme-primary)]" />
                    <span>{isEn ? 'Invite' : '拉进房间'}</span>
                  </button>
                )}
              </div>
            </div>

            {actionFeedback && (
              <div
                className={`px-4 py-1.5 text-[11px] flex items-center gap-1.5 border-b border-[var(--theme-border)] ${
                  actionFeedback.type === 'ok'
                    ? 'bg-emerald-500/12 text-emerald-300'
                    : actionFeedback.type === 'hint'
                    ? 'bg-amber-500/12 text-amber-300'
                    : 'bg-rose-500/12 text-rose-300'
                }`}
              >
                {actionFeedback.type === 'ok' ? (
                  <Check className="w-3.5 h-3.5" />
                ) : (
                  <AlertCircle className="w-3.5 h-3.5" />
                )}
                <span>{actionFeedback.text}</span>
              </div>
            )}

            {/* Message Bubbles Stream */}
            <div className="flex-1 min-h-0 overflow-y-auto px-4 py-4 space-y-2.5">
              {isLoadingMsgs ? (
                <div className="text-center py-10 text-xs text-slate-400">
                  {isEn ? 'Loading messages...' : '加载聊天记录中...'}
                </div>
              ) : messages.length === 0 ? (
                <div className="text-center py-12 text-xs text-slate-500">
                  {isEn ? 'No recent messages. Say hello!' : '暂无近期聊天记录，发条消息打个招呼吧'}
                </div>
              ) : (
                messages.map((m, idx) => (
                  <div
                    key={m.id || idx}
                    className={`flex flex-col ${m.isSelf ? 'items-end' : 'items-start'}`}
                  >
                    <div
                      className={`max-w-[78%] px-3.5 py-2 text-[13px] leading-relaxed break-words whitespace-pre-wrap ${
                        m.isSelf
                          ? 'bg-[#0a84ff] text-white rounded-2xl rounded-br-sm shadow-sm'
                          : 'bg-white/[0.08] text-slate-100 border border-[var(--theme-border)] rounded-2xl rounded-bl-sm'
                      }`}
                    >
                      {m.body}
                    </div>
                    {m.timestamp && (
                      <span className="text-[10px] text-slate-500 font-mono mt-1 px-1">
                        {formatMessageTime(m.timestamp)}
                      </span>
                    )}
                  </div>
                ))
              )}
              <div ref={messagesEndRef} />
            </div>

            {/* iMessage-style Pill Composer */}
            <div className="px-3.5 py-3 border-t border-[var(--theme-border)] bg-black/10">
              <div className="flex items-center gap-2 px-3 py-1.5 rounded-full surface-inset focus-within:border-[var(--theme-border-highlight)] transition-colors">
                <input
                  type="text"
                  value={draft}
                  onChange={(e) => setDraft(e.target.value)}
                  onKeyDown={(e) => {
                    if (e.key === 'Enter' && !e.shiftKey) {
                      e.preventDefault();
                      handleSend();
                    }
                  }}
                  placeholder={
                    isEn
                      ? `Message ${selectedFriend.gameName || selectedFriend.name}...`
                      : `给 ${selectedFriend.gameName || selectedFriend.name} 发消息（Enter 发送）...`
                  }
                  className="flex-1 bg-transparent text-[13px] text-slate-100 placeholder:text-slate-500 focus:outline-none py-0.5"
                />
                <button
                  onClick={() => handleSend()}
                  disabled={isSending || !draft.trim()}
                  className="w-7 h-7 rounded-full bg-[#0a84ff] hover:brightness-110 disabled:opacity-35 text-white flex items-center justify-center transition-all cursor-pointer shrink-0"
                  title={isEn ? 'Send' : '发送'}
                >
                  <Send className="w-3.5 h-3.5" />
                </button>
              </div>
            </div>
          </>
        )}
      </div>
    </div>
    </div>
  );
}
