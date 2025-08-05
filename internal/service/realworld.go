package service

import (
	v1 "realworld-gokratos/api/realworld/v1"
	"realworld-gokratos/internal/biz"
)

// RealWorldService is a realworld service.
type RealWorldService struct {
	v1.UnimplementedRealWorldServiceServer

	userUc    *biz.UserUsecase
	articleUc *biz.ArticleUsecase
	commentUc *biz.CommentUsecase
}

// NewRealWorldService new a realworld service.
func NewRealWorldService(uuc *biz.UserUsecase, auc *biz.ArticleUsecase, cuc *biz.CommentUsecase) *RealWorldService {
	return &RealWorldService{userUc: uuc, articleUc: auc, commentUc: cuc}
}
