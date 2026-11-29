package snow_world

import (
	"os"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/glstr/futty_golang/back_end/projects/data-display/service/datacollect"
	"github.com/glstr/futty_golang/back_end/projects/drama_maker/service/drama"
	"github.com/glstr/futty_golang/back_end/projects/drama_maker/service/storyjokes"
	"github.com/glstr/futty_golang/back_end/projects/frontier-intel/service/techinfo"
)

func listenAddr() string {
	if v := os.Getenv("SNOW_LISTEN_ADDR"); v != "" {
		return v
	}
	return "0.0.0.0:8882"
}

func StartHttpServer() error {
	e := gin.Default()
	e.MaxMultipartMemory = 80 << 20

	// AllowAllOrigins + AllowCredentials 会被浏览器拒绝，手机跨端口上传会失败
	config := cors.DefaultConfig()
	config.AllowOriginFunc = func(origin string) bool { return origin != "" }
	config.AllowMethods = []string{"GET", "POST", "PUT", "DELETE", "OPTIONS", "PATCH"}
	config.AllowHeaders = []string{"Origin", "Content-Type", "Content-Length", "Accept-Encoding", "X-CSRF-Token", "Authorization", "accept", "origin", "Cache-Control", "X-Requested-With"}
	config.ExposeHeaders = []string{"Content-Length"}
	config.AllowCredentials = true
	e.Use(cors.New(config))

	err := LoadRouter(e)
	if err != nil {
		return err
	}
	drama.GetDramaService().StartWorker()
	datacollect.GetService().StartScheduler()
	techinfo.GetService().StartScheduler()
	storyjokes.GetService().StartScheduler()
	e.Run(listenAddr())
	return nil
}
