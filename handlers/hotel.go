package handlers

import (
	"math"
	"net/http"
	"strconv"

	"hotel-watchdog-admin/database"
	"hotel-watchdog-admin/models"

	"github.com/gin-gonic/gin"
)

// HotelsPage 酒店管理页面
func HotelsPage(c *gin.Context) {
	c.HTML(http.StatusOK, "hotels.html", gin.H{
		"title":      "酒店管理 — Hotel Watchdog 管理后台",
		"pageTitle":  "酒店管理",
		"activeMenu": "hotels",
		"username":   c.GetString("username"),
		"role":       c.GetString("role"),
	})
}

// GetHotels 获取酒店列表（分页 + 筛选）
func GetHotels(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "15"))
	search := c.Query("search")
	city := c.Query("city")
	status := c.Query("status")
	sortField := c.DefaultQuery("sort", "id")
	sortOrder := c.DefaultQuery("order", "desc")

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 15
	}

	query := database.DB.Model(&models.Hotel{})
	if search != "" {
		query = query.Where("name LIKE ? OR address LIKE ? OR brand LIKE ?",
			"%"+search+"%", "%"+search+"%", "%"+search+"%")
	}
	if city != "" {
		query = query.Where("city = ?", city)
	}
	if status != "" {
		query = query.Where("status = ?", status)
	}
	// 舆情筛选：按舆情类型过滤酒店
	sentiment := c.Query("sentiment")
	if sentiment != "" {
		query = query.Where("id IN (SELECT DISTINCT hotel_id FROM sentiments WHERE hotel_id > 0 AND sentiment = ?)", sentiment)
	}

	var total int64
	query.Count(&total)

	var hotels []models.Hotel
	query.Order(sortField + " " + sortOrder).
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&hotels)

	c.JSON(http.StatusOK, models.PaginatedResponse{
		Items:      hotels,
		Total:      total,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: int(math.Ceil(float64(total) / float64(pageSize))),
	})
}

// GetHotel 获取单个酒店详情（含舆情记录）
func GetHotel(c *gin.Context) {
	id := c.Param("id")
	var hotel models.Hotel
	if err := database.DB.First(&hotel, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "酒店不存在"})
		return
	}

	// 获取该酒店的舆情记录
	var sentiments []models.Sentiment
	database.DB.Where("hotel_id = ?", id).Order("published_at DESC").Find(&sentiments)

	c.JSON(http.StatusOK, gin.H{
		"hotel":      hotel,
		"sentiments": sentiments,
	})
}

// CreateHotel 创建酒店
func CreateHotel(c *gin.Context) {
	var hotel models.Hotel
	if err := c.ShouldBindJSON(&hotel); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误: " + err.Error()})
		return
	}

	if err := database.DB.Create(&hotel).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建失败"})
		return
	}

	// 记录操作日志
	recordLog(c, "create", "hotel", hotel.ID, "创建酒店: "+hotel.Name)

	c.JSON(http.StatusOK, gin.H{"message": "创建成功", "id": hotel.ID})
}

// UpdateHotel 更新酒店
func UpdateHotel(c *gin.Context) {
	id := c.Param("id")
	var hotel models.Hotel
	if err := database.DB.First(&hotel, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "酒店不存在"})
		return
	}

	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
		return
	}

	if err := database.DB.Model(&hotel).Updates(updates).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新失败"})
		return
	}

	recordLog(c, "update", "hotel", hotel.ID, "更新酒店: "+hotel.Name)

	c.JSON(http.StatusOK, gin.H{"message": "更新成功"})
}

// DeleteHotel 删除酒店
func DeleteHotel(c *gin.Context) {
	id := c.Param("id")
	var hotel models.Hotel
	if err := database.DB.First(&hotel, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "酒店不存在"})
		return
	}

	// 删除关联的违规记录
	database.DB.Where("hotel_id = ?", id).Delete(&models.Violation{})
	database.DB.Delete(&hotel)

	recordLog(c, "delete", "hotel", hotel.ID, "删除酒店: "+hotel.Name)

	c.JSON(http.StatusOK, gin.H{"message": "删除成功"})
}

// BatchDeleteHotels 批量删除酒店
func BatchDeleteHotels(c *gin.Context) {
	var req struct {
		IDs []uint `json:"ids" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
		return
	}

	for _, id := range req.IDs {
		database.DB.Where("hotel_id = ?", id).Delete(&models.Violation{})
		database.DB.Delete(&models.Hotel{}, id)
	}

	recordLog(c, "delete", "hotel", 0, "批量删除酒店: "+strconv.Itoa(len(req.IDs))+" 条")

	c.JSON(http.StatusOK, gin.H{"message": "批量删除成功", "count": len(req.IDs)})
}

// recordLog 记录操作日志
func recordLog(c *gin.Context, action, resource string, resourceID uint, detail string) {
	userID := c.GetUint("user_id")
	username := c.GetString("username")
	database.DB.Create(&models.OperationLog{
		UserID:     userID,
		Username:   username,
		Action:     action,
		Resource:   resource,
		ResourceID: resourceID,
		Detail:     detail,
		IP:         c.ClientIP(),
	})
}
