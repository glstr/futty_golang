package account

import contentconst "github.com/glstr/futty_golang/back_end/projects/drama_walker/content/const"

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
