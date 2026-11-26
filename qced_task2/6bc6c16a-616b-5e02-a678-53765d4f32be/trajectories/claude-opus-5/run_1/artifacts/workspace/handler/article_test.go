package handler

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/xesina/golang-gin-realworld-example-app/utils"
)

func TestListArticlesCaseSuccess(t *testing.T) {
	tearDown()
	setup()
	rec := request(http.MethodGet, "/api/articles", "", "")
	if assert.Equal(t, http.StatusOK, rec.Code) {
		var aa articleListResponse
		err := json.Unmarshal(rec.Body.Bytes(), &aa)
		assert.NoError(t, err)
		assert.Equal(t, 2, aa.ArticlesCount)
	}
}

func TestGetArticlesCaseSuccess(t *testing.T) {
	tearDown()
	setup()
	rec := request(http.MethodGet, "/api/articles/article1-slug", "", "")
	if assert.Equal(t, http.StatusOK, rec.Code) {
		var a singleArticleResponse
		err := json.Unmarshal(rec.Body.Bytes(), &a)
		assert.NoError(t, err)
		assert.Equal(t, "article1-slug", a.Article.Slug)
		assert.Equal(t, 2, len(a.Article.TagList))
	}
}

func TestCreateArticlesCaseSuccess(t *testing.T) {
	tearDown()
	setup()
	var (
		reqJSON = `{"article":{"title":"article2", "description":"article2", "body":"article2", "tagList":["tag1","tag2"]}}`
	)
	rec := request(http.MethodPost, "/api/articles", reqJSON, utils.GenerateJWT(1))
	if assert.Equal(t, http.StatusCreated, rec.Code) {
		var a singleArticleResponse
		err := json.Unmarshal(rec.Body.Bytes(), &a)
		assert.NoError(t, err)
		assert.Equal(t, "article2", a.Article.Slug)
		assert.Equal(t, "article2", a.Article.Description)
		assert.Equal(t, "article2", a.Article.Title)
		assert.Equal(t, "user1", a.Article.Author.Username)
		assert.Equal(t, 2, len(a.Article.TagList))
	}
}

func TestCreateArticlesCaseMissingToken(t *testing.T) {
	tearDown()
	setup()
	var (
		reqJSON = `{"article":{"title":"article2", "description":"article2", "body":"article2"}}`
	)
	rec := request(http.MethodPost, "/api/articles", reqJSON, "")
	assert.Equal(t, http.StatusUnauthorized, rec.Code)
}

func TestCreateArticlesCaseInvalidBody(t *testing.T) {
	tearDown()
	setup()
	rec := request(http.MethodPost, "/api/articles", `{"article":{}}`, utils.GenerateJWT(1))
	assert.Equal(t, http.StatusUnprocessableEntity, rec.Code)
}

func TestUpdateArticlesCaseSuccess(t *testing.T) {
	tearDown()
	setup()
	var (
		reqJSON = `{"article":{"title":"article1 part 2", "tagList":["tag3"]}}`
	)
	rec := request(http.MethodPut, "/api/articles/article1-slug", reqJSON, utils.GenerateJWT(1))
	if assert.Equal(t, http.StatusOK, rec.Code) {
		var a singleArticleResponse
		err := json.Unmarshal(rec.Body.Bytes(), &a)
		assert.NoError(t, err)
		assert.Equal(t, "article1 part 2", a.Article.Title)
		assert.Equal(t, "article1-part-2", a.Article.Slug)
		assert.Equal(t, 1, len(a.Article.TagList))
		assert.Equal(t, "tag3", a.Article.TagList[0])
	}
}

func TestFeedCaseSuccess(t *testing.T) {
	tearDown()
	setup()
	rec := request(http.MethodGet, "/api/articles/feed", "", utils.GenerateJWT(1))
	if assert.Equal(t, http.StatusOK, rec.Code) {
		var a articleListResponse
		err := json.Unmarshal(rec.Body.Bytes(), &a)
		assert.NoError(t, err)
		assert.Equal(t, 1, len(a.Articles))
		assert.Equal(t, "article2 title", a.Articles[0].Title)
	}
}

func TestFeedCaseMissingToken(t *testing.T) {
	tearDown()
	setup()
	rec := request(http.MethodGet, "/api/articles/feed", "", "")
	assert.Equal(t, http.StatusUnauthorized, rec.Code)
}

func TestDeleteArticleCaseSuccess(t *testing.T) {
	tearDown()
	setup()
	rec := request(http.MethodDelete, "/api/articles/article1-slug", "", utils.GenerateJWT(1))
	assert.Equal(t, http.StatusOK, rec.Code)
}

func TestGetCommentsCaseSuccess(t *testing.T) {
	tearDown()
	setup()
	rec := request(http.MethodGet, "/api/articles/article1-slug/comments", "", utils.GenerateJWT(2))
	if assert.Equal(t, http.StatusOK, rec.Code) {
		var cc commentListResponse
		err := json.Unmarshal(rec.Body.Bytes(), &cc)
		assert.NoError(t, err)
		assert.Equal(t, 1, len(cc.Comments))
	}
}

func TestAddCommentCaseSuccess(t *testing.T) {
	tearDown()
	setup()
	var (
		reqJSON = `{"comment":{"body":"article1 comment2 by user2"}}`
	)
	rec := request(http.MethodPost, "/api/articles/article1-slug/comments", reqJSON, utils.GenerateJWT(2))
	if assert.Equal(t, http.StatusCreated, rec.Code) {
		var c singleCommentResponse
		err := json.Unmarshal(rec.Body.Bytes(), &c)
		assert.NoError(t, err)
		assert.Equal(t, "article1 comment2 by user2", c.Comment.Body)
		assert.Equal(t, "user2", c.Comment.Author.Username)
	}
}

func TestDeleteCommentCaseSuccess(t *testing.T) {
	tearDown()
	setup()
	rec := request(http.MethodDelete, "/api/articles/article1-slug/comments/1", "", utils.GenerateJWT(1))
	assert.Equal(t, http.StatusOK, rec.Code)
}

func TestFavoriteCaseSuccess(t *testing.T) {
	tearDown()
	setup()
	rec := request(http.MethodPost, "/api/articles/article1-slug/favorite", "", utils.GenerateJWT(2))
	if assert.Equal(t, http.StatusOK, rec.Code) {
		var a singleArticleResponse
		err := json.Unmarshal(rec.Body.Bytes(), &a)
		assert.NoError(t, err)
		assert.Equal(t, "article1 title", a.Article.Title)
		assert.True(t, a.Article.Favorited)
		assert.Equal(t, 1, a.Article.FavoritesCount)
	}
}

func TestUnfavoriteCaseSuccess(t *testing.T) {
	tearDown()
	setup()
	rec := request(http.MethodDelete, "/api/articles/article2-slug/favorite", "", utils.GenerateJWT(1))
	if assert.Equal(t, http.StatusOK, rec.Code) {
		var a singleArticleResponse
		err := json.Unmarshal(rec.Body.Bytes(), &a)
		assert.NoError(t, err)
		assert.Equal(t, "article2 title", a.Article.Title)
		assert.False(t, a.Article.Favorited)
		assert.Equal(t, 0, a.Article.FavoritesCount)
	}
}

func TestGetTagsCaseSuccess(t *testing.T) {
	tearDown()
	setup()
	rec := request(http.MethodGet, "/api/tags", "", "")
	if assert.Equal(t, http.StatusOK, rec.Code) {
		var tt tagListResponse
		err := json.Unmarshal(rec.Body.Bytes(), &tt)
		assert.NoError(t, err)
		assert.Equal(t, 2, len(tt.Tags))
		assert.Contains(t, tt.Tags, "tag1")
		assert.Contains(t, tt.Tags, "tag2")
	}
}

func TestUnknownRouteIsNotFound(t *testing.T) {
	tearDown()
	setup()
	rec := request(http.MethodGet, "/api/unknown", "", "")
	assert.Equal(t, http.StatusNotFound, rec.Code)
	assert.JSONEq(t, `{"message":"Not Found"}`, rec.Body.String())
}

func TestUnsupportedMethodIsNotAllowed(t *testing.T) {
	tearDown()
	setup()
	rec := request(http.MethodGet, "/api/users", "", "")
	assert.Equal(t, http.StatusMethodNotAllowed, rec.Code)
	assert.JSONEq(t, `{"message":"Method Not Allowed"}`, rec.Body.String())
}

func TestTrailingSlashIsIgnored(t *testing.T) {
	tearDown()
	setup()
	rec := request(http.MethodGet, "/api/tags/", "", "")
	assert.Equal(t, http.StatusOK, rec.Code)
}

func TestResponsesAreJSON(t *testing.T) {
	tearDown()
	setup()
	rec := request(http.MethodGet, "/api/tags", "", "")
	assert.Equal(t, "application/json; charset=UTF-8", rec.Header().Get("Content-Type"))
}
