package data

import (
	"context"
	"realworld-gokratos/internal/biz"
	"realworld-gokratos/internal/conf"
	"realworld-gokratos/internal/pkg/util"
	"strings"

	"github.com/go-kratos/kratos/v2/errors"
	"gorm.io/gorm"
)

type Article struct {
	gorm.Model
	Slug        string `gorm:"size:120;unique;not null;comment:文章唯一标识符"`
	Title       string `gorm:"size:120;not null;comment:文章标题"`
	Description string `gorm:"size:300;comment:文章摘要"`
	Body        string `gorm:"type:text;not null;comment:文章正文内容"`
	TagList     []Tag  `gorm:"many2many:article_tags;comment:关联标签列表"`
	AuthorID    uint   `gorm:"not null;comment:作者用户ID"`
	Author      User   `gorm:"foreignKey:ID;references:AuthorID;"`
}

type Tag struct {
	gorm.Model
	Name string `gorm:"size:50;unique;not null;comment:标签名称"`
}

type articleRepo struct {
	conf *conf.Data
	data *Data
}

func NewArticleRepo(conf *conf.Data, data *Data) biz.ArticleRepo {
	return &articleRepo{conf: conf, data: data}
}

func toStringTagList(tags []Tag) []string {
	tagList := make([]string, len(tags))
	for i, tag := range tags {
		tagList[i] = tag.Name
	}
	return tagList
}

func toArticleResponse(a *Article) *biz.ArticleResponse {
	return &biz.ArticleResponse{
		Article: biz.Article{
			ID:          a.ID,
			Slug:        a.Slug,
			Title:       a.Title,
			Description: a.Description,
			Body:        a.Body,
			TagList:     toStringTagList(a.TagList),
			CreatedAt:   a.CreatedAt,
			UpdatedAt:   a.UpdatedAt,
		},
		Author: toUserBiz(&a.Author),
	}
}

func (r *articleRepo) List(ctx context.Context, options *biz.ArticleOptions) ([]*biz.ArticleResponse, error) {
	options = biz.NormalizeArticleOptions(options)
	articles := make([]Article, 0)

	var authorID uint
	if options.Author != "" {
		err := r.data.engine.WithContext(ctx).Model(&User{}).Select("id").Where("username = ?", options.Author).Scan(&authorID).Error
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, errors.NotFound("USER_NOT_FOUND", "user not found by username")
			}
			return nil, err
		}
	}
	query := r.data.engine.WithContext(ctx).Model(&Article{})
	if authorID != 0 {
		query = query.Where("author_id = ?", authorID)
	}
	if options.Tag != "" {
		query = query.
			Joins("JOIN article_tags ON articles.id = article_tags.article_id").
			Joins("JOIN tags ON article_tags.tag_id = tags.id").
			Where("tags.name = ?", options.Tag)
	}
	if options.Favorited != "" {
		query = query.
			Joins("JOIN user_favorites ON articles.id = user_favorites.article_id").
			Joins("JOIN users ON user_favorites.user_id = users.id").
			Where("users.username = ?", options.Favorited)
	}

	err := query.
		Order("created_at DESC").Offset(options.Offset).Limit(options.Limit).
		Preload("TagList", nil).Preload("Author", nil).
		Find(&articles).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.NotFound("ARTICLE_NOT_FOUND", "article not found")
		}
		return nil, err
	}

	bizArticles := make([]*biz.ArticleResponse, len(articles))
	for i, article := range articles {
		bizArticles[i] = toArticleResponse(&article)
	}
	return bizArticles, nil
}

func (r *articleRepo) ListFeed(ctx context.Context, options *biz.ArticleOptions) ([]*biz.ArticleResponse, error) {
	options = biz.NormalizeArticleOptions(options)
	articles := make([]Article, 0)
	err := r.data.engine.WithContext(ctx).
		Order("created_at DESC").Offset(options.Offset).Limit(options.Limit).
		Preload("TagList", nil).Preload("Author", nil).
		Find(&articles).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.NotFound("ARTICLE_NOT_FOUND", "article not found")
		}
		return nil, err
	}

	bizArticles := make([]*biz.ArticleResponse, len(articles))
	for i, article := range articles {
		bizArticles[i] = toArticleResponse(&article)
	}
	return bizArticles, nil
}

func (r *articleRepo) Get(ctx context.Context, id uint) (*biz.ArticleResponse, error) {
	article := new(Article)
	err := r.data.engine.WithContext(ctx).Where("id = ?", id).Preload("TagList").Preload("Author").First(article).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.NotFound("ARTICLE_NOT_FOUND", "article not found by id")
		}
		return nil, err
	}
	return toArticleResponse(article), nil
}

func (r *articleRepo) GetIDBySlug(ctx context.Context, slug string) (uint, error) {
	var id uint
	err := r.data.engine.WithContext(ctx).Model(&Article{}).Select("id").Where("slug = ?", slug).Scan(&id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return 0, errors.NotFound("ARTICLE_NOT_FOUND", "article not found by slug")
		}
		return 0, err
	}
	return id, nil
}

func (r *articleRepo) GetBySlug(ctx context.Context, slug string) (*biz.ArticleResponse, error) {
	article := new(Article)
	err := r.data.engine.WithContext(ctx).Where("slug = ?", slug).Preload("TagList").Preload("Author").First(article).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.NotFound("ARTICLE_NOT_FOUND", "article not found by slug")
		}
		return nil, err
	}
	return toArticleResponse(article), nil
}

func (r *articleRepo) Create(ctx context.Context, in *biz.Article) (*biz.ArticleResponse, error) {
	article := &Article{
		Slug:        in.Slug,
		Title:       in.Title,
		Description: in.Description,
		Body:        in.Body,
		AuthorID:    in.AuthorID,
	}
	if in.Slug == "" {
		article.Slug = strings.ReplaceAll(strings.ToUpper(in.Title), " ", "_")
	}
	if len(in.TagList) > 0 {
		tags, err := r.GetTagList(ctx, in.TagList)
		if err != nil {
			return nil, err
		}
		article.TagList = tags
	}
	if err := r.data.engine.WithContext(ctx).Create(article).Error; err != nil {
		return nil, err
	}
	return r.Get(ctx, article.ID)
}

func (r *articleRepo) UpdateBySlug(ctx context.Context, slug string, in *biz.Article) (*biz.ArticleResponse, error) {
	article := new(Article)
	err := r.data.engine.WithContext(ctx).Where("slug = ?", slug).First(article).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.NotFound("ARTICLE_NOT_FOUND", "article not found by slug")
		}
		return nil, err
	}

	article.Title = in.Title
	article.Description = in.Description
	article.Body = in.Body
	article.Slug = in.Slug
	if in.Slug == "" {
		article.Slug = strings.ReplaceAll(strings.ToUpper(article.Title), " ", "_")
	}

	ass := r.data.engine.WithContext(ctx).Model(article).Association("TagList")
	if len(in.TagList) > 0 {
		tags, err := r.GetTagList(ctx, in.TagList)
		if err != nil {
			return nil, err
		}
		if err = ass.Replace(tags); err != nil {
			return nil, err
		}
		article.TagList = tags
	} else {
		if err := ass.Clear(); err != nil {
			return nil, err
		}
	}
	if err := r.data.engine.WithContext(ctx).Updates(article).Error; err != nil {
		return nil, err
	}
	return r.Get(ctx, article.ID)
}

func (r *articleRepo) DeleteBySlug(ctx context.Context, slug string) error {
	return r.data.engine.WithContext(ctx).Where("slug = ?", slug).Delete(&Article{}).Error
}

func (r *articleRepo) GetTagList(ctx context.Context, names []string) ([]Tag, error) {
	var allTags []Tag
	err := r.data.engine.WithContext(ctx).Find(&allTags).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	allTagsMap := make(map[string]Tag)
	for _, t := range allTags {
		allTagsMap[t.Name] = t
	}

	names = util.Unique(names)
	tags := make([]Tag, 0, len(names))
	for _, name := range names {
		if tag, ok := allTagsMap[name]; ok {
			tags = append(tags, tag)
		} else {
			tags = append(tags, Tag{Name: name})
		}
	}
	return tags, nil
}

func (r *articleRepo) ListTags(ctx context.Context) ([]string, error) {
	tags := make([]Tag, 0)
	err := r.data.engine.WithContext(ctx).Find(&tags).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.NotFound("TAG_NOT_FOUND", "tag not found")
		}
		return nil, err
	}
	return toStringTagList(tags), nil
}
