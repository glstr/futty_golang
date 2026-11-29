package drama_maker

import (
	"net/http"

	"github.com/gin-gonic/gin"
	hdrama "github.com/glstr/futty_golang/back_end/projects/drama_maker/handler/drama"
	himap "github.com/glstr/futty_golang/back_end/projects/drama_maker/handler/imap"
	hnovel "github.com/glstr/futty_golang/back_end/projects/drama_maker/handler/novel"
	hstoryjokes "github.com/glstr/futty_golang/back_end/projects/drama_maker/handler/storyjokes"
	"github.com/glstr/futty_golang/back_end/application/snow_world/controller/middleware"
)

func LoadRouter(e *gin.Engine) error {
	e.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"error_code": 0, "error_msg": "ok", "service": "drama_maker"})
	})

	open := e.Group("/snow", middleware.OptionalLogin)

	open.POST("/imap/room/create", himap.RoomCreate)
	open.POST("/imap/room/join", himap.RoomJoin)
	open.GET("/imap/room/state", himap.RoomState)
	open.POST("/imap/room/leave", himap.RoomLeave)
	open.POST("/imap/room/sync", himap.RoomSync)
	open.GET("/imap/route", himap.Route)

	open.GET("/novel/list", hnovel.NovelList)
	open.POST("/novel/create", hnovel.NovelCreate)
	open.GET("/novel/detail", hnovel.NovelDetail)
	open.POST("/novel/save", hnovel.NovelSave)
	open.POST("/novel/delete", hnovel.NovelDelete)
	open.POST("/novel/ensure_demo", hnovel.NovelEnsureDemo)
	open.POST("/novel/playstate", hnovel.NovelPlayState)

	open.GET("/drama/project/list", hdrama.ProjectList)
	open.POST("/drama/project/create", hdrama.ProjectCreate)
	open.GET("/drama/project/detail", hdrama.ProjectDetail)
	open.POST("/drama/project/advance", hdrama.ProjectAdvance)
	open.POST("/drama/project/queue/pause", hdrama.QueuePause)
	open.POST("/drama/project/queue/resume", hdrama.QueueResume)
	open.POST("/drama/script/generate", hdrama.ScriptGenerate)
	open.POST("/drama/script/save", hdrama.ScriptSave)
	open.POST("/drama/asset/upsert", hdrama.AssetUpsert)
	open.POST("/drama/episode/storyboard", hdrama.Storyboard)
	open.POST("/drama/shot/action", hdrama.ShotAction)
	open.POST("/drama/compose/run", hdrama.Compose)
	open.POST("/drama/qa/submit", hdrama.QASubmit)
	open.GET("/drama/provider/config", hdrama.ProviderConfigGet)
	open.POST("/drama/provider/config", hdrama.ProviderConfigSave)

	open.GET("/story_jokes/list", hstoryjokes.List)
	open.POST("/story_jokes/run", hstoryjokes.Run)
	open.PUT("/story_jokes/schedule", hstoryjokes.Schedule)

	return nil
}
