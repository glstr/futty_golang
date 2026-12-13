package contentconst

import "errors"

var (
	ErrParamInvalid  = errors.New("param invalid")
	ErrUnauthorized  = errors.New("unauthorized")
	ErrForbidden     = errors.New("forbidden")
	ErrNotFound      = errors.New("not found")
	ErrBadType       = errors.New("bad content type")
	ErrConflict      = errors.New("conflict")
	ErrInsufficient  = errors.New("insufficient coins")
	ErrAlreadyDone   = errors.New("already done")
	ErrDailyLimit    = errors.New("daily limit")
	ErrNeedLogin     = errors.New("need login")
	ErrWrongPassword = errors.New("wrong password")
	ErrUserExists    = errors.New("user exists")
)
