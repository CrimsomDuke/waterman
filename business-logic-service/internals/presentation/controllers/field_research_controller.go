package controllers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"crimsomlabs.com/waterman/backend/internals/application/dtos"
	appservices "crimsomlabs.com/waterman/backend/internals/application/services"
	"crimsomlabs.com/waterman/backend/internals/domain/enums"
	domrepos "crimsomlabs.com/waterman/backend/internals/domain/repositories"
	"crimsomlabs.com/waterman/backend/internals/domain/utils/wrappers"
	"crimsomlabs.com/waterman/backend/internals/presentation/middlewares"
)

type FieldResearchController struct {
	fieldResearchService appservices.IFieldResearchService
}

func NewFieldResearchController(fieldResearchService appservices.IFieldResearchService) *FieldResearchController {
	return &FieldResearchController{
		fieldResearchService: fieldResearchService,
	}
}

// RegisterRoutes registers the field research endpoints. Listing is available
// to any authenticated user (technicians only see their OWN trips via the JWT
// context); all other operations are Admin-only.
func (c *FieldResearchController) RegisterRoutes(g *gin.RouterGroup, authMiddleware *middlewares.AuthMiddleware) {
	reader := g.Group("/field-researches", authMiddleware.Handle())
	reader.GET("", c.List)

	admin := g.Group("/field-researches", authMiddleware.Handle(), authMiddleware.RequireRole(enums.RoleAdmin))
	admin.GET("/:id", c.Get)
	admin.POST("", c.Create)
	admin.PUT("/:id", c.Update)
	admin.DELETE("/:id", c.Delete)
	admin.POST("/:id/water-bodies", c.AssignWaterBody)
}

// GET /api/v1/field-researches/:id

// Get godoc
// @Summary 	Get a Field Research by ID (Admin)
// @Description Returns a single Field Research trip, including its assigned water body IDs.
// @Tags 		FieldResearches
// @Produce 	json
// @Security 	BearerAuth
// @Param 		id path string true "Field Research ID"
// @Success 	200 {object} wrappers.BaseResult[dtos.FieldResearchResponse]
// @Failure 	400 {object} wrappers.BaseResult[any]
// @Failure 	404 {object} wrappers.BaseResult[any]
// @Failure 	403 {object} wrappers.BaseResult[any]
// @Failure 	500 {object} wrappers.BaseResult[any]
// @Router 		/field-researches/{id} [get]
func (c *FieldResearchController) Get(ctx *gin.Context) {
	id, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, wrappers.NewErrorBaseResult[any]("malformed field research ID"))
		return
	}

	result := c.fieldResearchService.GetByID(id)
	if !result.Success {
		if result.ErrorMessage != nil && *result.ErrorMessage == appservices.ErrFieldResearchNotFound.Error() {
			ctx.JSON(http.StatusNotFound, wrappers.NewErrorBaseResult[any](*result.ErrorMessage))
			return
		}
		ctx.JSON(http.StatusInternalServerError, wrappers.NewErrorBaseResult[any](*result.ErrorMessage))
		return
	}

	ctx.JSON(http.StatusOK, result)
}

// POST /api/v1/field-researches

// Create godoc
// @Summary 	Create a Field Research trip (Admin)
// @Description Schedules a trip assigned to an existing technician (Researcher).
// @Tags 		FieldResearches
// @Accept 		json
// @Produce 	json
// @Security 	BearerAuth
// @Param 		fieldResearch body dtos.CreateFieldResearchRequest true "Field Research payload"
// @Success 	201 {object} wrappers.BaseResult[dtos.FieldResearchResponse]
// @Failure 	400 {object} wrappers.BaseResult[any]
// @Failure 	404 {object} wrappers.BaseResult[any]
// @Failure 	403 {object} wrappers.BaseResult[any]
// @Failure 	500 {object} wrappers.BaseResult[any]
// @Router 		/field-researches [post]
func (c *FieldResearchController) Create(ctx *gin.Context) {
	var request dtos.CreateFieldResearchRequest
	if err := ctx.ShouldBindJSON(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, wrappers.NewErrorBaseResult[any]("invalid field research payload: "+err.Error()))
		return
	}

	result := c.fieldResearchService.Create(request)
	if !result.Success {
		if result.ErrorMessage != nil && *result.ErrorMessage == appservices.ErrTechnicianNotFound.Error() {
			ctx.JSON(http.StatusBadRequest, wrappers.NewErrorBaseResult[any](*result.ErrorMessage))
			return
		}
		if result.ErrorMessage != nil && *result.ErrorMessage == appservices.ErrNameRequired.Error() {
			ctx.JSON(http.StatusBadRequest, wrappers.NewErrorBaseResult[any](*result.ErrorMessage))
			return
		}
		ctx.JSON(http.StatusInternalServerError, wrappers.NewErrorBaseResult[any](*result.ErrorMessage))
		return
	}

	ctx.JSON(http.StatusCreated, result)
}

// GET /api/v1/field-researches

// List godoc
// @Summary 	List Field Researches (Admin)
// @Description Returns all trips, optionally filtered by Departamento, Water Body or Technician.
// @Tags 		FieldResearches
// @Produce 	json
// @Security 	BearerAuth
// @Param 		departamentoId query string false "Departamento UUID filter"
// @Param 		waterBodyId query string false "Water Body UUID filter"
// @Param 		technicianId query string false "Technician (User) UUID filter"
// @Param 		searchTerm query string false "Search term for filtering trips"
// @Param 		pageNumber query int false "Page number for pagination" default(1)
// @Param 		pageSize query int false "Page size for pagination" default(10)
// @Success 	200 {object} wrappers.PagedResult[dtos.FieldResearchResponse]
// @Failure 	400 {object} wrappers.BaseResult[any]
// @Failure 	403 {object} wrappers.BaseResult[any]
// @Failure 	500 {object} wrappers.BaseResult[any]
// @Router 		/field-researches [get]
func (c *FieldResearchController) List(ctx *gin.Context) {
	filters := &domrepos.FieldResearchFilters{}
	if raw := ctx.Query("departamentoId"); raw != "" {
		parsed, err := uuid.Parse(raw)
		if err != nil {
			ctx.JSON(http.StatusBadRequest, wrappers.NewErrorBaseResult[any]("malformed departamentoId query parameter"))
			return
		}
		filters.DepartamentoID = &parsed
	}
	if raw := ctx.Query("waterBodyId"); raw != "" {
		parsed, err := uuid.Parse(raw)
		if err != nil {
			ctx.JSON(http.StatusBadRequest, wrappers.NewErrorBaseResult[any]("malformed waterBodyId query parameter"))
			return
		}
		filters.WaterBodyID = &parsed
	}
	if raw := ctx.Query("technicianId"); raw != "" {
		parsed, err := uuid.Parse(raw)
		if err != nil {
			ctx.JSON(http.StatusBadRequest, wrappers.NewErrorBaseResult[any]("malformed technicianId query parameter"))
			return
		}
		filters.TechnicianID = &parsed
	}

	searchTerm := ctx.Query("searchTerm")
	pageNumber, _ := strconv.Atoi(ctx.DefaultQuery("pageNumber", "1"))
	pageSize, _ := strconv.Atoi(ctx.DefaultQuery("pageSize", "10"))

	result := c.fieldResearchService.List(filters, wrappers.NewSearchQuery(searchTerm, pageNumber, pageSize), c.listScopeResearcherID(ctx))
	if !result.Success {
		ctx.JSON(http.StatusInternalServerError, result)
		return
	}

	ctx.JSON(http.StatusOK, result)
}

// listScopeResearcherID restricts trips to the technician's OWN assignments
// when the caller is a technician (BDD §6: their JWT ResearcherID context).
func (c *FieldResearchController) listScopeResearcherID(ctx *gin.Context) *uuid.UUID {
	claims, ok := middlewares.GetTokenClaims(ctx)
	if !ok {
		return nil
	}
	if claims.RoleName == enums.RoleTechnician && claims.ResearcherID != nil {
		return claims.ResearcherID
	}
	return nil
}

// PUT /api/v1/field-researches/:id

// Update godoc
// @Summary 	Update a Field Research (Admin)
// @Description Updates a trip; blocked with 400 when sampling analyses exist (domain rule).
// @Tags 		FieldResearches
// @Accept 		json
// @Produce 	json
// @Security 	BearerAuth
// @Param 		id path string true "Field Research ID"
// @Param 		fieldResearch body dtos.UpdateFieldResearchRequest true "Field Research payload"
// @Success 	200 {object} wrappers.BaseResult[dtos.FieldResearchResponse]
// @Failure 	400 {object} wrappers.BaseResult[any]
// @Failure 	404 {object} wrappers.BaseResult[any]
// @Failure 	403 {object} wrappers.BaseResult[any]
// @Failure 	500 {object} wrappers.BaseResult[any]
// @Router 		/field-researches/{id} [put]
func (c *FieldResearchController) Update(ctx *gin.Context) {
	id, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, wrappers.NewErrorBaseResult[any]("malformed field research ID"))
		return
	}

	var request dtos.UpdateFieldResearchRequest
	if err := ctx.ShouldBindJSON(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, wrappers.NewErrorBaseResult[any]("invalid field research payload"))
		return
	}

	result := c.fieldResearchService.Update(id, request)
	if !result.Success {
		switch {
		case result.ErrorMessage != nil && *result.ErrorMessage == appservices.ErrFieldResearchNotFound.Error():
			ctx.JSON(http.StatusNotFound, wrappers.NewErrorBaseResult[any](*result.ErrorMessage))
		case result.ErrorMessage != nil && *result.ErrorMessage == appservices.ErrFieldResearchLocked.Error():
			ctx.JSON(http.StatusBadRequest, wrappers.NewErrorBaseResult[any](*result.ErrorMessage))
		default:
			ctx.JSON(http.StatusInternalServerError, wrappers.NewErrorBaseResult[any](*result.ErrorMessage))
		}
		return
	}

	ctx.JSON(http.StatusOK, result)
}

// DELETE /api/v1/field-researches/:id

// Delete godoc
// @Summary 	Delete a Field Research (Admin)
// @Description Deletes a trip and its empty WaterBodyResearch junction records; blocked with 400 when sampling analyses exist.
// @Tags 		FieldResearches
// @Produce 	json
// @Security 	BearerAuth
// @Param 		id path string true "Field Research ID"
// @Success 	200 {object} wrappers.BaseResult[bool]
// @Failure 	400 {object} wrappers.BaseResult[any]
// @Failure 	404 {object} wrappers.BaseResult[any]
// @Failure 	403 {object} wrappers.BaseResult[any]
// @Failure 	500 {object} wrappers.BaseResult[any]
// @Router 		/field-researches/{id} [delete]
func (c *FieldResearchController) Delete(ctx *gin.Context) {
	id, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, wrappers.NewErrorBaseResult[any]("malformed field research ID"))
		return
	}

	result := c.fieldResearchService.Delete(id)
	if !result.Success {
		switch {
		case result.ErrorMessage != nil && *result.ErrorMessage == appservices.ErrFieldResearchNotFound.Error():
			ctx.JSON(http.StatusNotFound, wrappers.NewErrorBaseResult[any](*result.ErrorMessage))
		case result.ErrorMessage != nil && *result.ErrorMessage == appservices.ErrFieldResearchLocked.Error():
			ctx.JSON(http.StatusBadRequest, wrappers.NewErrorBaseResult[any](*result.ErrorMessage))
		default:
			ctx.JSON(http.StatusInternalServerError, wrappers.NewErrorBaseResult[any](*result.ErrorMessage))
		}
		return
	}

	ctx.JSON(http.StatusOK, result)
}

// POST /api/v1/field-researches/:id/water-bodies

// AssignWaterBody godoc
// @Summary 	Assign a Water Body to a Field Research (Admin)
// @Description Creates the WaterBodyResearch junction record linking both entities.
// @Tags 		FieldResearches
// @Accept 		json
// @Produce 	json
// @Security 	BearerAuth
// @Param 		id path string true "Field Research ID"
// @Param 		assignment body dtos.AssignWaterBodyRequest true "Assignment payload"
// @Success 	201 {object} wrappers.BaseResult[dtos.FieldResearchResponse]
// @Failure 	400 {object} wrappers.BaseResult[any]
// @Failure 	404 {object} wrappers.BaseResult[any]
// @Failure 	403 {object} wrappers.BaseResult[any]
// @Failure 	500 {object} wrappers.BaseResult[any]
// @Router 		/field-researches/{id}/water-bodies [post]
func (c *FieldResearchController) AssignWaterBody(ctx *gin.Context) {
	fieldResearchID, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, wrappers.NewErrorBaseResult[any]("malformed field research ID"))
		return
	}

	var request dtos.AssignWaterBodyRequest
	if err := ctx.ShouldBindJSON(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, wrappers.NewErrorBaseResult[any]("invalid assignment payload"))
		return
	}

	result := c.fieldResearchService.AssignWaterBody(fieldResearchID, request.WaterBodyID)
	if !result.Success {
		switch {
		case result.ErrorMessage != nil && *result.ErrorMessage == appservices.ErrFieldResearchNotFound.Error():
			ctx.JSON(http.StatusNotFound, wrappers.NewErrorBaseResult[any](*result.ErrorMessage))
		case result.ErrorMessage != nil && *result.ErrorMessage == appservices.ErrWaterBodyNotFound.Error():
			ctx.JSON(http.StatusNotFound, wrappers.NewErrorBaseResult[any](*result.ErrorMessage))
		case result.ErrorMessage != nil && *result.ErrorMessage == appservices.ErrWaterBodyAlreadyAssigned.Error():
			ctx.JSON(http.StatusBadRequest, wrappers.NewErrorBaseResult[any](*result.ErrorMessage))
		default:
			ctx.JSON(http.StatusInternalServerError, wrappers.NewErrorBaseResult[any](*result.ErrorMessage))
		}
		return
	}

	ctx.JSON(http.StatusCreated, result)
}
