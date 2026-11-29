package imap

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"
	"sync"
	"time"
)

type Player struct {
	ID       string `json:"id"`
	Nickname string `json:"nickname"`
	PlaceID  string `json:"place_id"`
	Color    string `json:"color"`
}

type GroundItem struct {
	ID      string `json:"id"`
	ItemKey string `json:"item_key"`
	PlaceID string `json:"place_id"`
}

type Room struct {
	Code             string
	HostID           string
	MapID            string
	Players          []*Player
	DefeatedEnemies  []string
	QuestStep        int
	GroundItems      []*GroundItem
	UpdatedAt        time.Time
}

type RoomRepo struct {
	mu    sync.Mutex
	rooms map[string]*Room
}

func NewRoomRepo() *RoomRepo {
	return &RoomRepo{rooms: map[string]*Room{}}
}

var defaultRepo = NewRoomRepo()

func Default() *RoomRepo { return defaultRepo }

var colors = []string{"#e07a7a", "#7ab0e0", "#a7e0c4", "#e0c87a"}

func code6() string {
	b := make([]byte, 3)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)[:6]
}

func (r *RoomRepo) Create(nickname, mapID string) (*Room, *Player, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.gcLocked()
	nick := nickname
	if nick == "" {
		nick = "旅人"
	}
	if len([]rune(nick)) > 12 {
		nick = string([]rune(nick)[:12])
	}
	var code string
	for i := 0; i < 8; i++ {
		code = code6()
		if _, ok := r.rooms[code]; !ok {
			break
		}
	}
	pid := "p_" + code6()
	p := &Player{ID: pid, Nickname: nick, PlaceID: "spawn", Color: colors[0]}
	room := &Room{
		Code:            code,
		HostID:          pid,
		MapID:           mapID,
		Players:         []*Player{p},
		DefeatedEnemies: []string{},
		GroundItems: []*GroundItem{
			{ID: "g_potion", ItemKey: "potion_small", PlaceID: "well"},
		},
		UpdatedAt: time.Now(),
	}
	r.rooms[code] = room
	return room, p, nil
}

func (r *RoomRepo) Join(code, nickname string) (*Room, *Player, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.gcLocked()
	code = strings.ToLower(strings.TrimSpace(code))
	room := r.rooms[code]
	if room == nil {
		return nil, nil, fmt.Errorf("房间不存在")
	}
	if len(room.Players) >= 4 {
		return nil, nil, fmt.Errorf("房间已满")
	}
	nick := nickname
	if nick == "" {
		nick = "旅人"
	}
	pid := "p_" + code6()
	p := &Player{ID: pid, Nickname: nick, PlaceID: "spawn", Color: colors[len(room.Players)%len(colors)]}
	room.Players = append(room.Players, p)
	room.UpdatedAt = time.Now()
	return room, p, nil
}

func (r *RoomRepo) Get(code string) *Room {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.gcLocked()
	return r.rooms[strings.ToLower(strings.TrimSpace(code))]
}

func (r *RoomRepo) Leave(code, playerID string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	code = strings.ToLower(strings.TrimSpace(code))
	room := r.rooms[code]
	if room == nil {
		return
	}
	if room.HostID == playerID {
		delete(r.rooms, code)
		return
	}
	out := room.Players[:0]
	for _, p := range room.Players {
		if p.ID != playerID {
			out = append(out, p)
		}
	}
	room.Players = out
	room.UpdatedAt = time.Now()
	if len(room.Players) == 0 {
		delete(r.rooms, code)
	}
}

func (r *RoomRepo) Sync(code, playerID, placeID string, defeated []string, groundTaken []string, questStep int) (*Room, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	code = strings.ToLower(strings.TrimSpace(code))
	room := r.rooms[code]
	if room == nil {
		return nil, fmt.Errorf("房间不存在")
	}
	found := false
	for _, p := range room.Players {
		if p.ID == playerID {
			p.PlaceID = placeID
			found = true
			break
		}
	}
	if !found {
		return nil, fmt.Errorf("玩家不在房间")
	}
	set := map[string]bool{}
	for _, e := range room.DefeatedEnemies {
		set[e] = true
	}
	for _, e := range defeated {
		set[e] = true
	}
	room.DefeatedEnemies = room.DefeatedEnemies[:0]
	for e := range set {
		room.DefeatedEnemies = append(room.DefeatedEnemies, e)
	}
	if questStep > room.QuestStep {
		room.QuestStep = questStep
	}
	taken := map[string]bool{}
	for _, id := range groundTaken {
		taken[id] = true
	}
	kept := room.GroundItems[:0]
	for _, g := range room.GroundItems {
		if !taken[g.ID] {
			kept = append(kept, g)
		}
	}
	room.GroundItems = kept
	room.UpdatedAt = time.Now()
	return room, nil
}

func (r *RoomRepo) gcLocked() {
	now := time.Now()
	for code, room := range r.rooms {
		if now.Sub(room.UpdatedAt) > 30*time.Minute {
			delete(r.rooms, code)
		}
	}
}
