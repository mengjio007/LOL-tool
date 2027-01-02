package lcu

import "testing"

func TestParseLobbyStatus(t *testing.T) {
	tests := []struct {
		name      string
		body      string
		wantCount int
		wantStart bool
		wantLead  bool
	}{
		{
			name: "non-leader with 2 members",
			body: `{
				"canStartActivity": true,
				"localMember": {"summonerId": 1001, "isLeader": false},
				"members": [{"summonerId": 1001}, {"summonerId": 1002}]
			}`,
			wantCount: 2,
			wantStart: true,
			wantLead:  false,
		},
		{
			name: "leader ready with 2 members",
			body: `{
				"canStartActivity": true,
				"localMember": {"summonerId": 1001, "isLeader": true},
				"members": [{"summonerId": 1001}, {"summonerId": 1002}]
			}`,
			wantCount: 2,
			wantStart: true,
			wantLead:  true,
		},
		{
			name: "missing localMember defaults to non-leader",
			body: `{
				"canStartActivity": false,
				"members": [{"summonerId": 1001}]
			}`,
			wantCount: 1,
			wantStart: false,
			wantLead:  false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			st, err := parseLobbyStatus([]byte(tc.body))
			if err != nil {
				t.Fatalf("parseLobbyStatus returned error: %v", err)
			}
			if st.MemberCount != tc.wantCount || st.CanStartActivity != tc.wantStart || st.IsLeader != tc.wantLead {
				t.Fatalf("got %+v, want count=%d start=%v leader=%v", st, tc.wantCount, tc.wantStart, tc.wantLead)
			}
		})
	}
}
