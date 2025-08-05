package service

import (
	"context"
	"net/http"
	v1 "realworld-gokratos/api/realworld/v1"
	"realworld-gokratos/internal/pkg/auth/jwtx"

	"github.com/go-kratos/kratos/v2/errors"
)

func (s *RealWorldService) CreateComment(ctx context.Context, req *v1.CreateCommentRequest) (*v1.CreateCommentResponse, error) {
	body := req.GetComment().GetBody()
	if body == "" {
		return nil, errors.New(http.StatusUnprocessableEntity, "INVALID_ARGUMENT", "body is empty")
	}
	comment, err := s.commentUc.Add(ctx, jwtx.ExtractUserIdFromContext(ctx), req.GetSlug(), req.GetComment())
	if err != nil {
		return nil, err
	}
	return &v1.CreateCommentResponse{Comment: comment}, nil
}

func (s *RealWorldService) ListComments(ctx context.Context, req *v1.ListCommentsRequest) (*v1.ListCommentsResponse, error) {
	comments, err := s.commentUc.List(ctx, jwtx.ExtractUserIdFromContext(ctx), req.GetSlug())
	if err != nil {
		return nil, err
	}
	return &v1.ListCommentsResponse{Comments: comments}, nil
}

func (s *RealWorldService) DeleteComment(ctx context.Context, req *v1.DeleteCommentRequest) (*v1.DeleteCommentResponse, error) {
	err := s.commentUc.Delete(ctx, jwtx.ExtractUserIdFromContext(ctx), uint(req.GetId()))
	if err != nil {
		return nil, err
	}
	return &v1.DeleteCommentResponse{}, nil
}
