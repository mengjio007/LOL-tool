package lcu

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strings"
)

// FriendInfo represents a League of Legends friend from /lol-chat/v1/friends
type FriendInfo struct {
	PID           string `json:"pid"`
	PUUID         string `json:"puuid"`
	SummonerID    int64  `json:"summonerId"`
	Name          string `json:"name"`
	GameName      string `json:"gameName"`
	GameTag       string `json:"gameTag"`
	Availability  string `json:"availability"` // "chat", "dnd", "away", "mobile", "offline"
	StatusMessage string `json:"statusMessage"`
	GameStatus    string `json:"gameStatus"`
	GroupName     string `json:"groupName"`
}

// ChatMessage represents a single message in a friend chat conversation
type ChatMessage struct {
	ID             string `json:"id"`
	ConversationID string `json:"conversationId"`
	FromPID        string `json:"fromPid"`
	FromSummonerID int64  `json:"fromSummonerId"`
	Body           string `json:"body"`
	Timestamp      string `json:"timestamp"`
	Type           string `json:"type"`
	IsSelf         bool   `json:"isSelf"`
}

func availabilityRank(avail string) int {
	switch strings.ToLower(avail) {
	case "chat":
		return 0
	case "dnd":
		return 1
	case "away":
		return 2
	case "mobile":
		return 3
	default:
		return 4
	}
}

// SortFriends orders friends by online status (Online > In-Game > Away > Mobile > Offline), then by display name
func SortFriends(list []FriendInfo) {
	sort.SliceStable(list, func(i, j int) bool {
		ri, rj := availabilityRank(list[i].Availability), availabilityRank(list[j].Availability)
		if ri != rj {
			return ri < rj
		}
		ni := strings.ToLower(list[i].GameName)
		if ni == "" {
			ni = strings.ToLower(list[i].Name)
		}
		nj := strings.ToLower(list[j].GameName)
		if nj == "" {
			nj = strings.ToLower(list[j].Name)
		}
		return ni < nj
	})
}

// BarePID strips any XMPP "/resource" suffix from a chat PID (e.g. "id@domain/RC-1" -> "id@domain")
func BarePID(pid string) string {
	if idx := strings.Index(pid, "/"); idx > 0 {
		return pid[:idx]
	}
	return pid
}

// PIDLocalPart returns the local identifier before '@' (e.g. "puuid@domain/res" -> "puuid")
func PIDLocalPart(pid string) string {
	b := BarePID(pid)
	if idx := strings.Index(b, "@"); idx > 0 {
		return b[:idx]
	}
	return b
}

// SameChatPeer returns true if two chat PIDs / conversation IDs refer to the same user
func SameChatPeer(a, b string) bool {
	ba, bb := strings.ToLower(BarePID(strings.TrimSpace(a))), strings.ToLower(BarePID(strings.TrimSpace(b)))
	if ba == "" || bb == "" {
		return false
	}
	if ba == bb {
		return true
	}
	la, lb := PIDLocalPart(ba), PIDLocalPart(bb)
	return la != "" && la == lb
}

// ExtractConversationIDFromMessageURI parses "/lol-chat/v1/conversations/{convId}/messages/{msgId}"
func ExtractConversationIDFromMessageURI(uri string) (string, bool) {
	const prefix = "/lol-chat/v1/conversations/"
	if !strings.HasPrefix(uri, prefix) {
		return "", false
	}
	rest := uri[len(prefix):]
	idx := strings.Index(rest, "/messages")
	if idx <= 0 {
		return "", false
	}
	rawID := rest[:idx]
	decoded, err := url.PathUnescape(rawID)
	if err != nil {
		return rawID, true
	}
	return decoded, true
}

// GetMyChatPID retrieves the local user's chat PID from /lol-chat/v1/me
func (c *Client) GetMyChatPID() (string, error) {
	status, body, err := c.Request(http.MethodGet, "/lol-chat/v1/me", nil)
	if err != nil || status != http.StatusOK {
		return "", fmt.Errorf("获取当前聊天身份失败 (HTTP %d): %w", status, err)
	}
	var me struct {
		PID string `json:"pid"`
		ID  string `json:"id"`
	}
	if err := json.Unmarshal(body, &me); err != nil {
		return "", err
	}
	if me.PID != "" {
		return me.PID, nil
	}
	return me.ID, nil
}

// GetFriends fetches all friends from /lol-chat/v1/friends
func (c *Client) GetFriends() ([]FriendInfo, error) {
	status, body, err := c.Request(http.MethodGet, "/lol-chat/v1/friends", nil)
	if err != nil || status != http.StatusOK {
		return nil, fmt.Errorf("获取好友列表失败 (HTTP %d): %w", status, err)
	}

	var raw []struct {
		PID           string `json:"pid"`
		ID            string `json:"id"`
		PUUID         string `json:"puuid"`
		SummonerID    int64  `json:"summonerId"`
		Name          string `json:"name"`
		GameName      string `json:"gameName"`
		GameTag       string `json:"gameTag"`
		Availability  string `json:"availability"`
		StatusMessage string `json:"statusMessage"`
		GroupName     string `json:"groupName"`
		Lol           struct {
			GameStatus string `json:"gameStatus"`
		} `json:"lol"`
	}
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, err
	}

	friends := make([]FriendInfo, 0, len(raw))
	for _, r := range raw {
		pid := r.PID
		if pid == "" {
			pid = r.ID
		}
		if pid == "" {
			continue
		}
		displayName := r.GameName
		if displayName == "" {
			displayName = r.Name
		}
		friends = append(friends, FriendInfo{
			PID:           pid,
			PUUID:         r.PUUID,
			SummonerID:    r.SummonerID,
			Name:          r.Name,
			GameName:      displayName,
			GameTag:       r.GameTag,
			Availability:  r.Availability,
			StatusMessage: r.StatusMessage,
			GameStatus:    r.Lol.GameStatus,
			GroupName:     r.GroupName,
		})
	}
	SortFriends(friends)
	return friends, nil
}

// EnsureFriendConversation returns the active conversation ID for a friend PID, creating it if needed
func (c *Client) EnsureFriendConversation(friendPID string) (string, error) {
	bareFriend := BarePID(friendPID)
	status, body, err := c.Request(http.MethodGet, "/lol-chat/v1/conversations", nil)
	if err == nil && status == http.StatusOK {
		var convs []struct {
			ID   string `json:"id"`
			PID  string `json:"pid"`
			Type string `json:"type"`
		}
		if json.Unmarshal(body, &convs) == nil {
			for _, cv := range convs {
				if cv.Type == "chat" && (SameChatPeer(cv.PID, bareFriend) || SameChatPeer(cv.ID, bareFriend)) {
					return cv.ID, nil
				}
			}
		}
	}

	// Create new direct chat conversation
	payload, _ := json.Marshal(map[string]string{
		"id":   bareFriend,
		"pid":  bareFriend,
		"type": "chat",
	})
	cStatus, cBody, cErr := c.Request(http.MethodPost, "/lol-chat/v1/conversations", payload)
	if cErr != nil {
		return bareFriend, cErr
	}
	if cStatus == http.StatusOK || cStatus == http.StatusCreated {
		var created struct {
			ID string `json:"id"`
		}
		if json.Unmarshal(cBody, &created) == nil && created.ID != "" {
			return created.ID, nil
		}
	}
	return bareFriend, nil
}

// GetFriendMessages fetches recent chat messages for a friend PID
func (c *Client) GetFriendMessages(friendPID string, myPID string) ([]ChatMessage, error) {
	convID, _ := c.EnsureFriendConversation(friendPID)
	endpoint := fmt.Sprintf("/lol-chat/v1/conversations/%s/messages", url.PathEscape(convID))
	status, body, err := c.Request(http.MethodGet, endpoint, nil)
	if err != nil {
		return []ChatMessage{}, err
	}
	if status == http.StatusNotFound {
		return []ChatMessage{}, nil
	}
	if status != http.StatusOK {
		return []ChatMessage{}, fmt.Errorf("获取聊天记录失败 (HTTP %d)", status)
	}

	var raw []struct {
		ID             string `json:"id"`
		FromPID        string `json:"fromPid"`
		FromID         string `json:"fromId"`
		FromSummonerID int64  `json:"fromSummonerId"`
		Body           string `json:"body"`
		Timestamp      string `json:"timestamp"`
		Type           string `json:"type"`
	}
	if err := json.Unmarshal(body, &raw); err != nil {
		return []ChatMessage{}, err
	}

	msgs := make([]ChatMessage, 0, len(raw))
	for _, m := range raw {
		if m.Type == "system" || strings.TrimSpace(m.Body) == "" {
			continue
		}
		from := m.FromPID
		if from == "" {
			from = m.FromID
		}
		msgs = append(msgs, ChatMessage{
			ID:             m.ID,
			ConversationID: convID,
			FromPID:        from,
			FromSummonerID: m.FromSummonerID,
			Body:           m.Body,
			Timestamp:      m.Timestamp,
			Type:           "chat",
			IsSelf:         SameChatPeer(from, myPID),
		})
	}
	return msgs, nil
}

// SendFriendMessage sends a direct chat message to a friend PID
func (c *Client) SendFriendMessage(friendPID string, message string, myPID string) (*ChatMessage, error) {
	message = strings.TrimSpace(message)
	if message == "" {
		return nil, fmt.Errorf("消息内容不能为空")
	}
	convID, err := c.EnsureFriendConversation(friendPID)
	if err != nil {
		return nil, err
	}
	payload, _ := json.Marshal(map[string]string{
		"body": message,
		"type": "chat",
	})
	endpoint := fmt.Sprintf("/lol-chat/v1/conversations/%s/messages", url.PathEscape(convID))
	status, body, err := c.Request(http.MethodPost, endpoint, payload)
	if err != nil {
		return nil, err
	}
	if status != http.StatusOK && status != http.StatusCreated && status != http.StatusNoContent {
		return nil, fmt.Errorf("SEND_FAILED")
	}

	var sent struct {
		ID        string `json:"id"`
		FromPID   string `json:"fromPid"`
		Body      string `json:"body"`
		Timestamp string `json:"timestamp"`
	}
	_ = json.Unmarshal(body, &sent)
	return &ChatMessage{
		ID:             sent.ID,
		ConversationID: convID,
		FromPID:        myPID,
		Body:           message,
		Timestamp:      sent.Timestamp,
		Type:           "chat",
		IsSelf:         true,
	}, nil
}

// InviteFriendToLobby sends a party lobby invitation to a friend's summoner ID
func (c *Client) InviteFriendToLobby(summonerID int64) error {
	if summonerID <= 0 {
		return fmt.Errorf("INVALID_SUMMONER_ID")
	}
	payload, _ := json.Marshal([]map[string]int64{
		{"toSummonerId": summonerID},
	})
	status, body, err := c.Request(http.MethodPost, "/lol-lobby/v2/lobby/invitations", payload)
	if err != nil {
		return err
	}
	if status != http.StatusOK && status != http.StatusCreated && status != http.StatusNoContent {
		low := strings.ToLower(string(body))
		if status == http.StatusNotFound || strings.Contains(low, "lobby not found") || strings.Contains(low, "not in a lobby") {
			return fmt.Errorf("NOT_IN_LOBBY")
		}
		if status == http.StatusForbidden {
			return fmt.Errorf("NO_INVITE_PERMISSION")
		}
		return fmt.Errorf("INVITE_FAILED")
	}
	return nil
}
