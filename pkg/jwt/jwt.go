package jwt

import (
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
func GenToken(userId int64, username string) (string, error) {
	// 创建一个我们自己的声明
	c := MyClaims{
		userId,
		username,
		jwt.StandardClaims{
			// 过期时间
			ExpiresAt: jwt.TimeFunc().Add(time.Duration(TokenExpireDuration) * time.Second).Unix(),
			Issuer:    "bluebell",
		},
	}
	// 使用指定的签名方法创建签名对象
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, c)
	// 使用指定的secret签名并获得完整的编码后的字符串token
	return token.SignedString(mySecret)
}

// ParseToken 解析JWT
func ParseToken(tokenString string) (*MyClaims, error) {
	// 解析token
	token, err := jwt.ParseWithClaims(tokenString, &MyClaims{}, func(token *jwt.Token) (interface{}, error) {
		return mySecret, nil
	})
	if err != nil {
		return nil, err
	}
	if claims, ok := token.Claims.(*MyClaims); ok && token.Valid {
		return claims, nil
	}
	return nil, errors.New("invalid token") // 返回无效token错误
}
