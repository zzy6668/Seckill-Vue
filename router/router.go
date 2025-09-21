package router

import (
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"seckill_go/controller"
)

// Init 初始化路由
func Init() *gin.Engine {
	r := gin.Default()
	// 指定信任的代理服务器
	if err := r.SetTrustedProxies([]string{"127.0.0.1"}); err != nil {
		return nil
	}
	// 全局中间件（跨域）
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5175"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE"},  // 明确允许的方法
		AllowHeaders:     []string{"Content-Type", "Authorization"}, // 支持 JSON 格式和 Token 头
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true, // 若需要传递 Cookie/Token，需设为 true
	}))
	// 路由分组：API 前缀
	api := r.Group("/api")
	{
		// 用户相关路由
		user := api.Group("/user")
		{
			user.POST("/register", controller.RegisterHandler) // 注册接口
			user.POST("/login", controller.LoginHandler)       // 登录接口
		}
		product := api.Group("/product")
		{
			product.GET("/list", controller.GetProductListHandler)
			product.POST("/seckill", controller.SeckillHandler)
		}
	}
	return r
}
