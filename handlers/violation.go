package handlers

import (
	"math"
	"net/http"
	"strconv"

	"hotel-watchdog-admin/database"
	"hotel-watchdog-admin/models"

	"github.com/gin-gonic/gin"
)

// ViolationsPage 违规记录管理页面
func ViolationsPage(c *gin.Context) {
	c.HTML(http.StatusOK, "violations.html", gin.H{
		"title":      "违规记录 — Hotel Watchdog 管理后台",
		"pageTitle":  "违规记录",
		"activeMenu": "violations",
		"username":   c.GetString("username"),
		"role":       c.GetString("role"),
	})
}

// GetViolations 获取违规记录列表（分页 + 筛选）
func GetViolations(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "15"))
	category := c.Query("category")
	search := c.Query("search")
	sortField := c.DefaultQuery("sort", "penalty_date")
	sortOrder := c.DefaultQuery("order", "desc")

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 15
	}

	query := database.DB.Model(&models.Violation{}).Preload("Hotel")
	if category != "" {
		query = query.Where("category = ?", category)
	}
	if search != "" {
		query = query.Where("hotel_name LIKE ? OR title LIKE ?",
			"%"+search+"%", "%"+search+"%")
	}

	var total int64
	query.Count(&total)

	var violations []models.Violation
	query.Order(sortField + " " + sortOrder).
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&violations)

	c.JSON(http.StatusOK, models.PaginatedResponse{
		Items:      violations,
		Total:      total,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: int(math.Ceil(float64(total) / float64(pageSize))),
	})
}

// CreateViolation 创建违规记录
func CreateViolation(c *gin.Context) {
	var violation models.Violation
	if err := c.ShouldBindJSON(&violation); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误: " + err.Error()})
		return
	}

	if err := database.DB.Create(&violation).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建失败"})
		return
	}

	// 更新酒店违规计数
	updateHotelViolationCount(violation.HotelID)

	recordLog(c, "create", "violation", violation.ID, "创建违规记录: "+violation.Title)

	c.JSON(http.StatusOK, gin.H{"message": "创建成功", "id": violation.ID})
}

// UpdateViolation 更新违规记录
func UpdateViolation(c *gin.Context) {
	id := c.Param("id")
	var violation models.Violation
	if err := database.DB.First(&violation, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "记录不存在"})
		return
	}

	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
		return
	}

	if err := database.DB.Model(&violation).Updates(updates).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新失败"})
		return
	}

	updateHotelViolationCount(violation.HotelID)

	recordLog(c, "update", "violation", violation.ID, "更新违规记录: "+violation.Title)

	c.JSON(http.StatusOK, gin.H{"message": "更新成功"})
}

// DeleteViolation 删除违规记录
func DeleteViolation(c *gin.Context) {
	id := c.Param("id")
	var violation models.Violation
	if err := database.DB.First(&violation, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "记录不存在"})
		return
	}

	hotelID := violation.HotelID
	database.DB.Delete(&violation)

	// 更新酒店违规计数
	updateHotelViolationCount(hotelID)

	recordLog(c, "delete", "violation", violation.ID, "删除违规记录: "+violation.Title)

	c.JSON(http.StatusOK, gin.H{"message": "删除成功"})
}

// updateHotelViolationCount 更新酒店违规统计
func updateHotelViolationCount(hotelID uint) {
	var total, safety, hygiene, price int64
	database.DB.Model(&models.Violation{}).Where("hotel_id = ?", hotelID).Count(&total)
	database.DB.Model(&models.Violation{}).Where("hotel_id = ? AND category = ?", hotelID, "safety").Count(&safety)
	database.DB.Model(&models.Violation{}).Where("hotel_id = ? AND category = ?", hotelID, "hygiene").Count(&hygiene)
	database.DB.Model(&models.Violation{}).Where("hotel_id = ? AND category = ?", hotelID, "price").Count(&price)

	database.DB.Model(&models.Hotel{}).Where("id = ?", hotelID).Updates(map[string]interface{}{
		"violation_count": total,
		"safety_count":    safety,
		"hygiene_count":   hygiene,
		"price_count":     price,
	})
}
