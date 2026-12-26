package repo

import (
	"github.com/glstr/futty_golang/back_end/projects/drama_walker/content/repo/dal/db"
	"github.com/glstr/futty_golang/back_end/projects/drama_walker/content/repo/model"
)

// CatalogRepo 读取内容目录。当前只有文件实现。
type CatalogRepo interface {
	List(typ, q string) ([]model.Item, error)
	ListPage(typ, q, sort string, offset, limit int) ([]model.Item, int, error)
	Detail(typ, id string) (*model.Item, error)
}

func NewCatalog() CatalogRepo {
	return db.GetCatalogService()
}
