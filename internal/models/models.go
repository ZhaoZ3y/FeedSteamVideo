// Package models 数据模型定义
package models

import (
	"database/sql"
	"time"
)

// BaseModel 基础模型，包含公共字段
type BaseModel struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt sql.NullTime   `gorm:"index" json:"deleted_at,omitempty"`
}

// User 用户模型
type User struct {
	BaseModel
	Username     string `gorm:"index;uniqueIndex;size:255" json:"username"`
	Email        string `gorm:"index;uniqueIndex;size:255" json:"email"`
	Password     string `gorm:"size:255" json:"-"`
	Avatar       string `json:"avatar"`
	Biography    string `gorm:"size:500" json:"biography"`
	FollowCount  int64  `json:"follow_count"`
	FollowerCount int64 `json:"follower_count"`
	Status       int    `json:"status"` // 0: 正常, 1: 禁用
}

// TableName 指定表名
func (User) TableName() string {
	return "users"
}

// Video 视频模型
type Video struct {
	BaseModel
	UserID       uint      `gorm:"index" json:"user_id"`
	Title        string    `gorm:"index;size:255" json:"title"`
	Description  string    `gorm:"size:1000" json:"description"`
	CoverURL     string    `json:"cover_url"`
	VideoURL     string    `json:"video_url"`
	Duration     int64     `json:"duration"` // 视频时长（秒）
	ViewCount    int64     `json:"view_count"`
	LikeCount    int64     `json:"like_count"`
	CommentCount int64     `json:"comment_count"`
	ShareCount   int64     `json:"share_count"`
	Status       int       `json:"status"`       // 0: 草稿, 1: 已发布, 2: 审核中, 3: 被拒绝
	Category     string    `gorm:"index;size:50" json:"category"`
	Tags         string    `gorm:"size:500" json:"tags"` // JSON 格式的标签数组
	PublishedAt  *time.Time `json:"published_at"`
	User         *User     `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

// TableName 指定表名
func (Video) TableName() string {
	return "videos"
}

// Comment 评论模型
type Comment struct {
	BaseModel
	VideoID   uint       `gorm:"index" json:"video_id"`
	UserID    uint       `gorm:"index" json:"user_id"`
	Content   string     `gorm:"size:2000" json:"content"`
	LikeCount int64      `json:"like_count"`
	ParentID  *uint      `json:"parent_id"` // 父评论 ID，用于回复
	Status    int        `json:"status"`    // 0: 正常, 1: 隐藏, 2: 删除
	Video     *Video     `gorm:"foreignKey:VideoID" json:"video,omitempty"`
	User      *User      `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

// TableName 指定表名
func (Comment) TableName() string {
	return "comments"
}

// Like 点赞模型
type Like struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"index" json:"user_id"`
	TargetID  uint      `gorm:"index" json:"target_id"` // 被点赞的对象 ID
	TargetType string   `gorm:"index;size:50" json:"target_type"` // video, comment
	CreatedAt time.Time `json:"created_at"`
}

// TableName 指定表名
func (Like) TableName() string {
	return "likes"
}

// Follow 关注模型
type Follow struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	FollowerID  uint      `gorm:"index" json:"follower_id"` // 粉丝
	FollowingID uint      `gorm:"index" json:"following_id"` // 被关注者
	CreatedAt   time.Time `json:"created_at"`
}

// TableName 指定表名
func (Follow) TableName() string {
	return "follows"
}

// Share 分享模型
type Share struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	UserID     uint      `gorm:"index" json:"user_id"`
	VideoID    uint      `gorm:"index" json:"video_id"`
	ShareTo    string    `gorm:"size:50" json:"share_to"` // 分享到的平台：wechat, qq, weibo
	CreatedAt  time.Time `json:"created_at"`
}

// TableName 指定表名
func (Share) TableName() string {
	return "shares"
}

// Notification 通知模型
type Notification struct {
	BaseModel
	UserID      uint   `gorm:"index" json:"user_id"`
	FromUserID  uint   `json:"from_user_id"`
	Type        string `gorm:"size:50" json:"type"`   // like, comment, follow, share
	TargetID    uint   `json:"target_id"`             // 相关资源 ID
	TargetType  string `gorm:"size:50" json:"target_type"`
	Content     string `gorm:"size:500" json:"content"`
	IsRead      bool   `gorm:"index" json:"is_read"`
	FromUser    *User  `gorm:"foreignKey:FromUserID" json:"from_user,omitempty"`
}

// TableName 指定表名
func (Notification) TableName() string {
	return "notifications"
}
