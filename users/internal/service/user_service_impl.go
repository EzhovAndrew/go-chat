package service

import (
	"context"
	"time"

	"github.com/go-chat/users/internal/domain"
	"github.com/go-chat/users/internal/repository"
)

// userService implements the UserService interface
type userService struct {
	profileRepo repository.ProfileRepository
}

// NewUserService creates a new user service with injected dependencies
func NewUserService(profileRepo repository.ProfileRepository) UserService {
	if profileRepo == nil {
		panic("profileRepo cannot be nil")
	}

	return &userService{
		profileRepo: profileRepo,
	}
}

// CreateProfile creates a new user profile
// Note: Nickname format validation is enforced at the proto validation layer before reaching this method
func (s *userService) CreateProfile(ctx context.Context, userID domain.UserID, create *domain.ProfileCreate) (*domain.UserProfile, error) {
	// Create profile entity
	now := time.Now()
	profile := &domain.UserProfile{
		UserID:    userID,
		Nickname:  create.Nickname,
		Bio:       create.Bio,
		AvatarURL: create.AvatarURL,
		CreatedAt: now,
		UpdatedAt: now,
	}

	// Store profile
	// Repository will return ErrProfileAlreadyExists if user already has a profile
	// Repository will return ErrNicknameAlreadyExists if nickname is already taken
	if err := s.profileRepo.Create(ctx, profile); err != nil {
		return nil, err
	}

	return profile, nil
}

// UpdateProfile updates an existing user profile with partial updates
// Note: Nickname format validation is enforced at the proto validation layer before reaching this method.
// Fields with nil pointers in ProfileUpdate are not updated.
func (s *userService) UpdateProfile(ctx context.Context, userID domain.UserID, update *domain.ProfileUpdate) (*domain.UserProfile, error) {
	// Delegate to repository - it handles the update efficiently (e.g., UPDATE ... RETURNING in PostgreSQL)
	// Repository will return ErrNicknameAlreadyExists on unique constraint violation
	// Repository will return ErrProfileNotFound if profile doesn't exist
	return s.profileRepo.Update(ctx, userID, update)
}

// GetProfileByID retrieves a profile by user ID
func (s *userService) GetProfileByID(ctx context.Context, userID domain.UserID) (*domain.UserProfile, error) {
	return s.profileRepo.GetByID(ctx, userID)
}

// GetProfilesByIDs retrieves multiple profiles by user IDs (batch operation)
func (s *userService) GetProfilesByIDs(ctx context.Context, userIDs []domain.UserID) ([]*domain.UserProfile, error) {
	// Handle empty list gracefully
	if len(userIDs) == 0 {
		return []*domain.UserProfile{}, nil
	}

	return s.profileRepo.GetByIDs(ctx, userIDs)
}

// GetProfileByNickname retrieves a profile by nickname
func (s *userService) GetProfileByNickname(ctx context.Context, nickname string) (*domain.UserProfile, error) {
	return s.profileRepo.GetByNickname(ctx, nickname)
}

// SearchByNickname searches for profiles matching a query with pagination
func (s *userService) SearchByNickname(ctx context.Context, query, cursor string, limit int32) ([]*domain.UserProfile, string, error) {
	return s.profileRepo.SearchByNickname(ctx, query, cursor, limit)
}
