package entities

import "github.com/dgrijalva/jwt-go"

type Claims struct {
	Userid int64 `json:"userid"`
	jwt.StandardClaims
}
