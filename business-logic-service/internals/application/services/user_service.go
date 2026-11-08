package services

import (
	"errors"
	"fmt"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"crimsomlabs.com/waterman/backend/internals/application/dtos"
	"crimsomlabs.com/waterman/backend/internals/application/mappers"
	"crimsomlabs.com/waterman/backend/internals/domain/enums"
	authmodels "crimsomlabs.com/waterman/backend/internals/domain/models/auth"
	researchs "crimsomlabs.com/waterman/backend/internals/domain/models/researchs"
	domrepos "crimsomlabs.com/waterman/backend/internals/domain/repositories"
	"crimsomlabs.com/waterman/backend/internals/domain/utils/wrappers"
)

// Sentinel errors used to map application outcomes to HTTP status codes.
var (
	ErrUserNotFound         = errors.New("user not found")
	ErrRoleNotFound         = errors.New("role not found")
	ErrUsernameInUse        = errors.New("username already in use")
	ErrTechnicianRestricted = errors.New("technician is linked to existing field researches and cannot be deleted")
)

type IUserService interface {
	Create(request dtos.CreateUserRequest) wrappers.BaseResult[dtos.UserResponse]
	List(filters *domrepos.UserFilters, searchQuery *wrappers.SearchQuery) wrappers.PagedResult[dtos.UserResponse]
	GetByID(id uuid.UUID) wrappers.BaseResult[dtos.UserResponse]
	Update(id uuid.UUID, request dtos.UpdateUserRequest) wrappers.BaseResult[dtos.UserResponse]
	Delete(id uuid.UUID) wrappers.BaseResult[bool]
}

type userService struct {
	userRepo       domrepos.IUserRepository
	roleRepo       domrepos.IRoleRepository
	researcherRepo domrepos.IResearcherRepository
}

func NewUserService(
	userRepo domrepos.IUserRepository,
	roleRepo domrepos.IRoleRepository,
	researcherRepo domrepos.IResearcherRepository,
) IUserService {
	return &userService{
		userRepo:       userRepo,
		roleRepo:       roleRepo,
		researcherRepo: researcherRepo,
	}
}

func (s *userService) Create(request dtos.CreateUserRequest) wrappers.BaseResult[dtos.UserResponse] {
	if request.Username == "" || request.Password == "" || request.RoleName == "" {
		return wrappers.NewErrorBaseResult[dtos.UserResponse]("username, password and role_name are required")
	}

	role, err := s.roleRepo.GetByName(enums.RoleName(request.RoleName))
	if err != nil {
		return wrappers.NewErrorBaseResult[dtos.UserResponse](fmt.Sprintf("failed to fetch role: %v", err))
	}
	if role == nil {
		return wrappers.NewErrorBaseResult[dtos.UserResponse](ErrRoleNotFound.Error())
	}

	// Verify the username is not taken.
	existing, err := s.userRepo.GetByUsername(request.Username)
	if err != nil {
		return wrappers.NewErrorBaseResult[dtos.UserResponse](fmt.Sprintf("failed to validate username: %v", err))
	}
	if existing != nil {
		return wrappers.NewErrorBaseResult[dtos.UserResponse](ErrUsernameInUse.Error())
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(request.Password), bcrypt.DefaultCost)
	if err != nil {
		return wrappers.NewErrorBaseResult[dtos.UserResponse](fmt.Sprintf("failed to hash password: %v", err))
	}

	user := &authmodels.User{
		ID:           uuid.New(),
		RoleID:       role.ID,
		Username:     request.Username,
		FirstName:    request.FirstName,
		LastName:     request.LastName,
		PasswordHash: string(hash),
	}

	if err := s.userRepo.Create(user); err != nil {
		return wrappers.NewErrorBaseResult[dtos.UserResponse](fmt.Sprintf("failed to persist user: %v", err))
	}

	// Populate the Role association for the response mapping (never re-fetched).
	user.Role = *role

	// Technicians always have a matching Researcher record created along them.
	var researcherID *uuid.UUID
	if role.RoleName == enums.RoleTechnician {
		researcher := &researchs.Researcher{
			ID:        uuid.New(),
			UserID:    user.ID,
			FirstName: user.FirstName,
			LastName:  user.LastName,
		}
		if err := s.researcherRepo.Create(researcher); err != nil {
			return wrappers.NewErrorBaseResult[dtos.UserResponse](fmt.Sprintf("failed to create researcher record: %v", err))
		}
		researcherID = &researcher.ID
	}

	response := mappers.ToUserResponse(user)
	response.ResearcherID = researcherID
	return wrappers.NewSuccessBaseResult(response)
}

func (s *userService) List(filters *domrepos.UserFilters, searchQuery *wrappers.SearchQuery) wrappers.PagedResult[dtos.UserResponse] {
	if searchQuery == nil {
		searchQuery = wrappers.NewSearchQuery("", 1, 10)
	}

	result, err := s.userRepo.List(filters, searchQuery)
	if err != nil {
		return wrappers.NewErrorPagedResult[dtos.UserResponse](searchQuery.PageNumber, searchQuery.PageSize, err.Error())
	}

	// Enrich technicians with their Researcher record ID in a single batched
	// query (avoids one lookup per user).
	userIDs := make([]uuid.UUID, 0, len(result.Data))
	for _, user := range result.Data {
		userIDs = append(userIDs, user.ID)
	}
	researchers, err := s.researcherRepo.GetByUserIDs(userIDs)
	if err != nil {
		return wrappers.NewErrorPagedResult[dtos.UserResponse](searchQuery.PageNumber, searchQuery.PageSize, fmt.Sprintf("failed to fetch researcher records: %v", err))
	}
	researcherByUserID := make(map[uuid.UUID]uuid.UUID, len(researchers))
	for _, researcher := range researchers {
		researcherByUserID[researcher.UserID] = researcher.ID
	}

	dtosList := mappers.ToUserResponseList(result.Data)
	for i := range dtosList {
		if researcherID, ok := researcherByUserID[dtosList[i].ID]; ok {
			id := researcherID
			dtosList[i].ResearcherID = &id
		}
	}
	return wrappers.NewPagedResult(dtosList, result.TotalCount, result.PageNumber, result.PageSize, result.Success, nil)
}

func (s *userService) GetByID(id uuid.UUID) wrappers.BaseResult[dtos.UserResponse] {
	user, err := s.userRepo.GetByID(id)
	if err != nil {
		return wrappers.NewErrorBaseResult[dtos.UserResponse](fmt.Sprintf("failed to fetch user: %v", err))
	}
	if user == nil {
		return wrappers.NewErrorBaseResult[dtos.UserResponse](ErrUserNotFound.Error())
	}

	response := mappers.ToUserResponse(user)
	if researcher, err := s.researcherRepo.GetByUserID(user.ID); err != nil {
		return wrappers.NewErrorBaseResult[dtos.UserResponse](fmt.Sprintf("failed to fetch researcher record: %v", err))
	} else if researcher != nil {
		response.ResearcherID = &researcher.ID
	}

	return wrappers.NewSuccessBaseResult(response)
}

func (s *userService) Update(id uuid.UUID, request dtos.UpdateUserRequest) wrappers.BaseResult[dtos.UserResponse] {
	user, err := s.userRepo.GetByID(id)
	if err != nil {
		return wrappers.NewErrorBaseResult[dtos.UserResponse](fmt.Sprintf("failed to fetch user: %v", err))
	}
	if user == nil {
		return wrappers.NewErrorBaseResult[dtos.UserResponse](ErrUserNotFound.Error())
	}

	user.FirstName = request.FirstName
	user.LastName = request.LastName
	if err := s.userRepo.Update(user); err != nil {
		return wrappers.NewErrorBaseResult[dtos.UserResponse](fmt.Sprintf("failed to update user: %v", err))
	}

	// Keep the denormalized name on the Researcher record in sync (if applicable).
	researcher, err := s.researcherRepo.GetByUserID(user.ID)
	if err != nil {
		return wrappers.NewErrorBaseResult[dtos.UserResponse](fmt.Sprintf("failed to fetch researcher record: %v", err))
	}
	response := mappers.ToUserResponse(user)
	if researcher != nil {
		researcher.FirstName = request.FirstName
		researcher.LastName = request.LastName
		if err := s.researcherRepo.Update(researcher); err != nil {
			return wrappers.NewErrorBaseResult[dtos.UserResponse](fmt.Sprintf("failed to update researcher record: %v", err))
		}
		response.ResearcherID = &researcher.ID
	}

	return wrappers.NewSuccessBaseResult(response)
}

func (s *userService) Delete(id uuid.UUID) wrappers.BaseResult[bool] {
	user, err := s.userRepo.GetByID(id)
	if err != nil {
		return wrappers.NewErrorBaseResult[bool](fmt.Sprintf("failed to fetch user: %v", err))
	}
	if user == nil {
		return wrappers.NewErrorBaseResult[bool](ErrUserNotFound.Error())
	}

	// Deletion restriction: a Technician linked to existing FieldResearches
	// cannot be deleted to preserve the data traceability.
	if user.Role.RoleName == enums.RoleTechnician {
		researcher, err := s.researcherRepo.GetByUserID(user.ID)
		if err != nil {
			return wrappers.NewErrorBaseResult[bool](fmt.Sprintf("failed to fetch researcher record: %v", err))
		}
		if researcher != nil {
			linked, err := s.researcherRepo.HasFieldResearches(researcher.ID)
			if err != nil {
				return wrappers.NewErrorBaseResult[bool](fmt.Sprintf("failed to verify field researches: %v", err))
			}
			if linked {
				return wrappers.NewErrorBaseResult[bool](ErrTechnicianRestricted.Error())
			}
		}
	}

	if err := s.userRepo.Delete(user.ID); err != nil {
		return wrappers.NewErrorBaseResult[bool](fmt.Sprintf("failed to delete user: %v", err))
	}

	return wrappers.NewSuccessBaseResult(true)
}
