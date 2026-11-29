package drama_seller

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func LoadRouter(e *gin.Engine) error {
	e.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"error_code": 0, "error_msg": "ok", "service": "drama_seller"})
	})
	return nil
}
