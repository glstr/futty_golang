package views

import (
	"errors"
	"net/http"

	svcdatacollect "github.com/glstr/futty_golang/back_end/projects/data-display/service/datacollect"
	svcstoryjokes "github.com/glstr/futty_golang/back_end/projects/drama_maker/service/storyjokes"
	svctechinfo "github.com/glstr/futty_golang/back_end/projects/frontier-intel/service/techinfo"
	"github.com/glstr/futty_golang/back_end/projects/common/service/svcerr"
)

var (
	ErrParamInvalid = errors.New("param error")
	ErrInternalErr  = errors.New("internal error")
)

var ErrStatusMap = map[error]int{
	ErrParamInvalid: http.StatusBadRequest,

	svcerr.ErrParamInvalid:          http.StatusBadRequest,
	svcerr.ErrNotFound:              http.StatusNotFound,
	svcerr.ErrPictureDBNotReady:     http.StatusInternalServerError,
	svcerr.ErrDuplicateBaby:         http.StatusConflict,
	svcerr.ErrDuplicateUsername:     http.StatusConflict,
	svcerr.ErrPermissionDenied:      http.StatusForbidden,
	svcerr.ErrAuthFailed:            http.StatusUnauthorized,
	svcerr.ErrUnauthorized:          http.StatusUnauthorized,
	svcerr.ErrJournalExists:         http.StatusConflict,
	svcerr.ErrNoJournal:             http.StatusBadRequest,
	svcerr.ErrJournalBabyLimit:      http.StatusConflict,
	svcerr.ErrInviteInvalid:         http.StatusGone,
	svcerr.ErrVerifyCode:            http.StatusBadRequest,
	svcerr.ErrAlreadyMember:         http.StatusConflict,
	svcerr.ErrRateLimited:           http.StatusTooManyRequests,
	svcerr.ErrGrowthNeedOne:         http.StatusBadRequest,
	svcerr.ErrGrowthRange:           http.StatusBadRequest,
	svcerr.ErrGrowthFuture:          http.StatusBadRequest,
	svcerr.ErrGenderRequired:        http.StatusBadRequest,
	svcerr.ErrHashMismatch:          http.StatusBadRequest,
	svcerr.ErrProductMissing:        http.StatusNotFound,
	svcerr.ErrProductNotPurchasable: http.StatusConflict,
	svcerr.ErrStripeUnavailable:     http.StatusBadGateway,
	svcerr.ErrStripeLiveForbidden:   http.StatusBadGateway,
	svcerr.ErrWebhookSignature:      http.StatusBadRequest,
	svcerr.ErrWebhookRetry:          http.StatusInternalServerError,
	svcerr.ErrSkillExists:           http.StatusConflict,
	svcerr.ErrSkillMissing:          http.StatusNotFound,
	svcdatacollect.ErrBusy:          http.StatusConflict,
	svctechinfo.ErrBusy:             http.StatusConflict,
	svcstoryjokes.ErrBusy:           http.StatusConflict,
}

func GetErrInfoFromErr(err error) (int32, string) {
	if err == nil {
		return 0, "success"
	}

	if errCode, ok := ErrStatusMap[err]; ok {
		return int32(errCode), err.Error()
	}
	for keyErr, statusCode := range ErrStatusMap {
		if errors.Is(err, keyErr) {
			return int32(statusCode), err.Error()
		}
	}

	return http.StatusInternalServerError, ErrInternalErr.Error()
}
