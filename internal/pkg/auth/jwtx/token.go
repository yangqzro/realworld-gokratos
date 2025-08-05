package jwtx

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	Audience  = "aud"
	ExpireAt  = "exp"
	Id        = "jti"
	IssueAt   = "iat"
	Issuer    = "iss"
	NotBefore = "nbf"
	Subject   = "sub"
)

func Generate(payload jwt.MapClaims, secret string) (string, error) {
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, payload).SignedString([]byte(secret))
	if err != nil {
		return "", err
	}
	return token, nil
}

// GenerateWithExpire 生成带过期时间的 token，expire 单位为秒
func GenerateWithExpire(payload jwt.MapClaims, secret string, expire int) (string, *time.Time, error) {
	if expire <= 0 {
		return "", nil, errors.New("expire must be greater than 0")
	}
	now := time.Now()
	exp := now.Add(time.Second * time.Duration(expire))
	payload[IssueAt] = now.Unix()
	payload[ExpireAt] = exp.Unix()
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, payload).SignedString([]byte(secret))
	if err != nil {
		return "", &exp, err
	}
	return token, &exp, nil
}
