package growth

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/glstr/futty_golang/back_end/application/snow_world/controller/middleware"
	"github.com/glstr/futty_golang/back_end/infra/context"
	"github.com/glstr/futty_golang/back_end/infra/logger"
	svc "github.com/glstr/futty_golang/back_end/projects/drama_walker/growth/service"
	usersvc "github.com/glstr/futty_golang/back_end/projects/drama_walker/user/service"
)

func RewardHome(c *gin.Context) {
	ctx := context.GetContext()
	var res struct {
		middleware.CommonResponse
		CheckedInToday bool                 `json:"checked_in_today"`
		CheckinReward  int                  `json:"checkin_reward"`
		Streak         int                  `json:"streak"`
		Schedule       []int                `json:"schedule"`
		Tasks          []svc.RewardTaskView `json:"tasks"`
		Balance        int                  `json:"balance"`
		AdUnlockLeft   int                  `json:"ad_unlock_left"`
		AdCoinLeft     int                  `json:"ad_coin_left"`
		PushClaimed    bool                 `json:"push_claimed"`
	}
	res.RequestId = ctx.Logid
	ctx.LogBuffer.WriteLog("method[GlstrRewardHome] ")
	defer done(c, ctx, &res)

	u, err := requireUser(c)
	if err != nil {
		res.ErrorCode, res.ErrorMsg = mapErr(err)
		return
	}
	home, err := svc.GetRewardService().RewardHome(u.ID)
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
	bal, reward, err := svc.GetRewardService().Checkin(u.ID)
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
	bal, reward, err := svc.GetRewardService().ClaimTask(u.ID, req.TaskCode)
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

func requireUser(c *gin.Context) (*usersvc.User, error) {
	return usersvc.GetService().UserByToken(bearer(c))
}

func optionalUserID(c *gin.Context) uint64 {
	u, err := usersvc.GetService().UserByToken(bearer(c))
	if err != nil || u == nil {
		return 0
	}
	return u.ID
}

func catalogErr(err error) (int32, string) {
	switch {
	case errors.Is(err, svc.ErrParamInvalid):
		return http.StatusBadRequest, "type/id 参数无效"
	case errors.Is(err, svc.ErrBadType):
		return http.StatusBadRequest, "内容类型不匹配"
	case errors.Is(err, svc.ErrNotFound):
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
	left, err := svc.GetRewardService().AdUnlock(u.ID, req.ContentType, req.ContentID, req.UnitID)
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
	bal, reward, left, err := svc.GetRewardService().AdCoin(u.ID)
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
	bal, reward, err := svc.GetRewardService().ShareReward(u.ID)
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
	bal, reward, err := svc.GetRewardService().PushReward(u.ID)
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

func mapErr(err error) (int32, string) {
	switch {
	case errors.Is(err, svc.ErrParamInvalid):
		return http.StatusBadRequest, "参数无效"
	case errors.Is(err, svc.ErrUnauthorized), errors.Is(err, svc.ErrNeedLogin):
		return http.StatusUnauthorized, "请先登录"
	case errors.Is(err, svc.ErrForbidden):
		return http.StatusForbidden, "无权限"
	case errors.Is(err, svc.ErrNotFound):
		return http.StatusNotFound, "资源不存在"
	case errors.Is(err, svc.ErrConflict), errors.Is(err, svc.ErrUserExists):
		return http.StatusConflict, "已存在"
	case errors.Is(err, svc.ErrInsufficient):
		return http.StatusPaymentRequired, "金币不足"
	case errors.Is(err, svc.ErrAlreadyDone):
		return http.StatusConflict, "已完成"
	case errors.Is(err, svc.ErrDailyLimit):
		return http.StatusTooManyRequests, "今日次数已用完"
	case errors.Is(err, svc.ErrWrongPassword):
		return http.StatusUnauthorized, "用户名或密码错误"
	default:
		return http.StatusInternalServerError, err.Error()
	}
}
