package record

import (
	"database/sql"
	"fmt"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/glstr/futty_golang/back_end/infra/global"
	data "github.com/glstr/futty_golang/back_end/projects/baby-journal/repo/record"
	"github.com/glstr/futty_golang/back_end/infra/rpc/geocode"
	"github.com/glstr/futty_golang/back_end/projects/baby-journal/service/identity"
	"github.com/glstr/futty_golang/back_end/projects/common/service/svcerr"
	"github.com/glstr/futty_golang/back_end/infra/utils"
)

type Record = data.Record
type RecordMedia = data.RecordMedia

type RecordMediaItem struct {
	MediaType       uint8  `json:"media_type"`
	StorageKey      string `json:"storage_key"`
	Sha256          string `json:"sha256"`
	SizeBytes       uint64 `json:"size_bytes"`
	WidthPx         uint32 `json:"width_px"`
	HeightPx        uint32 `json:"height_px"`
	DurationSeconds uint32 `json:"duration_seconds"`
	Mime            string `json:"mime"`
	ExifJSON        string `json:"exif_json"`
	SortIndex       uint32 `json:"sort_index"`
}

type RecordCreateReq struct {
	BabyID          uint64             `json:"baby_id"`
	PublisherUserID uint64             `json:"publisher_user_id"`
	Type            uint8              `json:"type"`
	Content         string             `json:"content"`
	Title           string             `json:"title"`
	Media           []*RecordMediaItem `json:"media"`
	PublishAtMs     uint64             `json:"publish_at"`
	Location        string             `json:"location"`
	LocationLat     float64            `json:"location_lat"`
	LocationLng     float64            `json:"location_lng"`
	MilestoneCode   string             `json:"milestone_code"`
	Tags            []string           `json:"tags"`
	Mood            string             `json:"mood"`
	Weather         string             `json:"weather"`
}

type RecordUpdateReq struct {
	ID              uint64             `json:"id"`
	OwnerUserID     uint64             `json:"owner_user_id"`
	PublisherUserID uint64             `json:"publisher_user_id"`
	Type            uint8              `json:"type"`
	Content         string             `json:"content"`
	Title           string             `json:"title"`
	ReplaceMedia    bool               `json:"replace_media"`
	Media           []*RecordMediaItem `json:"media"`
	PublishAtMs     uint64             `json:"publish_at"`
	Location        string             `json:"location"`
	LocationLat     float64            `json:"location_lat"`
	LocationLng     float64            `json:"location_lng"`
	MilestoneCode   string             `json:"milestone_code"`
	Tags            []string           `json:"tags"`
	Mood            string             `json:"mood"`
	Weather         string             `json:"weather"`
}

type RecordDeleteReq struct {
	ID          uint64 `json:"id"`
	OwnerUserID uint64 `json:"owner_user_id"`
}

type RecordListReq struct {
	BabyID    uint64   `json:"baby_id"`
	OwnerUser uint64   `json:"owner_user_id"`
	Page      uint32   `json:"page"`
	Size      uint32   `json:"size"`
	TimeStart string   `json:"time_start"`
	TimeEnd   string   `json:"time_end"`
	Types     []uint8  `json:"types"`
	Tags      []string `json:"tags"`
	TagLogic  string   `json:"tag_logic"`
	Keyword   string   `json:"keyword"`
}

type RecordDetailReq struct {
	ID       uint64 `json:"id"`
	ByUserID uint64 `json:"user_id"`
}

type RecordCreateResp struct {
	RecordID  uint64                `json:"record_id"`
	Publisher *data.RecordPublisher `json:"publisher,omitempty"`
}

type RecordUpdateResp struct {
	Success bool `json:"success"`
}

type RecordDeleteResp struct {
	Success bool   `json:"success"`
	Message string `json:"message,omitempty"`
}

type RecordDetailResp struct {
	Record *Record        `json:"record"`
	Media  []*RecordMedia `json:"media"`
}

type RecordListResp struct {
	List  []*Record                 `json:"list"`
	Total uint64                    `json:"total"`
	Media map[uint64][]*RecordMedia `json:"media"`
}

type MapPointsReq struct {
	BabyID    uint64 `json:"baby_id"`
	OwnerUser uint64 `json:"owner_user_id"`
}

type MapPoint struct {
	ID          uint64                `json:"id"`
	Type        uint8                 `json:"type"`
	Title       string                `json:"title"`
	Content     string                `json:"content"`
	Location    string                `json:"location"`
	LocationLat float64               `json:"location_lat"`
	LocationLng float64               `json:"location_lng"`
	PublishAtMs uint64                `json:"publish_at"`
	Publisher   *data.RecordPublisher `json:"publisher,omitempty"`
}

type MapPointsResp struct {
	List []*MapPoint `json:"list"`
}

type ReverseGeocodeReq struct {
	Lat float64 `json:"lat"`
	Lng float64 `json:"lng"`
}

type ReverseGeocodeResp struct {
	Place string `json:"place"`
}

var (
	validMoods = map[string]bool{
		"😄": true, "😆": true, "🙂": true, "😐": true,
		"😫": true, "🥹": true, "😡": true, "😴": true,
	}
	validWeathers = map[string]bool{
		"☀️": true, "⛅": true, "☁️": true, "🌧️": true, "❄️": true,
		"🌫️": true, "🌪️": true, "🌈": true, "🌩️": true,
	}
)

func normalizeTags(raw []string) []string {
	if len(raw) == 0 {
		return nil
	}
	seen := make(map[string]bool, len(raw))
	out := make([]string, 0, len(raw))
	for _, s := range raw {
		t := strings.TrimSpace(s)
		if t == "" {
			continue
		}
		if seen[t] {
			continue
		}
		if strings.ContainsAny(t, "#/<> ") {
			continue
		}
		runes := []rune(t)
		if len(runes) > 20 {
			continue
		}
		seen[t] = true
		out = append(out, t)
	}
	if len(out) > 10 {
		out = out[:10]
	}
	return out
}

func validateTags(raw []string) error {
	norm := normalizeTags(raw)
	if len(raw) > 0 && len(norm) == 0 {
		return fmt.Errorf("%w: tags invalid (max 10, max 20 chars each, no #/<>/space)", svcerr.ErrParamInvalid)
	}
	return nil
}

type RecordService interface {
	InitSchema() error
	Create(req *RecordCreateReq) (*RecordCreateResp, error)
	Update(req *RecordUpdateReq) (*RecordUpdateResp, error)
	Delete(req *RecordDeleteReq) (*RecordDeleteResp, error)
	List(req *RecordListReq) (*RecordListResp, error)
	Detail(req *RecordDetailReq) (*RecordDetailResp, error)
	MapPoints(req *MapPointsReq) (*MapPointsResp, error)
	ReverseGeocode(req *ReverseGeocodeReq) (*ReverseGeocodeResp, error)
}

var (
	recordOnce sync.Once
	recordSvc  RecordService
)

func GetRecordService() RecordService {
	recordOnce.Do(func() {
		db := global.GCliResource.SqlDB
		recordSvc = &DefaultRecordService{
			db:   db,
			repo: data.NewRecordRepoSql(db),
		}
	})
	return recordSvc
}

type DefaultRecordService struct {
	db   *sql.DB
	repo data.RecordRepo
}

func (s *DefaultRecordService) ready() bool {
	return s != nil && s.db != nil && s.repo != nil
}

func (s *DefaultRecordService) InitSchema() error {
	if !s.ready() {
		return svcerr.ErrPictureDBNotReady
	}
	return s.repo.CreateTable()
}

func (s *DefaultRecordService) checkPublisherCanWriteBaby(babyID uint64, publisherUserID uint64) error {
	if babyID == 0 {
		return svcerr.ErrParamInvalid
	}
	if publisherUserID == 0 {
		return svcerr.ErrParamInvalid
	}
	svc := identity.GetBabyService()
	if svc == nil || !svc.Ready() {
		return svcerr.ErrPictureDBNotReady
	}
	baby, err := svc.GetByID(babyID)
	if err != nil {
		return err
	}
	if baby == nil {
		return svcerr.ErrNotFound
	}
	if baby.OwnerUserID == publisherUserID {
		return nil
	}
	role, err := identity.GetFamilyService().Role(baby.JournalID, publisherUserID)
	if err != nil {
		return err
	}
	if role == identity.RoleOwner || role == identity.RoleMember {
		return nil
	}
	return svcerr.ErrPermissionDenied
}

func (s *DefaultRecordService) checkCanReadBaby(babyID uint64, userID uint64) error {
	if babyID == 0 || userID == 0 {
		return svcerr.ErrParamInvalid
	}
	svc := identity.GetBabyService()
	if svc == nil || !svc.Ready() {
		return svcerr.ErrPictureDBNotReady
	}
	baby, err := svc.GetByID(babyID)
	if err != nil {
		return err
	}
	if baby == nil {
		return svcerr.ErrNotFound
	}
	if baby.OwnerUserID == userID {
		return nil
	}
	role, err := identity.GetFamilyService().Role(baby.JournalID, userID)
	if err != nil {
		return err
	}
	if role == identity.RoleOwner || role == identity.RoleMember || role == identity.RoleReadonly {
		return nil
	}
	return svcerr.ErrPermissionDenied
}

func isComposerRecordType(t uint8) bool {
	switch t {
	case data.RecordTypeImageText, data.RecordTypeVideo, data.RecordTypeTextOnly, data.RecordTypeAudio:
		return true
	default:
		return false
	}
}

func validateMediaMix(recType uint8, media []*RecordMediaItem) error {
	switch recType {
	case data.RecordTypeImageText:
		if len(media) > 9 {
			return fmt.Errorf("%w: media length %d > 9 (image text max 9 images)", svcerr.ErrParamInvalid, len(media))
		}
		for i, m := range media {
			if m == nil {
				return fmt.Errorf("%w: media[%d] is nil", svcerr.ErrParamInvalid, i)
			}
			if m.MediaType != data.MediaTypeImage {
				return fmt.Errorf("%w: 图文记录不能包含非图片媒体 (media[%d].media_type=%d)", svcerr.ErrParamInvalid, i, m.MediaType)
			}
			if m.Sha256 == "" || m.StorageKey == "" {
				return fmt.Errorf("%w: media[%d] sha256/storage_key required", svcerr.ErrParamInvalid, i)
			}
		}
	case data.RecordTypeVideo:
		if len(media) > 1 {
			return fmt.Errorf("%w: media length %d > 1 (video max 1)", svcerr.ErrParamInvalid, len(media))
		}
		if len(media) == 1 {
			m := media[0]
			if m == nil {
				return fmt.Errorf("%w: media[0] is nil", svcerr.ErrParamInvalid)
			}
			if m.MediaType != data.MediaTypeVideo {
				return fmt.Errorf("%w: 视频记录不能包含非视频媒体", svcerr.ErrParamInvalid)
			}
			if m.Sha256 == "" || m.StorageKey == "" {
				return fmt.Errorf("%w: media[0] sha256/storage_key required", svcerr.ErrParamInvalid)
			}
		}
	case data.RecordTypeAudio:
		if len(media) != 1 {
			return fmt.Errorf("%w: 音频记录必须包含 1 个音频文件", svcerr.ErrParamInvalid)
		}
		m := media[0]
		if m == nil {
			return fmt.Errorf("%w: media[0] is nil", svcerr.ErrParamInvalid)
		}
		if m.MediaType != data.MediaTypeAudio {
			return fmt.Errorf("%w: 音频记录不能包含非音频媒体", svcerr.ErrParamInvalid)
		}
		if m.Sha256 == "" || m.StorageKey == "" {
			return fmt.Errorf("%w: media[0] sha256/storage_key required", svcerr.ErrParamInvalid)
		}
		if m.DurationSeconds > 600 {
			return fmt.Errorf("%w: 音频最长 10 分钟", svcerr.ErrParamInvalid)
		}
		if m.SizeBytes > 50*1024*1024 {
			return fmt.Errorf("%w: 音频最大 50MB", svcerr.ErrParamInvalid)
		}
	case data.RecordTypeTextOnly:
		if len(media) > 0 {
			return fmt.Errorf("%w: 纯文记录不能包含媒体", svcerr.ErrParamInvalid)
		}
	default:
		return fmt.Errorf("%w: invalid record type %d (expect 1图文 2视频 3纯文 8音频)", svcerr.ErrParamInvalid, recType)
	}
	return nil
}

func (s *DefaultRecordService) Create(req *RecordCreateReq) (*RecordCreateResp, error) {
	if !s.ready() {
		return nil, svcerr.ErrPictureDBNotReady
	}
	if req == nil {
		return nil, svcerr.ErrParamInvalid
	}
	if req.PublisherUserID == 0 {
		return nil, svcerr.ErrPermissionDenied
	}
	if err := s.checkPublisherCanWriteBaby(req.BabyID, req.PublisherUserID); err != nil {
		return nil, err
	}
	if err := validateMediaMix(req.Type, req.Media); err != nil {
		return nil, err
	}
	runes := []rune(req.Content)
	if len(runes) > 200 {
		return nil, fmt.Errorf("%w: content too long (%d runes, max 200)", svcerr.ErrParamInvalid, len(runes))
	}
	if len(req.Media) == 0 && len(runes) == 0 {
		return nil, fmt.Errorf("%w: at least one non-empty media or content", svcerr.ErrParamInvalid)
	}
	if req.Type == data.RecordTypeTextOnly && len(runes) == 0 {
		return nil, fmt.Errorf("%w: 纯文记录正文不能为空", svcerr.ErrParamInvalid)
	}
	if len(runes) == 0 && len(req.Media) == 0 {
		return nil, fmt.Errorf("%w: content or media required", svcerr.ErrParamInvalid)
	}
	nowMsU := uint64(utils.NowMs())
	if req.PublishAtMs == 0 {
		req.PublishAtMs = nowMsU
	}
	if req.PublishAtMs > nowMsU+60*1000 {
		return nil, fmt.Errorf("%w: publish_at in future not allowed", svcerr.ErrParamInvalid)
	}
	if req.LocationLat != 0 && (req.LocationLat < -90 || req.LocationLat > 90) {
		return nil, fmt.Errorf("%w: location_lat %.6f out of range [-90,90]", svcerr.ErrParamInvalid, req.LocationLat)
	}
	if req.LocationLng != 0 && (req.LocationLng < -180 || req.LocationLng > 180) {
		return nil, fmt.Errorf("%w: location_lng %.6f out of range [-180,180]", svcerr.ErrParamInvalid, req.LocationLng)
	}
	if req.Mood != "" && !validMoods[req.Mood] {
		return nil, fmt.Errorf("%w: invalid mood %q", svcerr.ErrParamInvalid, req.Mood)
	}
	if req.Weather != "" && !validWeathers[req.Weather] {
		return nil, fmt.Errorf("%w: invalid weather %q", svcerr.ErrParamInvalid, req.Weather)
	}
	if err := validateTags(req.Tags); err != nil {
		return nil, err
	}
	normalizedTags := normalizeTags(req.Tags)
	req.Location = fillLocationFromGeo(req.Location, req.LocationLat, req.LocationLng)
	rec := &Record{
		BabyID:          req.BabyID,
		PublisherUserID: req.PublisherUserID,
		Type:            req.Type,
		Title:           req.Title,
		Content:         req.Content,
		Mood:            req.Mood,
		Weather:         req.Weather,
		Location:        req.Location,
		LocationLat:     req.LocationLat,
		LocationLng:     req.LocationLng,
		PublishAtMs:     req.PublishAtMs,
		MilestoneCode:   req.MilestoneCode,
		Status:          1,
		CreatedAt:       nowMsU,
		UpdatedAt:       nowMsU,
		DeletedAt:       0,
	}
	if rec.Title == "" && len(runes) > 0 {
		cut := 40
		if cut > len(runes) {
			cut = len(runes)
		}
		rec.Title = string(runes[:cut])
	}
	media := make([]*RecordMedia, 0, len(req.Media))
	for i, m := range req.Media {
		media = append(media, &RecordMedia{
			RecordID:        0,
			BabyID:          req.BabyID,
			MediaType:       m.MediaType,
			StorageKey:      m.StorageKey,
			Sha256:          m.Sha256,
			SizeBytes:       m.SizeBytes,
			WidthPx:         m.WidthPx,
			HeightPx:        m.HeightPx,
			DurationSeconds: m.DurationSeconds,
			Mime:            m.Mime,
			ExifJSON:        m.ExifJSON,
			SortIndex:       m.SortIndex,
			CreatedAt:       nowMsU,
		})
		if media[i].SortIndex == 0 {
			media[i].SortIndex = uint32(i)
		}
	}
	id, err := s.repo.InsertRecord(rec, media)
	if err != nil {
		return nil, err
	}
	if len(normalizedTags) > 0 {
		tagIDs, tagErr := s.repo.UpsertTags(req.BabyID, normalizedTags)
		if tagErr == nil && len(tagIDs) > 0 {
			_ = s.repo.LinkTagsToRecord(id, tagIDs)
		}
	}
	return &RecordCreateResp{RecordID: id, Publisher: publisherOf(req.PublisherUserID)}, nil
}

func (s *DefaultRecordService) Update(req *RecordUpdateReq) (*RecordUpdateResp, error) {
	if !s.ready() {
		return nil, svcerr.ErrPictureDBNotReady
	}
	if req == nil {
		return nil, svcerr.ErrParamInvalid
	}
	if req.ID == 0 {
		return nil, svcerr.ErrParamInvalid
	}
	operator := req.OwnerUserID
	if operator == 0 {
		operator = req.PublisherUserID
	}
	if operator == 0 {
		return nil, svcerr.ErrParamInvalid
	}
	existing, err := s.repo.GetByID(req.ID)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, svcerr.ErrNotFound
	}
	if existing.PublisherUserID != operator {
		return nil, svcerr.ErrPermissionDenied
	}
	if err := s.checkPublisherCanWriteBaby(existing.BabyID, operator); err != nil {
		return nil, err
	}
	patch := map[string]interface{}{}
	fullForm := req.Type != 0
	if req.Type != 0 {
		if !isComposerRecordType(req.Type) {
			return nil, fmt.Errorf("%w: invalid record type %d", svcerr.ErrParamInvalid, req.Type)
		}
		patch["type"] = req.Type
	}
	runes := []rune(req.Content)
	if len(runes) > 200 {
		return nil, fmt.Errorf("%w: content too long (%d runes, max 200)", svcerr.ErrParamInvalid, len(runes))
	}
	if fullForm || req.Content != "" || len(runes) > 0 {
		patch["content"] = req.Content
		if req.Title == "" {
			cut := 40
			if cut > len(runes) {
				cut = len(runes)
			}
			patch["title"] = string(runes[:cut])
		}
	}
	if req.Title != "" {
		patch["title"] = req.Title
	}
	latForGeo := req.LocationLat
	lngForGeo := req.LocationLng
	if latForGeo == 0 && lngForGeo == 0 {
		latForGeo = existing.LocationLat
		lngForGeo = existing.LocationLng
	}
	locForGeo := req.Location
	if !fullForm && locForGeo == "" {
		locForGeo = existing.Location
	}
	if fullForm || req.Location != "" || geocode.NeedsReverse(locForGeo) {
		req.Location = fillLocationFromGeo(locForGeo, latForGeo, lngForGeo)
		patch["location"] = req.Location
	}
	if fullForm || req.LocationLat != 0 || req.LocationLng != 0 {
		if req.LocationLat != 0 && (req.LocationLat < -90 || req.LocationLat > 90) {
			return nil, fmt.Errorf("%w: location_lat %.6f out of range", svcerr.ErrParamInvalid, req.LocationLat)
		}
		if req.LocationLng != 0 && (req.LocationLng < -180 || req.LocationLng > 180) {
			return nil, fmt.Errorf("%w: location_lng %.6f out of range", svcerr.ErrParamInvalid, req.LocationLng)
		}
		patch["location_lat"] = req.LocationLat
		patch["location_lng"] = req.LocationLng
	}
	if fullForm || req.PublishAtMs != 0 {
		nowMsU := uint64(utils.NowMs())
		if req.PublishAtMs != 0 && req.PublishAtMs > nowMsU+60*1000 {
			return nil, fmt.Errorf("%w: publish_at in future not allowed", svcerr.ErrParamInvalid)
		}
		if req.PublishAtMs != 0 {
			patch["publish_at"] = req.PublishAtMs
		}
	}
	if req.MilestoneCode != "" {
		patch["milestone_code"] = req.MilestoneCode
	}
	if fullForm {
		if req.Mood != "" && !validMoods[req.Mood] {
			return nil, fmt.Errorf("%w: invalid mood %q", svcerr.ErrParamInvalid, req.Mood)
		}
		patch["mood"] = req.Mood
		if req.Weather != "" && !validWeathers[req.Weather] {
			return nil, fmt.Errorf("%w: invalid weather %q", svcerr.ErrParamInvalid, req.Weather)
		}
		patch["weather"] = req.Weather
	} else {
		if req.Mood != "" {
			if !validMoods[req.Mood] {
				return nil, fmt.Errorf("%w: invalid mood %q", svcerr.ErrParamInvalid, req.Mood)
			}
			patch["mood"] = req.Mood
		}
		if req.Weather != "" {
			if !validWeathers[req.Weather] {
				return nil, fmt.Errorf("%w: invalid weather %q", svcerr.ErrParamInvalid, req.Weather)
			}
			patch["weather"] = req.Weather
		}
	}
	if err := validateTags(req.Tags); err != nil {
		return nil, err
	}
	normalizedUpdateTags := normalizeTags(req.Tags)
	var media []*RecordMedia
	if req.ReplaceMedia {
		applyType := req.Type
		if applyType == 0 {
			applyType = existing.Type
		}
		if err := validateMediaMix(applyType, req.Media); err != nil {
			return nil, err
		}
		if len(req.Media) == 0 && len(runes) == 0 {
			return nil, fmt.Errorf("%w: at least one non-empty media or content", svcerr.ErrParamInvalid)
		}
		if applyType == data.RecordTypeTextOnly && len(runes) == 0 {
			return nil, fmt.Errorf("%w: 纯文记录正文不能为空", svcerr.ErrParamInvalid)
		}
		media = make([]*RecordMedia, 0, len(req.Media))
		nowMsU := uint64(utils.NowMs())
		for i, m := range req.Media {
			media = append(media, &RecordMedia{
				BabyID:          existing.BabyID,
				MediaType:       m.MediaType,
				StorageKey:      m.StorageKey,
				Sha256:          m.Sha256,
				SizeBytes:       m.SizeBytes,
				WidthPx:         m.WidthPx,
				HeightPx:        m.HeightPx,
				DurationSeconds: m.DurationSeconds,
				Mime:            m.Mime,
				ExifJSON:        m.ExifJSON,
				SortIndex:       m.SortIndex,
				CreatedAt:       nowMsU,
			})
			if media[i].SortIndex == 0 {
				media[i].SortIndex = uint32(i)
			}
		}
	}
	if err := s.repo.Update(req.ID, operator, uint64(utils.NowMs()), patch, media); err != nil {
		if err == sql.ErrNoRows {
			return nil, svcerr.ErrNotFound
		}
		return nil, err
	}
	if req.Tags != nil {
		_ = s.repo.UnlinkAllTagsByRecordID(req.ID)
		if len(normalizedUpdateTags) > 0 {
			tagIDs, tagErr := s.repo.UpsertTags(existing.BabyID, normalizedUpdateTags)
			if tagErr == nil && len(tagIDs) > 0 {
				_ = s.repo.LinkTagsToRecord(req.ID, tagIDs)
			}
		}
	}
	return &RecordUpdateResp{Success: true}, nil
}

func (s *DefaultRecordService) Delete(req *RecordDeleteReq) (*RecordDeleteResp, error) {
	if !s.ready() {
		return nil, svcerr.ErrPictureDBNotReady
	}
	if req == nil {
		return nil, svcerr.ErrParamInvalid
	}
	if req.ID == 0 {
		return nil, svcerr.ErrParamInvalid
	}
	if req.OwnerUserID == 0 {
		return nil, svcerr.ErrParamInvalid
	}
	existing, err := s.repo.GetByID(req.ID)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, svcerr.ErrNotFound
	}
	if existing.PublisherUserID != req.OwnerUserID {
		return nil, svcerr.ErrPermissionDenied
	}
	affected, err := s.repo.SoftDelete(req.ID, req.OwnerUserID, uint64(utils.NowMs()))
	if err != nil {
		return nil, err
	}
	if affected == 0 {
		return nil, svcerr.ErrNotFound
	}
	return &RecordDeleteResp{Success: true, Message: "记录已删除"}, nil
}

func (s *DefaultRecordService) List(req *RecordListReq) (*RecordListResp, error) {
	if !s.ready() {
		return nil, svcerr.ErrPictureDBNotReady
	}
	if req == nil {
		return nil, svcerr.ErrParamInvalid
	}
	if req.BabyID == 0 {
		return nil, svcerr.ErrParamInvalid
	}
	if err := s.checkCanReadBaby(req.BabyID, req.OwnerUser); err != nil {
		if err == svcerr.ErrPermissionDenied {
			return nil, svcerr.ErrPermissionDenied
		}
		if err == svcerr.ErrNotFound {
			return &RecordListResp{List: []*Record{}, Total: 0, Media: make(map[uint64][]*RecordMedia)}, nil
		}
		return nil, err
	}
	list, total, err := s.repo.ListByBaby(&data.RecordListFilter{
		BabyID:    req.BabyID,
		TimeStart: req.TimeStart,
		TimeEnd:   req.TimeEnd,
		Types:     req.Types,
		Tags:      req.Tags,
		TagLogic:  req.TagLogic,
		Keyword:   req.Keyword,
		Page:      req.Page,
		Size:      req.Size,
	})
	if err != nil {
		if err == sql.ErrNoRows {
			return &RecordListResp{List: []*Record{}, Total: 0, Media: make(map[uint64][]*RecordMedia)}, nil
		}
		return nil, err
	}
	if list == nil {
		list = []*Record{}
	}
	// Batch-fetch media for all records
	var media map[uint64][]*RecordMedia
	if len(list) > 0 {
		ids := make([]uint64, len(list))
		for i, rec := range list {
			ids[i] = rec.ID
		}
		media, _ = s.repo.ListMediaByRecordIDs(ids)
	}
	if media == nil {
		media = make(map[uint64][]*RecordMedia)
	}
	attachPublishers(list)
	return &RecordListResp{List: list, Total: total, Media: media}, nil
}

func (s *DefaultRecordService) Detail(req *RecordDetailReq) (*RecordDetailResp, error) {
	if !s.ready() {
		return nil, svcerr.ErrPictureDBNotReady
	}
	if req == nil {
		return nil, svcerr.ErrParamInvalid
	}
	if req.ID == 0 {
		return nil, svcerr.ErrParamInvalid
	}
	rec, err := s.repo.GetByID(req.ID)
	if err != nil {
		return nil, err
	}
	if rec == nil {
		return nil, svcerr.ErrNotFound
	}
	if req.ByUserID != 0 {
		if err := s.checkCanReadBaby(rec.BabyID, req.ByUserID); err != nil {
			return nil, err
		}
	}
	media, err := s.repo.ListMediaByRecordID(req.ID)
	if err != nil && err != sql.ErrNoRows {
		return nil, err
	}
	if media == nil {
		media = []*RecordMedia{}
	}
	attachPublishers([]*Record{rec})
	return &RecordDetailResp{Record: rec, Media: media}, nil
}

func publisherOf(userID uint64) *data.RecordPublisher {
	p := &data.RecordPublisher{UserID: userID}
	if userID == 0 {
		return p
	}
	acc, err := identity.GetAccountService().Account(userID)
	if err != nil || acc == nil {
		return p
	}
	p.Username = acc.Username
	p.Identity = acc.Identity
	p.IdentityLabel = identity.IdentityLabel(acc.Identity)
	return p
}

func attachPublishers(list []*Record) {
	cache := map[uint64]*data.RecordPublisher{}
	for _, rec := range list {
		if rec == nil || rec.PublisherUserID == 0 {
			continue
		}
		p, ok := cache[rec.PublisherUserID]
		if !ok {
			p = publisherOf(rec.PublisherUserID)
			cache[rec.PublisherUserID] = p
		}
		rec.Publisher = p
	}
}

func fillLocationFromGeo(location string, lat, lng float64) string {
	if !geocode.NeedsReverse(location) {
		return strings.TrimSpace(location)
	}
	if !geocode.ValidLatLng(lat, lng) {
		return strings.TrimSpace(location)
	}
	place, err := geocode.Default().Reverse(lat, lng)
	if err != nil || place == "" {
		return strings.TrimSpace(location)
	}
	return place
}

func clipRunes(s string, max int) string {
	if max <= 0 || s == "" {
		return s
	}
	if utf8.RuneCountInString(s) <= max {
		return s
	}
	return string([]rune(s)[:max])
}

func (s *DefaultRecordService) MapPoints(req *MapPointsReq) (*MapPointsResp, error) {
	if !s.ready() {
		return nil, svcerr.ErrPictureDBNotReady
	}
	if req == nil || req.BabyID == 0 {
		return nil, svcerr.ErrParamInvalid
	}
	if err := s.checkCanReadBaby(req.BabyID, req.OwnerUser); err != nil {
		if err == svcerr.ErrPermissionDenied {
			return nil, svcerr.ErrPermissionDenied
		}
		if err == svcerr.ErrNotFound {
			return &MapPointsResp{List: []*MapPoint{}}, nil
		}
		return nil, err
	}
	rows, err := s.repo.ListMapPoints(req.BabyID, 500)
	if err != nil {
		if err == sql.ErrNoRows {
			return &MapPointsResp{List: []*MapPoint{}}, nil
		}
		return nil, err
	}
	if rows == nil {
		rows = []*Record{}
	}
	attachPublishers(rows)
	out := make([]*MapPoint, 0, len(rows))
	for _, rec := range rows {
		if rec == nil || !geocode.ValidLatLng(rec.LocationLat, rec.LocationLng) {
			continue
		}
		out = append(out, &MapPoint{
			ID:          rec.ID,
			Type:        rec.Type,
			Title:       rec.Title,
			Content:     clipRunes(rec.Content, 40),
			Location:    rec.Location,
			LocationLat: rec.LocationLat,
			LocationLng: rec.LocationLng,
			PublishAtMs: rec.PublishAtMs,
			Publisher:   rec.Publisher,
		})
	}
	return &MapPointsResp{List: out}, nil
}

func (s *DefaultRecordService) ReverseGeocode(req *ReverseGeocodeReq) (*ReverseGeocodeResp, error) {
	if req == nil || !geocode.ValidLatLng(req.Lat, req.Lng) {
		return nil, svcerr.ErrParamInvalid
	}
	place, err := geocode.Default().Reverse(req.Lat, req.Lng)
	if err != nil || place == "" {
		return nil, fmt.Errorf("%w: reverse geocode failed", svcerr.ErrParamInvalid)
	}
	return &ReverseGeocodeResp{Place: place}, nil
}
