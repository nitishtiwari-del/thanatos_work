package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/xesina/golang-gin-realworld-example-app/utils"
)

func TestSignUpCaseSuccess(t *testing.T) {
	tearDown()
	setup()
	var (
		reqJSON = `{"user":{"username":"alice","email":"alice@realworld.io","password":"secret"}}`
	)
	req := httptest.NewRequest(http.MethodPost, "/api/users", strings.NewReader(reqJSON))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if assert.Equal(t, http.StatusCreated, rec.Code) {
		m := responseMap(rec.Body.Bytes(), "user")
		assert.Equal(t, "alice", m["username"])
		assert.Equal(t, "alice@realworld.io", m["email"])
		assert.Nil(t, m["bio"])
		assert.Nil(t, m["image"])
		assert.NotEmpty(t, m["token"])
	}
}

func TestLoginCaseSuccess(t *testing.T) {
	tearDown()
	setup()
	var (
		reqJSON = `{"user":{"email":"user1@realworld.io","password":"secret"}}`
	)
	req := httptest.NewRequest(http.MethodPost, "/api/users/login", strings.NewReader(reqJSON))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if assert.Equal(t, http.StatusOK, rec.Code) {
		m := responseMap(rec.Body.Bytes(), "user")
		assert.Equal(t, "user1", m["username"])
		assert.Equal(t, "user1@realworld.io", m["email"])
		assert.NotEmpty(t, m["token"])
	}
}

func TestLoginCaseFailed(t *testing.T) {
	tearDown()
	setup()
	var (
		reqJSON = `{"user":{"email":"userx@realworld.io","password":"secret"}}`
	)
	req := httptest.NewRequest(http.MethodPost, "/api/users/login", strings.NewReader(reqJSON))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	assert.Equal(t, http.StatusForbidden, rec.Code)
}

func TestCurrentUserCaseSuccess(t *testing.T) {
	tearDown()
	setup()
	req := httptest.NewRequest(http.MethodGet, "/api/user", nil)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", authHeader(utils.GenerateJWT(1)))
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if assert.Equal(t, http.StatusOK, rec.Code) {
		m := responseMap(rec.Body.Bytes(), "user")
		assert.Equal(t, "user1", m["username"])
		assert.Equal(t, "user1@realworld.io", m["email"])
		assert.NotEmpty(t, m["token"])
	}
}

func TestCurrentUserCaseInvalid(t *testing.T) {
	tearDown()
	setup()
	req := httptest.NewRequest(http.MethodGet, "/api/user", nil)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", authHeader(utils.GenerateJWT(100)))
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	assert.Equal(t, http.StatusNotFound, rec.Code)
}

func TestUpdateUserEmail(t *testing.T) {
	tearDown()
	setup()
	var (
		user1UpdateReq = `{"user":{"email":"user1@user1.me"}}`
	)
	req := httptest.NewRequest(http.MethodPut, "/api/user", strings.NewReader(user1UpdateReq))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", authHeader(utils.GenerateJWT(1)))
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if assert.Equal(t, http.StatusOK, rec.Code) {
		m := responseMap(rec.Body.Bytes(), "user")
		assert.Equal(t, "user1", m["username"])
		assert.Equal(t, "user1@user1.me", m["email"])
		assert.NotEmpty(t, m["token"])
	}
}

func TestUpdateUserMultipleFields(t *testing.T) {
	tearDown()
	setup()
	var (
		user1UpdateReq = `{"user":{"username":"user11","email":"user11@user11.me","bio":"user11 bio"}}`
	)
	req := httptest.NewRequest(http.MethodPut, "/api/user", strings.NewReader(user1UpdateReq))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", authHeader(utils.GenerateJWT(1)))
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if assert.Equal(t, http.StatusOK, rec.Code) {
		m := responseMap(rec.Body.Bytes(), "user")
		assert.Equal(t, "user11", m["username"])
		assert.Equal(t, "user11@user11.me", m["email"])
		assert.Equal(t, "user11 bio", m["bio"])
		assert.NotEmpty(t, m["token"])
	}
}

func TestGetProfileCaseSuccess(t *testing.T) {
	tearDown()
	setup()
	req := httptest.NewRequest(http.MethodGet, "/api/profiles/user1", nil)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", authHeader(utils.GenerateJWT(1)))
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if assert.Equal(t, http.StatusOK, rec.Code) {
		m := responseMap(rec.Body.Bytes(), "profile")
		assert.Equal(t, "user1", m["username"])
		assert.Equal(t, "user1 bio", m["bio"])
		assert.Equal(t, "http://realworld.io/user1.jpg", m["image"])
		assert.Equal(t, false, m["following"])
	}
}

func TestGetProfileCaseNotFound(t *testing.T) {
	tearDown()
	setup()
	req := httptest.NewRequest(http.MethodGet, "/api/profiles/userx", nil)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", authHeader(utils.GenerateJWT(1)))
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	assert.Equal(t, http.StatusNotFound, rec.Code)
}

func TestFollowCaseSuccess(t *testing.T) {
	tearDown()
	setup()
	req := httptest.NewRequest(http.MethodPost, "/api/profiles/user2/follow", nil)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", authHeader(utils.GenerateJWT(1)))
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if assert.Equal(t, http.StatusOK, rec.Code) {
		m := responseMap(rec.Body.Bytes(), "profile")
		assert.Equal(t, "user2", m["username"])
		assert.Equal(t, "user2 bio", m["bio"])
		assert.Equal(t, "http://realworld.io/user2.jpg", m["image"])
		assert.Equal(t, true, m["following"])
	}
}

func TestFollowCaseInvalidUser(t *testing.T) {
	tearDown()
	setup()
	req := httptest.NewRequest(http.MethodPost, "/api/profiles/userx/follow", nil)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", authHeader(utils.GenerateJWT(1)))
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	assert.Equal(t, http.StatusNotFound, rec.Code)
}

func TestUnfollow(t *testing.T) {
	tearDown()
	setup()
	req := httptest.NewRequest(http.MethodDelete, "/api/profiles/user2/follow", nil)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", authHeader(utils.GenerateJWT(1)))
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if assert.Equal(t, http.StatusOK, rec.Code) {
		m := responseMap(rec.Body.Bytes(), "profile")
		assert.Equal(t, "user2", m["username"])
		assert.Equal(t, "user2 bio", m["bio"])
		assert.Equal(t, "http://realworld.io/user2.jpg", m["image"])
		assert.Equal(t, false, m["following"])
	}
}
