package middleware

import (
	"GinProject/utils"
	"errors"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v4"
	"net/http"
	"strings"
)

var ErrInvalidToken = errors.New("invalid token")
var ErrExpiredToken = errors.New("expired token")

func JWTmiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		//获取请求头的authorization字段
		authorization := c.GetHeader("Authorization")
		if authorization == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Authorization header is required",
			})
			c.Abort()
			return
		}
		//解析authorization字段
		parts := strings.SplitN(authorization, " ", 2)
		//authorization格式不正确
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Invalid Authorization header format",
			})
			c.Abort()
			return
		}
		tokenString := parts[1]

		//验证token
		token, err := utils.ValidateToken(tokenString)
		if err != nil {
			ve, ok := err.(*jwt.ValidationError)
			if ok && ve.Errors&jwt.ValidationErrorExpired != 0 { //token过期
				c.JSON(http.StatusUnauthorized, gin.H{
					"error": ErrExpiredToken.Error(),
				})
				c.Abort()
				return
			} else { //token无效
				c.JSON(http.StatusUnauthorized, gin.H{
					"error": ErrInvalidToken.Error()})
				c.Abort()
				return
			}
		}

		//提取token中的claims
		claims, err := utils.ExtractClaims(token)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "extract claims error",
			})
			c.Abort()
			return
		}
		//将claims中的信息存入context中
		c.Set("userid", claims["userid"])
		c.Set("username", claims["username"])
		//继续处理请求
		c.Next()
	}
}
