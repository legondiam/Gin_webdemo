package config

import "time"

type JWTConfig struct {
	SecretKey      string
	Issuer         string
	ExpirationTime time.Duration
}

var DefaultJWTConfig = JWTConfig{
	SecretKey:      "mysecretkey",
	Issuer:         "JwtConfigAdmin",
	ExpirationTime: time.Hour * 24,
}
