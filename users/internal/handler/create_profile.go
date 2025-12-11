package handler

import (
	"context"

	"github.com/go-chat/users/internal/domain"
	"github.com/go-chat/users/internal/dto"
	usersv1 "github.com/go-chat/users/pkg/api/users/v1"
)

// CreateProfile creates a new user profile
func (s *Server) CreateProfile(ctx context.Context, req *usersv1.CreateProfileRequest) (*usersv1.CreateProfileResponse, error) {
	// Convert proto request to domain create struct
	create := dto.ToProfileCreate(req)

	// Delegate to service layer
	profile, err := s.userService.CreateProfile(
		ctx,
		domain.NewUserID(req.UserId),
		create,
	)
	if err != nil {
		return nil, err // Middleware will map domain error to gRPC status
	}

	// Convert domain model to proto message
	return &usersv1.CreateProfileResponse{
		Profile: dto.ToProtoProfile(profile),
	}, nil
}
