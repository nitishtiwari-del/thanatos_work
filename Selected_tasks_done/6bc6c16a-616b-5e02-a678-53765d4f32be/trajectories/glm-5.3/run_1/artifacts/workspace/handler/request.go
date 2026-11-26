package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/gosimple/slug"
	"github.com/xesina/golang-gin-realworld-example-app/model"
	"gopkg.in/go-playground/validator.v9"
)

var errUnsupportedMediaType = errors.New("Unsupported Media Type")

// requestValidator checks the "validate" tags of the request structs.
var requestValidator = validator.New()

// validate reports i as invalid whenever one of its "validate" tags fails.
func validate(i interface{}) error {
	return requestValidator.Struct(i)
}

// bindJSON decodes the request body of c into i, the way the API has always
// bound request bodies: an empty body leaves i as it is, only JSON bodies are
// accepted, and decoding problems are reported with the decoding error itself.
func bindJSON(c *gin.Context, i interface{}) error {
	req := c.Request
	if req.ContentLength == 0 {
		return nil
	}
	if !strings.HasPrefix(req.Header.Get("Content-Type"), "application/json") {
		return errUnsupportedMediaType
	}
	if err := json.NewDecoder(req.Body).Decode(i); err != nil {
		switch e := err.(type) {
		case *json.UnmarshalTypeError:
			return fmt.Errorf("Unmarshal type error: expected=%v, got=%v, field=%v, offset=%v", e.Type, e.Value, e.Field, e.Offset)
		case *json.SyntaxError:
			return fmt.Errorf("Syntax error: offset=%v, error=%v", e.Offset, e.Error())
		}
		return err
	}
	return nil
}

type userUpdateRequest struct {
	User struct {
		Username string `json:"username"`
		Email    string `json:"email" validate:"email"`
		Password string `json:"password"`
		Bio      string `json:"bio"`
		Image    string `json:"image"`
	} `json:"user"`
}

func newUserUpdateRequest() *userUpdateRequest {
	return new(userUpdateRequest)
}

func (r *userUpdateRequest) populate(u *model.User) {
	r.User.Username = u.Username
	r.User.Email = u.Email
	r.User.Password = u.Password
	if u.Bio != nil {
		r.User.Bio = *u.Bio
	}
	if u.Image != nil {
		r.User.Image = *u.Image
	}
}

func (r *userUpdateRequest) bind(c *gin.Context, u *model.User) error {
	if err := bindJSON(c, r); err != nil {
		return err
	}
	if err := validate(r); err != nil {
		return err
	}
	u.Username = r.User.Username
	u.Email = r.User.Email
	if r.User.Password != u.Password {
		h, err := u.HashPassword(r.User.Password)
		if err != nil {
			return err
		}
		u.Password = h
	}
	u.Bio = &r.User.Bio
	u.Image = &r.User.Image
	return nil
}

type userRegisterRequest struct {
	User struct {
		Username string `json:"username" validate:"required"`
		Email    string `json:"email" validate:"required,email"`
		Password string `json:"password" validate:"required"`
	} `json:"user"`
}

func (r *userRegisterRequest) bind(c *gin.Context, u *model.User) error {
	if err := bindJSON(c, r); err != nil {
		return err
	}
	if err := validate(r); err != nil {
		return err
	}
	u.Username = r.User.Username
	u.Email = r.User.Email
	h, err := u.HashPassword(r.User.Password)
	if err != nil {
		return err
	}
	u.Password = h
	return nil
}

type userLoginRequest struct {
	User struct {
		Email    string `json:"email" validate:"required,email"`
		Password string `json:"password" validate:"required"`
	} `json:"user"`
}

func (r *userLoginRequest) bind(c *gin.Context) error {
	if err := bindJSON(c, r); err != nil {
		return err
	}
	if err := validate(r); err != nil {
		return err
	}
	return nil
}

type articleCreateRequest struct {
	Article struct {
		Title       string   `json:"title" validate:"required"`
		Description string   `json:"description" validate:"required"`
		Body        string   `json:"body" validate:"required"`
		Tags        []string `json:"tagList, omitempty"`
	} `json:"article"`
}

func (r *articleCreateRequest) bind(c *gin.Context, a *model.Article) error {
	if err := bindJSON(c, r); err != nil {
		return err
	}
	if err := validate(r); err != nil {
		return err
	}
	a.Title = r.Article.Title
	a.Slug = slug.Make(r.Article.Title)
	a.Description = r.Article.Description
	a.Body = r.Article.Body
	if r.Article.Tags != nil {
		for _, t := range r.Article.Tags {
			a.Tags = append(a.Tags, model.Tag{Tag: t})
		}
	}
	return nil
}

type articleUpdateRequest struct {
	Article struct {
		Title       string   `json:"title"`
		Description string   `json:"description"`
		Body        string   `json:"body"`
		Tags        []string `json:"tagList"`
	} `json:"article"`
}

func (r *articleUpdateRequest) populate(a *model.Article) {
	r.Article.Title = a.Title
	r.Article.Description = a.Description
	r.Article.Body = a.Body
}

func (r *articleUpdateRequest) bind(c *gin.Context, a *model.Article) error {
	if err := bindJSON(c, r); err != nil {
		return err
	}
	if err := validate(r); err != nil {
		return err
	}
	a.Title = r.Article.Title
	a.Slug = slug.Make(a.Title)
	a.Description = r.Article.Description
	a.Body = r.Article.Body
	return nil
}

type createCommentRequest struct {
	Comment struct {
		Body string `json:"body" validate:"required"`
	} `json:"comment"`
}

func (r *createCommentRequest) bind(c *gin.Context, cm *model.Comment) error {
	if err := bindJSON(c, r); err != nil {
		return err
	}
	if err := validate(r); err != nil {
		return err
	}
	cm.Body = r.Comment.Body
	cm.UserID = userIDFromToken(c)
	return nil
}
