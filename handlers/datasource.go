package handlers

import (
	"math"
	"net/http"
	"strconv"

	"hotel-watchdog-admin/database"
	"hotel-watchdog-admin/models"

	"github.com/gin-gonic/gin"
)

// DataSourcesPage 数据源管理页面
func DataSourcesPage(c *gin.Context) {
	c.HTML(http.StatusOK, "datasources.html", gin.H{
		"title":      "数据源管理 — Hotel Watchdog 管理后台",
		"pageTitle":  "数据源管理",
		"activeMenu": "datasources",
		"username":   c.GetString("username"),
		"role":       c.GetString("role"),
	})
}

// GetDataSources 获取数据源列表
func GetDataSources(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "15"))

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 15
	}

	var total int64
	database.DB.Model(&models.DataSource{}).Count(&total)

	var sources []models.DataSource
	database.DB.Order("id DESC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&sources)

	c.JSON(http.StatusOK, models.PaginatedResponse{
		Items:      sources,
		Total:      total,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: int(math.Ceil(float64(total) / float64(pageSize))),
	})
}

// CreateDataSource 创建数据源
func CreateDataSource(c *gin.Context) {
	var source models.DataSource
	if err := c.ShouldBindJSON(&source); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
		return
	}
	if err := database.DB.Create(&source).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建失败"})
		return
	}
	recordLog(c, "create", "datasource", source.ID, "创建数据源: "+source.Name)
	c.JSON(http.StatusOK, gin.H{"message": "创建成功", "id": source.ID})
}

// UpdateDataSource 更新数据源
func UpdateDataSource(c *gin.Context) {
	id := c.Param("id")
	var source models.DataSource
	if err := database.DB.First(&source, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "数据源不存在"})
		return
	}
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
		return
	}
	database.DB.Model(&source).Updates(updates)
	recordLog(c, "update", "datasource", source.ID, "更新数据源: "+source.Name)
	c.JSON(http.StatusOK, gin.H{"message": "更新成功"})
}

// DeleteDataSource 删除数据源
func DeleteDataSource(c *gin.Context) {
	id := c.Param("id")
	var source models.DataSource
	if err := database.DB.First(&source, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "数据源不存在"})
		return
	}
	database.DB.Delete(&source)
	recordLog(c, "delete", "datasource", source.ID, "删除数据源: "+source.Name)
	c.JSON(http.StatusOK, gin.H{"message": "删除成功"})
}
