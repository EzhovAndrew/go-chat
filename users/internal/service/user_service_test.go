package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/go-chat/users/internal/domain"
)

// Mock repository for testing
type mockProfileRepository struct {
	createFunc           func(ctx context.Context, profile *domain.UserProfile) error
	updateFunc           func(ctx context.Context, userID domain.UserID, update *domain.ProfileUpdate) (*domain.UserProfile, error)
	getByIDFunc          func(ctx context.Context, userID domain.UserID) (*domain.UserProfile, error)
	getByIDsFunc         func(ctx context.Context, userIDs []domain.UserID) ([]*domain.UserProfile, error)
	getByNicknameFunc    func(ctx context.Context, nickname string) (*domain.UserProfile, error)
	searchByNicknameFunc func(ctx context.Context, query, cursor string, limit int32) ([]*domain.UserProfile, string, error)
}

func (m *mockProfileRepository) Create(ctx context.Context, profile *domain.UserProfile) error {
	if m.createFunc != nil {
		return m.createFunc(ctx, profile)
	}
	return errors.New("not implemented")
}

func (m *mockProfileRepository) Update(ctx context.Context, userID domain.UserID, update *domain.ProfileUpdate) (*domain.UserProfile, error) {
	if m.updateFunc != nil {
		return m.updateFunc(ctx, userID, update)
	}
	return nil, errors.New("not implemented")
}

func (m *mockProfileRepository) GetByID(ctx context.Context, userID domain.UserID) (*domain.UserProfile, error) {
	if m.getByIDFunc != nil {
		return m.getByIDFunc(ctx, userID)
	}
	return nil, errors.New("not implemented")
}

func (m *mockProfileRepository) GetByIDs(ctx context.Context, userIDs []domain.UserID) ([]*domain.UserProfile, error) {
	if m.getByIDsFunc != nil {
		return m.getByIDsFunc(ctx, userIDs)
	}
	return nil, errors.New("not implemented")
}

func (m *mockProfileRepository) GetByNickname(ctx context.Context, nickname string) (*domain.UserProfile, error) {
	if m.getByNicknameFunc != nil {
		return m.getByNicknameFunc(ctx, nickname)
	}
	return nil, errors.New("not implemented")
}

func (m *mockProfileRepository) SearchByNickname(ctx context.Context, query, cursor string, limit int32) ([]*domain.UserProfile, string, error) {
	if m.searchByNicknameFunc != nil {
		return m.searchByNicknameFunc(ctx, query, cursor, limit)
	}
	return nil, "", errors.New("not implemented")
}

func TestNewUserService_NilProfileRepo_Panics(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Error("Expected panic with nil profileRepo")
		}
	}()
	NewUserService(nil)
}

func TestCreateProfile_ValidInput_ReturnsProfile(t *testing.T) {
	mockRepo := &mockProfileRepository{
		createFunc: func(ctx context.Context, profile *domain.UserProfile) error {
			return nil
		},
	}

	service := NewUserService(mockRepo)

	create := &domain.ProfileCreate{
		Nickname:  "testuser",
		Bio:       "Test bio",
		AvatarURL: "https://example.com/avatar.jpg",
	}
	profile, err := service.CreateProfile(context.Background(), domain.NewUserID("user-123"), create)
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	if profile == nil {
		t.Fatal("Expected profile, got nil")
	}

	if profile.UserID != domain.NewUserID("user-123") {
		t.Errorf("Expected user ID 'user-123', got '%s'", profile.UserID)
	}

	if profile.Nickname != "testuser" {
		t.Errorf("Expected nickname 'testuser', got '%s'", profile.Nickname)
	}

	if profile.Bio != "Test bio" {
		t.Errorf("Expected bio 'Test bio', got '%s'", profile.Bio)
	}

	if profile.AvatarURL != "https://example.com/avatar.jpg" {
		t.Errorf("Expected avatar URL 'https://example.com/avatar.jpg', got '%s'", profile.AvatarURL)
	}
}

func TestCreateProfile_NicknameAlreadyExists_ReturnsError(t *testing.T) {
	mockRepo := &mockProfileRepository{
		createFunc: func(ctx context.Context, profile *domain.UserProfile) error {
			return domain.ErrNicknameAlreadyExists
		},
	}

	service := NewUserService(mockRepo)

	create := &domain.ProfileCreate{
		Nickname: "testuser",
		Bio:      "Test bio",
	}
	_, err := service.CreateProfile(context.Background(), domain.NewUserID("user-123"), create)
	if !errors.Is(err, domain.ErrNicknameAlreadyExists) {
		t.Errorf("Expected ErrNicknameAlreadyExists, got: %v", err)
	}
}

func TestCreateProfile_ProfileAlreadyExists_ReturnsError(t *testing.T) {
	mockRepo := &mockProfileRepository{
		createFunc: func(ctx context.Context, profile *domain.UserProfile) error {
			return domain.ErrProfileAlreadyExists
		},
	}

	service := NewUserService(mockRepo)

	create := &domain.ProfileCreate{
		Nickname: "testuser",
		Bio:      "Test bio",
	}
	_, err := service.CreateProfile(context.Background(), domain.NewUserID("user-123"), create)
	if !errors.Is(err, domain.ErrProfileAlreadyExists) {
		t.Errorf("Expected ErrProfileAlreadyExists, got: %v", err)
	}
}

func TestUpdateProfile_ValidPartialUpdate_ReturnsProfile(t *testing.T) {
	updatedProfile := &domain.UserProfile{
		UserID:    domain.NewUserID("user-123"),
		Nickname:  "newnickname",
		Bio:       "Old bio",
		AvatarURL: "https://example.com/old.jpg",
		CreatedAt: time.Now().Add(-24 * time.Hour),
		UpdatedAt: time.Now(),
	}

	mockRepo := &mockProfileRepository{
		updateFunc: func(ctx context.Context, userID domain.UserID, update *domain.ProfileUpdate) (*domain.UserProfile, error) {
			if userID != domain.NewUserID("user-123") {
				t.Errorf("Expected userID 'user-123', got '%s'", userID)
			}
			// Verify only nickname is being updated
			if update.Nickname == nil || *update.Nickname != "newnickname" {
				t.Errorf("Expected nickname 'newnickname' to be updated")
			}
			if update.Bio != nil {
				t.Errorf("Expected bio to not be updated, got '%s'", *update.Bio)
			}
			if update.AvatarURL != nil {
				t.Errorf("Expected avatarURL to not be updated, got '%s'", *update.AvatarURL)
			}
			return updatedProfile, nil
		},
	}

	service := NewUserService(mockRepo)

	// Update only nickname
	newNickname := "newnickname"
	update := &domain.ProfileUpdate{Nickname: &newNickname}
	profile, err := service.UpdateProfile(context.Background(), domain.NewUserID("user-123"), update)
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	if profile.Nickname != "newnickname" {
		t.Errorf("Expected nickname 'newnickname', got '%s'", profile.Nickname)
	}

	if profile.Bio != "Old bio" {
		t.Errorf("Expected bio 'Old bio', got '%s'", profile.Bio)
	}

	if profile.AvatarURL != "https://example.com/old.jpg" {
		t.Errorf("Expected avatar 'https://example.com/old.jpg', got '%s'", profile.AvatarURL)
	}
}

func TestUpdateProfile_UpdateAllFields_ReturnsProfile(t *testing.T) {
	updatedProfile := &domain.UserProfile{
		UserID:    domain.NewUserID("user-123"),
		Nickname:  "newnickname",
		Bio:       "New bio",
		AvatarURL: "https://example.com/new.jpg",
		CreatedAt: time.Now().Add(-24 * time.Hour),
		UpdatedAt: time.Now(),
	}

	mockRepo := &mockProfileRepository{
		updateFunc: func(ctx context.Context, userID domain.UserID, update *domain.ProfileUpdate) (*domain.UserProfile, error) {
			// Verify all fields are being updated
			if update.Nickname == nil || *update.Nickname != "newnickname" {
				t.Error("Expected nickname to be updated")
			}
			if update.Bio == nil || *update.Bio != "New bio" {
				t.Error("Expected bio to be updated")
			}
			if update.AvatarURL == nil || *update.AvatarURL != "https://example.com/new.jpg" {
				t.Error("Expected avatarURL to be updated")
			}
			return updatedProfile, nil
		},
	}

	service := NewUserService(mockRepo)

	newNickname := "newnickname"
	newBio := "New bio"
	newAvatarURL := "https://example.com/new.jpg"
	update := &domain.ProfileUpdate{
		Nickname:  &newNickname,
		Bio:       &newBio,
		AvatarURL: &newAvatarURL,
	}
	profile, err := service.UpdateProfile(context.Background(), domain.NewUserID("user-123"), update)
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	if profile.Nickname != "newnickname" {
		t.Errorf("Expected nickname 'newnickname', got '%s'", profile.Nickname)
	}

	if profile.Bio != "New bio" {
		t.Errorf("Expected bio 'New bio', got '%s'", profile.Bio)
	}

	if profile.AvatarURL != "https://example.com/new.jpg" {
		t.Errorf("Expected avatar URL 'https://example.com/new.jpg', got '%s'", profile.AvatarURL)
	}
}

func TestUpdateProfile_ProfileNotFound_ReturnsError(t *testing.T) {
	mockRepo := &mockProfileRepository{
		updateFunc: func(ctx context.Context, userID domain.UserID, update *domain.ProfileUpdate) (*domain.UserProfile, error) {
			return nil, domain.ErrProfileNotFound
		},
	}

	service := NewUserService(mockRepo)

	newNickname := "newnickname"
	update := &domain.ProfileUpdate{Nickname: &newNickname}
	_, err := service.UpdateProfile(context.Background(), domain.NewUserID("user-123"), update)
	if !errors.Is(err, domain.ErrProfileNotFound) {
		t.Errorf("Expected ErrProfileNotFound, got: %v", err)
	}
}

func TestUpdateProfile_NicknameAlreadyExists_ReturnsError(t *testing.T) {
	mockRepo := &mockProfileRepository{
		updateFunc: func(ctx context.Context, userID domain.UserID, update *domain.ProfileUpdate) (*domain.UserProfile, error) {
			return nil, domain.ErrNicknameAlreadyExists
		},
	}

	service := NewUserService(mockRepo)

	takenNickname := "takennickname"
	update := &domain.ProfileUpdate{Nickname: &takenNickname}
	_, err := service.UpdateProfile(context.Background(), domain.NewUserID("user-123"), update)
	if !errors.Is(err, domain.ErrNicknameAlreadyExists) {
		t.Errorf("Expected ErrNicknameAlreadyExists, got: %v", err)
	}
}

func TestGetProfileByID_ProfileExists_ReturnsProfile(t *testing.T) {
	expectedProfile := &domain.UserProfile{
		UserID:    domain.NewUserID("user-123"),
		Nickname:  "testuser",
		Bio:       "Test bio",
		AvatarURL: "https://example.com/avatar.jpg",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	mockRepo := &mockProfileRepository{
		getByIDFunc: func(ctx context.Context, userID domain.UserID) (*domain.UserProfile, error) {
			return expectedProfile, nil
		},
	}

	service := NewUserService(mockRepo)

	profile, err := service.GetProfileByID(context.Background(), domain.NewUserID("user-123"))
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	if profile != expectedProfile {
		t.Error("Expected same profile instance")
	}
}

func TestGetProfileByID_ProfileNotFound_ReturnsError(t *testing.T) {
	mockRepo := &mockProfileRepository{
		getByIDFunc: func(ctx context.Context, userID domain.UserID) (*domain.UserProfile, error) {
			return nil, domain.ErrProfileNotFound
		},
	}

	service := NewUserService(mockRepo)

	_, err := service.GetProfileByID(context.Background(), domain.NewUserID("user-123"))
	if !errors.Is(err, domain.ErrProfileNotFound) {
		t.Errorf("Expected ErrProfileNotFound, got: %v", err)
	}
}

func TestGetProfilesByIDs_EmptyList_ReturnsEmptySlice(t *testing.T) {
	mockRepo := &mockProfileRepository{}
	service := NewUserService(mockRepo)

	profiles, err := service.GetProfilesByIDs(context.Background(), []domain.UserID{})
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	if profiles == nil {
		t.Fatal("Expected empty slice, got nil")
	}

	if len(profiles) != 0 {
		t.Errorf("Expected empty slice, got %d profiles", len(profiles))
	}
}

func TestGetProfilesByIDs_MultipleProfiles_ReturnsProfiles(t *testing.T) {
	expectedProfiles := []*domain.UserProfile{
		{
			UserID:    domain.NewUserID("user-1"),
			Nickname:  "user1",
			Bio:       "Bio 1",
			AvatarURL: "https://example.com/avatar1.jpg",
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
		{
			UserID:    domain.NewUserID("user-2"),
			Nickname:  "user2",
			Bio:       "Bio 2",
			AvatarURL: "https://example.com/avatar2.jpg",
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
	}

	mockRepo := &mockProfileRepository{
		getByIDsFunc: func(ctx context.Context, userIDs []domain.UserID) ([]*domain.UserProfile, error) {
			return expectedProfiles, nil
		},
	}

	service := NewUserService(mockRepo)

	profiles, err := service.GetProfilesByIDs(context.Background(), []domain.UserID{domain.NewUserID("user-1"), domain.NewUserID("user-2")})
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	if len(profiles) != 2 {
		t.Errorf("Expected 2 profiles, got %d", len(profiles))
	}
}

func TestGetProfileByNickname_ProfileExists_ReturnsProfile(t *testing.T) {
	expectedProfile := &domain.UserProfile{
		UserID:    domain.NewUserID("user-123"),
		Nickname:  "testuser",
		Bio:       "Test bio",
		AvatarURL: "https://example.com/avatar.jpg",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	mockRepo := &mockProfileRepository{
		getByNicknameFunc: func(ctx context.Context, nickname string) (*domain.UserProfile, error) {
			return expectedProfile, nil
		},
	}

	service := NewUserService(mockRepo)

	profile, err := service.GetProfileByNickname(context.Background(), "testuser")
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	if profile.Nickname != "testuser" {
		t.Errorf("Expected nickname 'testuser', got '%s'", profile.Nickname)
	}
}

func TestGetProfileByNickname_ProfileNotFound_ReturnsError(t *testing.T) {
	mockRepo := &mockProfileRepository{
		getByNicknameFunc: func(ctx context.Context, nickname string) (*domain.UserProfile, error) {
			return nil, domain.ErrProfileNotFound
		},
	}

	service := NewUserService(mockRepo)

	_, err := service.GetProfileByNickname(context.Background(), "nonexistent")
	if !errors.Is(err, domain.ErrProfileNotFound) {
		t.Errorf("Expected ErrProfileNotFound, got: %v", err)
	}
}

func TestSearchByNickname_WithResults_ReturnsProfilesAndCursor(t *testing.T) {
	expectedProfiles := []*domain.UserProfile{
		{
			UserID:    domain.NewUserID("user-1"),
			Nickname:  "testuser1",
			Bio:       "Bio 1",
			AvatarURL: "https://example.com/avatar1.jpg",
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
		{
			UserID:    domain.NewUserID("user-2"),
			Nickname:  "testuser2",
			Bio:       "Bio 2",
			AvatarURL: "https://example.com/avatar2.jpg",
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
	}

	mockRepo := &mockProfileRepository{
		searchByNicknameFunc: func(ctx context.Context, query, cursor string, limit int32) ([]*domain.UserProfile, string, error) {
			return expectedProfiles, "next-cursor", nil
		},
	}

	service := NewUserService(mockRepo)

	profiles, nextCursor, err := service.SearchByNickname(context.Background(), "test", "", 10)
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	if len(profiles) != 2 {
		t.Errorf("Expected 2 profiles, got %d", len(profiles))
	}

	if nextCursor != "next-cursor" {
		t.Errorf("Expected cursor 'next-cursor', got '%s'", nextCursor)
	}
}

func TestSearchByNickname_NoMoreResults_ReturnsEmptyCursor(t *testing.T) {
	expectedProfiles := []*domain.UserProfile{
		{
			UserID:    domain.NewUserID("user-1"),
			Nickname:  "testuser1",
			Bio:       "Bio 1",
			AvatarURL: "https://example.com/avatar1.jpg",
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
	}

	mockRepo := &mockProfileRepository{
		searchByNicknameFunc: func(ctx context.Context, query, cursor string, limit int32) ([]*domain.UserProfile, string, error) {
			return expectedProfiles, "", nil
		},
	}

	service := NewUserService(mockRepo)

	profiles, nextCursor, err := service.SearchByNickname(context.Background(), "test", "", 10)
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	if len(profiles) != 1 {
		t.Errorf("Expected 1 profile, got %d", len(profiles))
	}

	if nextCursor != "" {
		t.Errorf("Expected empty cursor, got '%s'", nextCursor)
	}
}
