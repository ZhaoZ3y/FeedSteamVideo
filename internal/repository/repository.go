// Package repository 数据访问层
package repository

import (
	"context"

	"github.com/ZhaoZ3y/feedvideo/internal/models"
	"gorm.io/gorm"
)

// UserRepository 用户数据访问接口
type UserRepository interface {
	Create(ctx context.Context, user *models.User) error
	GetByID(ctx context.Context, id uint) (*models.User, error)
	GetByUsername(ctx context.Context, username string) (*models.User, error)
	GetByEmail(ctx context.Context, email string) (*models.User, error)
	Update(ctx context.Context, user *models.User) error
	Delete(ctx context.Context, id uint) error
	List(ctx context.Context, offset, limit int) ([]*models.User, error)
}

// VideoRepository 视频数据访问接口
type VideoRepository interface {
	Create(ctx context.Context, video *models.Video) error
	GetByID(ctx context.Context, id uint) (*models.Video, error)
	Update(ctx context.Context, video *models.Video) error
	Delete(ctx context.Context, id uint) error
	ListByUserID(ctx context.Context, userID uint, offset, limit int) ([]*models.Video, error)
	ListPublished(ctx context.Context, offset, limit int) ([]*models.Video, error)
	GetByIDWithUser(ctx context.Context, id uint) (*models.Video, error)
}

// CommentRepository 评论数据访问接口
type CommentRepository interface {
	Create(ctx context.Context, comment *models.Comment) error
	GetByID(ctx context.Context, id uint) (*models.Comment, error)
	ListByVideoID(ctx context.Context, videoID uint, offset, limit int) ([]*models.Comment, error)
	Update(ctx context.Context, comment *models.Comment) error
	Delete(ctx context.Context, id uint) error
}

// LikeRepository 点赞数据访问接口
type LikeRepository interface {
	Create(ctx context.Context, like *models.Like) error
	GetByUserAndTarget(ctx context.Context, userID, targetID uint, targetType string) (*models.Like, error)
	Delete(ctx context.Context, userID, targetID uint, targetType string) error
	CountByTarget(ctx context.Context, targetID uint, targetType string) (int64, error)
}

// FollowRepository 关注数据访问接口
type FollowRepository interface {
	Create(ctx context.Context, follow *models.Follow) error
	GetByFollowerAndFollowing(ctx context.Context, followerID, followingID uint) (*models.Follow, error)
	Delete(ctx context.Context, followerID, followingID uint) error
	GetFollowers(ctx context.Context, userID uint, offset, limit int) ([]*models.User, error)
	GetFollowing(ctx context.Context, userID uint, offset, limit int) ([]*models.User, error)
	GetFollowCount(ctx context.Context, userID uint) (int64, int64, error)
}

// BaseRepository 基础数据访问仓库
type BaseRepository struct {
	db *gorm.DB
}

// NewBaseRepository 创建基础仓库
func NewBaseRepository(db *gorm.DB) *BaseRepository {
	return &BaseRepository{db: db}
}

// GetDB 获取数据库实例
func (r *BaseRepository) GetDB() *gorm.DB {
	return r.db
}
