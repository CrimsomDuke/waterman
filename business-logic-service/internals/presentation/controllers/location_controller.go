package controllers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"crimsomlabs.com/waterman/backend/internals/application/dtos"
	appservices "crimsomlabs.com/waterman/backend/internals/application/services"
	"crimsomlabs.com/waterman/backend/internals/domain/enums"
	"crimsomlabs.com/waterman/backend/internals/domain/utils/wrappers"
	"crimsomlabs.com/waterman/backend/internals/presentation/middlewares"
)

type LocationController struct {
	locationService appservices.ILocationService
}

func NewLocationController(locationService appservices.ILocationService) *LocationController {
	return &LocationController{
		locationService: locationService,
	}
}

// RegisterRoutes registers the location management endpoints. All of them are
// Admin-only: they are grouped behind the JWT middleware and the role guard.
func (c *LocationController) RegisterRoutes(g *gin.RouterGroup, authMiddleware *middlewares.AuthMiddleware) {
	locations := g.Group("", authMiddleware.Handle(), authMiddleware.RequireRole(enums.RoleAdmin))
	locations.POST("/departamentos", c.CreateDepartamento)
	locations.GET("/departamentos", c.ListDepartamentos)
	locations.POST("/municipios", c.CreateMunicipio)
	locations.GET("/municipios", c.ListMunicipios)
	locations.POST("/communities", c.CreateCommunity)
	locations.GET("/communities", c.ListCommunities)
}

// POST /api/v1/departamentos

// CreateDepartamento godoc
// @Summary 	Create a Departamento (Admin)
// @Description Creates and returns a new Departamento.
// @Tags 		Locations
// @Accept 		json
// @Produce 	json
// @Security 	BearerAuth
// @Param 		departamento body dtos.CreateDepartamentoRequest true "Departamento payload"
// @Success 	201 {object} wrappers.BaseResult[dtos.DepartamentoResponse]
// @Failure 	400 {object} wrappers.BaseResult[any]
// @Failure 	403 {object} wrappers.BaseResult[any]
// @Failure 	500 {object} wrappers.BaseResult[any]
// @Router 		/departamentos [post]
func (c *LocationController) CreateDepartamento(ctx *gin.Context) {
	var request dtos.CreateDepartamentoRequest
	if err := ctx.ShouldBindJSON(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, wrappers.NewErrorBaseResult[any]("invalid departamento payload"))
		return
	}

	result := c.locationService.CreateDepartamento(request)
	if !result.Success {
		if result.ErrorMessage != nil && *result.ErrorMessage == appservices.ErrNameRequired.Error() {
			ctx.JSON(http.StatusBadRequest, wrappers.NewErrorBaseResult[any](*result.ErrorMessage))
			return
		}
		ctx.JSON(http.StatusInternalServerError, wrappers.NewErrorBaseResult[any](*result.ErrorMessage))
		return
	}

	ctx.JSON(http.StatusCreated, result)
}

// GET /api/v1/departamentos

// ListDepartamentos godoc
// @Summary 	List Departamentos (Admin)
// @Description Returns a paginated list of Departamentos, with optional search.
// @Tags 		Locations
// @Produce 	json
// @Security 	BearerAuth
// @Param 		searchTerm query string false "Search term for filtering Departamentos"
// @Param 		pageNumber query int false "Page number for pagination" default(1)
// @Param 		pageSize query int false "Page size for pagination" default(10)
// @Success 	200 {object} wrappers.PagedResult[dtos.DepartamentoResponse]
// @Failure 	403 {object} wrappers.BaseResult[any]
// @Failure 	500 {object} wrappers.BaseResult[any]
// @Router 		/departamentos [get]
func (c *LocationController) ListDepartamentos(ctx *gin.Context) {
	result := c.listDepartamentos(ctx)
	if !result.Success {
		ctx.JSON(http.StatusInternalServerError, result)
		return
	}

	ctx.JSON(http.StatusOK, result)
}

func (c *LocationController) listDepartamentos(ctx *gin.Context) wrappers.PagedResult[*dtos.DepartamentoResponse] {
	searchTerm := ctx.Query("searchTerm")
	pageNumber, _ := strconv.Atoi(ctx.DefaultQuery("pageNumber", "1"))
	pageSize, _ := strconv.Atoi(ctx.DefaultQuery("pageSize", "10"))
	searchQuery := wrappers.NewSearchQuery(searchTerm, pageNumber, pageSize)
	return c.locationService.ListDepartamentos(searchQuery)
}

// POST /api/v1/municipios

// CreateMunicipio godoc
// @Summary 	Create a Municipio (Admin)
// @Description Creates a Municipio linked to an existing Departamento.
// @Tags 		Locations
// @Accept 		json
// @Produce 	json
// @Security 	BearerAuth
// @Param 		municipio body dtos.CreateMunicipioRequest true "Municipio payload"
// @Success 	201 {object} wrappers.BaseResult[dtos.MunicipioResponse]
// @Failure 	400 {object} wrappers.BaseResult[any]
// @Failure 	403 {object} wrappers.BaseResult[any]
// @Failure 	500 {object} wrappers.BaseResult[any]
// @Router 		/municipios [post]
func (c *LocationController) CreateMunicipio(ctx *gin.Context) {
	var request dtos.CreateMunicipioRequest
	if err := ctx.ShouldBindJSON(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, wrappers.NewErrorBaseResult[any]("invalid municipio payload"))
		return
	}

	result := c.locationService.CreateMunicipio(request)
	if !result.Success {
		if result.ErrorMessage != nil && (*result.ErrorMessage == appservices.ErrNameRequired.Error() || *result.ErrorMessage == appservices.ErrDepartamentoNotFound.Error()) {
			ctx.JSON(http.StatusBadRequest, wrappers.NewErrorBaseResult[any](*result.ErrorMessage))
			return
		}
		ctx.JSON(http.StatusInternalServerError, wrappers.NewErrorBaseResult[any](*result.ErrorMessage))
		return
	}

	ctx.JSON(http.StatusCreated, result)
}

// GET /api/v1/municipios

// ListMunicipios godoc
// @Summary 	List Municipios by Departamento (Admin)
// @Description Returns a paginated list of Municipios filtered by a DepartamentoID.
// @Tags 		Locations
// @Produce 	json
// @Security 	BearerAuth
// @Param 		departamentoId query string true "Departamento UUID"
// @Param 		searchTerm query string false "Search term for filtering Municipios"
// @Param 		pageNumber query int false "Page number for pagination" default(1)
// @Param 		pageSize query int false "Page size for pagination" default(10)
// @Success 	200 {object} wrappers.PagedResult[dtos.MunicipioResponse]
// @Failure 	404 {object} wrappers.BaseResult[any]
// @Failure 	403 {object} wrappers.BaseResult[any]
// @Failure 	500 {object} wrappers.BaseResult[any]
// @Router 		/municipios [get]
func (c *LocationController) ListMunicipios(ctx *gin.Context) {
	departamentoID, err := uuid.Parse(ctx.Query("departamentoId"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, wrappers.NewErrorBaseResult[any]("missing or malformed departamentoId query parameter"))
		return
	}

	result := c.listMunicipios(ctx, departamentoID)
	if !result.Success {
		if result.ErrorMessage != nil && *result.ErrorMessage == appservices.ErrDepartamentoNotFound.Error() {
			ctx.JSON(http.StatusNotFound, wrappers.NewErrorPagedResult[*dtos.MunicipioResponse](result.PageNumber, result.PageSize, *result.ErrorMessage))
			return
		}
		ctx.JSON(http.StatusInternalServerError, result)
		return
	}

	ctx.JSON(http.StatusOK, result)
}

func (c *LocationController) listMunicipios(ctx *gin.Context, departamentoID uuid.UUID) wrappers.PagedResult[*dtos.MunicipioResponse] {
	searchTerm := ctx.Query("searchTerm")
	pageNumber, _ := strconv.Atoi(ctx.DefaultQuery("pageNumber", "1"))
	pageSize, _ := strconv.Atoi(ctx.DefaultQuery("pageSize", "10"))
	searchQuery := wrappers.NewSearchQuery(searchTerm, pageNumber, pageSize)
	return c.locationService.ListMunicipios(departamentoID, searchQuery)
}

// POST /api/v1/communities

// CreateCommunity godoc
// @Summary 	Create a Community (Admin)
// @Description Creates a Community linked to an existing Municipio.
// @Tags 		Locations
// @Accept 		json
// @Produce 	json
// @Security 	BearerAuth
// @Param 		community body dtos.CreateCommunityRequest true "Community payload"
// @Success 	201 {object} wrappers.BaseResult[dtos.CommunityResponse]
// @Failure 	400 {object} wrappers.BaseResult[any]
// @Failure 	403 {object} wrappers.BaseResult[any]
// @Failure 	500 {object} wrappers.BaseResult[any]
// @Router 		/communities [post]
func (c *LocationController) CreateCommunity(ctx *gin.Context) {
	var request dtos.CreateCommunityRequest
	if err := ctx.ShouldBindJSON(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, wrappers.NewErrorBaseResult[any]("invalid community payload"))
		return
	}

	result := c.locationService.CreateCommunity(request)
	if !result.Success {
		if result.ErrorMessage != nil && (*result.ErrorMessage == appservices.ErrNameRequired.Error() || *result.ErrorMessage == appservices.ErrMunicipioNotFound.Error()) {
			ctx.JSON(http.StatusBadRequest, wrappers.NewErrorBaseResult[any](*result.ErrorMessage))
			return
		}
		ctx.JSON(http.StatusInternalServerError, wrappers.NewErrorBaseResult[any](*result.ErrorMessage))
		return
	}

	ctx.JSON(http.StatusCreated, result)
}

// GET /api/v1/communities

// ListCommunities godoc
// @Summary 	List Communities by Municipio (Admin)
// @Description Returns a paginated list of Communities filtered by a MunicipioID.
// @Tags 		Locations
// @Produce 	json
// @Security 	BearerAuth
// @Param 		municipioId query string true "Municipio UUID"
// @Param 		searchTerm query string false "Search term for filtering Communities"
// @Param 		pageNumber query int false "Page number for pagination" default(1)
// @Param 		pageSize query int false "Page size for pagination" default(10)
// @Success 	200 {object} wrappers.PagedResult[dtos.CommunityResponse]
// @Failure 	404 {object} wrappers.BaseResult[any]
// @Failure 	403 {object} wrappers.BaseResult[any]
// @Failure 	500 {object} wrappers.BaseResult[any]
// @Router 		/communities [get]
func (c *LocationController) ListCommunities(ctx *gin.Context) {
	municipioID, err := uuid.Parse(ctx.Query("municipioId"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, wrappers.NewErrorBaseResult[any]("missing or malformed municipioId query parameter"))
		return
	}

	result := c.listCommunities(ctx, municipioID)
	if !result.Success {
		if result.ErrorMessage != nil && *result.ErrorMessage == appservices.ErrMunicipioNotFound.Error() {
			ctx.JSON(http.StatusNotFound, wrappers.NewErrorPagedResult[*dtos.CommunityResponse](result.PageNumber, result.PageSize, *result.ErrorMessage))
			return
		}
		ctx.JSON(http.StatusInternalServerError, result)
		return
	}

	ctx.JSON(http.StatusOK, result)
}

func (c *LocationController) listCommunities(ctx *gin.Context, municipioID uuid.UUID) wrappers.PagedResult[*dtos.CommunityResponse] {
	searchTerm := ctx.Query("searchTerm")
	pageNumber, _ := strconv.Atoi(ctx.DefaultQuery("pageNumber", "1"))
	pageSize, _ := strconv.Atoi(ctx.DefaultQuery("pageSize", "10"))
	searchQuery := wrappers.NewSearchQuery(searchTerm, pageNumber, pageSize)
	return c.locationService.ListCommunities(municipioID, searchQuery)
}
