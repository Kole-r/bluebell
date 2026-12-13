# JWT Token 验证失败问题排查与修复

## 问题描述

**症状**：登录成功并获得 token 后，使用该 token 访问受保护的 API 端点时返回错误：

```json
{
  "code": 2005,
  "msg": "无效的Token"
}
```

**现象**：

- 用户可以成功调用 `/signup` 和 `/login` 接口
- `/login` 接口返回的 token 看起来正常
- 但将该 token 放入请求头的 `Authorization: Bearer <token>` 中访问受保护的接口时失败
- 中间件的 `jwt.ParseToken()` 函数无法正确解析 token

---

## 根本原因分析

**问题位置**：[`pkg/jwt/jwt.go`](/Users/dadanrw/Desktop/go_web/bluebell/pkg/jwt/jwt.go) 第 24 行

**原始代码**：

```go
const TokenExpireDuration = 24 * 7 * 3600 // token过期时间，单位为秒

// GenToken 生成JWT
func GenToken(userId int64, username string) (string, error) {
	c := MyClaims{
		userId,
		username,
		jwt.StandardClaims{
			// 过期时间 ❌ 这里有 BUG
			ExpiresAt: jwt.TimeFunc().Add(TokenExpireDuration).Unix(),
			Issuer:    "bluebell",
		},
	}
	// ...
}
```

**具体问题**：

1. **类型不匹配**：

   - `TokenExpireDuration` 是 `int` 类型，值为 `604800`（秒数）
   - `jwt.TimeFunc()` 返回 `time.Time` 类型
   - `time.Time` 的 `Add()` 方法签名：`func (t Time) Add(d Duration) Time`
   - `Add()` 方法期望接收 `time.Duration` 类型，但收到的是 `int`
2. **结果**：

   - Go 编译器会进行隐式类型转换，但 `int` 被转换为 `time.Duration` 时，单位被理解为**纳秒**，而不是秒
   - `604800` 纳秒 ≈ 0.6 毫秒
   - 导致生成的 token 的过期时间被设置为当前时间之后的 0.6 毫秒
   - Token 几乎立即过期
3. **后果**：

   - `ParseToken()` 验证 token 时，因为过期时间已经到了，所以 `token.Valid` 为 `false`
   - 返回 `invalid token` 错误
   - 中间件返回错误代码 2005

---

## 修复方案

**修复后的代码**：

```go
package jwt

import (
	"errors"
	"time"  // ✅ 添加导入

	"github.com/golang-jwt/jwt"
)

const TokenExpireDuration = 24 * 7 * 3600 // token过期时间，单位为秒

// GenToken 生成JWT
func GenToken(userId int64, username string) (string, error) {
	c := MyClaims{
		userId,
		username,
		jwt.StandardClaims{
			// 过期时间 ✅ 正确转换为 time.Duration
			ExpiresAt: jwt.TimeFunc().Add(time.Duration(TokenExpireDuration) * time.Second).Unix(),
			Issuer:    "bluebell",
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, c)
	return token.SignedString(mySecret)
}

// ParseToken 解析JWT
func ParseToken(tokenString string) (*MyClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &MyClaims{}, func(token *jwt.Token) (interface{}, error) {
		return mySecret, nil
	})
	if err != nil {
		return nil, err
	}
	if claims, ok := token.Claims.(*MyClaims); ok && token.Valid {
		return claims, nil
	}
	return nil, errors.New("invalid token")
}
```

**关键改动**：

1. 添加 `import "time"` 导入
2. 将第 24 行改为：

   ```go
   ExpiresAt: jwt.TimeFunc().Add(time.Duration(TokenExpireDuration) * time.Second).Unix(),
   ```

   - 先将 `int` 转换为 `time.Duration`
   - 再乘以 `time.Second` 确保单位正确
   - 最后调用 `Add()` 方法

---

## 技术细节

### time.Duration 单位

`time.Duration` 是 `int64` 的类型别名，单位是**纳秒**：

```go
const (
	Nanosecond  Duration = 1
	Microsecond          = 1000 * Nanosecond
	Millisecond          = 1000 * Microsecond
	Second               = 1000 * Millisecond
	Minute               = 60 * Second
	Hour                 = 60 * Minute
)
```

因此：

- **错误做法**：`Add(604800)` 表示添加 604800 纳秒 ≈ 0.6 毫秒
- **正确做法**：`Add(time.Duration(604800) * time.Second)` 表示添加 604800 秒 ≈ 7 天

### JWT 过期验证

`jwt.ParseWithClaims()` 会自动验证 `StandardClaims` 中的：

- `ExpiresAt`：token 过期时间
- `NotBefore`：token 生效时间
- `IssuedAt`：token 发放时间

如果当前时间晚于 `ExpiresAt`，`token.Valid` 会为 `false`。

---

## 测试验证

修复后的验证步骤：

1. **编译检查**：

   ```bash
   go build -o bluebell .
   ```

   ✅ 编译成功，无类型错误
2. **登录获取 token**：

   ```bash
   curl -X POST http://localhost:8080/login \
     -H "Content-Type: application/json" \
     -d '{"username":"testuser","password":"password"}'
   ```

   返回正常的 token
3. **使用 token 访问受保护接口**：

   ```bash
   curl http://localhost:8080/test \
     -H "Authorization: Bearer <your_token>"
   ```

   ✅ 返回 `200 OK` 和 `"Hello, World!"`

---

## 相关代码位置

- **Token 生成**：[`pkg/jwt/jwt.go` - GenToken 函数](/Users/dadanrw/Desktop/go_web/bluebell/pkg/jwt/jwt.go)
- **Token 验证**：[`routers/routes.go` - JWTAuthMiddleware 函数](/Users/dadanrw/Desktop/go_web/bluebell/routers/routes.go)
- **错误返回**：中间件返回 HTTP 200 状态码（应该是 401）和错误代码 2005

---

## 经验总结

1. **Go 类型系统**：Go 允许隐式类型转换，但在处理 `time.Duration` 时要特别注意单位
2. **JWT 过期管理**：token 过期时间务必使用正确的时间单位
3. **调试建议**：
   - 打印 token 的过期时间：`ExpiresAt: xxx`
   - 对比当前时间和过期时间
   - 使用 JWT 解码工具（jwt.io）检查 token 内容
