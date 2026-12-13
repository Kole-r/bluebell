package controller

import (
	"errors"

	"github.com/gin-gonic/gin"
)

const CtxUserIDKey = "userID"

var ErrNeedLogin = errors.New("需要登录")

func GetCurrentUser(c *gin.Context) (userID int64, err error) {
	uID, ok := c.Get(CtxUserIDKey)
	if !ok {
		err = ErrNeedLogin
		return
	}
	userID, ok = uID.(int64) //
	if !ok {
		err = ErrNeedLogin
		return
	}
	return
}
