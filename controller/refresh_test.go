package controller

import (
	"bluebell/pkg/jwt"
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	jwtlib "github.com/golang-jwt/jwt"
)

func TestRefreshTokenHandler(t *testing.T) {
	original := jwtlib.TimeFunc
	t.Cleanup(func() { jwtlib.TimeFunc = original })
	now := time.Now()
	jwtlib.TimeFunc = func() time.Time { return now }
	a, r, err := jwt.GenToken(42, "tester")
	if err != nil {
		t.Fatal(err)
	}
	router := gin.New()
	router.POST("/refresh_token", RefreshTokenHandler)
	body, err := json.Marshal(map[string]string{"access_token": a, "refresh_token": r})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		elapsed time.Duration
		want    ResCode
	}{{time.Minute, CodeSuccess}, {8 * 24 * time.Hour, CodeInvalidToken}} {
		now = now.Add(tc.elapsed)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest("POST", "/refresh_token", bytes.NewReader(body)))
		var result struct {
			Code ResCode
			Data map[string]string
		}
		if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
			t.Fatal(err)
		}
		if result.Code != tc.want {
			t.Fatalf("got %d, want %d", result.Code, tc.want)
		}
		if tc.want == CodeSuccess {
			claims, err := jwt.ParseToken(result.Data["access_token"])
			if err != nil || claims.UserId != 42 || result.Data["refresh_token"] == "" {
				t.Fatal("expected a refreshed pair for user 42")
			}
		}
	}
}
