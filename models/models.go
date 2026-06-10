package models

import "time"

// User 后台管理员用户
type User struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	Username  string    `json:"username" gorm:"uniqueIndex;size:64;not null"`
	Password  string    `json:"-" gorm:"size:255;not null"`
	RealName  string    `json:"real_name" gorm:"size:64"`
	Avatar    string    `json:"avatar" gorm:"size:255"`
	Role      string    `json:"role" gorm:"size:20;default:editor"` // admin / editor / viewer
	Status    string    `json:"status" gorm:"size:20;default:active"`
	LastLogin time.Time `json:"last_login"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Hotel 酒店
type Hotel struct {
	ID              uint      `json:"id" gorm:"primaryKey"`
	Name            string    `json:"name" gorm:"size:255;not null;index"`
	Brand           string    `json:"brand" gorm:"size:128"`
	Address         string    `json:"address" gorm:"size:512"`
	Province        string    `json:"province" gorm:"size:64;index"`
	City            string    `json:"city" gorm:"size:64;index"`
	District        string    `json:"district" gorm:"size:64"`
	ViolationCount  int       `json:"violation_count" gorm:"default:0"`
	SafetyCount     int       `json:"safety_count" gorm:"default:0"`
	HygieneCount    int       `json:"hygiene_count" gorm:"default:0"`
	PriceCount      int       `json:"price_count" gorm:"default:0"`
	Status          string    `json:"status" gorm:"size:20;default:active;index"` // active / reviewing / abnormal
	Source          string    `json:"source" gorm:"size:255"`
	LastDataUpdate  time.Time `json:"last_data_update"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// Violation 违规记录
type Violation struct {
	ID            uint      `json:"id" gorm:"primaryKey"`
	HotelID       uint      `json:"hotel_id" gorm:"index;not null"`
	HotelName     string    `json:"hotel_name" gorm:"size:255"`
	Category      string    `json:"category" gorm:"size:20;not null;index"` // safety / hygiene / price
	Title         string    `json:"title" gorm:"size:255;not null"`
	Description   string    `json:"description" gorm:"type:text"`
	PenaltyResult string    `json:"penalty_result" gorm:"size:512"`
	PenaltyAmount float64   `json:"penalty_amount"`
	PenaltyNo     string    `json:"penalty_no" gorm:"size:128;index"`
	PenaltyAgency string    `json:"penalty_agency" gorm:"size:255"`
	PenaltyDate   time.Time `json:"penalty_date" gorm:"index"`
	SourceType    string    `json:"source_type" gorm:"size:30"`     // government / third_party
	SourceURL     string    `json:"source_url" gorm:"size:512"`
	Status        string    `json:"status" gorm:"size:20;default:published"` // draft / published / archived
	PublishedAt   time.Time `json:"published_at"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`

	Hotel Hotel `json:"hotel,omitempty" gorm:"foreignKey:HotelID"`
}

// DataSource 数据来源
type DataSource struct {
	ID            uint      `json:"id" gorm:"primaryKey"`
	Name          string    `json:"name" gorm:"size:255;not null"`
	SourceType    string    `json:"source_type" gorm:"size:30;not null"` // government / third_party
	URL           string    `json:"url" gorm:"size:512"`
	Status        string    `json:"status" gorm:"size:20;default:online"` // online / warning / offline / pending
	LastSyncAt    time.Time `json:"last_sync_at"`
	RecordsCount  int       `json:"records_count" gorm:"default:0"`
	SyncFrequency string    `json:"sync_frequency" gorm:"size:30;default:daily"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// OperationLog 操作日志
type OperationLog struct {
	ID         uint      `json:"id" gorm:"primaryKey"`
	UserID     uint      `json:"user_id"`
	Username   string    `json:"username" gorm:"size:64"`
	Action     string    `json:"action" gorm:"size:50;not null"` // create / update / delete / export / import
	Resource   string    `json:"resource" gorm:"size:50"`        // hotel / violation / user / datasource
	ResourceID uint      `json:"resource_id"`
	Detail     string    `json:"detail" gorm:"type:text"`
	IP         string    `json:"ip" gorm:"size:45"`
	CreatedAt  time.Time `json:"created_at"`
}

// --- API Request/Response types ---

// LoginRequest 登录请求
type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// LoginResponse 登录响应
type LoginResponse struct {
	Token    string `json:"token"`
	UserID   uint   `json:"user_id"`
	Username string `json:"username"`
	RealName string `json:"real_name"`
	Role     string `json:"role"`
}

// PaginatedResponse 分页响应
type PaginatedResponse struct {
	Items      interface{} `json:"items"`
	Total      int64       `json:"total"`
	Page       int         `json:"page"`
	PageSize   int         `json:"page_size"`
	TotalPages int         `json:"total_pages"`
}

// DashboardStats 仪表盘统计
type DashboardStats struct {
	TotalHotels    int64   `json:"total_hotels"`
	TotalViolations int64  `json:"total_violations"`
	MonthlyQueries  int64  `json:"monthly_queries"`
	AvgDataFreshness float64 `json:"avg_data_freshness"` // hours

	SafetyCount  int64 `json:"safety_count"`
	HygieneCount int64 `json:"hygiene_count"`
	PriceCount   int64 `json:"price_count"`

	ActiveHotels  int64 `json:"active_hotels"`
	ReviewingHotels int64 `json:"reviewing_hotels"`
	AbnormalHotels  int64 `json:"abnormal_hotels"`

	TrendHotels      float64 `json:"trend_hotels"`
	TrendViolations  float64 `json:"trend_violations"`
	TrendQueries     float64 `json:"trend_queries"`
	TrendFreshness   float64 `json:"trend_freshness"`
}

// ViolationTrend 违规趋势
type ViolationTrend struct {
	Date    string `json:"date"`
	Safety  int    `json:"safety"`
	Hygiene int    `json:"hygiene"`
	Price   int    `json:"price"`
}

// CityDistribution 城市分布
type CityDistribution struct {
	City  string `json:"city"`
	Count int    `json:"count"`
}

// Sentiment 舆情监控
type Sentiment struct {
	ID          uint      `json:"id" gorm:"primaryKey"`
	HotelID     uint      `json:"hotel_id" gorm:"index;default:0"`
	HotelName   string    `json:"hotel_name" gorm:"size:255;index"`
	Title       string    `json:"title" gorm:"size:512;not null"`
	Source      string    `json:"source" gorm:"size:128;not null"`      // 来源：微博/小红书/抖音/新闻媒体/点评网站
	SourceURL   string    `json:"source_url" gorm:"size:1024"`
	Sentiment   string    `json:"sentiment" gorm:"size:10;not null;index"` // positive / neutral / negative
	Summary     string    `json:"summary" gorm:"type:text"`
	Influence   int       `json:"influence" gorm:"default:0"`           // 影响力指数（阅读/转发/评论加权）
	Author      string    `json:"author" gorm:"size:128"`               // 作者/发布者
	PublishedAt time.Time `json:"published_at" gorm:"index"`
	Status      string    `json:"status" gorm:"size:20;default:unread"` // unread / reviewed / archived
	Tags        string    `json:"tags" gorm:"size:512"`                 // 逗号分隔的关键词标签
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	Hotel Hotel `json:"hotel,omitempty" gorm:"foreignKey:HotelID"`
}
