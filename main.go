package main

import (
	"log"
	"os"

	"hotel-watchdog-admin/config"
	"hotel-watchdog-admin/database"
	"hotel-watchdog-admin/handlers"
	"hotel-watchdog-admin/middleware"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.Load()

	// 初始化数据库
	if err := database.Init(cfg.DBPath); err != nil {
		log.Fatalf("数据库初始化失败: %v", err)
	}
	log.Println("数据库初始化完成")

	// 创建 Gin 引擎
	r := gin.Default()

	// 全局中间件
	r.Use(middleware.CORS())
	r.Use(middleware.Logger())

	// 加载模板
	r.LoadHTMLGlob("templates/**/*.html")

	// 静态文件
	r.Static("/static", "./static")
	if _, err := os.Stat("./data"); os.IsNotExist(err) {
		os.MkdirAll("./data", 0755)
	}

	// 公开路由（无需认证）
	r.GET("/login", handlers.LoginPage)
	r.POST("/api/login", handlers.Login(cfg))
	r.GET("/api/logout", handlers.Logout)

	// 小程序公开 API（无需认证）
	publicAPI := r.Group("/api")
	{
		publicAPI.GET("/hotels", handlers.GetHotels)
		publicAPI.GET("/hotels/:id", handlers.GetHotel)
		publicAPI.GET("/sentiments", handlers.GetSentiments)
	}

	// 需要认证的路由（后台管理）
	auth := r.Group("/", middleware.AuthRequired(cfg))
	{
		// 页面路由
		auth.GET("/", handlers.DashboardPage)
		auth.GET("/hotels", handlers.HotelsPage)
		auth.GET("/violations", handlers.ViolationsPage)
		auth.GET("/datasources", handlers.DataSourcesPage)
			auth.GET("/sentiments", handlers.SentimentsPage)

			// API 路由
		api := auth.Group("/api")
		{
			// 当前用户
			api.GET("/me", handlers.GetCurrentUser)

			// 仪表盘
			api.GET("/dashboard/stats", handlers.GetDashboardStats)
			api.GET("/dashboard/violation-trend", handlers.GetViolationTrend)
			api.GET("/dashboard/city-distribution", handlers.GetCityDistribution)

			// 酒店管理
			api.POST("/hotels", handlers.CreateHotel)
			api.PUT("/hotels/:id", handlers.UpdateHotel)
			api.DELETE("/hotels/:id", handlers.DeleteHotel)
			api.POST("/hotels/batch-delete", handlers.BatchDeleteHotels)

			// 违规记录
			api.GET("/violations", handlers.GetViolations)
			api.POST("/violations", handlers.CreateViolation)
			api.PUT("/violations/:id", handlers.UpdateViolation)
			api.DELETE("/violations/:id", handlers.DeleteViolation)

			// 数据源
			api.GET("/datasources", handlers.GetDataSources)
			api.POST("/datasources", handlers.CreateDataSource)
			api.PUT("/datasources/:id", handlers.UpdateDataSource)
			api.DELETE("/datasources/:id", handlers.DeleteDataSource)

			// 舆情监控
			api.POST("/sentiments", handlers.CreateSentiment)
			api.PUT("/sentiments/:id", handlers.UpdateSentiment)
			api.DELETE("/sentiments/:id", handlers.DeleteSentiment)
			api.POST("/sentiments/batch-delete", handlers.BatchDeleteSentiments)
		}
	}

	// 启动服务
	log.Printf("Hotel Watchdog 管理后台启动于 http://localhost%s", cfg.ServerAddr)
	log.Printf("默认管理员密码请通过环境变量 ADMIN_PASSWORD 设置")
	if err := r.Run(cfg.ServerAddr); err != nil {
		log.Fatalf("启动失败: %v", err)
	}
}
