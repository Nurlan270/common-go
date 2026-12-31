package jwt

import "errors"

var (
	ErrTokenInvalid    = errors.New("jwt: token invalid")
	ErrMalformedClaims = errors.New("jwt: malformed claims")
	ErrMissingSecret   = errors.New("jwt: missing secret")
)
