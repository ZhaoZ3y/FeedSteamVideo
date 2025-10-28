// Package service 业务逻辑层package service

package service

import (
	"context"

	"github.com/ZhaoZ3y/feedvideo/internal/models"
	"github.com/ZhaoZ3y/feedvideo/internal/repository"
)

// UserService 用户业务逻辑接口
type UserService interface {
	Register(ctx context.Context, username, email, password string) (*models.User, error)
	Login(ctx context.Context, username, password string) (*models.User, error)
	GetUserByID(ctx context.Context, id uint) (*models.User, error)
	UpdateUserProfile(ctx context.Context, user *models.User) error
	Follow(ctx context.Context, userID, targetID uint) error
	Unfollow(ctx context.Context, userID, targetID uint) error
}

// VideoService 视频业务逻辑接口
type VideoService interface {
	UploadVideo(ctx context.Context, video *models.Video) error
	GetVideoByID(ctx context.Context, id uint) (*models.Video, error)
	ListVideos(ctx context.Context, offset, limit int) ([]*models.Video, error)
	DeleteVideo(ctx context.Context, id uint) error
	UpdateVideoInfo(ctx context.Context, video *models.Video) error
}

// CommentService 评论业务逻辑接口
type CommentService interface {
	CreateComment(ctx context.Context, comment *models.Comment) error
	DeleteComment(ctx context.Context, id uint) error
	GetComments(ctx context.Context, videoID uint, offset, limit int) ([]*models.Comment, error)
}

// InteractionService 互动业务逻辑接口
type InteractionService interface {
	LikeVideo(ctx context.Context, userID, videoID uint) error
	UnlikeVideo(ctx context.Context, userID, videoID uint) error
	ShareVideo(ctx context.Context, userID, videoID uint, shareTo string) error
}

// FeedService 信息流业务逻辑接口
type FeedService interface {
	GetFeed(ctx context.Context, userID uint, offset, limit int) ([]*models.Video, error)
	GetRecommendations(ctx context.Context, userID uint, offset, limit int) ([]*models.Video, error)
}

// SearchService 搜索业务逻辑接口
type SearchService interface {
	SearchVideos(ctx context.Context, query string, offset, limit int) ([]*models.Video, error)
	SearchUsers(ctx context.Context, query string, offset, limit int) ([]*models.User, error)
}

// NotificationService 通知业务逻辑接口
type NotificationService interface {
	GetNotifications(ctx context.Context, userID uint, offset, limit int) ([]*models.Notification, error)
	MarkAsRead(ctx context.Context, notificationID uint) error
	SendNotification(ctx context.Context, notification *models.Notification) error
}

// BaseService 基础业务逻辑层
type BaseService struct {
	userRepo      repository.UserRepository
	videoRepo     repository.VideoRepository
	commentRepo   repository.CommentRepository
	likeRepo      repository.LikeRepository
	followRepo    repository.FollowRepository
}

// NewBaseService 创建基础服务
func NewBaseService(
	userRepo repository.UserRepository,
	videoRepo repository.VideoRepository,
	commentRepo repository.CommentRepository,
	likeRepo repository.LikeRepository,
	followRepo repository.FollowRepository,
) *BaseService {
	return &BaseService{
		userRepo:    userRepo,
		videoRepo:   videoRepo,
		commentRepo: commentRepo,
		likeRepo:    likeRepo,
		followRepo:  followRepo,
	}
}
