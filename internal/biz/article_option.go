package biz

type ArticleOption func(*ArticleOptions)

type ArticleOptions struct {
	Author    string
	Favorited string
	Tag       string
	Limit     int
	Offset    int
}

const (
	DEFAULT_LIMIT  = 20
	DEFAULT_OFFSET = 0
)

func WithArticleTag(tag string) ArticleOption {
	return func(opts *ArticleOptions) {
		opts.Tag = tag
	}
}

func WithArticleAuthor(author string) ArticleOption {
	return func(opts *ArticleOptions) {
		opts.Author = author
	}
}

func WithArticleFavorited(favorited string) ArticleOption {
	return func(opts *ArticleOptions) {
		opts.Favorited = favorited
	}
}

func WithArticleLimit(limit int) ArticleOption {
	return func(opts *ArticleOptions) {
		if limit <= 0 {
			limit = DEFAULT_LIMIT
		}
		opts.Limit = limit
	}
}

func WithArticleOffset(offset int) ArticleOption {
	return func(opts *ArticleOptions) {
		if offset < 0 {
			offset = DEFAULT_OFFSET
		}
		opts.Offset = offset
	}
}

func NewArticleOptions(opts ...ArticleOption) *ArticleOptions {
	options := &ArticleOptions{
		Limit:  DEFAULT_LIMIT,
		Offset: DEFAULT_OFFSET,
	}
	for _, opt := range opts {
		opt(options)
	}
	return options
}

func NormalizeArticleOptions(options *ArticleOptions) *ArticleOptions {
	if options == nil {
		return NewArticleOptions()
	}
	if options.Offset < 0 {
		options.Offset = DEFAULT_OFFSET
	}
	if options.Limit <= 0 {
		options.Limit = DEFAULT_LIMIT
	}
	return options
}
