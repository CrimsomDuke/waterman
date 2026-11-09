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

type WaterBodyController struct {
	waterBodyService appservices.IWaterBodyService
}

func NewWaterBodyController(waterBodyService appservices.IWaterBodyService) *WaterBodyController {
	return &WaterBodyController{
		waterBodyService: waterBodyService,
	}
}

// RegisterRoutes registers the water body management endpoints. CRUD and media
// management are Admin-only.
func (c *WaterBodyController) RegisterRoutes(g *gin.RouterGroup, authMiddleware *middlewares.AuthMiddleware) {
	admin := g.Group("", authMiddleware.Handle(), authMiddleware.RequireRole(enums.RoleAdmin))
	admin.POST("/water-bodies", c.Create)
	admin.GET("/water-bodies", c.List)
	admin.PUT("/water-bodies/:id", c.Update)
	admin.DELETE("/water-bodies/:id", c.Delete)
	admin.POST("/water-bodies/:id/media", c.LinkMedia)
	admin.DELETE("/water-bodies/:id/media/:mediaId", c.UnlinkMedia)

	// Media galleries and water body details are readable by any authenticated
	// user (Admin or Technician); the unauthenticated public version arrives
	// with the Public Portal use cases.
	reader := g.Group("", authMiddleware.Handle())
	reader.GET("/water-bodies/:id", c.Get)
	reader.GET("/water-bodies/:id/media", c.GetMedia)
}

// POST /api/v1/water-bodies

// Create godoc
// @Summary 	Create a Water Body (Admin)
// @Description Creates a Water Body after validating its type (RIVER, STREAM, LAKE, WETLAND) and the CommunityID.
// @Tags 		WaterBodies
// @Accept 		json
// @Produce 	json
// @Security 	BearerAuth
// @Param 		waterBody body dtos.CreateWaterBodyRequest true "Water Body payload"
// @Success 	201 {object} wrappers.BaseResult[dtos.WaterBodyResponse]
// @Failure 	400 {object} wrappers.BaseResult[any]
// @Failure 	403 {object} wrappers.BaseResult[any]
// @Failure 	500 {object} wrappers.BaseResult[any]
// @Router 		/water-bodies [post]
func (c *WaterBodyController) Create(ctx *gin.Context) {
	var request dtos.CreateWaterBodyRequest
	if err := ctx.ShouldBindJSON(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, wrappers.NewErrorBaseResult[any]("invalid water body payload"))
		return
	}

	result := c.waterBodyService.Create(request)
	if !result.Success {
		if c.isBadRequest(result.ErrorMessage) {
			ctx.JSON(http.StatusBadRequest, wrappers.NewErrorBaseResult[any](*result.ErrorMessage))
			return
		}
		ctx.JSON(http.StatusInternalServerError, wrappers.NewErrorBaseResult[any](*result.ErrorMessage))
		return
	}

	ctx.JSON(http.StatusCreated, result)
}

// GET /api/v1/water-bodies

// List godoc
// @Summary 	List Water Bodies (Admin)
// @Description Returns a paginated list of Water Bodies with optional search.
// @Tags 		WaterBodies
// @Produce 	json
// @Security 	BearerAuth
// @Param 		searchTerm query string false "Search term for filtering Water Bodies"
// @Param 		pageNumber query int false "Page number for pagination" default(1)
// @Param 		pageSize query int false "Page size for pagination" default(10)
// @Success 	200 {object} wrappers.PagedResult[dtos.WaterBodyResponse]
// @Failure 	403 {object} wrappers.BaseResult[any]
// @Failure 	500 {object} wrappers.BaseResult[any]
// @Router 		/water-bodies [get]
func (c *WaterBodyController) List(ctx *gin.Context) {
	searchTerm := ctx.Query("searchTerm")
	pageNumber, _ := strconv.Atoi(ctx.DefaultQuery("pageNumber", "1"))
	pageSize, _ := strconv.Atoi(ctx.DefaultQuery("pageSize", "10"))

	result := c.waterBodyService.List(wrappers.NewSearchQuery(searchTerm, pageNumber, pageSize))
	if !result.Success {
		ctx.JSON(http.StatusInternalServerError, result)
		return
	}

	ctx.JSON(http.StatusOK, result)
}

// PUT /api/v1/water-bodies/:id

// Update godoc
// @Summary 	Update a Water Body (Admin)
// @Description Updates details of an existing Water Body (partial update semantics).
// @Tags 		WaterBodies
// @Accept 		json
// @Produce 	json
// @Security 	BearerAuth
// @Param 		id path string true "Water Body ID"
// @Param 		waterBody body dtos.UpdateWaterBodyRequest true "Water Body payload"
// @Success 	200 {object} wrappers.BaseResult[dtos.WaterBodyResponse]
// @Failure 	400 {object} wrappers.BaseResult[any]
// @Failure 	404 {object} wrappers.BaseResult[any]
// @Failure 	403 {object} wrappers.BaseResult[any]
// @Failure 	500 {object} wrappers.BaseResult[any]
// @Router 		/water-bodies/{id} [put]
func (c *WaterBodyController) Update(ctx *gin.Context) {
	id, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, wrappers.NewErrorBaseResult[any]("malformed water body ID"))
		return
	}

	var request dtos.UpdateWaterBodyRequest
	if err := ctx.ShouldBindJSON(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, wrappers.NewErrorBaseResult[any]("invalid water body payload"))
		return
	}

	result := c.waterBodyService.Update(id, request)
	if !result.Success {
		if result.ErrorMessage != nil && *result.ErrorMessage == appservices.ErrWaterBodyNotFound.Error() {
			ctx.JSON(http.StatusNotFound, wrappers.NewErrorBaseResult[any](*result.ErrorMessage))
			return
		}
		if c.isBadRequest(result.ErrorMessage) {
			ctx.JSON(http.StatusBadRequest, wrappers.NewErrorBaseResult[any](*result.ErrorMessage))
			return
		}
		ctx.JSON(http.StatusInternalServerError, wrappers.NewErrorBaseResult[any](*result.ErrorMessage))
		return
	}

	ctx.JSON(http.StatusOK, result)
}

// DELETE /api/v1/water-bodies/:id

// Delete godoc
// @Summary 	Delete a Water Body (Admin)
// @Description Deletes a Water Body if it has no WaterBodyResearch traces; otherwise blocks the deletion.
// @Tags 		WaterBodies
// @Produce 	json
// @Security 	BearerAuth
// @Param 		id path string true "Water Body ID"
// @Success 	200 {object} wrappers.BaseResult[bool]
// @Failure 	400 {object} wrappers.BaseResult[any]
// @Failure 	404 {object} wrappers.BaseResult[any]
// @Failure 	403 {object} wrappers.BaseResult[any]
// @Failure 	500 {object} wrappers.BaseResult[any]
// @Router 		/water-bodies/{id} [delete]
func (c *WaterBodyController) Delete(ctx *gin.Context) {
	id, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, wrappers.NewErrorBaseResult[any]("malformed water body ID"))
		return
	}

	result := c.waterBodyService.Delete(id)
	if !result.Success {
		if result.ErrorMessage != nil && *result.ErrorMessage == appservices.ErrWaterBodyNotFound.Error() {
			ctx.JSON(http.StatusNotFound, wrappers.NewErrorBaseResult[any](*result.ErrorMessage))
			return
		}
		if result.ErrorMessage != nil && *result.ErrorMessage == appservices.ErrWaterBodyLinked.Error() {
			ctx.JSON(http.StatusBadRequest, wrappers.NewErrorBaseResult[any](*result.ErrorMessage))
			return
		}
		ctx.JSON(http.StatusInternalServerError, wrappers.NewErrorBaseResult[any](*result.ErrorMessage))
		return
	}

	ctx.JSON(http.StatusOK, result)
}

// POST /api/v1/water-bodies/:id/media

// LinkMedia godoc
// @Summary 	Link media gallery to a Water Body (Admin)
// @Description Associates already-uploaded MGS MediaFile IDs with a Water Body gallery.
// @Tags 		WaterBodies
// @Accept 		json
// @Produce 	json
// @Security 	BearerAuth
// @Param 		id path string true "Water Body ID"
// @Param 		link body dtos.LinkMediaRequest true "MediaFile IDs payload"
// @Success 	201 {object} wrappers.BaseResult[dtos.WaterBodyMediaListResponse]
// @Failure 	400 {object} wrappers.BaseResult[any]
// @Failure 	404 {object} wrappers.BaseResult[any]
// @Failure 	403 {object} wrappers.BaseResult[any]
// @Failure 	500 {object} wrappers.BaseResult[any]
// @Router 		/water-bodies/{id}/media [post]
func (c *WaterBodyController) LinkMedia(ctx *gin.Context) {
	waterBodyID, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, wrappers.NewErrorBaseResult[any]("malformed water body ID"))
		return
	}

	var request dtos.LinkMediaRequest
	if err := ctx.ShouldBindJSON(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, wrappers.NewErrorBaseResult[any]("invalid or empty media_ids payload"))
		return
	}

	result := c.waterBodyService.LinkMedia(ctx.Request.Context(), waterBodyID, request)
	if !result.Success {
		if result.ErrorMessage != nil && *result.ErrorMessage == appservices.ErrWaterBodyNotFound.Error() {
			ctx.JSON(http.StatusNotFound, wrappers.NewErrorBaseResult[any](*result.ErrorMessage))
			return
		}
		ctx.JSON(http.StatusInternalServerError, wrappers.NewErrorBaseResult[any](*result.ErrorMessage))
		return
	}

	ctx.JSON(http.StatusCreated, result)
}

// DELETE /api/v1/water-bodies/:id/media/:mediaId

// UnlinkMedia godoc
// @Summary 	Unlink media from a Water Body (Admin)
// @Description Removes the junction record first and then purges the file from the MGS.
// @Tags 		WaterBodies
// @Produce 	json
// @Security 	BearerAuth
// @Param 		id path string true "Water Body ID"
// @Param 		mediaId path string true "MediaFile ID"
// @Success 	200 {object} wrappers.BaseResult[bool]
// @Failure 	404 {object} wrappers.BaseResult[any]
// @Failure 	403 {object} wrappers.BaseResult[any]
// @Failure 	500 {object} wrappers.BaseResult[any]
// @Router 		/water-bodies/{id}/media/{mediaId} [delete]
func (c *WaterBodyController) UnlinkMedia(ctx *gin.Context) {
	waterBodyID, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, wrappers.NewErrorBaseResult[any]("malformed water body ID"))
		return
	}
	mediaID, err := uuid.Parse(ctx.Param("mediaId"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, wrappers.NewErrorBaseResult[any]("malformed media ID"))
		return
	}

	result := c.waterBodyService.UnlinkMedia(ctx.Request.Context(), waterBodyID, mediaID)
	if !result.Success {
		if result.ErrorMessage != nil && *result.ErrorMessage == appservices.ErrWaterBodyNotFound.Error() {
			ctx.JSON(http.StatusNotFound, wrappers.NewErrorBaseResult[any](*result.ErrorMessage))
			return
		}
		if result.ErrorMessage != nil && *result.ErrorMessage == appservices.ErrMediaNotLinked.Error() {
			ctx.JSON(http.StatusNotFound, wrappers.NewErrorBaseResult[any](*result.ErrorMessage))
			return
		}
		ctx.JSON(http.StatusInternalServerError, wrappers.NewErrorBaseResult[any](*result.ErrorMessage))
		return
	}

	ctx.JSON(http.StatusOK, result)
}

// GET /api/v1/water-bodies/:id

// Get godoc
// @Summary 	Get a Water Body by ID (Admin or Technician)
// @Description Returns a single Water Body by its ID.
// @Tags 		WaterBodies
// @Produce 	json
// @Security 	BearerAuth
// @Param 		id path string true "Water Body ID"
// @Success 	200 {object} wrappers.BaseResult[dtos.WaterBodyResponse]
// @Failure 	400 {object} wrappers.BaseResult[any]
// @Failure 	404 {object} wrappers.BaseResult[any]
// @Failure 	403 {object} wrappers.BaseResult[any]
// @Failure 	500 {object} wrappers.BaseResult[any]
// @Router 		/water-bodies/{id} [get]
func (c *WaterBodyController) Get(ctx *gin.Context) {
	id, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, wrappers.NewErrorBaseResult[any]("malformed water body ID"))
		return
	}

	result := c.waterBodyService.GetByID(id)
	if !result.Success {
		if result.ErrorMessage != nil && *result.ErrorMessage == appservices.ErrWaterBodyNotFound.Error() {
			ctx.JSON(http.StatusNotFound, wrappers.NewErrorBaseResult[any](*result.ErrorMessage))
			return
		}
		ctx.JSON(http.StatusInternalServerError, wrappers.NewErrorBaseResult[any](*result.ErrorMessage))
		return
	}

	ctx.JSON(http.StatusOK, result)
}

// GET /api/v1/water-bodies/:id/media

// GetMedia godoc
// @Summary 	List the media gallery of a Water Body (Admin or Technician)
// @Description Returns the external MediaFile IDs linked to a Water Body gallery, each with an access URL served directly by the MGS.
// @Tags 		WaterBodies
// @Produce 	json
// @Security 	BearerAuth
// @Param 		id path string true "Water Body ID"
// @Success 	200 {object} wrappers.BaseResult[dtos.WaterBodyMediaListResponse]
// @Failure 	404 {object} wrappers.BaseResult[any]
// @Failure 	403 {object} wrappers.BaseResult[any]
// @Failure 	500 {object} wrappers.BaseResult[any]
// @Router 		/water-bodies/{id}/media [get]
func (c *WaterBodyController) GetMedia(ctx *gin.Context) {
	waterBodyID, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, wrappers.NewErrorBaseResult[any]("malformed water body ID"))
		return
	}

	result := c.waterBodyService.GetMedia(ctx.Request.Context(), waterBodyID)
	if !result.Success {
		if result.ErrorMessage != nil && *result.ErrorMessage == appservices.ErrWaterBodyNotFound.Error() {
			ctx.JSON(http.StatusNotFound, wrappers.NewErrorBaseResult[any](*result.ErrorMessage))
			return
		}
		ctx.JSON(http.StatusInternalServerError, wrappers.NewErrorBaseResult[any](*result.ErrorMessage))
		return
	}

	ctx.JSON(http.StatusOK, result)
}

// isBadRequest reports whether the given error message corresponds to a
// client-side validation failure (mapped to 400 in the controller).
func (c *WaterBodyController) isBadRequest(errorMessage *string) bool {
	if errorMessage == nil {
		return false
	}
	msg := *errorMessage
	return msg == appservices.ErrCommunityNotFound.Error() ||
		msg == appservices.ErrInvalidWaterBodyType.Error() ||
		msg == appservices.ErrNameRequired.Error()
}
