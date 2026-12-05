package lcu

import "testing"

func TestSortFriends(t *testing.T) {
	friends := []FriendInfo{
		{PID: "3", GameName: "Zed", Availability: "offline"},
		{PID: "2", GameName: "Lux", Availability: "dnd"},
		{PID: "1", GameName: "Ahri", Availability: "chat"},
		{PID: "4", GameName: "Braum", Availability: "chat"},
	}
	SortFriends(friends)
	if friends[0].GameName != "Ahri" || friends[1].GameName != "Braum" || friends[2].GameName != "Lux" || friends[3].GameName != "Zed" {
		t.Fatalf("unexpected friend order: %+v", friends)
	}
}

func TestExtractConversationIDFromMessageURI(t *testing.T) {
	id, ok := ExtractConversationIDFromMessageURI("/lol-chat/v1/conversations/abc-123%40pvp.net/messages/msg-1")
	if !ok || id != "abc-123@pvp.net" {
		t.Fatalf("expected abc-123@pvp.net, got id=%q ok=%v", id, ok)
	}
	if _, ok := ExtractConversationIDFromMessageURI("/lol-gameflow/v1/gameflow-phase"); ok {
		t.Fatalf("expected false for non-chat uri")
	}
}

func TestSameChatPeer(t *testing.T) {
	if !SameChatPeer("abc-123@hn1.pvp.net/RC-999", "abc-123@hn1.pvp.net") {
		t.Fatalf("expected same peer ignoring resource suffix")
	}
	if !SameChatPeer("abc-123@tencent.pvp.net", "abc-123@hn1.pvp.net") {
		t.Fatalf("expected same peer matching local part across domains")
	}
	if SameChatPeer("abc-123@hn1.pvp.net", "xyz-456@hn1.pvp.net") {
		t.Fatalf("expected different peers to return false")
	}
}
