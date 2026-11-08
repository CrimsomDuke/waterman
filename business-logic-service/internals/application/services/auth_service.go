package services

import (
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"crimsomlabs.com/waterman/backend/internals/application/dtos"
	"crimsomlabs.com/waterman/backend/internals/application/mappers"
	"crimsomlabs.com/waterman/backend/internals/domain/enums"
	domrepos "crimsomlabs.com/waterman/backend/internals/domain/repositories"
	domservices "crimsomlabs.com/waterman/backend/internals/domain/services"
	"crimsomlabs.com/waterman/backend/internals/domain/utils/wrappers"
)

// Sentinel errors used to map application outcomes to HTTP status codes.
var (
	ErrInvalidCredentials = errors.New("invalid username or password")
)

type IAuthService interface {
	Login(request dtos.LoginRequest) wrappers.BaseResult[dtos.LoginResponse]
}

type authService struct {
	userRepo       domrepos.IUserRepository
	roleRepo       domrepos.IRoleRepository
	researcherRepo domrepos.IResearcherRepository
	tokenService   domservices.ITokenService
}

func NewAuthService(
	userRepo domrepos.IUserRepository,
	roleRepo domrepos.IRoleRepository,
	researcherRepo domrepos.IResearcherRepository,
	tokenService domservices.ITokenService,
) IAuthService {
	return &authService{
		userRepo:       userRepo,
		roleRepo:       roleRepo,
		researcherRepo: researcherRepo,
		tokenService:   tokenService,
	}
}

func (s *authService) Login(request dtos.LoginRequest) wrappers.BaseResult[dtos.LoginResponse] {
	if request.Username == "" || request.Password == "" {
		return wrappers.NewErrorBaseResult[dtos.LoginResponse](ErrInvalidCredentials.Error())
	}

	user, err := s.userRepo.GetByUsername(request.Username)
	if err != nil {
		return wrappers.NewErrorBaseResult[dtos.LoginResponse](fmt.Sprintf("failed to fetch user: %v", err))
	}
	if user == nil {
		return wrappers.NewErrorBaseResult[dtos.LoginResponse](ErrInvalidCredentials.Error())
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(request.Password)); err != nil {
		return wrappers.NewErrorBaseResult[dtos.LoginResponse](ErrInvalidCredentials.Error())
	}

	// Resolve the ResearcherID claim (only technicians have one).
	var researcherID *uuid.UUID
	if user.Role.RoleName == enums.RoleTechnician {
		researcher, err := s.researcherRepo.GetByUserID(user.ID)
		if err != nil {
			return wrappers.NewErrorBaseResult[dtos.LoginResponse](fmt.Sprintf("failed to resolve researcher profile: %v", err))
		}
		if researcher != nil {
			researcherID = &researcher.ID
		}
	}

	token, err := s.tokenService.Generate(domservices.TokenClaims{
		UserID:       user.ID,
		RoleName:     user.Role.RoleName,
		ResearcherID: researcherID,
	})
	if err != nil {
		return wrappers.NewErrorBaseResult[dtos.LoginResponse](fmt.Sprintf("failed to generate token: %v", err))
	}

	// Persist the last login timestamp (best effort; never blocks the login).
	now := time.Now()
	user.LastLoginDate = &now
	_ = s.userRepo.Update(user)

	return wrappers.NewSuccessBaseResult(dtos.LoginResponse{
		Token: token,
		User:  mappers.ToUserResponse(user),
	})
}
