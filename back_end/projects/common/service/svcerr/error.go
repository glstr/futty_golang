package svcerr

import "errors"

var (
	ErrNotFound          = errors.New("not found")
	ErrNotFoundCmd       = errors.New("not found cmd")
	ErrDuplicateBaby     = errors.New("duplicate baby profile: same owner + name + birth_date already exists")
	ErrPermissionDenied  = errors.New("permission denied")
	ErrParamInvalid      = errors.New("param error")
	ErrDuplicateUsername = errors.New("用户名已存在")
	ErrAuthFailed        = errors.New("用户名或密码错误")
	ErrUnauthorized      = errors.New("未登录")
	ErrJournalExists     = errors.New("已经有一本手账了")
	ErrNoJournal         = errors.New("还没有手账")
	ErrJournalBabyLimit  = errors.New("这本手账宝宝数量已满")
	ErrInviteInvalid     = errors.New("邀请已失效")
	ErrVerifyCode        = errors.New("验证码错误")
	ErrAlreadyMember     = errors.New("已加入别人的手账")
	ErrRateLimited       = errors.New("尝试太频繁，请稍后再试")
	ErrGrowthNeedOne     = errors.New("身高、体重、头围至少填一项")
	ErrGrowthRange       = errors.New("数值超出合理范围")
	ErrGrowthFuture      = errors.New("不能选未来的日期")
	ErrGenderRequired    = errors.New("请先把宝宝性别设为男孩或女孩")

	ErrProductMissing        = errors.New("找不到这个商品")
	ErrProductNotPurchasable = errors.New("这个商品现在不能买")
	ErrStripeUnavailable     = errors.New("支付服务暂时不可用")
	ErrStripeLiveForbidden   = errors.New("当前环境禁止使用生产密钥")
	ErrWebhookSignature      = errors.New("签名校验失败")
	ErrWebhookRetry          = errors.New("订单尚未写入")

	ErrSkillExists  = errors.New("Skill 已存在")
	ErrSkillMissing = errors.New("找不到这个 Skill")

	ErrPictureDBNotReady = errors.New("mysql sql db is not initialized")
	ErrHashMismatch      = errors.New("sha256 mismatch")
	ErrNotFoundService   = errors.New("not found service")
)

type PayParamError struct {
	Msg string
}

func (e *PayParamError) Error() string { return e.Msg }

func (e *PayParamError) Unwrap() error { return ErrParamInvalid }

func PayParam(msg string) error {
	return &PayParamError{Msg: msg}
}
