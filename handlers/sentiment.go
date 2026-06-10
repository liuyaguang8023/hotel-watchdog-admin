package handlers

import (
	"math"
	"net/http"
	"strconv"

	"hotel-watchdog-admin/database"
	"hotel-watchdog-admin/models"

	"github.com/gin-gonic/gin"
)

// SentimentsPage 舆情监控页面
func SentimentsPage(c *gin.Context) {
	c.HTML(http.StatusOK, "sentiments.html", gin.H{
		"title":      "舆情监控 — Hotel Watchdog 管理后台",
		"pageTitle":  "舆情监控",
		"activeMenu": "sentiments",
		"username":   c.GetString("username"),
		"role":       c.GetString("role"),
	})
}

// GetSentiments 获取舆情列表（分页 + 筛选）
func GetSentiments(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "15"))
	sentiment := c.Query("sentiment")
	status := c.Query("status")
	search := c.Query("search")
	source := c.Query("source")

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 15
	}

	query := database.DB.Model(&models.Sentiment{})
	if sentiment != "" {
		query = query.Where("sentiment = ?", sentiment)
	}
	if status != "" {
		query = query.Where("status = ?", status)
	}
	if source != "" {
		query = query.Where("source = ?", source)
	}
	if search != "" {
		query = query.Where("title LIKE ? OR hotel_name LIKE ? OR summary LIKE ?",
			"%"+search+"%", "%"+search+"%", "%"+search+"%")
	}

	var total int64
	query.Count(&total)

	var sentiments []models.Sentiment
	query.Order("published_at DESC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&sentiments)

	c.JSON(http.StatusOK, models.PaginatedResponse{
		Items:      sentiments,
		Total:      total,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: int(math.Ceil(float64(total) / float64(pageSize))),
	})
}

// CreateSentiment 创建舆情记录
func CreateSentiment(c *gin.Context) {
	var sentiment models.Sentiment
	if err := c.ShouldBindJSON(&sentiment); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误: " + err.Error()})
		return
	}
	if err := database.DB.Create(&sentiment).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建失败"})
		return
	}
	recordLog(c, "create", "sentiment", sentiment.ID, "创建舆情: "+sentiment.Title)
	c.JSON(http.StatusOK, gin.H{"message": "创建成功", "id": sentiment.ID})
}

// UpdateSentiment 更新舆情记录
func UpdateSentiment(c *gin.Context) {
	id := c.Param("id")
	var sentiment models.Sentiment
	if err := database.DB.First(&sentiment, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "舆情不存在"})
		return
	}
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
		return
	}
	database.DB.Model(&sentiment).Updates(updates)
	recordLog(c, "update", "sentiment", sentiment.ID, "更新舆情: "+sentiment.Title)
	c.JSON(http.StatusOK, gin.H{"message": "更新成功"})
}

// DeleteSentiment 删除舆情记录
func DeleteSentiment(c *gin.Context) {
	id := c.Param("id")
	var sentiment models.Sentiment
	if err := database.DB.First(&sentiment, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "舆情不存在"})
		return
	}
	database.DB.Delete(&sentiment)
	recordLog(c, "delete", "sentiment", sentiment.ID, "删除舆情: "+sentiment.Title)
	c.JSON(http.StatusOK, gin.H{"message": "删除成功"})
}

// BatchDeleteSentiments 批量删除舆情
func BatchDeleteSentiments(c *gin.Context) {
	var req struct {
		IDs []uint `json:"ids" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
		return
	}
	for _, id := range req.IDs {
		database.DB.Delete(&models.Sentiment{}, id)
	}
	recordLog(c, "delete", "sentiment", 0, "批量删除舆情: "+strconv.Itoa(len(req.IDs))+" 条")
	c.JSON(http.StatusOK, gin.H{"message": "批量删除成功", "count": len(req.IDs)})
}
