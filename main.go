package main

import (
	"GinProject/middleware"
	"GinProject/utils"
	"github.com/gin-gonic/gin"
	"net/http"
)

//	type user struct {
//		Username string `json:"username" binding:"required"`
//		Password string `json:"password"`
//		Age      int    `json:"age" binding:"gte=1,lte=100"`
//	}
//
//	func main() {
//		// 创建带默认中间件（日志与恢复）的 Gin 路由器
//		r := gin.Default()
//		// 定义简单的 GET 路由
//
//		//路由参数
//		r.GET("/user/:level/:userID", func(c *gin.Context) {
//
//			level := c.Param("level")
//			userid := c.Param("userID")
//			c.JSON(http.StatusOK, gin.H{
//				"level":  level,
//				"userID": userid,
//			})
//		})
//		//查询参数
//		r.GET("/search", func(c *gin.Context) {
//
//			query := c.DefaultQuery("page", "1")
//			c.JSON(http.StatusOK, gin.H{
//				"page": query,
//			})
//		})
//		r.GET("/hello", func(c *gin.Context) {
//			Name := c.DefaultQuery("name", "小a")
//			c.String(http.StatusOK, "hello,%s!", Name)
//		})
//
//		//html模板
//		r.LoadHTMLGlob("templates/*")
//		//r.LoadHTMLFiles("index.html")
//		//html渲染
//		r.GET("/index", func(c *gin.Context) {
//			c.HTML(http.StatusOK, "index.html", gin.H{
//				"title":   "你好！",
//				"message": "HTML显示成功!",
//			})
//		})
//
//		//重定向
//		r.GET("/redirect", func(c *gin.Context) {
//			c.Redirect(http.StatusMovedPermanently, "https://www.baidu.com")
//		})
//		v1 := r.Group("/api/v1")
//		//v1.Use(AuthMiddleware())
//		{
//			v1.GET("users", func(c *gin.Context) {
//				c.JSON(http.StatusOK, gin.H{
//					"users": []string{"user1", "user2"},
//				})
//			})
//			v1.POST("users", func(c *gin.Context) {
//				c.JSON(http.StatusOK, gin.H{
//					"message": "create user success"})
//			})
//
//			v1.POST("login", func(context *gin.Context) {
//				username := context.PostForm("username")
//				password := context.DefaultPostForm("password", "123456")
//				context.JSON(http.StatusOK, gin.H{
//					"username": username,
//					"password": password,
//				})
//			})
//			v1.POST("register", func(context *gin.Context) {
//				var u user
//				//绑定请求中的json到结构体u
//				err := context.ShouldBindJSON(&u)
//				if err != nil {
//					context.JSON(http.StatusBadRequest, gin.H{
//						"error": err.Error()})
//				}
//				context.JSON(http.StatusOK, gin.H{
//					"username_": u.Username,
//					"password_": u.Password,
//					"age_":      u.Age,
//				})
//			})
//		}
//
//		err := r.Run()
//		if err != nil {
//			panic("Failed to start server: " + err.Error())
//		}
//	}
type user struct {
	Username string `json:"Username" binding:"required"`
	Password string `json:"Password" binding:"required"`
}

func main() {
	route := gin.Default()
	// 加载HTML模板
	route.LoadHTMLGlob("templates/*")

	route.Static("/static", "./static")
	route.StaticFile("/info.html", "./templates/info.html")

	// 添加登录页面路由
	route.GET("/login", func(c *gin.Context) {
		c.HTML(http.StatusOK, "index.html", nil)
	})
	route.POST("/login", func(context *gin.Context) {
		var userinfo user
		//绑定json请求到u结构体
		err := context.ShouldBindJSON(&userinfo)
		if err != nil {
			context.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		//登录成功
		if userinfo.Username == "admin" && userinfo.Password == "123" {
			//生成token
			token, err := utils.GenerateToken("234", "admin")
			if err != nil {
				context.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate token"})
				return
			}
			//返回token,提示登录成功
			context.JSON(http.StatusOK, gin.H{
				"message": "login success",
				"token":   token})

			//登录失败
		} else {
			context.JSON(http.StatusUnauthorized, gin.H{"error": "Username or Password is incorrect"})
		}
	})
	//私有路由，需要验证token
	PrivateRoute := route.Group("/private")
	PrivateRoute.Use(middleware.JWTmiddleware())
	//获取用户信息
	PrivateRoute.GET("/info", func(context *gin.Context) {
		userid, _ := context.Get("userid")
		username, _ := context.Get("username")
		context.JSON(http.StatusOK, gin.H{
			"userid":   userid,
			"username": username,
		})

	})

	route.Run(":8080")
}
