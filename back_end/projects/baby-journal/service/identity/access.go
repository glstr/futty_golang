package identity

import (
	data "github.com/glstr/futty_golang/back_end/projects/baby-journal/repo/identity"
	"github.com/glstr/futty_golang/back_end/projects/common/service/svcerr"
)

const (
	AccessOwner = "owner"
	AccessWrite = "write"
	AccessRead  = "read"
)

// LookupBabyRole 返回当前用户对这只宝宝的角色。不是家人则 svcerr.ErrPermissionDenied。
func LookupBabyRole(userID, babyID uint64) (uint8, error) {
	if userID == 0 || babyID == 0 {
		return 0, svcerr.ErrParamInvalid
	}
	svc := GetBabyService()
	if svc == nil || !svc.Ready() {
		return 0, svcerr.ErrPictureDBNotReady
	}
	baby, err := svc.GetByID(babyID)
	if err != nil {
		return 0, err
	}
	if baby == nil {
		return 0, svcerr.ErrNotFound
	}
	if baby.OwnerUserID == userID {
		return RoleOwner, nil
	}
	role, err := GetFamilyService().Role(baby.JournalID, userID)
	if err != nil {
		return 0, err
	}
	if role == RoleOwner || role == RoleMember || role == RoleReadonly {
		return role, nil
	}
	return 0, svcerr.ErrPermissionDenied
}

func RoleAllows(level string, role uint8) bool {
	switch level {
	case AccessOwner:
		return role == RoleOwner
	case AccessWrite:
		return role == RoleOwner || role == RoleMember
	case AccessRead:
		return role == RoleOwner || role == RoleMember || role == RoleReadonly
	default:
		return false
	}
}

// JournalIDOfBaby 给备份和家族树用。
func JournalIDOfBaby(babyID uint64) (uint64, *data.BabyProfile, error) {
	svc := GetBabyService()
	if svc == nil || !svc.Ready() {
		return 0, nil, svcerr.ErrPictureDBNotReady
	}
	baby, err := svc.GetByID(babyID)
	if err != nil {
		return 0, nil, err
	}
	if baby == nil {
		return 0, nil, svcerr.ErrNotFound
	}
	return baby.JournalID, baby, nil
}
