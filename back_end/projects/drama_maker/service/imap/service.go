package imap

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"

	data "github.com/glstr/futty_golang/back_end/projects/drama_maker/repo/imap"
	"github.com/glstr/futty_golang/back_end/projects/common/service/svcerr"
)

type Service struct {
	repo       *data.RoomRepo
	httpClient *http.Client
}

var (
	once sync.Once
	svc  *Service
)

func Get() *Service {
	once.Do(func() {
		svc = &Service{
			repo:       data.Default(),
			httpClient: &http.Client{Timeout: 8 * time.Second},
		}
	})
	return svc
}

type CreateReq struct {
	Nickname string `json:"nickname"`
	MapID    string `json:"map_id"`
}

type JoinReq struct {
	RoomCode string `json:"room_code"`
	Nickname string `json:"nickname"`
}

type SyncReq struct {
	RoomCode         string   `json:"room_code"`
	PlayerID         string   `json:"player_id"`
	PlaceID          string   `json:"place_id"`
	DefeatedEnemies  []string `json:"defeated_enemies"`
	GroundTaken      []string `json:"ground_taken"`
	QuestStep        int      `json:"quest_step"`
}

type RoomResp struct {
	RoomCode        string            `json:"room_code"`
	PlayerID        string            `json:"player_id,omitempty"`
	HostID          string            `json:"host_id"`
	Players         []*data.Player    `json:"players"`
	DefeatedEnemies []string          `json:"defeated_enemies"`
	QuestStep       int               `json:"quest_step"`
	GroundItems     []*data.GroundItem `json:"ground_items"`
}

func (s *Service) Create(req *CreateReq) (*RoomResp, error) {
	if req == nil {
		return nil, svcerr.ErrParamInvalid
	}
	mapID := req.MapID
	if mapID == "" {
		mapID = "demo-valley"
	}
	room, p, err := s.repo.Create(req.Nickname, mapID)
	if err != nil {
		return nil, err
	}
	return roomResp(room, p.ID), nil
}

func (s *Service) Join(req *JoinReq) (*RoomResp, error) {
	if req == nil || req.RoomCode == "" {
		return nil, svcerr.ErrParamInvalid
	}
	room, p, err := s.repo.Join(req.RoomCode, req.Nickname)
	if err != nil {
		return nil, fmt.Errorf("%w: %s", svcerr.ErrParamInvalid, err.Error())
	}
	return roomResp(room, p.ID), nil
}

func (s *Service) State(code, playerID string) (*RoomResp, error) {
	if code == "" {
		return nil, svcerr.ErrParamInvalid
	}
	room := s.repo.Get(code)
	if room == nil {
		return nil, fmt.Errorf("%w: 房间不存在", svcerr.ErrParamInvalid)
	}
	return roomResp(room, playerID), nil
}

func (s *Service) Leave(code, playerID string) error {
	if code == "" || playerID == "" {
		return svcerr.ErrParamInvalid
	}
	s.repo.Leave(code, playerID)
	return nil
}

func (s *Service) Sync(req *SyncReq) (*RoomResp, error) {
	if req == nil || req.RoomCode == "" || req.PlayerID == "" {
		return nil, svcerr.ErrParamInvalid
	}
	room, err := s.repo.Sync(req.RoomCode, req.PlayerID, req.PlaceID, req.DefeatedEnemies, req.GroundTaken, req.QuestStep)
	if err != nil {
		return nil, fmt.Errorf("%w: %s", svcerr.ErrParamInvalid, err.Error())
	}
	return roomResp(room, req.PlayerID), nil
}

func roomResp(room *data.Room, playerID string) *RoomResp {
	return &RoomResp{
		RoomCode:        room.Code,
		PlayerID:        playerID,
		HostID:          room.HostID,
		Players:         room.Players,
		DefeatedEnemies: room.DefeatedEnemies,
		QuestStep:       room.QuestStep,
		GroundItems:     room.GroundItems,
	}
}

type RoutePoint struct {
	Lat float64 `json:"lat"`
	Lng float64 `json:"lng"`
}

type RouteResp struct {
	Points     []RoutePoint `json:"points"`
	DistanceM  float64      `json:"distance_m"`
	DurationS  float64      `json:"duration_s"`
}

func (s *Service) Route(fromLng, fromLat, toLng, toLat float64, mode string) (*RouteResp, error) {
	if fromLng < -180 || fromLng > 180 || toLng < -180 || toLng > 180 ||
		fromLat < -90 || fromLat > 90 || toLat < -90 || toLat > 90 {
		return nil, svcerr.ErrParamInvalid
	}
	profile := "foot"
	if mode == "car" || mode == "driving" {
		profile = "driving"
	}
	coords := fmt.Sprintf("%f,%f;%f,%f", fromLng, fromLat, toLng, toLat)
	u := fmt.Sprintf("https://router.project-osrm.org/route/v1/%s/%s?overview=full&geometries=geojson", profile, coords)
	req, err := http.NewRequest(http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "futty_golang-imap/1.0")
	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: 路线服务不可用", svcerr.ErrParamInvalid)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: 路线服务返回 %d", svcerr.ErrParamInvalid, resp.StatusCode)
	}
	var parsed struct {
		Code   string `json:"code"`
		Routes []struct {
			Distance float64 `json:"distance"`
			Duration float64 `json:"duration"`
			Geometry struct {
				Coordinates [][]float64 `json:"coordinates"`
			} `json:"geometry"`
		} `json:"routes"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil, err
	}
	if parsed.Code != "Ok" || len(parsed.Routes) == 0 {
		return nil, fmt.Errorf("%w: 找不到路线", svcerr.ErrParamInvalid)
	}
	rt := parsed.Routes[0]
	pts := make([]RoutePoint, 0, len(rt.Geometry.Coordinates))
	for _, c := range rt.Geometry.Coordinates {
		if len(c) < 2 {
			continue
		}
		pts = append(pts, RoutePoint{Lng: c[0], Lat: c[1]})
	}
	return &RouteResp{Points: pts, DistanceM: rt.Distance, DurationS: rt.Duration}, nil
}
