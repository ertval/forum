package ports

import (
	"context"
	"forum/internal/modules/comment/domain"
	"testing"
)

// Compile-time interface conformance assertions and lightweight mocks.
// These tests ensure the input/output ports for the comment module remain stable.

// Ensure our mock types implement the interfaces at compile time.
var _ CommentService = (*mockCommentService)(nil)
var _ CommentRepository = (*mockCommentRepository)(nil)

type mockCommentService struct{}

func (m *mockCommentService) CreateComment(ctx context.Context, postPublicID string, userID int, content string) (*domain.Comment, error) {
	return nil, nil
}
func (m *mockCommentService) GetComment(ctx context.Context, commentPublicID string) (*domain.Comment, error) {
	return nil, nil
}
func (m *mockCommentService) UpdateComment(ctx context.Context, commentPublicID string, content string) error {
	return nil
}
func (m *mockCommentService) DeleteComment(ctx context.Context, commentPublicID string) error {
	return nil
}
func (m *mockCommentService) ListCommentsByPost(ctx context.Context, postPublicID string) ([]*domain.Comment, error) {
	return nil, nil
}
func (m *mockCommentService) ListCommentsByUser(ctx context.Context, userPublicID string) ([]*domain.Comment, error) {
	return nil, nil
}
func (m *mockCommentService) ListCommentsByUserPaginated(ctx context.Context, userPublicID string, limit, offset int) ([]*domain.Comment, error) {
	return nil, nil
}
func (m *mockCommentService) CountCommentsByUser(ctx context.Context, userPublicID string) (int, error) {
	return 0, nil
}

type mockCommentRepository struct{}

func (m *mockCommentRepository) Create(ctx context.Context, comment *domain.Comment) error {
	return nil
}
func (m *mockCommentRepository) GetByPublicID(ctx context.Context, commentPublicID string) (*domain.Comment, error) {
	return nil, nil
}
func (m *mockCommentRepository) Update(ctx context.Context, comment *domain.Comment) error {
	return nil
}
func (m *mockCommentRepository) DeleteByPublicID(ctx context.Context, commentPublicID string) error {
	return nil
}
func (m *mockCommentRepository) ListByPostPublicID(ctx context.Context, postPublicID string) ([]*domain.Comment, error) {
	return nil, nil
}
func (m *mockCommentRepository) ListByUser(ctx context.Context, userID int) ([]*domain.Comment, error) {
	return nil, nil
}
func (m *mockCommentRepository) ListByUserPaginated(ctx context.Context, userID int, limit, offset int) ([]*domain.Comment, error) {
	return nil, nil
}
func (m *mockCommentRepository) CountByUser(ctx context.Context, userID int) (int, error) {
	return 0, nil
}

func TestInterfaceConformance(t *testing.T) {
	// The compile-time assertions above are sufficient; this runtime test simply
	// exercises the mock implementations to avoid dead-code elimination in some
	// toolchains and provides a single smoke-check during `go test`.
	ctx := context.Background()

	svc := &mockCommentService{}
	repo := &mockCommentRepository{}

	if _, err := svc.CreateComment(ctx, "post-uuid", 1, "x"); err != nil {
		t.Fatalf("mock service CreateComment returned error: %v", err)
	}
	if _, err := repo.GetByPublicID(ctx, "c-uuid"); err != nil {
		t.Fatalf("mock repo GetByPublicID returned error: %v", err)
	}
}
