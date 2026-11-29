package contenthub

import (
	"github.com/gin-gonic/gin"
	"github.com/glstr/futty_golang/back_end/projects/contenthub/handler/catalog"
	"github.com/glstr/futty_golang/back_end/projects/contenthub/handler/glstrapi"
)

func LoadRouter(e *gin.Engine) error {
	// 兼容旧 Content Hub 前缀
	g := e.Group("/content")
	g.GET("/health", catalog.Health)
	g.GET("/catalog/list", catalog.List)
	g.GET("/catalog/detail", catalog.Detail)

	// GlstrWorld API（RD011）
	gw := e.Group("/glstr")
	gw.GET("/health", glstrapi.Health)
	gw.GET("/catalog/list", glstrapi.CatalogList)
	gw.GET("/catalog/detail", glstrapi.CatalogDetail)

	gw.POST("/device/register", glstrapi.DeviceRegister)
	gw.POST("/auth/guest", glstrapi.AuthGuest)
	gw.POST("/auth/register", glstrapi.AuthRegister)
	gw.POST("/auth/login", glstrapi.AuthLogin)
	gw.POST("/auth/oauth/mock", glstrapi.AuthOAuthMock)
	gw.POST("/auth/logout", glstrapi.AuthLogout)
	gw.GET("/me", glstrapi.Me)
	gw.GET("/search", glstrapi.Search)
	gw.GET("/config/home", glstrapi.ConfigHome)
	gw.GET("/config/tabs", glstrapi.ConfigTabs)
	gw.PUT("/ops/config/home", glstrapi.OpsSaveHome)
	gw.PUT("/ops/config/tabs", glstrapi.OpsSaveTabs)
	gw.GET("/ops/sku", glstrapi.OpsGetSKU)
	gw.PUT("/ops/sku", glstrapi.OpsSaveSKU)
	gw.GET("/ops/campaigns", glstrapi.OpsGetCampaigns)
	gw.PUT("/ops/campaigns", glstrapi.OpsSaveCampaigns)
	gw.GET("/ops/tasks", glstrapi.OpsGetTasks)
	gw.PUT("/ops/tasks", glstrapi.OpsSaveTasks)
	gw.GET("/ops/users", glstrapi.OpsUsers)

	gw.GET("/history/list", glstrapi.HistoryList)
	gw.POST("/history/upsert", glstrapi.HistoryUpsert)
	gw.GET("/favorite/list", glstrapi.FavoriteList)
	gw.POST("/favorite/add", glstrapi.FavoriteAdd)
	gw.POST("/favorite/remove", glstrapi.FavoriteRemove)

	gw.GET("/wallet/balance", glstrapi.WalletBalance)
	gw.GET("/wallet/ledger", glstrapi.WalletLedger)
	gw.GET("/vip/status", glstrapi.VIPStatus)
	gw.POST("/unlock/coin", glstrapi.UnlockCoin)
	gw.GET("/unlock/remaining_quote", glstrapi.RemainingPackQuote)
	gw.POST("/unlock/remaining_pack", glstrapi.UnlockRemainingPack)
	gw.POST("/play/ticket", glstrapi.PlayTicket)

	gw.GET("/paywall/list", glstrapi.PaywallList)
	gw.GET("/campaign/list", glstrapi.CampaignList)
	gw.POST("/pay/checkout", glstrapi.PayCheckout)
	gw.POST("/pay/confirm_mock", glstrapi.PayConfirmMock)

	gw.GET("/reward/home", glstrapi.RewardHome)
	gw.POST("/reward/checkin", glstrapi.RewardCheckin)
	gw.POST("/reward/task/claim", glstrapi.RewardClaim)
	gw.POST("/reward/ad/unlock", glstrapi.RewardAdUnlock)
	gw.POST("/reward/ad/coins", glstrapi.RewardAdCoins)
	gw.POST("/reward/share", glstrapi.RewardShare)
	gw.POST("/reward/push", glstrapi.RewardPush)

	return nil
}
