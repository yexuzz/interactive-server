package ginx

import "github.com/golang-jwt/jwt/v5"

// 这个地方是强耦合在一起了
type UserClaims struct {
	UID       string `json:"uid"`
	UserAgent string `json:"userAgent"`
	Ssid      string `json:"ssid"`
	jwt.RegisteredClaims
}
