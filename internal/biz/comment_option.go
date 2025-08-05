package biz

type CommentOption func(*CommentOptions)

type CommentOptions struct {
	ArticleID uint
}

func WithCommentArticleID(id uint) CommentOption {
	return func(opts *CommentOptions) {
		opts.ArticleID = id
	}
}

func NewCommentOptions(opts ...CommentOption) *CommentOptions {
	options := &CommentOptions{}
	for _, opt := range opts {
		opt(options)
	}
	return options
}
