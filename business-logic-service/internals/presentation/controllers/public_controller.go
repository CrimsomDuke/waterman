package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	appservices "crimsomlabs.com/waterman/backend/internals/application/services"
	"crimsomlabs.com/waterman/backend/internals/domain/utils/wrappers"
)

// PublicController exposes the unauthenticated, read-only Public Portal
// endpoints (BDD §8). No JWT middleware is applied to these routes.
type PublicController struct {
	publicPortalService appservices.IPublicPortalService
}

func NewPublicController(publicPortalService appservices.IPublicPortalService) *PublicController {
	return &PublicController{
		publicPortalService: publicPortalService,
	}
}

// RegisterRoutes registers the public portal routes WITHOUT authentication.
func (c *PublicController) RegisterRoutes(g *gin.RouterGroup) {
	g.GET("/public/water-bodies", c.List)
	g.GET("/public/water-bodies/:id", c.Get)
}

func (c *PublicController) statusFor(errorMessage *string) int {
	if errorMessage == nil {
		return http.StatusInternalServerError
	}
	msg := *errorMessage
	switch {
	case msg == appservices.ErrWaterBodyNotFound.Error(),
		msg == appservices.ErrWaterBodyNotPublished.Error():
		return http.StatusNotFound
	default:
		return http.StatusInternalServerError
	}
}

// GET /api/v1/public/water-bodies

// List godoc
// @Summary 	List public water bodies
// @Description Unauthenticated landing data: water bodies with at least one published WaterBodyResearch, each with the textual quality status derived from the most recent published NTU value and the main gallery media.
// @Tags 		Public
// @Produce 	json
// @Success 	200 {object} wrappers.BaseResult[[]dtos.PublicWaterBodySummary]
// @Failure 	500 {object} wrappers.BaseResult[any]
// @Router 		/public/water-bodies [get]
func (c *PublicController) List(ctx *gin.Context) {
	result := c.publicPortalService.ListWaterBodies(ctx.Request.Context())
	if !result.Success {
		ctx.JSON(http.StatusInternalServerError, result)
		return
	}

	ctx.JSON(http.StatusOK, result)
}

// GET /api/v1/public/water-bodies/:id

// Get godoc
// @Summary 	View public water body details
// @Description Unauthenticated read-only view: water body details, the information article of each published research, the history of its published Flow and Turbidity analyses, plus its main gallery and sampling media references.
// @Tags 		Public
// @Produce 	json
// @Param 		id path string true "Water Body ID"
// @Success 	200 {object} wrappers.BaseResult[dtos.PublicWaterBodyDetails]
// @Failure 	404 {object} wrappers.BaseResult[any]
// @Failure 	500 {object} wrappers.BaseResult[any]
// @Router 		/public/water-bodies/{id} [get]
func (c *PublicController) Get(ctx *gin.Context) {
	waterBodyID, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, wrappers.NewErrorBaseResult[any]("malformed water body ID"))
		return
	}

	result := c.publicPortalService.GetWaterBody(ctx.Request.Context(), waterBodyID)
	if !result.Success {
		ctx.JSON(c.statusFor(result.ErrorMessage), wrappers.NewErrorBaseResult[any](*result.ErrorMessage))
		return
	}

	ctx.JSON(http.StatusOK, result)
}
