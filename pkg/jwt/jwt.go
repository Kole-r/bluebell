package jwt

import (
	"crypto/sha256"
	"encoding/hex"
	"errors" // 导入错误处理包
	"time"

	"github.com/golang-jwt/jwt"
)

// MyClaims 自定义的声明结构体并内嵌 jwt.StandardClaims
type MyClaims struct {
	UserId             int64  `json:"user_id"`
	Username           string `json:"username"`
	jwt.StandardClaims        // 内嵌标准的声明
}

const TokenExpireDuration = 24 * 7 * 3600 // token过期时间，单位为秒

var mySecret = []byte("bluebell") // jwt签名

// GenToken 生成JWT
func GenToken(userId int64, username string) (accessToken, refreshToken string, err error) {
	// 创建一个我们自己的声明
	c := MyClaims{
		userId,
		username,
		jwt.StandardClaims{
			// 过期时间
			ExpiresAt: jwt.TimeFunc().Add(time.Second * 30).Unix(),
			Issuer:    "bluebell",
		},
	}
	//创建accessToken
	accessToken, err = jwt.NewWithClaims(jwt.SigningMethodHS256, c).SignedString(mySecret)
	if err != nil {
		return "", "", errors.New("failed to generate access token")
	}
	// 将刷新凭证绑定到同一对中的 Access Token。
	refreshToken, err = jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.StandardClaims{
		Audience:  "refresh",
		Subject:   accessDigest(accessToken),
		ExpiresAt: jwt.TimeFunc().Add(time.Duration(TokenExpireDuration) * time.Second).Unix(),
		Issuer:    "bluebell",
	}).SignedString(mySecret)

	return
}

// keyFunc 用于解析JWT时提供密钥
func keyFunc(token *jwt.Token) (interface{}, error) {
	if token.Method != jwt.SigningMethodHS256 {
		return nil, ErrInvalidToken
	}
	return mySecret, nil
}

// ParseToken 解析JWT
func ParseToken(accessToken string) (*MyClaims, error) {
	// 解析token
	token, err := jwt.ParseWithClaims(accessToken, &MyClaims{}, keyFunc)
	if err != nil {
		return nil, errors.New("invalid token") // 返回无效token错误
	}
	if claims, ok := token.Claims.(*MyClaims); ok && token.Valid && claims.Audience == "" && claims.UserId != 0 {
		return claims, nil
	}
	return nil, errors.New("invalid token") // 返回无效token错误
}

var ErrInvalidToken = errors.New("invalid token")

func accessDigest(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

func RefreshToken(accessToken, refreshToken string) (string, string, error) {
	//判断refreshToken是否过期/
	var refresh jwt.StandardClaims
	r, err := jwt.ParseWithClaims(refreshToken, &refresh, keyFunc)
	if err != nil || !r.Valid || refresh.Audience != "refresh" || refresh.ExpiresAt == 0 ||
		refresh.Issuer != "bluebell" || refresh.Subject != accessDigest(accessToken) {
		return "", "", ErrInvalidToken
	}
	// 解析旧accessToken，获取Claims
	var claims MyClaims
	_, err = jwt.ParseWithClaims(accessToken, &claims, keyFunc)
	// 只允许过期这一种校验错误。
	var validationErr *jwt.ValidationError
	if err != nil && (!errors.As(err, &validationErr) || validationErr.Errors != jwt.ValidationErrorExpired) {
		return "", "", ErrInvalidToken
	}
	if claims.Audience != "" || claims.Issuer != "bluebell" || claims.UserId == 0 {
		return "", "", ErrInvalidToken
	}
	// 生成新的accessToken和refreshToken
	return GenToken(claims.UserId, claims.Username)
}
