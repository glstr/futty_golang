package imap

import (
	"strings"
	"testing"
)

func TestRoomCreateJoinSyncLeave(t *testing.T) {
	r := NewRoomRepo()
	room, host, err := r.Create("甲", "demo-valley")
	if err != nil {
		t.Fatal(err)
	}
	if room.Code == "" || host.ID == "" {
		t.Fatalf("empty room/host: %+v %+v", room, host)
	}
	_, guest, err := r.Join(strings.ToUpper(room.Code), "乙")
	if err != nil {
		t.Fatal(err)
	}
	if len(room.Players) != 2 {
		t.Fatalf("want 2 players, got %d", len(room.Players))
	}
	synced, err := r.Sync(room.Code, guest.ID, "town", []string{"e1"}, []string{"g_potion"}, 2)
	if err != nil {
		t.Fatal(err)
	}
	if synced.QuestStep != 2 {
		t.Fatalf("quest_step=%d", synced.QuestStep)
	}
	if len(synced.DefeatedEnemies) != 1 || synced.DefeatedEnemies[0] != "e1" {
		t.Fatalf("defeated=%v", synced.DefeatedEnemies)
	}
	if len(synced.GroundItems) != 0 {
		t.Fatalf("ground should be empty, got %v", synced.GroundItems)
	}
	got := r.Get(room.Code)
	if got == nil || got.Players[1].PlaceID != "town" {
		t.Fatalf("place not synced: %+v", got)
	}
	r.Leave(room.Code, guest.ID)
	if len(r.Get(room.Code).Players) != 1 {
		t.Fatalf("guest leave failed")
	}
	r.Leave(room.Code, host.ID)
	if r.Get(room.Code) != nil {
		t.Fatalf("host leave should dissolve room")
	}
}

func TestRoomFull(t *testing.T) {
	r := NewRoomRepo()
	room, _, err := r.Create("a", "m")
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 3; i++ {
		if _, _, err := r.Join(room.Code, "x"); err != nil {
			t.Fatal(err)
		}
	}
	if _, _, err := r.Join(room.Code, "full"); err == nil {
		t.Fatal("expected full room error")
	}
}
