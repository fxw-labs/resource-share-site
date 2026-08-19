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

// LinkType 下载链接类型
type LinkType string

const (
	LinkTypeMagnet  LinkType = "magnet"  // 磁力链接
	LinkTypeEd2k    LinkType = "ed2k"    // 电驴链接
	LinkTypeThunder LinkType = "thunder" // 迅雷链接
	LinkTypeBaidu   LinkType = "baidu"   // 百度网盘
	LinkTypeAliyun  LinkType = "aliyun"  // 阿里云盘
	LinkTypeQuark   LinkType = "quark"   // 夸克网盘
	LinkTypeXunlei  LinkType = "xunlei"  // 迅雷云盘
	LinkType115     LinkType = "115"     // 115 网盘
	LinkTypeOther   LinkType = "other"   // 其他
)

// LinkSource 链接来源
type LinkSource string

const (
	LinkSourceUser    LinkSource = "user"    // 用户提交
	LinkSourceCrawler LinkSource = "crawler" // 爬虫抓取
	LinkSourceAdmin   LinkSource = "admin"   // 管理员添加
)

// LinkStatus 链接状态
type LinkStatus string

const (
	LinkStatusActive   LinkStatus = "active"   // 有效
	LinkStatusDead     LinkStatus = "dead"     // 失效
	LinkStatusReported LinkStatus = "reported" // 被举报
	LinkStatusBanned   LinkStatus = "banned"   // 已封禁
)

// ResourceLink 资源下载链接模型
// 一条影视资源（Resource）可以对应多个下载链接
type ResourceLink struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	// 关联的影视资源
	MovieID uint     `gorm:"not null;index" json:"movie_id"`
	Movie   Resource `gorm:"foreignKey:MovieID" json:"-"`

	// 外部 ID（方便直接按豆瓣/IMDB/TMDB 查询链接）
	DoubanID string `gorm:"size:20;index" json:"douban_id"`
	IMDBID   string `gorm:"size:20;index" json:"imdb_id"`
	TMDBID   string `gorm:"size:20;index" json:"tmdb_id"`

	// 链接信息
	LinkType       LinkType   `gorm:"size:20;index;not null" json:"link_type"`   // 链接类型
	LinkName       string     `gorm:"size:200" json:"link_name"`                 // 链接名称，如"蓝光 1080P"
	LinkSource     LinkSource `gorm:"size:20;index;not null" json:"link_source"` // 来源
	LinkResolution string     `gorm:"size:50" json:"link_resolution"`            // 分辨率，如 4K / 1080P
	LinkSize       string     `gorm:"size:50" json:"link_size"`                  // 文件大小，如 12.5GB
	LinkURL        string     `gorm:"type:text;not null" json:"link_url"`        // 实际链接
	LinkURLHash    string     `gorm:"size:64;index" json:"link_url_hash"`        // 链接哈希，用于去重

	// 附加信息
	TagJSON    string `gorm:"type:text" json:"tag_json"`             // 扩展标签 JSON
	UnlockCost int    `gorm:"default:0;not null" json:"unlock_cost"` // 解锁所需积分，0 免费

	// 状态
	Status    LinkStatus `gorm:"default:'active';not null;size:20;index" json:"status"`
	IsDeleted bool       `gorm:"default:false;index" json:"is_deleted"` // 逻辑删除标记
}

// TableName 指定表名
func (ResourceLink) TableName() string {
	return "resource_links"
}

// BeforeCreate 创建钩子
func (l *ResourceLink) BeforeCreate(tx *gorm.DB) error {
	if l.Status == "" {
		l.Status = LinkStatusActive
	}
	if l.LinkSource == "" {
		l.LinkSource = LinkSourceUser
	}
	return nil
}
