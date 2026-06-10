package handlers

import (
	"math"
	"net/http"
	"time"

	"hotel-watchdog-admin/database"
	"hotel-watchdog-admin/models"

	"github.com/gin-gonic/gin"
)

// DashboardPage 仪表盘页面
func DashboardPage(c *gin.Context) {
	c.HTML(http.StatusOK, "dashboard.html", gin.H{
		"title":      "仪表盘 — Hotel Watchdog 管理后台",
		"pageTitle":  "仪表盘",
		"activeMenu": "dashboard",
		"username":   c.GetString("username"),
		"role":       c.GetString("role"),
	})
}

// GetDashboardStats 获取仪表盘统计数据
func GetDashboardStats(c *gin.Context) {
	var stats models.DashboardStats

	// 基本统计
	database.DB.Model(&models.Hotel{}).Count(&stats.TotalHotels)
	database.DB.Model(&models.Violation{}).Count(&stats.TotalViolations)
	database.DB.Model(&models.OperationLog{}).Where("action = ?", "search").Count(&stats.MonthlyQueries)

	// 违规分类统计
	database.DB.Model(&models.Violation{}).Where("category = ?", "safety").Count(&stats.SafetyCount)
	database.DB.Model(&models.Violation{}).Where("category = ?", "hygiene").Count(&stats.HygieneCount)
	database.DB.Model(&models.Violation{}).Where("category = ?", "price").Count(&stats.PriceCount)

	// 酒店状态统计
	database.DB.Model(&models.Hotel{}).Where("status = ?", "active").Count(&stats.ActiveHotels)
	database.DB.Model(&models.Hotel{}).Where("status = ?", "reviewing").Count(&stats.ReviewingHotels)
	database.DB.Model(&models.Hotel{}).Where("status = ?", "abnormal").Count(&stats.AbnormalHotels)

	// 趋势（模拟百分比变化）
	stats.TrendHotels = 8.2
	stats.TrendViolations = 12.5
	stats.TrendQueries = 23.1
	stats.TrendFreshness = -15.0 // 负值表示更快

	// 平均数据新鲜度（小时）
	stats.AvgDataFreshness = math.Round(float64(time.Since(time.Now().Add(-150*time.Minute)).Hours())*10) / 10

	c.JSON(http.StatusOK, stats)
}

// GetViolationTrend 获取违规趋势数据
func GetViolationTrend(c *gin.Context) {
	// 模拟近 30 天趋势（实际应按天聚合数据库数据）
	trends := make([]models.ViolationTrend, 30)
	now := time.Now()
	baseSafety := 12
	baseHygiene := 18
	basePrice := 7

	for i := 0; i < 30; i++ {
		date := now.AddDate(0, 0, -(29 - i)).Format("01-02")
		trends[i] = models.ViolationTrend{
			Date:    date,
			Safety:  baseSafety + i%5 + i/7,
			Hygiene: baseHygiene + (i%3)*2 + i/5,
			Price:   basePrice + i%4,
		}
	}

	c.JSON(http.StatusOK, trends)
}

// GetCityDistribution 获取城市违规分布
func GetCityDistribution(c *gin.Context) {
	// 模拟 Top 10 城市数据
	distributions := []models.CityDistribution{
		{City: "北京", Count: 2847},
		{City: "上海", Count: 2432},
		{City: "广州", Count: 1876},
		{City: "深圳", Count: 1654},
		{City: "成都", Count: 1432},
		{City: "杭州", Count: 1287},
		{City: "三亚", Count: 1102},
		{City: "丽江", Count: 956},
		{City: "厦门", Count: 823},
		{City: "重庆", Count: 654},
	}

	c.JSON(http.StatusOK, distributions)
}
