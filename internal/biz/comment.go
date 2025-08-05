package biz

import (
	"context"
	v1 "realworld-gokratos/api/realworld/v1"
	"time"

	"github.com/go-kratos/kratos/v2/errors"
	"github.com/go-kratos/kratos/v2/log"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type Comment struct {
	ID        uint
	CreatedAt time.Time
	UpdatedAt time.Time
	Body      string
	ArticleID uint
	AuthorID  uint
}

type CommentResponse struct {
	Comment
	Author *User
}

type CommentRepo interface {
	List(ctx context.Context, options *CommentOptions) ([]*CommentResponse, error)
	Get(ctx context.Context, id uint) (*CommentResponse, error)
	Create(ctx context.Context, comment *Comment) (*CommentResponse, error)
	Delete(ctx context.Context, id uint) error
}

type CommentUsecase struct {
	repo        CommentRepo
	userRepo    UserRepo
	articleRepo ArticleRepo
	log         *log.Helper
}

func NewCommentUsecase(repo CommentRepo, userRepo UserRepo, articleRepo ArticleRepo, logger log.Logger) *CommentUsecase {
	return &CommentUsecase{repo: repo, userRepo: userRepo, articleRepo: articleRepo, log: log.NewHelper(logger)}
}

func (cu *CommentUsecase) toV1CommentResponse(ctx context.Context, currentUserID uint, comment *CommentResponse) *v1.Comment {
	return &v1.Comment{
		Id:        int32(comment.ID),
		Body:      comment.Body,
		CreatedAt: timestamppb.New(comment.CreatedAt),
		UpdatedAt: timestamppb.New(comment.UpdatedAt),
		Author: &v1.Profile{
			Username:  comment.Author.Username,
			Bio:       comment.Author.Bio,
			Image:     comment.Author.Image,
			Following: cu.userRepo.IsFollowing(ctx, currentUserID, comment.Author.ID),
		},
	}
}

func (cu *CommentUsecase) Add(ctx context.Context, currentUserID uint, slug string, comment *v1.Comment) (*v1.Comment, error) {
	articleID, err := cu.articleRepo.GetIDBySlug(ctx, slug)
	if err != nil {
		return nil, err
	}
	response, err := cu.repo.Create(ctx, &Comment{Body: comment.GetBody(), ArticleID: articleID, AuthorID: currentUserID})
	if err != nil {
		return nil, err
	}
	return cu.toV1CommentResponse(ctx, currentUserID, response), nil
}

func (cu *CommentUsecase) List(ctx context.Context, currentUserID uint, slug string) ([]*v1.Comment, error) {
	articleID, err := cu.articleRepo.GetIDBySlug(ctx, slug)
	if err != nil {
		return nil, err
	}
	comments, err := cu.repo.List(ctx, &CommentOptions{ArticleID: articleID})
	if err != nil {
		return nil, err
	}
	responses := make([]*v1.Comment, 0, len(comments))
	for i := range comments {
		responses = append(responses, cu.toV1CommentResponse(ctx, currentUserID, comments[i]))
	}
	return responses, nil
}

func (cu *CommentUsecase) Delete(ctx context.Context, currentUserID uint, id uint) error {
	comment, err := cu.repo.Get(ctx, id)
	if err != nil {
		return err
	}
	if comment.AuthorID != currentUserID {
		return errors.Forbidden("FORBIDDEN", "you can only delete your own comments")
	}
	return cu.repo.Delete(ctx, id)
}
