package mappers

import (
	"crimsomlabs.com/waterman/backend/internals/application/dtos"
	authmodels "crimsomlabs.com/waterman/backend/internals/domain/models/auth"
)

// ToUserResponse maps a domain User into its transmission object, omitting
// sensitive data such as the password hash.
func ToUserResponse(user *authmodels.User) dtos.UserResponse {
	return dtos.UserResponse{
		ID:            user.ID,
		Username:      user.Username,
		FirstName:     user.FirstName,
		LastName:      user.LastName,
		RoleName:      string(user.Role.RoleName),
		CreationDate:  user.CreationDate,
		LastLoginDate: user.LastLoginDate,
	}
}

func ToUserResponseList(users []*authmodels.User) []dtos.UserResponse {
	result := make([]dtos.UserResponse, 0, len(users))
	for _, user := range users {
		if user != nil {
			result = append(result, ToUserResponse(user))
		}
	}
	return result
}
