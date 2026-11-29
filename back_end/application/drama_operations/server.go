package drama_operations

import (
	"os"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func listenAddr() string {
	if v := os.Getenv("DRAMA_OPERATIONS_LISTEN_ADDR"); v != "" {
		return v
	}
	return "0.0.0.0:8886"
}

func Start() error {
	e := gin.Default()
	cfg := cors.DefaultConfig()
	cfg.AllowOriginFunc = func(origin string) bool { return origin != "" }
	cfg.AllowMethods = []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"}
	cfg.AllowHeaders = []string{"Origin", "Content-Type", "Accept", "Authorization", "X-Device-Id"}
	cfg.AllowCredentials = true
	e.Use(cors.New(cfg))

	if err := LoadRouter(e); err != nil {
		return err
	}
	return e.Run(listenAddr())
}
