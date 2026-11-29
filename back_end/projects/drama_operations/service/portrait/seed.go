package portrait

import (
	"time"

	"github.com/glstr/futty_golang/back_end/projects/drama_operations/repo/portrait"
)

type seedUser struct {
	id, name, gender, age, city, lang, device, channel string
	regDays                                            int
}

type seedEvent struct {
	user, typ, genre string
	day, hour        int
}

func seedInto(db *portrait.DB, now time.Time) {
	users := []seedUser{
		{"u_lin", "林晓", "女", "18-24", "上海", "zh", "ios", "organic", 1},
		{"u_zhou", "周屿", "男", "25-34", "成都", "zh", "android", "ads", 20},
		{"u_su", "苏晚", "女", "25-34", "新加坡", "en", "ios", "share", 40},
		{"u_ma", "马山", "男", "35-44", "西安", "zh", "android", "ads", 30},
		{"u_chen", "陈蔓", "女", "25-34", "杭州", "zh", "android", "organic", 40},
	}
	events := []seedEvent{
		{"u_lin", "open", "", 1, 20},
		{"u_lin", "play", "甜宠", 1, 20},
		{"u_lin", "play", "甜宠", 1, 21},
		{"u_zhou", "open", "", 0, 11},
		{"u_zhou", "open", "", 1, 20},
		{"u_zhou", "play", "逆袭", 0, 11},
		{"u_zhou", "play", "逆袭", 1, 20},
		{"u_zhou", "play", "逆袭", 1, 21},
		{"u_zhou", "play", "甜宠", 2, 20},
		{"u_zhou", "pay_coin", "", 1, 21},
		{"u_zhou", "follow", "逆袭", 1, 21},
		{"u_su", "open", "", 0, 19},
		{"u_su", "play", "古装", 0, 19},
		{"u_su", "play", "古装", 1, 19},
		{"u_su", "subscribe", "", 2, 20},
		{"u_ma", "open", "", 0, 21},
		{"u_ma", "play", "战神", 0, 21},
		{"u_ma", "play", "战神", 1, 21},
		{"u_ma", "ad_unlock", "", 0, 21},
		{"u_ma", "ad_unlock", "", 1, 21},
		{"u_ma", "ad_unlock", "", 1, 22},
		{"u_chen", "open", "", 20, 21},
		{"u_chen", "play", "悬疑", 20, 21},
	}
	db.Users = nil
	db.Events = nil
	db.Tags = nil
	db.Segments = nil
	for _, u := range users {
		db.Users = append(db.Users, portrait.User{
			ID:           u.id,
			Name:         u.name,
			Gender:       u.gender,
			AgeBand:      u.age,
			City:         u.city,
			Language:     u.lang,
			Device:       u.device,
			Channel:      u.channel,
			RegisteredAt: atDays(now, u.regDays, 9).UnixMilli(),
		})
	}
	for _, e := range events {
		db.Events = append(db.Events, portrait.Event{
			UserID: e.user,
			Type:   e.typ,
			Genre:  e.genre,
			At:     atDays(now, e.day, e.hour).UnixMilli(),
		})
	}
	db.NextSegment = 2
	db.Segments = []portrait.Segment{{
		ID:        "s1",
		Name:      "流失未付费",
		Lifecycle: LifeLost,
		PayStatus: PayFree,
	}}
	db.Seeded = true
}

func atDays(now time.Time, daysAgo, hour int) time.Time {
	start := dayStart(now)
	return start.AddDate(0, 0, -daysAgo).Add(time.Duration(hour) * time.Hour)
}
