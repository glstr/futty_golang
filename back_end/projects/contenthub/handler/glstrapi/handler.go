package glstrapi

import (
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/glstr/futty_golang/back_end/application/snow_world/controller/middleware"
	"github.com/glstr/futty_golang/back_end/infra/context"
	"github.com/glstr/futty_golang/back_end/infra/logger"
	chsvc "github.com/glstr/futty_golang/back_end/projects/contenthub/service/contenthub"
	"github.com/glstr/futty_golang/back_end/projects/contenthub/service/glstr"
)

func Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"error_code": 0, "error_msg": "ok", "service": "glstrworld"})
}

func CatalogList(c *gin.Context) {
	ctx := context.GetContext()
	var res struct {
		middleware.CommonResponse
		Items []chsvc.Item `json:"items"`
	}
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[GlstrCatalogList] ")
	defer done(c, ctx, &res)

	items, err := chsvc.GetCatalogService().List(c.Query("type"), c.Query("q"))
	if err != nil {
		res.ErrorCode, res.ErrorMsg = catalogErr(err)
		return
	}
	res.ErrorCode = 0
	res.ErrorMsg = "success"
	res.Items = items
}

func CatalogDetail(c *gin.Context) {
	ctx := context.GetContext()
	var res struct {
		middleware.CommonResponse
		Item       interface{} `json:"item"`
		ContentURL string      `json:"content_url"`
		PlayURL    string      `json:"play_url,omitempty"`
		LockReason string      `json:"lock_reason,omitempty"`
		Allowed    bool        `json:"allowed"`
	}
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[GlstrCatalogDetail] ")
	defer done(c, ctx, &res)

	view, err := glstr.GetService().CatalogDetailView(optionalUserID(c), c.Query("type"), c.Query("id"), c.Query("unit_id"))
	if err != nil {
		res.ErrorCode, res.ErrorMsg = catalogErr(err)
		return
	}
	res.ErrorCode = 0
	res.ErrorMsg = "success"
	res.Item = view.Item
	res.ContentURL = view.ContentURL
	res.PlayURL = view.PlayURL
	res.LockReason = view.LockReason
	res.Allowed = view.Allowed
}

func DeviceRegister(c *gin.Context) {
	ctx := context.GetContext()
	var req struct {
		Platform    string `json:"platform"`
		AppVer      string `json:"app_ver"`
		Fingerprint string `json:"fingerprint"`
	}
	var res struct {
		middleware.CommonResponse
		DeviceID string `json:"device_id"`
	}
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[GlstrDeviceRegister] ")
	defer done(c, ctx, &res)

	if err := c.ShouldBindJSON(&req); err != nil {
		res.ErrorCode, res.ErrorMsg = http.StatusBadRequest, "参数无效"
		return
	}
	d, err := glstr.GetService().RegisterDevice(req.Platform, req.AppVer, req.Fingerprint)
	if err != nil {
		res.ErrorCode, res.ErrorMsg = mapErr(err)
		return
	}
	res.ErrorCode = 0
	res.ErrorMsg = "success"
	res.DeviceID = d.ID
}

func AuthRegister(c *gin.Context) {
	ctx := context.GetContext()
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
		Nickname string `json:"nickname"`
	}
	var res struct {
		middleware.CommonResponse
		UserID   uint64 `json:"user_id"`
		Username string `json:"username"`
	}
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[GlstrAuthRegister] ")
	defer done(c, ctx, &res)

	if err := c.ShouldBindJSON(&req); err != nil {
		res.ErrorCode, res.ErrorMsg = http.StatusBadRequest, "参数无效"
		return
	}
	u, err := glstr.GetService().Register(req.Username, req.Password, req.Nickname)
	if err != nil {
		res.ErrorCode, res.ErrorMsg = mapErr(err)
		return
	}
	res.ErrorCode = 0
	res.ErrorMsg = "success"
	res.UserID = u.ID
	res.Username = u.Username
}

func AuthLogin(c *gin.Context) {
	ctx := context.GetContext()
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	var res struct {
		middleware.CommonResponse
		Token    string `json:"token"`
		UserID   uint64 `json:"user_id"`
		Username string `json:"username"`
		ExpireAt int64  `json:"expire_at"`
	}
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[GlstrAuthLogin] ")
	defer done(c, ctx, &res)

	if err := c.ShouldBindJSON(&req); err != nil {
		res.ErrorCode, res.ErrorMsg = http.StatusBadRequest, "参数无效"
		return
	}
	token, u, exp, err := glstr.GetService().Login(req.Username, req.Password)
	if err != nil {
		res.ErrorCode, res.ErrorMsg = mapErr(err)
		return
	}
	res.ErrorCode = 0
	res.ErrorMsg = "success"
	res.Token = token
	res.UserID = u.ID
	res.Username = u.Username
	res.ExpireAt = exp
}

func AuthLogout(c *gin.Context) {
	ctx := context.GetContext()
	var res middleware.CommonResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[GlstrAuthLogout] ")
	defer done(c, ctx, &res)
	_ = glstr.GetService().Logout(bearer(c))
	res.ErrorCode = 0
	res.ErrorMsg = "success"
}

func Me(c *gin.Context) {
	ctx := context.GetContext()
	var res struct {
		middleware.CommonResponse
		UserID      uint64 `json:"user_id"`
		Username    string `json:"username"`
		Nickname    string `json:"nickname"`
		AccountType string `json:"account_type"`
		Coins       int    `json:"coins"`
		VIP         bool   `json:"vip"`
		VIPExpireAt int64  `json:"vip_expire_at"`
		DeviceID    string `json:"device_id"`
	}
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[GlstrMe] ")
	defer done(c, ctx, &res)

	u, err := requireUser(c)
	if err != nil {
		res.ErrorCode, res.ErrorMsg = mapErr(err)
		return
	}
	me, err := glstr.GetService().Me(u.ID, c.GetHeader("X-Device-Id"))
	if err != nil {
		res.ErrorCode, res.ErrorMsg = mapErr(err)
		return
	}
	res.ErrorCode = 0
	res.ErrorMsg = "success"
	res.UserID = me.UserID
	res.Username = me.Username
	res.Nickname = me.Nickname
	res.AccountType = me.AccountType
	res.Coins = me.Coins
	res.VIP = me.VIP
	res.VIPExpireAt = me.VIPExpireAt
	res.DeviceID = me.DeviceID
}

func HistoryList(c *gin.Context) {
	ctx := context.GetContext()
	var res struct {
		middleware.CommonResponse
		Items []glstr.History `json:"items"`
	}
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[GlstrHistoryList] ")
	defer done(c, ctx, &res)

	items, err := glstr.GetService().HistoryList(optionalUserID(c), c.GetHeader("X-Device-Id"))
	if err != nil {
		res.ErrorCode, res.ErrorMsg = mapErr(err)
		return
	}
	res.ErrorCode = 0
	res.ErrorMsg = "success"
	res.Items = items
}

func HistoryUpsert(c *gin.Context) {
	ctx := context.GetContext()
	var req struct {
		ContentType string `json:"content_type"`
		ContentID   string `json:"content_id"`
		UnitID      string `json:"unit_id"`
		Title       string `json:"title"`
		Progress    int    `json:"progress"`
	}
	var res middleware.CommonResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[GlstrHistoryUpsert] ")
	defer done(c, ctx, &res)

	if err := c.ShouldBindJSON(&req); err != nil {
		res.ErrorCode, res.ErrorMsg = http.StatusBadRequest, "参数无效"
		return
	}
	err := glstr.GetService().HistoryUpsert(optionalUserID(c), c.GetHeader("X-Device-Id"), glstr.History{
		ContentType: req.ContentType,
		ContentID:   req.ContentID,
		UnitID:      req.UnitID,
		Title:       req.Title,
		Progress:    req.Progress,
	})
	if err != nil {
		res.ErrorCode, res.ErrorMsg = mapErr(err)
		return
	}
	res.ErrorCode = 0
	res.ErrorMsg = "success"
}

func FavoriteList(c *gin.Context) {
	ctx := context.GetContext()
	var res struct {
		middleware.CommonResponse
		Items []glstr.Favorite `json:"items"`
	}
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[GlstrFavoriteList] ")
	defer done(c, ctx, &res)

	u, err := requireUser(c)
	if err != nil {
		res.ErrorCode, res.ErrorMsg = mapErr(err)
		return
	}
	items, err := glstr.GetService().FavoriteList(u.ID)
	if err != nil {
		res.ErrorCode, res.ErrorMsg = mapErr(err)
		return
	}
	res.ErrorCode = 0
	res.ErrorMsg = "success"
	res.Items = items
}

func FavoriteAdd(c *gin.Context) {
	ctx := context.GetContext()
	var req struct {
		ContentType string `json:"content_type"`
		ContentID   string `json:"content_id"`
	}
	var res middleware.CommonResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[GlstrFavoriteAdd] ")
	defer done(c, ctx, &res)

	u, err := requireUser(c)
	if err != nil {
		res.ErrorCode, res.ErrorMsg = mapErr(err)
		return
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		res.ErrorCode, res.ErrorMsg = http.StatusBadRequest, "参数无效"
		return
	}
	if err := glstr.GetService().FavoriteAdd(u.ID, req.ContentType, req.ContentID); err != nil {
		res.ErrorCode, res.ErrorMsg = mapErr(err)
		return
	}
	res.ErrorCode = 0
	res.ErrorMsg = "success"
}

func FavoriteRemove(c *gin.Context) {
	ctx := context.GetContext()
	var req struct {
		ContentType string `json:"content_type"`
		ContentID   string `json:"content_id"`
	}
	var res middleware.CommonResponse
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[GlstrFavoriteRemove] ")
	defer done(c, ctx, &res)

	u, err := requireUser(c)
	if err != nil {
		res.ErrorCode, res.ErrorMsg = mapErr(err)
		return
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		res.ErrorCode, res.ErrorMsg = http.StatusBadRequest, "参数无效"
		return
	}
	if err := glstr.GetService().FavoriteRemove(u.ID, req.ContentType, req.ContentID); err != nil {
		res.ErrorCode, res.ErrorMsg = mapErr(err)
		return
	}
	res.ErrorCode = 0
	res.ErrorMsg = "success"
}

func WalletBalance(c *gin.Context) {
	ctx := context.GetContext()
	var res struct {
		middleware.CommonResponse
		Balance int `json:"balance"`
	}
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[GlstrWalletBalance] ")
	defer done(c, ctx, &res)

	u, err := requireUser(c)
	if err != nil {
		res.ErrorCode, res.ErrorMsg = mapErr(err)
		return
	}
	bal, err := glstr.GetService().WalletBalance(u.ID)
	if err != nil {
		res.ErrorCode, res.ErrorMsg = mapErr(err)
		return
	}
	res.ErrorCode = 0
	res.ErrorMsg = "success"
	res.Balance = bal
}

func WalletLedger(c *gin.Context) {
	ctx := context.GetContext()
	var res struct {
		middleware.CommonResponse
		Items []glstr.Ledger `json:"items"`
	}
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[GlstrWalletLedger] ")
	defer done(c, ctx, &res)

	u, err := requireUser(c)
	if err != nil {
		res.ErrorCode, res.ErrorMsg = mapErr(err)
		return
	}
	items, err := glstr.GetService().WalletLedger(u.ID)
	if err != nil {
		res.ErrorCode, res.ErrorMsg = mapErr(err)
		return
	}
	res.ErrorCode = 0
	res.ErrorMsg = "success"
	res.Items = items
}

func VIPStatus(c *gin.Context) {
	ctx := context.GetContext()
	var res struct {
		middleware.CommonResponse
		VIP      bool  `json:"vip"`
		ExpireAt int64 `json:"expire_at"`
	}
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[GlstrVIPStatus] ")
	defer done(c, ctx, &res)

	u, err := requireUser(c)
	if err != nil {
		res.ErrorCode, res.ErrorMsg = mapErr(err)
		return
	}
	vip, exp, err := glstr.GetService().VIPStatus(u.ID)
	if err != nil {
		res.ErrorCode, res.ErrorMsg = mapErr(err)
		return
	}
	res.ErrorCode = 0
	res.ErrorMsg = "success"
	res.VIP = vip
	res.ExpireAt = exp
}

func UnlockCoin(c *gin.Context) {
	ctx := context.GetContext()
	var req struct {
		UnitID      string `json:"unit_id"`
		ContentType string `json:"content_type"`
		ContentID   string `json:"content_id"`
	}
	var res struct {
		middleware.CommonResponse
		Balance int `json:"balance"`
	}
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[GlstrUnlockCoin] ")
	defer done(c, ctx, &res)

	u, err := requireUser(c)
	if err != nil {
		res.ErrorCode, res.ErrorMsg = mapErr(err)
		return
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		res.ErrorCode, res.ErrorMsg = http.StatusBadRequest, "参数无效"
		return
	}
	bal, err := glstr.GetService().UnlockCoin(u.ID, req.ContentType, req.ContentID, req.UnitID)
	if err != nil {
		res.ErrorCode, res.ErrorMsg = mapErr(err)
		return
	}
	res.ErrorCode = 0
	res.ErrorMsg = "success"
	res.Balance = bal
}

func RemainingPackQuote(c *gin.Context) {
	ctx := context.GetContext()
	var res struct {
		middleware.CommonResponse
		Quote *glstr.RemainingPackQuote `json:"quote"`
	}
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[GlstrRemainingPackQuote] ")
	defer done(c, ctx, &res)
	u, err := requireUser(c)
	if err != nil {
		res.ErrorCode, res.ErrorMsg = mapErr(err)
		return
	}
	q, err := glstr.GetService().RemainingPackQuote(u.ID, c.Query("content_type"), c.Query("content_id"))
	if err != nil {
		res.ErrorCode, res.ErrorMsg = mapErr(err)
		return
	}
	res.ErrorCode = 0
	res.ErrorMsg = "success"
	res.Quote = q
}

func UnlockRemainingPack(c *gin.Context) {
	ctx := context.GetContext()
	var req struct {
		ContentType string `json:"content_type"`
		ContentID   string `json:"content_id"`
	}
	var res struct {
		middleware.CommonResponse
		Balance  int `json:"balance"`
		Charged  int `json:"charged"`
		Unlocked int `json:"unlocked"`
	}
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[GlstrUnlockRemainingPack] ")
	defer done(c, ctx, &res)
	u, err := requireUser(c)
	if err != nil {
		res.ErrorCode, res.ErrorMsg = mapErr(err)
		return
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		res.ErrorCode, res.ErrorMsg = http.StatusBadRequest, "参数无效"
		return
	}
	bal, charged, n, err := glstr.GetService().UnlockRemainingPack(u.ID, req.ContentType, req.ContentID)
	if err != nil {
		res.ErrorCode, res.ErrorMsg = mapErr(err)
		res.Balance = bal
		return
	}
	res.ErrorCode = 0
	res.ErrorMsg = "success"
	res.Balance = bal
	res.Charged = charged
	res.Unlocked = n
}

func PlayTicket(c *gin.Context) {
	ctx := context.GetContext()
	var req struct {
		Type      string `json:"type"`
		ContentID string `json:"content_id"`
		UnitID    string `json:"unit_id"`
	}
	var res struct {
		middleware.CommonResponse
		Allowed   bool   `json:"allowed"`
		PlayURL   string `json:"play_url,omitempty"`
		Reason    string `json:"reason,omitempty"`
		CoinPrice int    `json:"coin_price,omitempty"`
		Access    string `json:"access,omitempty"`
	}
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[GlstrPlayTicket] ")
	defer done(c, ctx, &res)

	if err := c.ShouldBindJSON(&req); err != nil {
		res.ErrorCode, res.ErrorMsg = http.StatusBadRequest, "参数无效"
		return
	}
	t, err := glstr.GetService().PlayTicket(optionalUserID(c), req.Type, req.ContentID, req.UnitID)
	if err != nil {
		res.ErrorCode, res.ErrorMsg = mapErr(err)
		return
	}
	res.Allowed = t.Allowed
	res.PlayURL = t.PlayURL
	res.Reason = t.Reason
	res.CoinPrice = t.CoinPrice
	res.Access = t.Access
	if t.Allowed {
		res.ErrorCode = 0
		res.ErrorMsg = "success"
	} else {
		res.ErrorCode = http.StatusPaymentRequired
		res.ErrorMsg = t.Reason
	}
}

func PaywallList(c *gin.Context) {
	ctx := context.GetContext()
	var res struct {
		middleware.CommonResponse
		Items []glstr.Sku `json:"items"`
	}
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[GlstrPaywallList] ")
	defer done(c, ctx, &res)
	res.ErrorCode = 0
	res.ErrorMsg = "success"
	res.Items = glstr.GetService().PaywallFor(optionalUserID(c))
}

func CampaignList(c *gin.Context) {
	ctx := context.GetContext()
	var res struct {
		middleware.CommonResponse
		Items []glstr.Campaign `json:"items"`
	}
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[GlstrCampaignList] ")
	defer done(c, ctx, &res)
	res.ErrorCode = 0
	res.ErrorMsg = "success"
	res.Items = glstr.GetService().CampaignList()
}

func PayCheckout(c *gin.Context) {
	ctx := context.GetContext()
	var req struct {
		SkuID string `json:"sku_id"`
	}
	var res struct {
		middleware.CommonResponse
		OrderID     string `json:"order_id"`
		CheckoutURL string `json:"checkout_url"`
		Mock        bool   `json:"mock"`
	}
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[GlstrPayCheckout] ")
	defer done(c, ctx, &res)

	u, err := requireUser(c)
	if err != nil {
		res.ErrorCode, res.ErrorMsg = mapErr(err)
		return
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		res.ErrorCode, res.ErrorMsg = http.StatusBadRequest, "参数无效"
		return
	}
	o, url, mock, err := glstr.GetService().Checkout(u.ID, req.SkuID)
	if err != nil {
		res.ErrorCode, res.ErrorMsg = mapErr(err)
		return
	}
	res.ErrorCode = 0
	res.ErrorMsg = "success"
	res.OrderID = o.ID
	res.CheckoutURL = url
	res.Mock = mock
}

func PayConfirmMock(c *gin.Context) {
	ctx := context.GetContext()
	var req struct {
		OrderID string `json:"order_id"`
	}
	var res struct {
		middleware.CommonResponse
		OK bool `json:"ok"`
	}
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[GlstrPayConfirmMock] ")
	defer done(c, ctx, &res)

	u, err := requireUser(c)
	if err != nil {
		res.ErrorCode, res.ErrorMsg = mapErr(err)
		return
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		res.ErrorCode, res.ErrorMsg = http.StatusBadRequest, "参数无效"
		return
	}
	if err := glstr.GetService().ConfirmMock(u.ID, req.OrderID); err != nil {
		res.ErrorCode, res.ErrorMsg = mapErr(err)
		return
	}
	res.ErrorCode = 0
	res.ErrorMsg = "success"
	res.OK = true
}

func RewardHome(c *gin.Context) {
	ctx := context.GetContext()
	var res struct {
		middleware.CommonResponse
		CheckedInToday bool                   `json:"checked_in_today"`
		CheckinReward  int                    `json:"checkin_reward"`
		Streak         int                    `json:"streak"`
		Schedule       []int                  `json:"schedule"`
		Tasks          []glstr.RewardTaskView `json:"tasks"`
		Balance        int                    `json:"balance"`
		AdUnlockLeft   int                    `json:"ad_unlock_left"`
		AdCoinLeft     int                    `json:"ad_coin_left"`
		PushClaimed    bool                   `json:"push_claimed"`
	}
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[GlstrRewardHome] ")
	defer done(c, ctx, &res)

	u, err := requireUser(c)
	if err != nil {
		res.ErrorCode, res.ErrorMsg = mapErr(err)
		return
	}
	home, err := glstr.GetService().RewardHome(u.ID)
	if err != nil {
		res.ErrorCode, res.ErrorMsg = mapErr(err)
		return
	}
	res.ErrorCode = 0
	res.ErrorMsg = "success"
	res.CheckedInToday = home.CheckedInToday
	res.CheckinReward = home.CheckinReward
	res.Streak = home.Streak
	res.Schedule = home.Schedule
	res.Tasks = home.Tasks
	res.Balance = home.Balance
	res.AdUnlockLeft = home.AdUnlockLeft
	res.AdCoinLeft = home.AdCoinLeft
	res.PushClaimed = home.PushClaimed
}

func RewardCheckin(c *gin.Context) {
	ctx := context.GetContext()
	var res struct {
		middleware.CommonResponse
		Balance int `json:"balance"`
		Reward  int `json:"reward"`
	}
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[GlstrRewardCheckin] ")
	defer done(c, ctx, &res)

	u, err := requireUser(c)
	if err != nil {
		res.ErrorCode, res.ErrorMsg = mapErr(err)
		return
	}
	bal, reward, err := glstr.GetService().Checkin(u.ID)
	if err != nil {
		res.ErrorCode, res.ErrorMsg = mapErr(err)
		return
	}
	res.ErrorCode = 0
	res.ErrorMsg = "success"
	res.Balance = bal
	res.Reward = reward
}

func RewardClaim(c *gin.Context) {
	ctx := context.GetContext()
	var req struct {
		TaskCode string `json:"task_code"`
	}
	var res struct {
		middleware.CommonResponse
		Balance int `json:"balance"`
		Reward  int `json:"reward"`
	}
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[GlstrRewardClaim] ")
	defer done(c, ctx, &res)

	u, err := requireUser(c)
	if err != nil {
		res.ErrorCode, res.ErrorMsg = mapErr(err)
		return
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		res.ErrorCode, res.ErrorMsg = http.StatusBadRequest, "参数无效"
		return
	}
	bal, reward, err := glstr.GetService().ClaimTask(u.ID, req.TaskCode)
	if err != nil {
		res.ErrorCode, res.ErrorMsg = mapErr(err)
		return
	}
	res.ErrorCode = 0
	res.ErrorMsg = "success"
	res.Balance = bal
	res.Reward = reward
}

func done(c *gin.Context, ctx *context.Context, body any) {
	logger.Notice("%s", ctx.LogBuffer.String())
	c.JSON(http.StatusOK, body)
	context.PutContext(ctx)
}

func bearer(c *gin.Context) string {
	h := c.GetHeader("Authorization")
	if len(h) > 7 && strings.EqualFold(h[:7], "bearer ") {
		return strings.TrimSpace(h[7:])
	}
	return ""
}

func requireUser(c *gin.Context) (*glstr.User, error) {
	return glstr.GetService().UserByToken(bearer(c))
}

func optionalUserID(c *gin.Context) uint64 {
	u, err := glstr.GetService().UserByToken(bearer(c))
	if err != nil || u == nil {
		return 0
	}
	return u.ID
}

func catalogErr(err error) (int32, string) {
	switch {
	case errors.Is(err, chsvc.ErrParamInvalid):
		return http.StatusBadRequest, "type/id 参数无效"
	case errors.Is(err, chsvc.ErrBadType):
		return http.StatusBadRequest, "内容类型不匹配"
	case errors.Is(err, chsvc.ErrNotFound):
		return http.StatusNotFound, "内容不存在"
	default:
		return http.StatusInternalServerError, err.Error()
	}
}

func RewardAdUnlock(c *gin.Context) {
	ctx := context.GetContext()
	var req struct {
		ContentType string `json:"content_type"`
		ContentID   string `json:"content_id"`
		UnitID      string `json:"unit_id"`
	}
	var res struct {
		middleware.CommonResponse
		Left int `json:"left"`
	}
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[GlstrRewardAdUnlock] ")
	defer done(c, ctx, &res)
	u, err := requireUser(c)
	if err != nil {
		res.ErrorCode, res.ErrorMsg = mapErr(err)
		return
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		res.ErrorCode, res.ErrorMsg = http.StatusBadRequest, "参数无效"
		return
	}
	left, err := glstr.GetService().AdUnlock(u.ID, req.ContentType, req.ContentID, req.UnitID)
	if err != nil {
		res.ErrorCode, res.ErrorMsg = mapErr(err)
		return
	}
	res.ErrorCode = 0
	res.ErrorMsg = "success"
	res.Left = left
}

func RewardAdCoins(c *gin.Context) {
	ctx := context.GetContext()
	var res struct {
		middleware.CommonResponse
		Balance int `json:"balance"`
		Reward  int `json:"reward"`
		Left    int `json:"left"`
	}
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[GlstrRewardAdCoins] ")
	defer done(c, ctx, &res)
	u, err := requireUser(c)
	if err != nil {
		res.ErrorCode, res.ErrorMsg = mapErr(err)
		return
	}
	bal, reward, left, err := glstr.GetService().AdCoin(u.ID)
	if err != nil {
		res.ErrorCode, res.ErrorMsg = mapErr(err)
		res.Balance = bal
		res.Left = left
		return
	}
	res.ErrorCode = 0
	res.ErrorMsg = "success"
	res.Balance = bal
	res.Reward = reward
	res.Left = left
}

func RewardShare(c *gin.Context) {
	ctx := context.GetContext()
	var res struct {
		middleware.CommonResponse
		Balance int `json:"balance"`
		Reward  int `json:"reward"`
	}
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[GlstrRewardShare] ")
	defer done(c, ctx, &res)
	u, err := requireUser(c)
	if err != nil {
		res.ErrorCode, res.ErrorMsg = mapErr(err)
		return
	}
	bal, reward, err := glstr.GetService().ShareReward(u.ID)
	if err != nil {
		res.ErrorCode, res.ErrorMsg = mapErr(err)
		res.Balance = bal
		return
	}
	res.ErrorCode = 0
	res.ErrorMsg = "success"
	res.Balance = bal
	res.Reward = reward
}

func RewardPush(c *gin.Context) {
	ctx := context.GetContext()
	var res struct {
		middleware.CommonResponse
		Balance int `json:"balance"`
		Reward  int `json:"reward"`
	}
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[GlstrRewardPush] ")
	defer done(c, ctx, &res)
	u, err := requireUser(c)
	if err != nil {
		res.ErrorCode, res.ErrorMsg = mapErr(err)
		return
	}
	bal, reward, err := glstr.GetService().PushReward(u.ID)
	if err != nil {
		res.ErrorCode, res.ErrorMsg = mapErr(err)
		res.Balance = bal
		return
	}
	res.ErrorCode = 0
	res.ErrorMsg = "success"
	res.Balance = bal
	res.Reward = reward
}

func AuthGuest(c *gin.Context) {
	ctx := context.GetContext()
	var req struct {
		DeviceID string `json:"device_id"`
		Platform string `json:"platform"`
		Channel  string `json:"channel"`
	}
	var res struct {
		middleware.CommonResponse
		Token       string `json:"token"`
		UserID      uint64 `json:"user_id"`
		AccountType string `json:"account_type"`
		ExpireAt    int64  `json:"expire_at"`
	}
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[GlstrAuthGuest] ")
	defer done(c, ctx, &res)
	if err := c.ShouldBindJSON(&req); err != nil {
		res.ErrorCode, res.ErrorMsg = http.StatusBadRequest, "参数无效"
		return
	}
	if req.DeviceID == "" {
		req.DeviceID = c.GetHeader("X-Device-Id")
	}
	token, u, exp, err := glstr.GetService().IssueGuest(req.DeviceID, req.Platform, req.Channel)
	if err != nil {
		res.ErrorCode, res.ErrorMsg = mapErr(err)
		return
	}
	res.ErrorCode = 0
	res.ErrorMsg = "success"
	res.Token = token
	res.UserID = u.ID
	res.AccountType = u.AccountType
	res.ExpireAt = exp
}

func AuthOAuthMock(c *gin.Context) {
	ctx := context.GetContext()
	var req struct {
		Provider     string `json:"provider"`
		MockIDToken  string `json:"mock_id_token"`
		Platform     string `json:"platform"`
		Channel      string `json:"channel"`
	}
	var res struct {
		middleware.CommonResponse
		Token       string `json:"token"`
		UserID      uint64 `json:"user_id"`
		Nickname    string `json:"nickname"`
		AccountType string `json:"account_type"`
		ExpireAt    int64  `json:"expire_at"`
	}
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[GlstrAuthOAuthMock] ")
	defer done(c, ctx, &res)
	if err := c.ShouldBindJSON(&req); err != nil {
		res.ErrorCode, res.ErrorMsg = http.StatusBadRequest, "参数无效"
		return
	}
	token, u, exp, err := glstr.GetService().OAuthMock(
		req.Provider, req.MockIDToken, bearer(c), c.GetHeader("X-Device-Id"), req.Platform, req.Channel,
	)
	if err != nil {
		res.ErrorCode, res.ErrorMsg = mapErr(err)
		return
	}
	res.ErrorCode = 0
	res.ErrorMsg = "success"
	res.Token = token
	res.UserID = u.ID
	res.Nickname = u.Nickname
	res.AccountType = u.AccountType
	res.ExpireAt = exp
}

func Search(c *gin.Context) {
	ctx := context.GetContext()
	var res struct {
		middleware.CommonResponse
		Items []glstr.SearchHit `json:"items"`
	}
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[GlstrSearch] ")
	defer done(c, ctx, &res)
	items, err := glstr.GetService().Search(c.Query("q"))
	if err != nil {
		res.ErrorCode, res.ErrorMsg = catalogErr(err)
		return
	}
	res.ErrorCode = 0
	res.ErrorMsg = "success"
	res.Items = items
}

func ConfigHome(c *gin.Context) {
	ctx := context.GetContext()
	var res struct {
		middleware.CommonResponse
		Modules []glstr.HomeModule `json:"modules"`
	}
	res.RequestId = ctx.Logid
	defer done(c, ctx, &res)
	res.ErrorCode = 0
	res.ErrorMsg = "success"
	res.Modules = glstr.GetService().GetHomeLayout()
}

func ConfigTabs(c *gin.Context) {
	ctx := context.GetContext()
	var res struct {
		middleware.CommonResponse
		Tabs []glstr.TabConfig `json:"tabs"`
	}
	res.RequestId = ctx.Logid
	defer done(c, ctx, &res)
	res.ErrorCode = 0
	res.ErrorMsg = "success"
	res.Tabs = glstr.GetService().GetTabs()
}

func OpsSaveHome(c *gin.Context) {
	ctx := context.GetContext()
	var req struct {
		Modules []glstr.HomeModule `json:"modules"`
	}
	var res middleware.CommonResponse
	res.RequestId = ctx.Logid
	defer done(c, ctx, &res)
	if err := c.ShouldBindJSON(&req); err != nil {
		res.ErrorCode, res.ErrorMsg = http.StatusBadRequest, "参数无效"
		return
	}
	if err := glstr.GetService().SaveHomeLayout(req.Modules); err != nil {
		res.ErrorCode, res.ErrorMsg = mapErr(err)
		return
	}
	res.ErrorCode = 0
	res.ErrorMsg = "success"
}

func OpsSaveTabs(c *gin.Context) {
	ctx := context.GetContext()
	var req struct {
		Tabs []glstr.TabConfig `json:"tabs"`
	}
	var res middleware.CommonResponse
	res.RequestId = ctx.Logid
	defer done(c, ctx, &res)
	if err := c.ShouldBindJSON(&req); err != nil {
		res.ErrorCode, res.ErrorMsg = http.StatusBadRequest, "参数无效"
		return
	}
	if err := glstr.GetService().SaveTabs(req.Tabs); err != nil {
		res.ErrorCode, res.ErrorMsg = mapErr(err)
		return
	}
	res.ErrorCode = 0
	res.ErrorMsg = "success"
}

func OpsGetSKU(c *gin.Context) {
	ctx := context.GetContext()
	var res struct {
		middleware.CommonResponse
		Items []glstr.Sku `json:"items"`
	}
	res.RequestId = ctx.Logid
	defer done(c, ctx, &res)
	res.ErrorCode = 0
	res.ErrorMsg = "success"
	res.Items = glstr.GetService().GetSKUs()
}

func OpsSaveSKU(c *gin.Context) {
	ctx := context.GetContext()
	var req struct {
		Items []glstr.Sku `json:"items"`
	}
	var res middleware.CommonResponse
	res.RequestId = ctx.Logid
	defer done(c, ctx, &res)
	if err := c.ShouldBindJSON(&req); err != nil {
		res.ErrorCode, res.ErrorMsg = http.StatusBadRequest, "参数无效"
		return
	}
	if err := glstr.GetService().SaveSKUs(req.Items); err != nil {
		res.ErrorCode, res.ErrorMsg = mapErr(err)
		return
	}
	res.ErrorCode = 0
	res.ErrorMsg = "success"
}

func OpsGetCampaigns(c *gin.Context) {
	ctx := context.GetContext()
	var res struct {
		middleware.CommonResponse
		Items []glstr.CampaignConfig `json:"items"`
	}
	res.RequestId = ctx.Logid
	defer done(c, ctx, &res)
	res.ErrorCode = 0
	res.ErrorMsg = "success"
	res.Items = glstr.GetService().GetCampaignConfigs()
}

func OpsSaveCampaigns(c *gin.Context) {
	ctx := context.GetContext()
	var req struct {
		Items []glstr.CampaignConfig `json:"items"`
	}
	var res middleware.CommonResponse
	res.RequestId = ctx.Logid
	defer done(c, ctx, &res)
	if err := c.ShouldBindJSON(&req); err != nil {
		res.ErrorCode, res.ErrorMsg = http.StatusBadRequest, "参数无效"
		return
	}
	if err := glstr.GetService().SaveCampaignConfigs(req.Items); err != nil {
		res.ErrorCode, res.ErrorMsg = mapErr(err)
		return
	}
	res.ErrorCode = 0
	res.ErrorMsg = "success"
}

func OpsGetTasks(c *gin.Context) {
	ctx := context.GetContext()
	var res struct {
		middleware.CommonResponse
		Items []glstr.TaskDef `json:"items"`
	}
	res.RequestId = ctx.Logid
	defer done(c, ctx, &res)
	res.ErrorCode = 0
	res.ErrorMsg = "success"
	res.Items = glstr.GetService().GetTaskDefs()
}

func OpsSaveTasks(c *gin.Context) {
	ctx := context.GetContext()
	var req struct {
		Items []glstr.TaskDef `json:"items"`
	}
	var res middleware.CommonResponse
	res.RequestId = ctx.Logid
	defer done(c, ctx, &res)
	if err := c.ShouldBindJSON(&req); err != nil {
		res.ErrorCode, res.ErrorMsg = http.StatusBadRequest, "参数无效"
		return
	}
	if err := glstr.GetService().SaveTaskDefs(req.Items); err != nil {
		res.ErrorCode, res.ErrorMsg = mapErr(err)
		return
	}
	res.ErrorCode = 0
	res.ErrorMsg = "success"
}

func OpsUsers(c *gin.Context) {
	ctx := context.GetContext()
	var res struct {
		middleware.CommonResponse
		Items []glstr.UserView `json:"items"`
	}
	res.RequestId = ctx.Logid
	defer done(c, ctx, &res)
	f := glstr.UserFilter{
		Channel: c.Query("channel"), Platform: c.Query("platform"), AccountType: c.Query("account_type"),
	}
	if v := c.Query("is_vip"); v == "true" || v == "1" {
		b := true
		f.IsVIP = &b
	} else if v == "false" || v == "0" {
		b := false
		f.IsVIP = &b
	}
	if v := c.Query("coin_min"); v != "" {
		var n int
		if _, err := fmt.Sscanf(v, "%d", &n); err == nil {
			f.CoinMin = &n
		}
	}
	if v := c.Query("coin_max"); v != "" {
		var n int
		if _, err := fmt.Sscanf(v, "%d", &n); err == nil {
			f.CoinMax = &n
		}
	}
	if v := c.Query("active_within_days"); v != "" {
		var n int
		if _, err := fmt.Sscanf(v, "%d", &n); err == nil {
			f.ActiveWithinDays = &n
		}
	}
	res.ErrorCode = 0
	res.ErrorMsg = "success"
	res.Items = glstr.GetService().FilterUsers(f)
}

func mapErr(err error) (int32, string) {
	switch {
	case errors.Is(err, glstr.ErrParamInvalid):
		return http.StatusBadRequest, "参数无效"
	case errors.Is(err, glstr.ErrUnauthorized), errors.Is(err, glstr.ErrNeedLogin):
		return http.StatusUnauthorized, "请先登录"
	case errors.Is(err, glstr.ErrForbidden):
		return http.StatusForbidden, "无权限"
	case errors.Is(err, glstr.ErrNotFound):
		return http.StatusNotFound, "资源不存在"
	case errors.Is(err, glstr.ErrConflict), errors.Is(err, glstr.ErrUserExists):
		return http.StatusConflict, "已存在"
	case errors.Is(err, glstr.ErrInsufficient):
		return http.StatusPaymentRequired, "金币不足"
	case errors.Is(err, glstr.ErrAlreadyDone):
		return http.StatusConflict, "已完成"
	case errors.Is(err, glstr.ErrDailyLimit):
		return http.StatusTooManyRequests, "今日次数已用完"
	case errors.Is(err, glstr.ErrWrongPassword):
		return http.StatusUnauthorized, "用户名或密码错误"
	default:
		return http.StatusInternalServerError, err.Error()
	}
}
