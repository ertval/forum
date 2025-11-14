package adapters

import (
	"context"
	"errors"
	"html/template"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	authDomain "forum/internal/modules/auth/domain"
	authPorts "forum/internal/modules/auth/ports"
	postDomain "forum/internal/modules/post/domain"
	postPorts "forum/internal/modules/post/ports"
	userDomain "forum/internal/modules/user/domain"
	userPorts "forum/internal/modules/user/ports"
	"forum/internal/platform/config"
)

type stubServices struct {
	post     postPorts.PostService
	category postPorts.CategoryService
	auth     authPorts.AuthService
	user     userPorts.UserService
}

func (s stubServices) Post() postPorts.PostService         { return s.post }
func (s stubServices) Category() postPorts.CategoryService { return s.category }
func (s stubServices) Auth() authPorts.AuthService         { return s.auth }
func (s stubServices) User() userPorts.UserService         { return s.user }

type stubPostService struct {
	posts []*postDomain.Post
	err   error
}

func (s *stubPostService) CreatePost(context.Context, int, string, string, []string, []byte) (*postDomain.Post, error) {
	return nil, errors.New("not implemented")
}

func (s *stubPostService) GetPost(context.Context, string) (*postDomain.Post, error) {
	return nil, errors.New("not implemented")
}

func (s *stubPostService) UpdatePost(context.Context, string, string, string) error {
	return errors.New("not implemented")
}

func (s *stubPostService) DeletePost(context.Context, string) error {
	return errors.New("not implemented")
}

func (s *stubPostService) ListPosts(context.Context, postPorts.PostFilter) ([]*postDomain.Post, error) {
	if s.err != nil {
		return nil, s.err
	}
	return s.posts, nil
}

type stubCategoryService struct {
	categories []*postDomain.Category
	err        error
}

func (s *stubCategoryService) Create(context.Context, string, string) (*postDomain.Category, error) {
	return nil, errors.New("not implemented")
}

func (s *stubCategoryService) Get(context.Context, string) (*postDomain.Category, error) {
	return nil, errors.New("not implemented")
}

func (s *stubCategoryService) List(context.Context) ([]*postDomain.Category, error) {
	if s.err != nil {
		return nil, s.err
	}
	return s.categories, nil
}

func (s *stubCategoryService) Delete(context.Context, string) error {
	return errors.New("not implemented")
}

type stubAuthService struct {
	session *authDomain.Session
	err     error
}

func (s *stubAuthService) Register(context.Context, string, string, string) (int, *authDomain.Session, error) {
	return 0, nil, errors.New("not implemented")
}

func (s *stubAuthService) Login(context.Context, string, string) (*authDomain.Session, error) {
	return nil, errors.New("not implemented")
}

func (s *stubAuthService) Logout(context.Context, string) error {
	return errors.New("not implemented")
}

func (s *stubAuthService) ValidateSession(context.Context, string) (*authDomain.Session, error) {
	return s.session, s.err
}

func (s *stubAuthService) RefreshSession(context.Context, string) (*authDomain.Session, error) {
	return nil, errors.New("not implemented")
}

func (s *stubAuthService) GetSession(context.Context, string) (*authDomain.Session, error) {
	return nil, errors.New("not implemented")
}

type stubUserService struct {
	user *userDomain.User
}

func (s *stubUserService) GetByID(context.Context, int) (*userDomain.User, error) {
	if s.user != nil {
		return s.user, nil
	}
	return nil, errors.New("not implemented")
}

func (s *stubUserService) GetByUsername(context.Context, string) (*userDomain.User, error) {
	return nil, errors.New("not implemented")
}

func (s *stubUserService) GetByEmail(context.Context, string) (*userDomain.User, error) {
	return nil, errors.New("not implemented")
}

func (s *stubUserService) GetProfile(context.Context, int) (*userDomain.UserProfile, error) {
	return nil, errors.New("not implemented")
}

func (s *stubUserService) UpdateRole(context.Context, int, userDomain.Role) error {
	return errors.New("not implemented")
}

func (s *stubUserService) DeactivateUser(context.Context, int) error {
	return errors.New("not implemented")
}

func (s *stubUserService) ActivateUser(context.Context, int) error {
	return errors.New("not implemented")
}

func (s *stubUserService) ListUsers(context.Context, int, int) ([]*userDomain.User, error) {
	return nil, errors.New("not implemented")
}

func (s *stubUserService) GetUserStats(context.Context, int) (*userPorts.UserStats, error) {
	return nil, errors.New("not implemented")
}

func newTestPageHandler(t *testing.T, postSvc postPorts.PostService, categorySvc postPorts.CategoryService) *PageHandler {
	t.Helper()
	tmplPath := filepath.Join("..", "..", "..", "..", "templates", "home.html")
	tmpl := template.Must(template.ParseFiles(tmplPath))
	cfg := &config.Config{}
	cfg.Session.CookieName = "session_token"
	services := stubServices{
		post:     postSvc,
		category: categorySvc,
		auth:     &stubAuthService{err: errors.New("no session")},
		user:     &stubUserService{},
	}
	return NewPageHandler(services, tmpl, cfg)
}

func TestHomePageRendersPosts(t *testing.T) {
	posts := []*postDomain.Post{
		{
			ID:             "post-1",
			Title:          "Sample Post",
			Content:        "Hello world",
			AuthorUsername: "alice",
			Categories:     []string{"general"},
			CreatedAt:      time.Date(2024, 12, 25, 10, 0, 0, 0, time.UTC),
		},
	}
	postSvc := &stubPostService{posts: posts}
	catSvc := &stubCategoryService{categories: []*postDomain.Category{{Name: "general"}}}
	handler := newTestPageHandler(t, postSvc, catSvc)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	res := httptest.NewRecorder()
	handler.HomePage(res, req)

	if res.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", res.Code)
	}
	body := res.Body.String()
	if !strings.Contains(body, "Sample Post") {
		t.Fatalf("expected rendered post title, got body: %s", body)
	}
	if !strings.Contains(body, "general") {
		t.Fatalf("expected category name in output")
	}
}

func TestHomePageHandlesListError(t *testing.T) {
	postSvc := &stubPostService{err: errors.New("db down")}
	catSvc := &stubCategoryService{}
	handler := newTestPageHandler(t, postSvc, catSvc)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	res := httptest.NewRecorder()
	handler.HomePage(res, req)

	if res.Code != http.StatusInternalServerError {
		t.Fatalf("expected status 500, got %d", res.Code)
	}
	if !strings.Contains(res.Body.String(), "Failed to load posts") {
		t.Fatalf("expected failure message in response body")
	}
}
