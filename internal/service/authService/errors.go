package authservice

import "errors"

var (
	ErrInvalidCredentials  = errors.New("email or password is incorrect")
	ErrInvalidRefreshToken = errors.New("refresh token is invalid")
)
