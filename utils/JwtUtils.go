package utils

import (
	"GinProject/config"
	"github.com/golang-jwt/jwt/v4"
)

// GenerateToken 生成token
func GenerateToken(userID string, username string) (string, error) {
	//获取jwt配置
	jwtconfig := config.DefaultJWTConfig
	//声明jwt
	claims := jwt.MapClaims{
		"userid":   userID,
		"username": username,
	}
	//生成token
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	//签名完整jwt令牌
	tokenString, err := token.SignedString([]byte(jwtconfig.SecretKey))
	if err != nil {
		return "", err
	}
	return tokenString, nil
}

// ValidateToken 验证token
func ValidateToken(tokenString string) (*jwt.Token, error) {
	//解析token
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		//检查签名算法
		_, ok := token.Method.(*jwt.SigningMethodHMAC)
		if !ok {
			return nil, jwt.ErrSignatureInvalid
		}
		return []byte(config.DefaultJWTConfig.SecretKey), nil
	})
	//解析失败
	if err != nil {
		return nil, err
	}
	return token, nil
}

func ExtractClaims(token *jwt.Token) (jwt.MapClaims, error) {
	claims, ok := token.Claims.(jwt.MapClaims)
	if ok && token.Valid {
		return claims, nil
	} else {
		return nil, jwt.ErrSignatureInvalid
	}
}
