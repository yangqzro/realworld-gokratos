package server

import (
	"context"
	"slices"

	"github.com/go-kratos/kratos/v2/middleware/selector"
)

const Bearer = "Token"

func NotApplyList() selector.MatchFunc {
	list := []string{
		"/realworld.v1.RealWorldService/Login",
		"/realworld.v1.RealWorldService/Register",
	}
	return func(ctx context.Context, operation string) bool {
		return !slices.Contains(list, operation)
	}
}

var WhiteList = []string{
	"/realworld.v1.RealWorldService/GetProfile",   // optional
	"/realworld.v1.RealWorldService/ListArticles", // optional
	"/realworld.v1.RealWorldService/GetArticle",
	"/realworld.v1.RealWorldService/ListComments", // optional
	"/realworld.v1.RealWorldService/ListTags",
}
