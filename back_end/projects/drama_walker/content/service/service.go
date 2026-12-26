package service

import (
	contentconst "github.com/glstr/futty_golang/back_end/projects/drama_walker/content/const"
	"github.com/glstr/futty_golang/back_end/projects/drama_walker/content/repo"
	"github.com/glstr/futty_golang/back_end/projects/drama_walker/content/repo/model"
	"github.com/glstr/futty_golang/back_end/projects/drama_walker/internal/account"
)

type Item = model.Item
type HomeModule = model.HomeModule
type TabConfig = model.TabConfig
type SearchHit = account.SearchHit

var (
	ErrParamInvalid  = contentconst.ErrParamInvalid
	ErrUnauthorized  = contentconst.ErrUnauthorized
	ErrForbidden     = contentconst.ErrForbidden
	ErrNotFound      = contentconst.ErrNotFound
	ErrBadType       = contentconst.ErrBadType
	ErrConflict      = contentconst.ErrConflict
	ErrInsufficient  = contentconst.ErrInsufficient
	ErrAlreadyDone   = contentconst.ErrAlreadyDone
	ErrDailyLimit    = contentconst.ErrDailyLimit
	ErrNeedLogin     = contentconst.ErrNeedLogin
	ErrWrongPassword = contentconst.ErrWrongPassword
	ErrUserExists    = contentconst.ErrUserExists
)

// ContentService 编排目录、搜索、首页配置和播放票据。
type ContentService struct {
	catalog repo.CatalogRepo
}

func GetService() *ContentService { return contentSvc }

var contentSvc = &ContentService{catalog: repo.NewCatalog()}

func (s *ContentService) List(typ, q string) ([]Item, error) {
	return s.catalog.List(typ, q)
}

type ListPageResult struct {
	Items   []Item
	Total   int
	Offset  int
	Limit   int
	HasMore bool
}

// ListPage 校验分页参数后读取切片。搜索继续走全量 List。
func (s *ContentService) ListPage(typ, q, sort string, offset, limit int, hasLimit bool) (*ListPageResult, error) {
	if sort != "" && sort != "heat" {
		return nil, ErrParamInvalid
	}
	if offset < 0 {
		return nil, ErrParamInvalid
	}
	if hasLimit && (limit < 1 || limit > 50) {
		return nil, ErrParamInvalid
	}
	useLimit := 0
	if hasLimit {
		useLimit = limit
	}
	items, total, err := s.catalog.ListPage(typ, q, sort, offset, useLimit)
	if err != nil {
		return nil, err
	}
	outLimit := limit
	if !hasLimit {
		outLimit = total
		if offset > 0 && offset < total {
			outLimit = total - offset
		} else if offset >= total {
			outLimit = 0
		}
	}
	hasMore := offset+len(items) < total
	return &ListPageResult{
		Items:   items,
		Total:   total,
		Offset:  offset,
		Limit:   outLimit,
		HasMore: hasMore,
	}, nil
}

func (s *ContentService) Detail(typ, id string) (*Item, error) {
	return s.catalog.Detail(typ, id)
}

func (s *ContentService) Search(q string) ([]SearchHit, error) {
	return account.GetService().Search(q)
}

func (s *ContentService) PlayTicket(userID uint64, contentType, contentID, unitID string) (*account.TicketResp, error) {
	return account.GetService().PlayTicket(userID, contentType, contentID, unitID)
}

func (s *ContentService) GetHomeLayout() []HomeModule {
	return account.GetService().GetHomeLayout()
}

func (s *ContentService) SaveHomeLayout(mods []HomeModule) error {
	return account.GetService().SaveHomeLayout(mods)
}

func (s *ContentService) GetTabs() []TabConfig {
	return account.GetService().GetTabs()
}

func (s *ContentService) SaveTabs(tabs []TabConfig) error {
	return account.GetService().SaveTabs(tabs)
}
