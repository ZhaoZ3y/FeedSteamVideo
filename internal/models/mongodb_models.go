// Package models MongoDB 文档模型
package models

import "time"

// UserActivityLog 用户活动日志
type UserActivityLog struct {
	ID        string    `bson:"_id,omitempty"`
	UserID    uint      `bson:"user_id"`
	Action    string    `bson:"action"` // view, like, comment, share
	TargetID  uint      `bson:"target_id"`
	TargetType string   `bson:"target_type"` // video, user
	CreatedAt time.Time `bson:"created_at"`
}

// VideoStatistics 视频统计数据
type VideoStatistics struct {
	ID            string    `bson:"_id,omitempty"`
	VideoID       uint      `bson:"video_id"`
	ViewCount     int64     `bson:"view_count"`
	LikeCount     int64     `bson:"like_count"`
	CommentCount  int64     `bson:"comment_count"`
	ShareCount    int64     `bson:"share_count"`
	LastUpdatedAt time.Time `bson:"last_updated_at"`
}

// UserBehavior 用户行为分析
type UserBehavior struct {
	ID              string    `bson:"_id,omitempty"`
	UserID          uint      `bson:"user_id"`
	ViewedVideoIDs  []uint    `bson:"viewed_video_ids"`
	LikedVideoIDs   []uint    `bson:"liked_video_ids"`
	FollowingIDs    []uint    `bson:"following_ids"`
	LastActiveAt    time.Time `bson:"last_active_at"`
}
