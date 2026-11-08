package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"crimsomlabs.com/waterman/backend/internals/application/dtos"
	"crimsomlabs.com/waterman/backend/internals/application/services"
	"crimsomlabs.com/waterman/backend/internals/domain/utils/wrappers"
)

type AuthController struct {
	authService services.IAuthService
}

func NewAuthController(authService services.IAuthService) *AuthController {
	return &AuthController{
		authService: authService,
	}
}

func (c *AuthController) RegisterRoutes(g *gin.RouterGroup) {
	g.POST("/auth/login", c.Login)
}

// POST /api/v1/auth/login

// Login godoc
// @Summary 	User login
// @Description Verifies credentials and returns a signed JWT with the user identity.
// @Tags 		Auth
// @Accept 		json
// @Produce 	json
// @Param 		login body dtos.LoginRequest true "User credentials"
// @Success 	200 {object} wrappers.BaseResult[dtos.LoginResponse]
// @Failure 	400 {object} wrappers.BaseResult[any]
// @Failure 	401 {object} wrappers.BaseResult[any]
// @Router 		/auth/login [post]
func (c *AuthController) Login(ctx *gin.Context) {
	var request dtos.LoginRequest
	if err := ctx.ShouldBindJSON(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, wrappers.NewErrorBaseResult[any]("invalid login payload"))
		return
	}

	result := c.authService.Login(request)
	if !result.Success {
		if result.ErrorMessage != nil && *result.ErrorMessage == services.ErrInvalidCredentials.Error() {
			ctx.JSON(http.StatusUnauthorized, result)
			return
		}
		ctx.JSON(http.StatusInternalServerError, result)
		return
	}

	ctx.JSON(http.StatusOK, result)
}
