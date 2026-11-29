package drama_operations

import (
	"github.com/gin-gonic/gin"
	"github.com/glstr/futty_golang/back_end/application/snow_world/controller/middleware"
	had "github.com/glstr/futty_golang/back_end/projects/drama_operations/handler/ad"
	hpage "github.com/glstr/futty_golang/back_end/projects/drama_operations/handler/page"
	hcontent "github.com/glstr/futty_golang/back_end/projects/drama_walker/handler/content"
	hportrait "github.com/glstr/futty_golang/back_end/projects/drama_operations/handler/portrait"
	hproduct "github.com/glstr/futty_golang/back_end/projects/drama_operations/handler/product"
	hgrowth "github.com/glstr/futty_golang/back_end/projects/drama_walker/handler/growth"
)

func LoadRouter(e *gin.Engine) error {
	e.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"error_code": 0, "error_msg": "ok", "service": "drama_operations"})
	})

	ops := e.Group("/ops")
	ops.GET("/config/home", hcontent.ConfigHome)
	ops.GET("/config/tabs", hcontent.ConfigTabs)
	ops.PUT("/config/home", hpage.OpsSaveHome)
	ops.PUT("/config/tabs", hpage.OpsSaveTabs)
	ops.GET("/sku", hpage.OpsGetSKU)
	ops.PUT("/sku", hpage.OpsSaveSKU)
	ops.GET("/campaigns", hpage.OpsGetCampaigns)
	ops.PUT("/campaigns", hpage.OpsSaveCampaigns)
	ops.GET("/tasks", hpage.OpsGetTasks)
	ops.PUT("/tasks", hpage.OpsSaveTasks)
	ops.GET("/users", hpage.OpsUsers)

	open := e.Group("/ops", middleware.OptionalLogin)
	open.GET("/ad/account/list", had.NetworkList)
	open.POST("/ad/account/save", had.AccountSave)
	open.POST("/ad/account/delete", had.AccountDelete)
	open.POST("/ad/revenue/sync", had.RevenueSync)
	open.POST("/ad/revenue/sample", had.RevenueSample)
	open.GET("/ad/revenue/summary", had.RevenueSummary)

	open.GET("/product/list", hproduct.ProductList)
	open.POST("/product/create", hproduct.ProductCreate)
	open.POST("/product/update", hproduct.ProductUpdate)
	open.POST("/product/delete", hproduct.ProductDelete)
	open.POST("/product/paywall", hproduct.ProductPaywall)
	open.GET("/stripe/callback/list", hproduct.StripeCallbackList)

	open.GET("/portrait/users", hportrait.Users)
	open.GET("/portrait/user", hportrait.User)
	open.POST("/portrait/event", hportrait.Event)
	open.POST("/portrait/tag", hportrait.Tag)
	open.GET("/portrait/segments", hportrait.Segments)
	open.POST("/portrait/segment/save", hportrait.SaveSegment)
	open.POST("/portrait/segment/delete", hportrait.DeleteSegment)
	open.GET("/portrait/segment", hportrait.Segment)
	open.POST("/portrait/reset", hportrait.Reset)

	open.GET("/recommend/users", hgrowth.Users)
	open.GET("/recommend/items", hgrowth.Items)
	open.POST("/recommend/item/save", hgrowth.SaveItem)
	open.POST("/recommend/item/status", hgrowth.SetStatus)
	open.POST("/recommend/feed", hgrowth.Feed)
	open.POST("/recommend/event", hgrowth.Record)
	open.GET("/recommend/profile", hgrowth.Profile)
	open.GET("/recommend/activity", hgrowth.Activity)
	open.GET("/recommend/weights", hgrowth.GetWeights)
	open.POST("/recommend/weights", hgrowth.SetWeights)
	open.GET("/recommend/pins", hgrowth.Pins)
	open.POST("/recommend/pin", hgrowth.SetPin)
	open.GET("/recommend/blacklist", hgrowth.Blacklist)
	open.POST("/recommend/blacklist", hgrowth.SetBlack)
	open.GET("/recommend/metrics", hgrowth.Metrics)
	open.GET("/recommend/replay", hgrowth.Replay)
	open.POST("/recommend/reset", hgrowth.Reset)

	e.GET("/ops/paywall/list", hproduct.PaywallList)
	e.GET("/ops/pay/providers", hproduct.PayProviders)
	e.POST("/ops/pay/checkout", hproduct.PayCheckout)
	e.POST("/ops/pay/confirm_mock", hproduct.PayConfirmMock)
	e.GET("/ops/pay/order", hproduct.PayOrder)
	e.POST("/ops/stripe/webhook", hproduct.StripeWebhook)
	e.POST("/ops/paypal/webhook", hproduct.PayPalWebhook)
	e.POST("/ops/apple/webhook", hproduct.AppleWebhook)
	e.POST("/ops/google/webhook", hproduct.GoogleWebhook)

	return nil
}
