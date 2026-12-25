package database

import (
	"os"
	"path/filepath"
	"time"

	"hotel-watchdog-admin/models"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func Init(dbPath string) error {
	// 确保数据目录存在
	dir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	db, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
	})
	if err != nil {
		return err
	}

	DB = db

	// 自动迁移
	if err := DB.AutoMigrate(
		&models.User{},
		&models.Hotel{},
		&models.Violation{},
		&models.DataSource{},
		&models.OperationLog{},
		&models.Sentiment{},
	); err != nil {
		return err
	}

	// 种子数据
	seed()

	return nil
}

func seed() {
	// 创建默认管理员
	var count int64
	DB.Model(&models.User{}).Where("username = ?", "admin").Count(&count)
	if count == 0 {
		if adminPwd := os.Getenv("ADMIN_PASSWORD"); adminPwd != "" {
			hash, _ := bcrypt.GenerateFromPassword([]byte(adminPwd), bcrypt.DefaultCost)
			DB.Create(&models.User{
				Username: "admin",
				Password: string(hash),
				RealName: "系统管理员",
				Role:     "admin",
				Status:   "active",
			})
		}
	}

	// 创建示例数据源
	DB.Model(&models.DataSource{}).Where("name = ?", "北京市东城区卫健委").Count(&count)
	if count == 0 {
		DB.Create(&models.DataSource{
			Name:       "北京市东城区卫健委",
			SourceType: "government",
			URL:        "https://example.gov.cn/health",
			Status:     "online",
		})
		DB.Create(&models.DataSource{
			Name:       "上海市市场监管局",
			SourceType: "government",
			URL:        "https://example.gov.cn/market",
			Status:     "online",
		})
		DB.Create(&models.DataSource{
			Name:       "广东省消防救援总队",
			SourceType: "government",
			URL:        "https://example.gov.cn/fire",
			Status:     "warning",
		})
	}

	// 创建示例酒店和违规记录
	DB.Model(&models.Hotel{}).Count(&count)
	if count == 0 {
		hotels := []models.Hotel{
			{Name: "如家酒店（北京王府井店）", Brand: "如家酒店集团", Address: "北京市东城区王府井大街218号", Province: "北京市", City: "北京市", District: "东城区", ViolationCount: 3, SafetyCount: 1, HygieneCount: 1, PriceCount: 1, Status: "active", Source: "北京市卫健委"},
			{Name: "七天连锁酒店（上海外滩店）", Brand: "七天酒店集团", Address: "上海市黄浦区中山东一路18号", Province: "上海市", City: "上海市", District: "黄浦区", ViolationCount: 1, HygieneCount: 1, Status: "active", Source: "上海市市场监管局"},
			{Name: "锦江之星（广州天河店）", Brand: "锦江国际集团", Address: "广州市天河区天河路228号", Province: "广东省", City: "广州市", District: "天河区", ViolationCount: 0, Status: "active"},
			{Name: "汉庭酒店（深圳南山店）", Brand: "华住集团", Address: "深圳市南山区科技园路88号", Province: "广东省", City: "深圳市", District: "南山区", ViolationCount: 2, SafetyCount: 2, Status: "reviewing", Source: "深圳市消防救援支队"},
			{Name: "全季酒店（杭州西湖店）", Brand: "华住集团", Address: "杭州市上城区湖滨路55号", Province: "浙江省", City: "杭州市", District: "上城区", ViolationCount: 1, PriceCount: 1, Status: "active", Source: "杭州市市场监管局"},
			{Name: "桔子酒店（成都春熙路店）", Brand: "华住集团", Address: "成都市锦江区春熙路128号", Province: "四川省", City: "成都市", District: "锦江区", ViolationCount: 2, HygieneCount: 2, Status: "active", Source: "成都市卫健委"},
			{Name: "亚朵酒店（南京新街口店）", Brand: "亚朵集团", Address: "南京市秦淮区中山南路100号", Province: "江苏省", City: "南京市", District: "秦淮区", ViolationCount: 0, Status: "active"},
			{Name: "维也纳酒店（厦门思明店）", Brand: "维也纳酒店集团", Address: "厦门市思明区鹭江道288号", Province: "福建省", City: "厦门市", District: "思明区", ViolationCount: 1, SafetyCount: 1, Status: "abnormal", Source: "厦门市消防救援支队"},
		}

		for i := range hotels {
			DB.Create(&hotels[i])

			if hotels[i].ViolationCount > 0 {
				if hotels[i].SafetyCount > 0 {
					DB.Create(&models.Violation{
						HotelID: hotels[i].ID, HotelName: hotels[i].Name,
						Category: "safety", Title: "消防违规",
						Description: "未按规定设置消防设施，疏散通道堆放杂物",
						PenaltyResult: "罚款5000元", PenaltyNo: "消行罚决字[2025]第0127号",
						PenaltyAgency: "消防救援支队", SourceType: "government",
					})
				}
				if hotels[i].HygieneCount > 0 {
					DB.Create(&models.Violation{
						HotelID: hotels[i].ID, HotelName: hotels[i].Name,
						Category: "hygiene", Title: "卫生检查不合格",
						Description: "客房布草未做到一客一换，消毒间设施不完善",
						PenaltyResult: "警告并处罚款3000元", PenaltyNo: "卫公罚字[2025]第0089号",
						PenaltyAgency: "卫健委", SourceType: "government",
					})
				}
				if hotels[i].PriceCount > 0 {
					DB.Create(&models.Violation{
						HotelID: hotels[i].ID, HotelName: hotels[i].Name,
						Category: "price", Title: "价格欺诈",
						Description: "虚构原价进行价格比较，属价格欺诈行为",
						PenaltyResult: "处违法所得3倍罚款", PenaltyNo: "市监罚字[2025]第0034号",
						PenaltyAgency: "市场监督管理局", SourceType: "government",
					})
				}
			}
		}

		// 种子舆情数据
		seedSentiments()
	}
}

func seedSentiments() {
	var count int64
	DB.Model(&models.Sentiment{}).Count(&count)
	if count > 0 {
		return
	}

	now := time.Now()
	sentiments := []models.Sentiment{
		{HotelName: "如家酒店（北京王府井店）", Title: "如家北京王府井店被曝卫生问题引发热议", Source: "微博", SourceURL: "https://weibo.com/example/001", Sentiment: "negative", Summary: "有网友发帖称入住后发现床单有明显污渍，质疑酒店一客一换的执行情况。该帖文获得超过2万次转发，引发广泛讨论。", Influence: 23000, Author: "用户@旅行者小王", PublishedAt: now.Add(-12 * time.Hour), Status: "unread", Tags: "卫生,床单,投诉"},
		{HotelName: "维也纳酒店（厦门思明店）", Title: "维也纳厦门店被投诉夜间噪音扰民", Source: "抖音", SourceURL: "https://douyin.com/example/003", Sentiment: "negative", Summary: "多名网友在抖音发布视频投诉维也纳酒店厦门思明店夜间施工噪音严重，影响住客休息。视频播放量累计超50万。", Influence: 52000, Author: "厦门本地资讯", PublishedAt: now.Add(-6 * time.Hour), Status: "unread", Tags: "噪音,投诉,卫生"},
		{HotelName: "锦江之星（广州天河店）", Title: "锦江之星广州天河店电梯故障引发安全担忧", Source: "微博", SourceURL: "https://weibo.com/example/007", Sentiment: "negative", Summary: "网友反映锦江之星广州天河店电梯频繁出现异响和停运，质疑酒店设备维护不及时。消防部门已介入检查。", Influence: 15800, Author: "广州同城", PublishedAt: now.Add(-18 * time.Hour), Status: "unread", Tags: "安全,电梯,投诉"},
		{HotelName: "七天连锁酒店（上海外滩店）", Title: "七天连锁上海外滩店被指虚假宣传，消费者要求退款", Source: "微博", SourceURL: "https://weibo.com/example/008", Sentiment: "negative", Summary: "消费者投诉七天连锁上海外滩店在网络平台标注'步行至外滩仅200米'，实际距离超过800米，质疑商家虚假宣传。12315已介入调解。", Influence: 41000, Author: "消费者权益保护", PublishedAt: now.Add(-8 * time.Hour), Status: "unread", Tags: "虚假宣传,投诉,消费者"},
		{HotelName: "全季酒店（杭州西湖店）", Title: "全季杭州西湖店遭曝光：客人信息泄露", Source: "小红书", SourceURL: "https://xiaohongshu.com/example/009", Sentiment: "negative", Summary: "有住客在小红书发帖称入住全季酒店后频繁收到骚扰电话和短信，怀疑个人信息遭到泄露。帖子获得超过1.5万次转发，引发广泛关注。", Influence: 35000, Author: "用户@隐私保护者", PublishedAt: now.Add(-3 * time.Hour), Status: "unread", Tags: "隐私,信息安全,投诉"},
		{HotelName: "汉庭酒店（深圳南山店）", Title: "汉庭深圳南山店被曝客房摄像头偷拍事件", Source: "抖音", SourceURL: "https://douyin.com/example/010", Sentiment: "negative", Summary: "抖音博主发视频称在汉庭深圳南山店客房发现隐蔽摄像头，视频播放量突破200万。酒店方面已报警处理，警方正在调查。", Influence: 210000, Author: "深圳同城聚焦", PublishedAt: now.Add(-1 * time.Hour), Status: "unread", Tags: "隐私,安全,摄像头,严重"},
		{HotelName: "桔子酒店（成都春熙路店）", Title: "桔子酒店成都春熙路店食品安全投诉", Source: "点评网站", SourceURL: "https://dianping.com/example/011", Sentiment: "negative", Summary: "多名住客在大众点评投诉桔子酒店提供的早餐存在食品变质问题，有用户称食用后出现腹泻症状。市场监管部门已介入调查。", Influence: 8900, Author: "多位用户", PublishedAt: now.Add(-24 * time.Hour), Status: "unread", Tags: "食品安全,投诉,卫生"},
		{HotelName: "亚朵酒店（南京新街口店）", Title: "亚朵南京新街口店被曝强制消费会员卡", Source: "微博", SourceURL: "https://weibo.com/example/012", Sentiment: "negative", Summary: "网友爆料亚朵酒店南京新街口店在办理入住时强制客人购买会员卡，否则不予入住。话题登上微博热搜，阅读量超800万。", Influence: 820000, Author: "凤凰网财经", PublishedAt: now.Add(-4 * time.Hour), Status: "unread", Tags: "强制消费,投诉,热搜"},
	}

	for i := range sentiments {
		// 尝试关联数据库中的酒店
		var hotel models.Hotel
		if err := DB.Where("name = ?", sentiments[i].HotelName).First(&hotel).Error; err == nil {
			sentiments[i].HotelID = hotel.ID
		}
		DB.Create(&sentiments[i])
	}
}
