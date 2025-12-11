package repository

import (
	"context"

	"github.com/go-chat/users/internal/domain"
)

// ProfileRepository defines the interface for user profile data access operations
type ProfileRepository interface {
	// Create stores a new user profile
	// Returns domain.ErrNicknameAlreadyExists if nickname already exists (unique constraint violation)
	// Returns domain.ErrProfileAlreadyExists if profile already exists
	Create(ctx context.Context, profile *domain.UserProfile) error

	// Update modifies an existing profile with partial updates
	// Only fields present in ProfileUpdate (non-nil pointers) are updated
	// Returns the updated profile (supports efficient RETURNING clause in SQL)
	Update(ctx context.Context, userID domain.UserID, update *domain.ProfileUpdate) (*domain.UserProfile, error)

	// GetByID retrieves a profile by user ID
	GetByID(ctx context.Context, userID domain.UserID) (*domain.UserProfile, error)

	// GetByIDs batch retrieves multiple profiles
	GetByIDs(ctx context.Context, userIDs []domain.UserID) ([]*domain.UserProfile, error)

	// GetByNickname retrieves a profile by nickname
	GetByNickname(ctx context.Context, nickname string) (*domain.UserProfile, error)

	// SearchByNickname searches profiles with cursor pagination
	// Returns profiles and next cursor (empty if no more results)
	SearchByNickname(ctx context.Context, query, cursor string, limit int32) ([]*domain.UserProfile, string, error)
}
