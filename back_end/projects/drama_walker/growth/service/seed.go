package service

import (
	"fmt"
	"time"

	"github.com/glstr/futty_golang/back_end/projects/drama_walker/growth/repo/model"
)

func seedInto(db *model.MemoryDB, now int64) {
	hour := int64(time.Hour / time.Millisecond)
	day := 24 * hour
	db.Users = []model.MemoryUser{
		{ID: "u_xiaoman", Name: "小满"},
		{ID: "u_xiaohe", Name: "小禾"},
		{ID: "u_newbie", Name: "新朋友"},
		{ID: "u_aux1", Name: "辅助甲", Hidden: true},
		{ID: "u_aux2", Name: "辅助乙", Hidden: true},
	}
	db.Weights = model.MemoryWeights{Hot: 0.35, Latest: 0.15, Content: 0.30, CF: 0.20}
	db.Items = nil
	db.Events = nil
	type catSpec struct {
		name string
		key  string
	}
	cats := []catSpec{{"科幻", "sf"}, {"美食", "food"}, {"旅行", "trip"}, {"音乐", "music"}}
	for ci, cat := range cats {
		for i := 1; i <= 8; i++ {
			db.Items = append(db.Items, model.MemoryItem{
				ID:       fmt.Sprintf("it_%s_%d", cat.key, i),
				Title:    fmt.Sprintf("%s样本%d", cat.name, i),
				Category: cat.name,
				Tags:     []string{cat.name, fmt.Sprintf("%s题%d", cat.name, i)},
				Online:   true,
				ListedAt: now - int64(30-ci)*day - int64(i)*hour,
			})
		}
	}
	db.Items = append(db.Items,
		model.MemoryItem{ID: "it_sf_cf", Title: "科幻协同样本", Category: "科幻", Tags: []string{"科幻", "协同"}, Online: true, ListedAt: now - 20*day},
		model.MemoryItem{ID: "it_new_sf", Title: "科幻新品探索", Category: "科幻", Tags: []string{"科幻", "新品"}, Online: true, ListedAt: now - day},
		model.MemoryItem{ID: "it_new_food", Title: "美食新品探索", Category: "美食", Tags: []string{"美食", "新品"}, Online: true, ListedAt: now - day},
	)
	add := func(user, item, typ string, hoursAgo int64) {
		db.NextEvent++
		db.Events = append(db.Events, model.MemoryEvent{
			ID: db.NextEvent, UserID: user, ItemID: item, Type: typ, Scene: SceneHome, At: now - hoursAgo*hour,
		})
	}
	add("u_xiaoman", "it_sf_1", EvLike, 48)
	add("u_xiaoman", "it_sf_2", EvLike, 47)
	add("u_xiaoman", "it_sf_3", EvLike, 46)
	add("u_xiaoman", "it_sf_4", EvClick, 45)
	add("u_xiaohe", "it_food_1", EvLike, 48)
	add("u_xiaohe", "it_food_2", EvLike, 47)
	add("u_xiaohe", "it_food_3", EvLike, 46)
	add("u_xiaohe", "it_food_4", EvClick, 45)
	add("u_aux1", "it_sf_1", EvLike, 40)
	add("u_aux1", "it_sf_cf", EvLike, 39)
	add("u_aux2", "it_sf_2", EvLike, 38)
	add("u_aux2", "it_sf_cf", EvLike, 37)
	db.NextID = 100
	db.Seeded = true
	db.Pins = nil
	db.Blacklist = nil
}
