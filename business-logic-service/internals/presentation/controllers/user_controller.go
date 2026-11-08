package controllers

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"crimsomlabs.com/waterman/backend/internals/application/dtos"
	appservices "crimsomlabs.com/waterman/backend/internals/application/services"
	"crimsomlabs.com/waterman/backend/internals/domain/enums"
	domrepos "crimsomlabs.com/waterman/backend/internals/domain/repositories"
	"crimsomlabs.com/waterman/backend/internals/domain/utils/wrappers"
	"crimsomlabs.com/waterman/backend/internals/presentation/middlewares"
)

type UserController struct {
	userService appservices.IUserService
}

func NewUserController(userService appservices.IUserService) *UserController {
	return &UserController{
		userService: userService,
	}
}

// RegisterRoutes registers the user management endpoints. All of them are
// Admin-only: they are grouped behind the JWT middleware and the role guard.
func (c *UserController) RegisterRoutes(g *gin.RouterGroup, authMiddleware *middlewares.AuthMiddleware) {
	users := g.Group("/users", authMiddleware.Handle(), authMiddleware.RequireRole(enums.RoleAdmin))
	users.POST("", c.Create)
	users.GET("", c.List)
	users.GET("/:id", c.GetByID)
	users.PUT("/:id", c.Update)
	users.DELETE("/:id", c.Delete)
}

// POST /api/v1/users

// Create godoc
// @Summary 	Create a user (Admin)
// @Description Creates a new user (admin or technician). Technicians get an associated researcher record.
// @Tags 		Users
// @Accept 		json
// @Produce 	json
// @Security 	BearerAuth
// @Param 		user body dtos.CreateUserRequest true "New user payload"
// @Success 	201 {object} wrappers.BaseResult[dtos.UserResponse]
// @Failure 	400 {object} wrappers.BaseResult[any]
// @Failure 	403 {object} wrappers.BaseResult[any]
// @Failure 	500 {object} wrappers.BaseResult[any]
// @Router 		/users [post]
func (c *UserController) Create(ctx *gin.Context) {
	var request dtos.CreateUserRequest
	if err := ctx.ShouldBindJSON(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, wrappers.NewErrorBaseResult[any]("invalid user payload"))
		return
	}

	result := c.userService.Create(request)
	if !result.Success {
		if result.ErrorMessage != nil && *result.ErrorMessage == appservices.ErrRoleNotFound.Error() {
			ctx.JSON(http.StatusBadRequest, result)
			return
		}
		if result.ErrorMessage == nil {
			ctx.JSON(http.StatusInternalServerError, result)
			return
		}
		ctx.JSON(http.StatusBadRequest, result)
		return
	}

	ctx.JSON(http.StatusCreated, result)
}

// GET /api/v1/users

// List godoc
// @Summary 	List users (Admin)
// @Description Returns a paginated list of users, omitting password hashes.
// @Tags 		Users
// @Produce 	json
// @Security 	BearerAuth
// @Param 		searchTerm query string false "Search term for filtering users"
// @Param 		role query string false "Role filter: ADMINISTRATOR or TECHNICIAN"
// @Param 		pageNumber query int false "Page number for pagination" default(1)
// @Param 		pageSize query int false "Page size for pagination" default(10)
// @Success 	200 {object} wrappers.PagedResult[dtos.UserResponse]
// @Failure 	403 {object} wrappers.BaseResult[any]
// @Failure 	500 {object} wrappers.BaseResult[any]
// @Router 		/users [get]
func (c *UserController) List(ctx *gin.Context) {
	searchTerm := ctx.Query("searchTerm")
	pageNumber, _ := strconv.Atoi(ctx.DefaultQuery("pageNumber", "1"))
	pageSize, _ := strconv.Atoi(ctx.DefaultQuery("pageSize", "10"))

	filters := &domrepos.UserFilters{}
	if raw := ctx.Query("role"); raw != "" {
		role := enums.RoleName(strings.ToUpper(strings.TrimSpace(raw)))
		if role != enums.RoleAdmin && role != enums.RoleTechnician {
			ctx.JSON(http.StatusBadRequest, wrappers.NewErrorBaseResult[any]("invalid role filter; allowed values: ADMINISTRATOR, TECHNICIAN"))
			return
		}
		filters.RoleName = &role
	}

	searchQuery := wrappers.NewSearchQuery(searchTerm, pageNumber, pageSize)
	result := c.userService.List(filters, searchQuery)

	if !result.Success {
		ctx.JSON(http.StatusInternalServerError, result)
		return
	}

	ctx.JSON(http.StatusOK, result)
}

// GET /api/v1/users/:id

// GetByID godoc
// @Summary 	Get a user by ID (Admin)
// @Description Returns the user with the given ID, omitting the password hash.
// @Tags 		Users
// @Produce 	json
// @Security 	BearerAuth
// @Param 		id path string true "User ID"
// @Success 	200 {object} wrappers.BaseResult[dtos.UserResponse]
// @Failure 	404 {object} wrappers.BaseResult[any]
// @Failure 	403 {object} wrappers.BaseResult[any]
// @Failure 	500 {object} wrappers.BaseResult[any]
// @Router 		/users/{id} [get]
func (c *UserController) GetByID(ctx *gin.Context) {
	id, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, wrappers.NewErrorBaseResult[any]("malformed user ID"))
		return
	}

	result := c.userService.GetByID(id)
	if !result.Success {
		if result.ErrorMessage != nil && *result.ErrorMessage == appservices.ErrUserNotFound.Error() {
			ctx.JSON(http.StatusNotFound, result)
			return
		}
		ctx.JSON(http.StatusInternalServerError, result)
		return
	}

	ctx.JSON(http.StatusOK, result)
}

// PUT /api/v1/users/:id

// Update godoc
// @Summary 	Update a user profile (Admin)
// @Description Updates the first and last name of a user (and its researcher record if applicable).
// @Tags 		Users
// @Accept 		json
// @Produce 	json
// @Security 	BearerAuth
// @Param 		id path string true "User ID"
// @Param 		user body dtos.UpdateUserRequest true "Updated profile payload"
// @Success 	200 {object} wrappers.BaseResult[dtos.UserResponse]
// @Failure 	404 {object} wrappers.BaseResult[any]
// @Failure 	403 {object} wrappers.BaseResult[any]
// @Failure 	500 {object} wrappers.BaseResult[any]
// @Router 		/users/{id} [put]
func (c *UserController) Update(ctx *gin.Context) {
	id, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, wrappers.NewErrorBaseResult[any]("malformed user ID"))
		return
	}

	var request dtos.UpdateUserRequest
	if err := ctx.ShouldBindJSON(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, wrappers.NewErrorBaseResult[any]("invalid update payload"))
		return
	}

	result := c.userService.Update(id, request)
	if !result.Success {
		if result.ErrorMessage != nil && *result.ErrorMessage == appservices.ErrUserNotFound.Error() {
			ctx.JSON(http.StatusNotFound, result)
			return
		}
		ctx.JSON(http.StatusInternalServerError, result)
		return
	}

	ctx.JSON(http.StatusOK, result)
}

// DELETE /api/v1/users/:id

// Delete godoc
// @Summary 	Delete a user (Admin)
// @Description Deletes a user. Technicians linked to existing field researches are protected.
// @Tags 		Users
// @Produce 	json
// @Security 	BearerAuth
// @Param 		id path string true "User ID"
// @Success 	200 {object} wrappers.BaseResult[bool]
// @Failure 	400 {object} wrappers.BaseResult[any]
// @Failure 	404 {object} wrappers.BaseResult[any]
// @Failure 	403 {object} wrappers.BaseResult[any]
// @Failure 	500 {object} wrappers.BaseResult[any]
// @Router 		/users/{id} [delete]
func (c *UserController) Delete(ctx *gin.Context) {
	id, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, wrappers.NewErrorBaseResult[any]("malformed user ID"))
		return
	}

	result := c.userService.Delete(id)
	if !result.Success {
		if result.ErrorMessage != nil && *result.ErrorMessage == appservices.ErrUserNotFound.Error() {
			ctx.JSON(http.StatusNotFound, result)
			return
		}
		if result.ErrorMessage != nil && *result.ErrorMessage == appservices.ErrTechnicianRestricted.Error() {
			ctx.JSON(http.StatusBadRequest, result)
			return
		}
		ctx.JSON(http.StatusInternalServerError, result)
		return
	}

	ctx.JSON(http.StatusOK, result)
}
