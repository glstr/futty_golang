package service

import (
	contentconst "github.com/glstr/futty_golang/back_end/projects/drama_walker/content/const"
	"github.com/glstr/futty_golang/back_end/projects/drama_walker/internal/account"
)

var (
	ErrParamInvalid  = contentconst.ErrParamInvalid
	ErrUnauthorized  = contentconst.ErrUnauthorized
	ErrForbidden     = contentconst.ErrForbidden
	ErrNotFound      = contentconst.ErrNotFound
	ErrBadType       = contentconst.ErrBadType
	ErrConflict      = contentconst.ErrConflict
	ErrInsufficient  = contentconst.ErrInsufficient
	ErrAlreadyDone   = contentconst.ErrAlreadyDone
	ErrDailyLimit    = contentconst.ErrDailyLimit
	ErrNeedLogin     = contentconst.ErrNeedLogin
	ErrWrongPassword = contentconst.ErrWrongPassword
	ErrUserExists    = contentconst.ErrUserExists
)

type RewardTaskView = account.RewardTaskView
type TaskDef = account.TaskDef

// RewardService 处理签到、任务和激励发放。
type RewardService struct{}

func GetRewardService() *RewardService { return rewardSvc }

var rewardSvc = &RewardService{}

func (s *RewardService) RewardHome(userID uint64) (*account.RewardHomeResp, error) {
	return account.GetService().RewardHome(userID)
}

func (s *RewardService) Checkin(userID uint64) (int, int, error) {
	return account.GetService().Checkin(userID)
}

func (s *RewardService) ClaimTask(userID uint64, taskCode string) (int, int, error) {
	return account.GetService().ClaimTask(userID, taskCode)
}

func (s *RewardService) AdUnlock(userID uint64, contentType, contentID, unitID string) (int, error) {
	return account.GetService().AdUnlock(userID, contentType, contentID, unitID)
}

func (s *RewardService) AdCoin(userID uint64) (int, int, int, error) {
	return account.GetService().AdCoin(userID)
}

func (s *RewardService) ShareReward(userID uint64) (int, int, error) {
	return account.GetService().ShareReward(userID)
}

func (s *RewardService) PushReward(userID uint64) (int, int, error) {
	return account.GetService().PushReward(userID)
}

func (s *RewardService) GetTaskDefs() []TaskDef {
	return account.GetService().GetTaskDefs()
}

func (s *RewardService) SaveTaskDefs(defs []TaskDef) error {
	return account.GetService().SaveTaskDefs(defs)
}
