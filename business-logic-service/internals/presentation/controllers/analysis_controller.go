package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"crimsomlabs.com/waterman/backend/internals/application/dtos"
	appservices "crimsomlabs.com/waterman/backend/internals/application/services"
	"crimsomlabs.com/waterman/backend/internals/domain/enums"
	"crimsomlabs.com/waterman/backend/internals/domain/utils/wrappers"
	"crimsomlabs.com/waterman/backend/internals/presentation/middlewares"
)

// AnalysisController exposes the §6 Sampling & Analyses endpoints: Flow and
// Turbidity analyses registered by Technicians on their own sampling sites,
// plus the media gallery of each sampling site (WaterBodyResearch).
//
// Route layout:
//
//	POST /water-body-researches/:id/flow-analyses          (Technician, own trip)
//	POST /water-body-researches/:id/turbidity-analyses     (Technician, own trip)
//	GET  /water-body-researches/:id/media                  (any authenticated)
//	POST /water-body-researches/:id/media                  (Admin or owning Technician)
//	DELETE /water-body-researches/:id/media/:mediaId       (Admin or owning Technician)
//	PUT  /analyses/flow/:analysisId                        (Technician, own trip)
//	DELETE /analyses/flow/:analysisId                      (Admin or owning Technician)
//	PUT  /analyses/turbidity/:analysisId                   (Technician, own trip)
//	DELETE /analyses/turbidity/:analysisId                 (Admin or owning Technician)
type AnalysisController struct {
	analysisService          appservices.IAnalysisService
	waterBodyResearchService appservices.IWaterBodyResearchService
}

func NewAnalysisController(
	analysisService appservices.IAnalysisService,
	waterBodyResearchService appservices.IWaterBodyResearchService,
) *AnalysisController {
	return &AnalysisController{
		analysisService:          analysisService,
		waterBodyResearchService: waterBodyResearchService,
	}
}

// RegisterRoutes registers the sampling & analysis endpoints. Mutations do
// NOT use role guards: the Application layer enforces ownership rules from
// the JWT claims (ResearcherID), producing 403 responses granularly.
func (c *AnalysisController) RegisterRoutes(g *gin.RouterGroup, authMiddleware *middlewares.AuthMiddleware) {
	routes := g.Group("", authMiddleware.Handle())

	// Sampling-site resources
	routes.POST("/water-body-researches/:id/flow-analyses", c.RegisterFlow)
	routes.POST("/water-body-researches/:id/turbidity-analyses", c.RegisterTurbidity)
	routes.GET("/water-body-researches/:id/flow-analyses", c.ListFlow)
	routes.GET("/water-body-researches/:id/turbidity-analyses", c.ListTurbidity)
	routes.GET("/water-body-researches/:id/media", c.GetMedia)
	routes.POST("/water-body-researches/:id/media", c.LinkMedia)
	routes.DELETE("/water-body-researches/:id/media/:mediaId", c.UnlinkMedia)

	// Top-level analysis resources
	routes.PUT("/analyses/flow/:analysisId", c.UpdateFlow)
	routes.DELETE("/analyses/flow/:analysisId", c.DeleteFlow)
	routes.PUT("/analyses/turbidity/:analysisId", c.UpdateTurbidity)
	routes.DELETE("/analyses/turbidity/:analysisId", c.DeleteTurbidity)

	// Review & Publishing (BDD §7, Admin-only)
	admin := g.Group("/water-body-researches", authMiddleware.Handle(), authMiddleware.RequireRole(enums.RoleAdmin))
	admin.PUT("/:id/article", c.SetInformationArticle)
	admin.PUT("/:id/publish", c.Publish)
	admin.PUT("/:id/unpublish", c.Unpublish)
}

// statusFor maps application error messages to HTTP status codes.
func (c *AnalysisController) statusFor(errorMessage *string) int {
	if errorMessage == nil {
		return http.StatusInternalServerError
	}
	msg := *errorMessage
	switch {
	case msg == appservices.ErrWaterBodyResearchNotFound.Error(),
		msg == appservices.ErrFlowAnalysisNotFound.Error(),
		msg == appservices.ErrTurbidityAnalysisNotFound.Error(),
		msg == appservices.ErrMediaNotLinked.Error():
		return http.StatusNotFound
	case msg == appservices.ErrTripForbidden.Error(),
		msg == appservices.ErrTechnicianRequired.Error(),
		msg == appservices.ErrForbidden.Error():
		return http.StatusForbidden
	case msg == appservices.ErrInvalidNTU.Error(),
		msg == appservices.ErrInvalidMeasure.Error(),
		msg == appservices.ErrResearchNotPublishable.Error():
		return http.StatusBadRequest
	default:
		return http.StatusInternalServerError
	}
}

// POST /api/v1/water-body-researches/:id/flow-analyses

// RegisterFlow godoc
// @Summary 	Register a Flow Analysis (Technician)
// @Description Registers a Flow Analysis on a sampling site of a trip assigned to the caller. Calculates Area = Width * Depth and Flow Q = Area * Speed before persisting.
// @Tags 		Analyses
// @Accept 		json
// @Produce 	json
// @Security 	BearerAuth
// @Param 		id path string true "WaterBodyResearch ID"
// @Param 		analysis body dtos.CreateFlowAnalysisRequest true "Flow measurements"
// @Success 	201 {object} wrappers.BaseResult[dtos.FlowAnalysisResponse]
// @Failure 	400 {object} wrappers.BaseResult[any]
// @Failure 	403 {object} wrappers.BaseResult[any]
// @Failure 	404 {object} wrappers.BaseResult[any]
// @Failure 	500 {object} wrappers.BaseResult[any]
// @Router 		/water-body-researches/{id}/flow-analyses [post]
func (c *AnalysisController) RegisterFlow(ctx *gin.Context) {
	waterBodyResearchID, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, wrappers.NewErrorBaseResult[any]("malformed sampling site ID"))
		return
	}

	var request dtos.CreateFlowAnalysisRequest
	if err := ctx.ShouldBindJSON(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, wrappers.NewErrorBaseResult[any]("invalid flow analysis payload"))
		return
	}

	claims, _ := middlewares.GetTokenClaims(ctx)
	result := c.analysisService.RegisterFlow(ctx.Request.Context(), waterBodyResearchID, claims, request)
	if !result.Success {
		ctx.JSON(c.statusFor(result.ErrorMessage), wrappers.NewErrorBaseResult[any](*result.ErrorMessage))
		return
	}

	ctx.JSON(http.StatusCreated, result)
}

// ListFlow godoc
// @Summary 	List the Flow Analyses of a sampling site (Owner or Admin)
// @Description Returns every Flow Analysis recorded on a sampling site. Admins may list any; technicians only the trips assigned to them.
// @Tags 		Analyses
// @Produce 	json
// @Security 	BearerAuth
// @Param 		id path string true "WaterBodyResearch ID"
// @Success 	200 {object} wrappers.BaseResult[[]dtos.FlowAnalysisResponse]
// @Failure 	400 {object} wrappers.BaseResult[any]
// @Failure 	403 {object} wrappers.BaseResult[any]
// @Failure 	404 {object} wrappers.BaseResult[any]
// @Failure 	500 {object} wrappers.BaseResult[any]
// @Router 		/water-body-researches/{id}/flow-analyses [get]
func (c *AnalysisController) ListFlow(ctx *gin.Context) {
	waterBodyResearchID, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, wrappers.NewErrorBaseResult[any]("malformed sampling site ID"))
		return
	}

	claims, _ := middlewares.GetTokenClaims(ctx)
	result := c.analysisService.ListFlow(ctx.Request.Context(), waterBodyResearchID, claims)
	if !result.Success {
		ctx.JSON(c.statusFor(result.ErrorMessage), wrappers.NewErrorBaseResult[any](*result.ErrorMessage))
		return
	}

	ctx.JSON(http.StatusOK, result)
}

// PUT /api/v1/analyses/flow/:analysisId

// UpdateFlow godoc
// @Summary 	Update a Flow Analysis (Technician)
// @Description Updates the measurements of an existing Flow Analysis; Area and Flow Q are recalculated before persisting. Only analyses of trips assigned to the caller can be updated.
// @Tags 		Analyses
// @Accept 		json
// @Produce 	json
// @Security 	BearerAuth
// @Param 		analysisId path string true "Flow Analysis ID"
// @Param 		analysis body dtos.UpdateFlowAnalysisRequest true "Updated flow measurements"
// @Success 	200 {object} wrappers.BaseResult[dtos.FlowAnalysisResponse]
// @Failure 	400 {object} wrappers.BaseResult[any]
// @Failure 	403 {object} wrappers.BaseResult[any]
// @Failure 	404 {object} wrappers.BaseResult[any]
// @Failure 	500 {object} wrappers.BaseResult[any]
// @Router 		/analyses/flow/{analysisId} [put]
func (c *AnalysisController) UpdateFlow(ctx *gin.Context) {
	flowAnalysisID, err := uuid.Parse(ctx.Param("analysisId"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, wrappers.NewErrorBaseResult[any]("malformed flow analysis ID"))
		return
	}

	var request dtos.UpdateFlowAnalysisRequest
	if err := ctx.ShouldBindJSON(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, wrappers.NewErrorBaseResult[any]("invalid flow analysis payload"))
		return
	}

	claims, _ := middlewares.GetTokenClaims(ctx)
	result := c.analysisService.UpdateFlow(ctx.Request.Context(), flowAnalysisID, claims, request)
	if !result.Success {
		ctx.JSON(c.statusFor(result.ErrorMessage), wrappers.NewErrorBaseResult[any](*result.ErrorMessage))
		return
	}

	ctx.JSON(http.StatusOK, result)
}

// DELETE /api/v1/analyses/flow/:analysisId

// DeleteFlow godoc
// @Summary 	Delete a Flow Analysis (Technician or Admin)
// @Description Removes a Flow Analysis record. Technicians may delete only analyses of their own trips; Admins may delete any.
// @Tags 		Analyses
// @Produce 	json
// @Security 	BearerAuth
// @Param 		analysisId path string true "Flow Analysis ID"
// @Success 	200 {object} wrappers.BaseResult[bool]
// @Failure 	403 {object} wrappers.BaseResult[any]
// @Failure 	404 {object} wrappers.BaseResult[any]
// @Failure 	500 {object} wrappers.BaseResult[any]
// @Router 		/analyses/flow/{analysisId} [delete]
func (c *AnalysisController) DeleteFlow(ctx *gin.Context) {
	flowAnalysisID, err := uuid.Parse(ctx.Param("analysisId"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, wrappers.NewErrorBaseResult[any]("malformed flow analysis ID"))
		return
	}

	claims, _ := middlewares.GetTokenClaims(ctx)
	result := c.analysisService.DeleteFlow(ctx.Request.Context(), flowAnalysisID, claims)
	if !result.Success {
		ctx.JSON(c.statusFor(result.ErrorMessage), wrappers.NewErrorBaseResult[any](*result.ErrorMessage))
		return
	}

	ctx.JSON(http.StatusOK, result)
}

// POST /api/v1/water-body-researches/:id/turbidity-analyses

// RegisterTurbidity godoc
// @Summary 	Register a Turbidity Analysis (Technician)
// @Description Registers a Turbidity Analysis (NTU value and date) on a sampling site of a trip assigned to the caller. Returns the textual quality status derived from the NTU bracket rules.
// @Tags 		Analyses
// @Accept 		json
// @Produce 	json
// @Security 	BearerAuth
// @Param 		id path string true "WaterBodyResearch ID"
// @Param 		analysis body dtos.CreateTurbidityAnalysisRequest true "Turbidity payload"
// @Success 	201 {object} wrappers.BaseResult[dtos.TurbidityAnalysisResponse]
// @Failure 	400 {object} wrappers.BaseResult[any]
// @Failure 	403 {object} wrappers.BaseResult[any]
// @Failure 	404 {object} wrappers.BaseResult[any]
// @Failure 	500 {object} wrappers.BaseResult[any]
// @Router 		/water-body-researches/{id}/turbidity-analyses [post]
func (c *AnalysisController) RegisterTurbidity(ctx *gin.Context) {
	waterBodyResearchID, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, wrappers.NewErrorBaseResult[any]("malformed sampling site ID"))
		return
	}

	var request dtos.CreateTurbidityAnalysisRequest
	if err := ctx.ShouldBindJSON(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, wrappers.NewErrorBaseResult[any]("invalid turbidity analysis payload"))
		return
	}

	claims, _ := middlewares.GetTokenClaims(ctx)
	result := c.analysisService.RegisterTurbidity(ctx.Request.Context(), waterBodyResearchID, claims, request)
	if !result.Success {
		ctx.JSON(c.statusFor(result.ErrorMessage), wrappers.NewErrorBaseResult[any](*result.ErrorMessage))
		return
	}

	ctx.JSON(http.StatusCreated, result)
}

// PUT /api/v1/analyses/turbidity/:analysisId

// UpdateTurbidity godoc
// @Summary 	Update a Turbidity Analysis (Technician)
// @Description Updates a corrected NTU value and/or date of an existing Turbidity Analysis. Only analyses of trips assigned to the caller can be updated.
// @Tags 		Analyses
// @Accept 		json
// @Produce 	json
// @Security 	BearerAuth
// @Param 		analysisId path string true "Turbidity Analysis ID"
// @Param 		analysis body dtos.UpdateTurbidityAnalysisRequest true "Updated turbidity payload"
// @Success 	200 {object} wrappers.BaseResult[dtos.TurbidityAnalysisResponse]
// @Failure 	400 {object} wrappers.BaseResult[any]
// @Failure 	403 {object} wrappers.BaseResult[any]
// @Failure 	404 {object} wrappers.BaseResult[any]
// @Failure 	500 {object} wrappers.BaseResult[any]
// @Router 		/analyses/turbidity/{analysisId} [put]
func (c *AnalysisController) UpdateTurbidity(ctx *gin.Context) {
	turbidityAnalysisID, err := uuid.Parse(ctx.Param("analysisId"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, wrappers.NewErrorBaseResult[any]("malformed turbidity analysis ID"))
		return
	}

	var request dtos.UpdateTurbidityAnalysisRequest
	if err := ctx.ShouldBindJSON(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, wrappers.NewErrorBaseResult[any]("invalid turbidity analysis payload"))
		return
	}

	claims, _ := middlewares.GetTokenClaims(ctx)
	result := c.analysisService.UpdateTurbidity(ctx.Request.Context(), turbidityAnalysisID, claims, request)
	if !result.Success {
		ctx.JSON(c.statusFor(result.ErrorMessage), wrappers.NewErrorBaseResult[any](*result.ErrorMessage))
		return
	}

	ctx.JSON(http.StatusOK, result)
}

// DELETE /api/v1/analyses/turbidity/:analysisId

// DeleteTurbidity godoc
// @Summary 	Delete a Turbidity Analysis (Technician or Admin)
// @Description Removes a Turbidity Analysis record. Technicians may delete only analyses of their own trips; Admins may delete any.
// @Tags 		Analyses
// @Produce 	json
// @Security 	BearerAuth
// @Param 		analysisId path string true "Turbidity Analysis ID"
// @Success 	200 {object} wrappers.BaseResult[bool]
// @Failure 	403 {object} wrappers.BaseResult[any]
// @Failure 	404 {object} wrappers.BaseResult[any]
// @Failure 	500 {object} wrappers.BaseResult[any]
// @Router 		/analyses/turbidity/{analysisId} [delete]
func (c *AnalysisController) DeleteTurbidity(ctx *gin.Context) {
	turbidityAnalysisID, err := uuid.Parse(ctx.Param("analysisId"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, wrappers.NewErrorBaseResult[any]("malformed turbidity analysis ID"))
		return
	}

	claims, _ := middlewares.GetTokenClaims(ctx)
	result := c.analysisService.DeleteTurbidity(ctx.Request.Context(), turbidityAnalysisID, claims)
	if !result.Success {
		ctx.JSON(c.statusFor(result.ErrorMessage), wrappers.NewErrorBaseResult[any](*result.ErrorMessage))
		return
	}

	ctx.JSON(http.StatusOK, result)
}

// ListTurbidity godoc
// @Summary 	List the Turbidity Analyses of a sampling site (Owner or Admin)
// @Description Returns every Turbidity Analysis recorded on a sampling site. Admins may list any; technicians only the trips assigned to them.
// @Tags 		Analyses
// @Produce 	json
// @Security 	BearerAuth
// @Param 		id path string true "WaterBodyResearch ID"
// @Success 	200 {object} wrappers.BaseResult[[]dtos.TurbidityAnalysisResponse]
// @Failure 	400 {object} wrappers.BaseResult[any]
// @Failure 	403 {object} wrappers.BaseResult[any]
// @Failure 	404 {object} wrappers.BaseResult[any]
// @Failure 	500 {object} wrappers.BaseResult[any]
// @Router 		/water-body-researches/{id}/turbidity-analyses [get]
func (c *AnalysisController) ListTurbidity(ctx *gin.Context) {
	waterBodyResearchID, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, wrappers.NewErrorBaseResult[any]("malformed sampling site ID"))
		return
	}

	claims, _ := middlewares.GetTokenClaims(ctx)
	result := c.analysisService.ListTurbidity(ctx.Request.Context(), waterBodyResearchID, claims)
	if !result.Success {
		ctx.JSON(c.statusFor(result.ErrorMessage), wrappers.NewErrorBaseResult[any](*result.ErrorMessage))
		return
	}

	ctx.JSON(http.StatusOK, result)
}

// GET /api/v1/water-body-researches/:id/media

// GetSamplingSiteMedia godoc
// @Summary 	List the media gallery of a sampling site
// @Description Returns the external MediaFile IDs linked to the sampling site's gallery, each with an access URL served directly by the MGS.
// @Tags 		Analyses
// @Produce 	json
// @Security 	BearerAuth
// @Param 		id path string true "WaterBodyResearch ID"
// @Success 	200 {object} wrappers.BaseResult[dtos.ResearchMediaListResponse]
// @Failure 	400 {object} wrappers.BaseResult[any]
// @Failure 	403 {object} wrappers.BaseResult[any]
// @Failure 	404 {object} wrappers.BaseResult[any]
// @Failure 	500 {object} wrappers.BaseResult[any]
// @Router 		/water-body-researches/{id}/media [get]
func (c *AnalysisController) GetMedia(ctx *gin.Context) {
	waterBodyResearchID, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, wrappers.NewErrorBaseResult[any]("malformed sampling site ID"))
		return
	}

	claims, _ := middlewares.GetTokenClaims(ctx)
	result := c.waterBodyResearchService.GetMedia(ctx.Request.Context(), waterBodyResearchID, claims)
	if !result.Success {
		ctx.JSON(c.statusFor(result.ErrorMessage), wrappers.NewErrorBaseResult[any](*result.ErrorMessage))
		return
	}

	ctx.JSON(http.StatusOK, result)
}

// POST /api/v1/water-body-researches/:id/media

// LinkSamplingSiteMedia godoc
// @Summary 	Link media gallery to a sampling site
// @Description Associates already-uploaded MGS MediaFile IDs with a sampling site. Admins may link to any site; Technicians only to their own trips.
// @Tags 		Analyses
// @Accept 		json
// @Produce 	json
// @Security 	BearerAuth
// @Param 		id path string true "WaterBodyResearch ID"
// @Param 		link body dtos.LinkMediaRequest true "MediaFile IDs payload"
// @Success 	201 {object} wrappers.BaseResult[dtos.ResearchMediaListResponse]
// @Failure 	400 {object} wrappers.BaseResult[any]
// @Failure 	403 {object} wrappers.BaseResult[any]
// @Failure 	404 {object} wrappers.BaseResult[any]
// @Failure 	500 {object} wrappers.BaseResult[any]
// @Router 		/water-body-researches/{id}/media [post]
func (c *AnalysisController) LinkMedia(ctx *gin.Context) {
	waterBodyResearchID, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, wrappers.NewErrorBaseResult[any]("malformed sampling site ID"))
		return
	}

	var request dtos.LinkMediaRequest
	if err := ctx.ShouldBindJSON(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, wrappers.NewErrorBaseResult[any]("invalid or empty media_ids payload"))
		return
	}

	claims, _ := middlewares.GetTokenClaims(ctx)
	result := c.waterBodyResearchService.LinkMedia(ctx.Request.Context(), waterBodyResearchID, claims, request)
	if !result.Success {
		ctx.JSON(c.statusFor(result.ErrorMessage), wrappers.NewErrorBaseResult[any](*result.ErrorMessage))
		return
	}

	ctx.JSON(http.StatusCreated, result)
}

// DELETE /api/v1/water-body-researches/:id/media/:mediaId

// UnlinkSamplingSiteMedia godoc
// @Summary 	Unlink media from a sampling site
// @Description Removes the sampling-site junction record first and then purges the file from the MGS. Admins may unlink from any site; Technicians only from their own trips.
// @Tags 		Analyses
// @Produce 	json
// @Security 	BearerAuth
// @Param 		id path string true "WaterBodyResearch ID"
// @Param 		mediaId path string true "MediaFile ID"
// @Success 	200 {object} wrappers.BaseResult[bool]
// @Failure 	403 {object} wrappers.BaseResult[any]
// @Failure 	404 {object} wrappers.BaseResult[any]
// @Failure 	500 {object} wrappers.BaseResult[any]
// @Router 		/water-body-researches/{id}/media/{mediaId} [delete]
func (c *AnalysisController) UnlinkMedia(ctx *gin.Context) {
	waterBodyResearchID, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, wrappers.NewErrorBaseResult[any]("malformed sampling site ID"))
		return
	}
	mediaID, err := uuid.Parse(ctx.Param("mediaId"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, wrappers.NewErrorBaseResult[any]("malformed media ID"))
		return
	}

	claims, _ := middlewares.GetTokenClaims(ctx)
	result := c.waterBodyResearchService.UnlinkMedia(ctx.Request.Context(), waterBodyResearchID, mediaID, claims)
	if !result.Success {
		ctx.JSON(c.statusFor(result.ErrorMessage), wrappers.NewErrorBaseResult[any](*result.ErrorMessage))
		return
	}

	ctx.JSON(http.StatusOK, result)
}

// PUT /api/v1/water-body-researches/:id/article

// SetInformationArticle godoc
// @Summary 	Add an information article to a sampling site (Admin)
// @Description Updates the informative text attached to a WaterBodyResearch junction record.
// @Tags 		ReviewPublishing
// @Accept 		json
// @Produce 	json
// @Security 	BearerAuth
// @Param 		id path string true "WaterBodyResearch ID"
// @Param 		article body dtos.SetInformationArticleRequest true "Information article payload"
// @Success 	200 {object} wrappers.BaseResult[dtos.WaterBodyResearchResponse]
// @Failure 	403 {object} wrappers.BaseResult[any]
// @Failure 	404 {object} wrappers.BaseResult[any]
// @Failure 	500 {object} wrappers.BaseResult[any]
// @Router 		/water-body-researches/{id}/article [put]
func (c *AnalysisController) SetInformationArticle(ctx *gin.Context) {
	waterBodyResearchID, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, wrappers.NewErrorBaseResult[any]("malformed sampling site ID"))
		return
	}

	var request dtos.SetInformationArticleRequest
	if err := ctx.ShouldBindJSON(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, wrappers.NewErrorBaseResult[any]("invalid information article payload"))
		return
	}

	result := c.waterBodyResearchService.SetInformationArticle(ctx.Request.Context(), waterBodyResearchID, request)
	if !result.Success {
		ctx.JSON(c.statusFor(result.ErrorMessage), wrappers.NewErrorBaseResult[any](*result.ErrorMessage))
		return
	}

	ctx.JSON(http.StatusOK, result)
}

// PUT /api/v1/water-body-researches/:id/publish

// Publish godoc
// @Summary 	Publish a Water Body Research (Admin)
// @Description Flags a sampling site as published, making its attached analyses visible on the public portal. Requires at least ONE attached Flow or Turbidity analysis (400 otherwise).
// @Tags 		ReviewPublishing
// @Produce 	json
// @Security 	BearerAuth
// @Param 		id path string true "WaterBodyResearch ID"
// @Success 	200 {object} wrappers.BaseResult[dtos.WaterBodyResearchResponse]
// @Failure 	400 {object} wrappers.BaseResult[any]
// @Failure 	403 {object} wrappers.BaseResult[any]
// @Failure 	404 {object} wrappers.BaseResult[any]
// @Failure 	500 {object} wrappers.BaseResult[any]
// @Router 		/water-body-researches/{id}/publish [put]
func (c *AnalysisController) Publish(ctx *gin.Context) {
	waterBodyResearchID, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, wrappers.NewErrorBaseResult[any]("malformed sampling site ID"))
		return
	}

	result := c.waterBodyResearchService.Publish(ctx.Request.Context(), waterBodyResearchID)
	if !result.Success {
		ctx.JSON(c.statusFor(result.ErrorMessage), wrappers.NewErrorBaseResult[any](*result.ErrorMessage))
		return
	}

	ctx.JSON(http.StatusOK, result)
}

// PUT /api/v1/water-body-researches/:id/unpublish

// Unpublish godoc
// @Summary 	Unpublish a Water Body Research (Admin)
// @Description Flags a previously published sampling site as unpublished, removing its attached analyses from the public portal.
// @Tags 		ReviewPublishing
// @Produce 	json
// @Security 	BearerAuth
// @Param 		id path string true "WaterBodyResearch ID"
// @Success 	200 {object} wrappers.BaseResult[dtos.WaterBodyResearchResponse]
// @Failure 	403 {object} wrappers.BaseResult[any]
// @Failure 	404 {object} wrappers.BaseResult[any]
// @Failure 	500 {object} wrappers.BaseResult[any]
// @Router 		/water-body-researches/{id}/unpublish [put]
func (c *AnalysisController) Unpublish(ctx *gin.Context) {
	waterBodyResearchID, err := uuid.Parse(ctx.Param("id"))
	if err != nil {
		ctx.JSON(http.StatusBadRequest, wrappers.NewErrorBaseResult[any]("malformed sampling site ID"))
		return
	}

	result := c.waterBodyResearchService.Unpublish(ctx.Request.Context(), waterBodyResearchID)
	if !result.Success {
		ctx.JSON(c.statusFor(result.ErrorMessage), wrappers.NewErrorBaseResult[any](*result.ErrorMessage))
		return
	}

	ctx.JSON(http.StatusOK, result)
}
