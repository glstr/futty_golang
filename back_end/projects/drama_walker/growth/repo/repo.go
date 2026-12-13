package repo

import (
	"github.com/glstr/futty_golang/back_end/projects/drama_walker/growth/repo/dal/db"
	"github.com/glstr/futty_golang/back_end/projects/drama_walker/growth/repo/model"
)

// RecommendRepo 读写推荐存储。调用方只看见业务编排所需的存储快照，具体文件实现由 New 注入。
type RecommendRepo interface {
	Update(fn func(*model.MemoryDB) error) error
	View(fn func(*model.MemoryDB) error) error
}

func New(path string) RecommendRepo {
	return db.NewStore(path)
}
