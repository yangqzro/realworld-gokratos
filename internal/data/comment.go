package data

import (
	"context"
	"realworld-gokratos/internal/biz"

	"github.com/go-kratos/kratos/v2/errors"
	"gorm.io/gorm"
)

type Comment struct {
	gorm.Model
	Body      string `gorm:"type:text;not null;comment:评论内容"`
	ArticleID uint   `gorm:"not null;comment:文章ID"`
	AuthorID  uint   `gorm:"not null;comment:作者用户ID"`
	Author    User   `gorm:"foreignKey:ID;references:AuthorID;"`
}

type commentRepo struct {
	data *Data
}

func NewCommentRepo(data *Data) biz.CommentRepo {
	return &commentRepo{data: data}
}

func toCommentResponse(c *Comment) *biz.CommentResponse {
	return &biz.CommentResponse{
		Comment: biz.Comment{
			ID:        c.ID,
			CreatedAt: c.CreatedAt,
			UpdatedAt: c.UpdatedAt,
			Body:      c.Body,
			ArticleID: c.ArticleID,
			AuthorID:  c.AuthorID,
		},
		Author: toUserBiz(&c.Author),
	}
}

func (r *commentRepo) List(ctx context.Context, options *biz.CommentOptions) ([]*biz.CommentResponse, error) {
	comments := make([]Comment, 0)
	err := r.data.engine.WithContext(ctx).Where("article_id = ?", options.ArticleID).Preload("Author").Find(&comments).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.NotFound("COMMENT_NOT_FOUND", "comment not found by article id")
		}
		return nil, err
	}
	bizComments := make([]*biz.CommentResponse, len(comments))
	for i, comment := range comments {
		bizComments[i] = toCommentResponse(&comment)
	}
	return bizComments, nil
}

func (r *commentRepo) Get(ctx context.Context, id uint) (*biz.CommentResponse, error) {
	comment := new(Comment)
	err := r.data.engine.WithContext(ctx).Where("id = ?", id).Preload("Author").First(comment).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.NotFound("COMMENT_NOT_FOUND", "comment not found by id")
		}
		return nil, err
	}
	return toCommentResponse(comment), nil
}

func (r *commentRepo) Create(ctx context.Context, in *biz.Comment) (*biz.CommentResponse, error) {
	comment := &Comment{Body: in.Body, ArticleID: in.ArticleID, AuthorID: in.AuthorID}
	if err := r.data.engine.WithContext(ctx).Create(comment).Error; err != nil {
		return nil, err
	}
	return r.Get(ctx, comment.ID)
}

func (r *commentRepo) Delete(ctx context.Context, id uint) error {
	return r.data.engine.WithContext(ctx).Where("id = ?", id).Delete(&Comment{}).Error
}
