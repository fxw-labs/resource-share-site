/*
Package model defines all data models for the resource share site.

Author: Felix Wang
Email: felixwang.biz@gmail.com
*/

package model

import (
	"time"

	"gorm.io/gorm"
)

// ResourceStatus 资源状态枚举
type ResourceStatus string

const (
	ResourceStatusPending  ResourceStatus = "pending"  // 待审核
	ResourceStatusApproved ResourceStatus = "approved" // 已发布
	ResourceStatusRejected ResourceStatus = "rejected" // 已拒绝
)

// ResourceSource 资源来源枚举
type ResourceSource string

const (
	ResourceSourceManual  ResourceSource = "manual"  // 管理员手动添加
	ResourceSourceUser    ResourceSource = "user"    // 用户上传
	ResourceSourceCrawler ResourceSource = "crawler" // 爬虫抓取
	ResourceSourceExcel   ResourceSource = "excel"   // Excel 导入
)

// MediaType 影视资源类型
type MediaType string

const (
	MediaTypeMovie       MediaType = "movie"       // 电影
	MediaTypeTV          MediaType = "tv"          // 剧集
	MediaTypeAnime       MediaType = "anime"       // 动漫
	MediaTypeDocumentary MediaType = "documentary" // 纪录片
	MediaTypeConcert     MediaType = "concert"     // 演唱会
)

// Resource 资源模型（扩展为影视资源模型）
type Resource struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	// 基本信息
	Title       string    `gorm:"not null;size:200" json:"title" binding:"required,min=1,max=200"`
	Description string    `gorm:"type:text" json:"description"`
	CategoryID  uint      `gorm:"not null;index" json:"category_id"`
	Category    *Category `gorm:"foreignKey:CategoryID" json:"category"`

	// 影视元数据
	OriginalTitle      string    `gorm:"size:200" json:"original_title"`       // 原始片名
	Year               int       `gorm:"index" json:"year"`                    // 上映年份
	MediaType          MediaType `gorm:"size:20;index" json:"media_type"`      // 影视类型
	Genre              string    `gorm:"size:500" json:"genre"`                // 类型标签，如动作,科幻
	Rating             float64   `gorm:"default:0" json:"rating"`              // 豆瓣评分
	VoteCount          int       `gorm:"default:0" json:"vote_count"`          // 评分人数
	IMDBRating         float64   `gorm:"default:0" json:"imdb_rating"`         // IMDB 评分
	TMDBRating         float64   `gorm:"default:0" json:"tmdb_rating"`         // TMDB 评分
	TMDBType           string    `gorm:"size:20" json:"tmdb_type"`             // TMDB 类型
	SeasonNumber       int       `gorm:"default:0" json:"season_number"`       // 季数（剧集/动漫）
	EpisodeCount       int       `gorm:"default:0" json:"episode_count"`       // 总集数
	AKA                string    `gorm:"type:text" json:"aka"`                 // 又名
	Director           string    `gorm:"size:500" json:"director"`             // 导演
	Actors             string    `gorm:"type:text" json:"actors"`              // 演员
	Duration           int       `gorm:"default:0" json:"duration"`            // 片长（分钟）
	Countries          string    `gorm:"size:300" json:"countries"`            // 国家/地区
	HonorInfos         string    `gorm:"type:text" json:"honor_infos"`         // 获奖信息 JSON
	SubjectCollections string    `gorm:"type:text" json:"subject_collections"` // 所属片单 JSON
	Intro              string    `gorm:"type:text" json:"intro"`               // 详细简介

	// 外部 ID（用于关联豆瓣/IMDB/TMDB）
	DoubanID string `gorm:"size:20;index" json:"douban_id"`
	IMDBID   string `gorm:"size:20;index" json:"imdb_id"`
	TMDBID   string `gorm:"size:20;index" json:"tmdb_id"`

	// 图片资源
	CoverURL     string `gorm:"size:500" json:"cover_url"`     // 封面图 URL
	PosterPath   string `gorm:"size:500" json:"poster_path"`   // 海报路径
	BackdropPath string `gorm:"size:500" json:"backdrop_path"` // 背景图路径
	CDNPoster    string `gorm:"size:500" json:"cdn_poster"`    // CDN 海报地址
	CDNBackdrop  string `gorm:"size:500" json:"cdn_backdrop"`  // CDN 背景地址

	// 资源信息（保留原有网盘字段兼容旧数据）
	NetdiskURL  string `gorm:"size:500" json:"netdisk_url"`
	PointsPrice int    `gorm:"default:0;not null" json:"points_price"` // 0 表示免费

	// 来源信息
	Source ResourceSource `gorm:"not null;size:20" json:"source"`

	// 上传者
	UploadedByID uint  `gorm:"not null;index" json:"uploaded_by_id"`
	UploadedBy   *User `gorm:"foreignKey:UploadedByID" json:"uploader"`

	// 状态
	Status ResourceStatus `gorm:"default:'pending';not null;size:20" json:"status"`

	// 审核信息
	ReviewedByID *uint      `gorm:"index" json:"reviewed_by_id"`
	ReviewedBy   *User      `gorm:"foreignKey:ReviewedByID" json:"-"`
	ReviewedAt   *time.Time `json:"reviewed_at"`
	ReviewNotes  string     `gorm:"size:500" json:"review_notes"`

	// 统计信息
	DownloadsCount uint `gorm:"default:0" json:"downloads_count"`
	ViewsCount     uint `gorm:"default:0" json:"views_count"`

	// 标签（使用 JSON 格式存储）
	Tags string `gorm:"type:text;size:1000" json:"tags"`

	// 关联关系
	Comments []Comment      `gorm:"foreignKey:ResourceID" json:"-"`
	Links    []ResourceLink `gorm:"foreignKey:MovieID" json:"-"`

	// 导入任务 ID（如果是导入的）
	ImportTaskID *uint `gorm:"index" json:"import_task_id"`
}

// TableName 指定表名
func (Resource) TableName() string {
	return "resources"
}

// BeforeCreate 创建钩子
func (r *Resource) BeforeCreate(tx *gorm.DB) error {
	// 设置默认状态为待审核
	if r.Status == "" {
		r.Status = ResourceStatusPending
	}

	// 设置默认来源为用户上传
	if r.Source == "" {
		r.Source = ResourceSourceUser
	}

	return nil
}
