package drama_walker

import (
	"github.com/gin-gonic/gin"
	content "github.com/glstr/futty_golang/back_end/projects/drama_walker/content/handler"
	growth "github.com/glstr/futty_golang/back_end/projects/drama_walker/growth/handler"
	userauth "github.com/glstr/futty_golang/back_end/projects/drama_walker/handler/user"
	monetize "github.com/glstr/futty_golang/back_end/projects/drama_walker/monetize/handler"
	user "github.com/glstr/futty_golang/back_end/projects/drama_walker/user/handler"
)

func LoadRouter(e *gin.Engine) error {
	g := e.Group("/drama_walker")

	g.GET("/health", content.Health)
	g.GET("/catalog/list", content.List)
	g.GET("/catalog/detail", content.Detail)
	g.GET("/search", content.Search)
	g.GET("/config/home", content.ConfigHome)
	g.GET("/config/tabs", content.ConfigTabs)
	g.POST("/play/ticket", content.PlayTicket)

	g.POST("/device/register", userauth.RegisterDevice)
	g.POST("/auth/guest", userauth.GuestLogin)
	g.POST("/auth/register", user.AuthRegister)
	g.POST("/auth/login", user.AuthLogin)
	g.POST("/auth/oauth/mock", user.AuthOAuthMock)
	g.POST("/auth/oauth/google", userauth.OAuthGoogle)
	g.POST("/auth/oauth/meta", userauth.OAuthMeta)
	g.POST("/auth/refresh", userauth.Refresh)
	g.POST("/auth/logout", user.AuthLogout)
	g.GET("/me", userauth.Me)
	g.POST("/profile/update", userauth.ProfileUpdate)
	g.POST("/profile/avatar", userauth.ProfileAvatar)
	g.GET("/profile/avatar_file/:name", userauth.ProfileAvatarFile)
	g.POST("/settings/notify", userauth.SettingsNotify)
	g.GET("/history/list", user.HistoryList)
	g.POST("/history/upsert", user.HistoryUpsert)
	g.GET("/favorite/list", user.FavoriteList)
	g.POST("/favorite/add", user.FavoriteAdd)
	g.POST("/favorite/remove", user.FavoriteRemove)

	g.GET("/wallet/balance", monetize.WalletBalance)
	g.GET("/wallet/ledger", monetize.WalletLedger)
	g.GET("/vip/status", monetize.VIPStatus)
	g.POST("/unlock/coin", monetize.UnlockCoin)
	g.GET("/unlock/remaining_quote", monetize.RemainingPackQuote)
	g.POST("/unlock/remaining_pack", monetize.UnlockRemainingPack)
	g.GET("/paywall/list", monetize.PaywallList)
	g.GET("/campaign/list", monetize.CampaignList)
	g.POST("/pay/checkout", monetize.PayCheckout)
	g.POST("/pay/confirm_mock", monetize.PayConfirmMock)

	g.GET("/reward/home", growth.RewardHome)
	g.POST("/reward/checkin", growth.RewardCheckin)
	g.POST("/reward/task/claim", growth.RewardClaim)
	g.POST("/reward/ad/unlock", growth.RewardAdUnlock)
	g.POST("/reward/ad/coins", growth.RewardAdCoins)
	g.POST("/reward/share", growth.RewardShare)
	g.POST("/reward/push", growth.RewardPush)
	g.POST("/recommend/feed", growth.Feed)
	g.POST("/recommend/event", growth.Record)

	e.GET("/health", content.Health)
	return nil
}
