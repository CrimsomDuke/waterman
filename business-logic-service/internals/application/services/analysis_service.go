package services

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"crimsomlabs.com/waterman/backend/internals/application/dtos"
	"crimsomlabs.com/waterman/backend/internals/application/mappers"
	"crimsomlabs.com/waterman/backend/internals/domain/enums"
	researchs "crimsomlabs.com/waterman/backend/internals/domain/models/researchs"
	domrepos "crimsomlabs.com/waterman/backend/internals/domain/repositories"
	domservices "crimsomlabs.com/waterman/backend/internals/domain/services"
	"crimsomlabs.com/waterman/backend/internals/domain/utils/wrappers"
)

// Sentinel errors used to map application outcomes to HTTP status codes.
var (
	ErrWaterBodyResearchNotFound = errors.New("water body research not found")
	ErrFlowAnalysisNotFound      = errors.New("flow analysis not found")
	ErrTurbidityAnalysisNotFound = errors.New("turbidity analysis not found")
	// ErrTripForbidden: the authenticated technician is not assigned to the
	// field research trip owning the sampling site (WaterBodyResearch).
	ErrTripForbidden = errors.New("this sampling site belongs to a field research trip not assigned to you")
	// ErrTechnicianRequired: the operation may only be performed by
	// technicians (e.g. registering/updating analyses).
	ErrTechnicianRequired = errors.New("this operation requires the technician role")
	// ErrForbidden: attempting to manage a sampling site neither owned
	// by the technician (via the trip) nor by an admin.
	ErrForbidden      = errors.New("insufficient permissions for this sampling site")
	ErrInvalidNTU     = errors.New("ntu must be a non-negative numeric value")
	ErrInvalidMeasure = errors.New("measurements must be non-negative numeric values")
	// ErrResearchNotPublishable: publishing requires at least one attached
	// Flow or Turbidity analysis (BDD §7).
	ErrResearchNotPublishable = errors.New("water body research has no attached analyses and cannot be published")
	// ErrWaterBodyNotPublished: the requested water body has no published
	// research, so it is not part of the public portal (BDD §8).
	ErrWaterBodyNotPublished = errors.New("water body has no published research")
)

// verifyWaterBodyResearchAccess resolves a WaterBodyResearch junction and
// enforces the §6 ownership rules from the JWT context:
//   - unknown sampling site              -> ErrWaterBodyResearchNotFound (404)
//   - technician not owning the trip     -> ErrTripForbidden (403)
//   - technicians always match their own ResearcherID claim
//
// Admins bypass the ownership check (they may read/manage any trip).
func verifyWaterBodyResearchAccess(
	waterBodyResearchRepo domrepos.IWaterBodyResearchRepository,
	waterBodyResearchID uuid.UUID,
	claims *domservices.TokenClaims,
) (*researchs.WaterBodyResearch, error) {
	junction, err := waterBodyResearchRepo.GetByID(waterBodyResearchID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch sampling site: %v", err)
	}
	if junction == nil {
		return nil, ErrWaterBodyResearchNotFound
	}

	if claims != nil && claims.RoleName == enums.RoleTechnician {
		if claims.ResearcherID == nil || junction.FieldResearch.ResearcherID != *claims.ResearcherID {
			return nil, ErrTripForbidden
		}
	}

	return junction, nil
}

// canManageSamplingSite reports whether the claims allow mutating a sampling
// site they do not own: Admins may manage any; technicians may only manage
// their own trips.
func canManageSamplingSite(claims *domservices.TokenClaims, junction *researchs.WaterBodyResearch) error {
	if claims == nil {
		return ErrForbidden
	}
	if claims.RoleName == enums.RoleAdmin {
		return nil
	}
	if claims.RoleName == enums.RoleTechnician &&
		claims.ResearcherID != nil &&
		junction.FieldResearch.ResearcherID == *claims.ResearcherID {
		return nil
	}
	return ErrForbidden
}

type IAnalysisService interface {
	// Flow analyses (Technician only; ownership enforced through the JWT).
	RegisterFlow(ctx context.Context, waterBodyResearchID uuid.UUID, claims *domservices.TokenClaims, request dtos.CreateFlowAnalysisRequest) wrappers.BaseResult[*dtos.FlowAnalysisResponse]
	UpdateFlow(ctx context.Context, flowAnalysisID uuid.UUID, claims *domservices.TokenClaims, request dtos.UpdateFlowAnalysisRequest) wrappers.BaseResult[*dtos.FlowAnalysisResponse]
	DeleteFlow(ctx context.Context, flowAnalysisID uuid.UUID, claims *domservices.TokenClaims) wrappers.BaseResult[bool]

	// Turbidity analyses (Technician only; ownership enforced through the JWT).
	RegisterTurbidity(ctx context.Context, waterBodyResearchID uuid.UUID, claims *domservices.TokenClaims, request dtos.CreateTurbidityAnalysisRequest) wrappers.BaseResult[*dtos.TurbidityAnalysisResponse]
	UpdateTurbidity(ctx context.Context, turbidityAnalysisID uuid.UUID, claims *domservices.TokenClaims, request dtos.UpdateTurbidityAnalysisRequest) wrappers.BaseResult[*dtos.TurbidityAnalysisResponse]
	DeleteTurbidity(ctx context.Context, turbidityAnalysisID uuid.UUID, claims *domservices.TokenClaims) wrappers.BaseResult[bool]

	// Listing (Admins and the owning technician; enforced through the JWT).
	ListFlow(ctx context.Context, waterBodyResearchID uuid.UUID, claims *domservices.TokenClaims) wrappers.BaseResult[[]*dtos.FlowAnalysisResponse]
	ListTurbidity(ctx context.Context, waterBodyResearchID uuid.UUID, claims *domservices.TokenClaims) wrappers.BaseResult[[]*dtos.TurbidityAnalysisResponse]
}

type analysisService struct {
	flowAnalysisRepo      domrepos.IFlowAnalysisRepository
	turbidityAnalysisRepo domrepos.ITurbidityAnalysisRepository
	waterBodyResearchRepo domrepos.IWaterBodyResearchRepository
}

func NewAnalysisService(
	flowAnalysisRepo domrepos.IFlowAnalysisRepository,
	turbidityAnalysisRepo domrepos.ITurbidityAnalysisRepository,
	waterBodyResearchRepo domrepos.IWaterBodyResearchRepository,
) IAnalysisService {
	return &analysisService{
		flowAnalysisRepo:      flowAnalysisRepo,
		turbidityAnalysisRepo: turbidityAnalysisRepo,
		waterBodyResearchRepo: waterBodyResearchRepo,
	}
}

// ---------- Flow ----------

func (s *analysisService) RegisterFlow(_ context.Context, waterBodyResearchID uuid.UUID, claims *domservices.TokenClaims, request dtos.CreateFlowAnalysisRequest) wrappers.BaseResult[*dtos.FlowAnalysisResponse] {
	if claims == nil || claims.RoleName != enums.RoleTechnician {
		return wrappers.NewErrorBaseResult[*dtos.FlowAnalysisResponse](ErrTechnicianRequired.Error())
	}

	// Ownership check (404 or 403 handled by the controller).
	if _, err := verifyWaterBodyResearchAccess(s.waterBodyResearchRepo, waterBodyResearchID, claims); err != nil {
		return wrappers.NewErrorBaseResult[*dtos.FlowAnalysisResponse](err.Error())
	}

	if request.RecordedWaterSpeed < 0 || request.WidthSampleSite < 0 || request.HeightSampleSite < 0 {
		return wrappers.NewErrorBaseResult[*dtos.FlowAnalysisResponse](ErrInvalidMeasure.Error())
	}

	analysis := &researchs.FlowAnalysis{
		ID:                  uuid.New(),
		WaterBodyResearchID: waterBodyResearchID,
		Date:                nowOr(request.Date),
		RecordedWaterSpeed:  request.RecordedWaterSpeed,
		WidthSampleSite:     request.WidthSampleSite,
		HeightSampleSite:    request.HeightSampleSite,
	}
	// Calculated fields (NFR): Area = Width * Height, Flow Q = Area * Speed
	// are computed in the Application layer before persisting.
	analysis.CalculateFlow()

	if err := s.flowAnalysisRepo.Create(analysis); err != nil {
		return wrappers.NewErrorBaseResult[*dtos.FlowAnalysisResponse](fmt.Sprintf("failed to persist flow analysis: %v", err))
	}

	return wrappers.NewSuccessBaseResult(mappers.ToFlowAnalysisResponse(analysis))
}

func (s *analysisService) UpdateFlow(_ context.Context, flowAnalysisID uuid.UUID, claims *domservices.TokenClaims, request dtos.UpdateFlowAnalysisRequest) wrappers.BaseResult[*dtos.FlowAnalysisResponse] {
	// Technicians may update only analyses of their own trips.
	analysis, err := s.getFlowForUpdate(flowAnalysisID, claims)
	if err != nil {
		return wrappers.NewErrorBaseResult[*dtos.FlowAnalysisResponse](err.Error())
	}

	if request.Date != nil {
		analysis.Date = *request.Date
	}
	if request.RecordedWaterSpeed != nil {
		if *request.RecordedWaterSpeed < 0 {
			return wrappers.NewErrorBaseResult[*dtos.FlowAnalysisResponse](ErrInvalidMeasure.Error())
		}
		analysis.RecordedWaterSpeed = *request.RecordedWaterSpeed
	}
	if request.WidthSampleSite != nil {
		if *request.WidthSampleSite < 0 {
			return wrappers.NewErrorBaseResult[*dtos.FlowAnalysisResponse](ErrInvalidMeasure.Error())
		}
		analysis.WidthSampleSite = *request.WidthSampleSite
	}
	if request.HeightSampleSite != nil {
		if *request.HeightSampleSite < 0 {
			return wrappers.NewErrorBaseResult[*dtos.FlowAnalysisResponse](ErrInvalidMeasure.Error())
		}
		analysis.HeightSampleSite = *request.HeightSampleSite
	}

	// Recalculate Area and Flow Q before persisting the updates.
	analysis.CalculateFlow()

	if err := s.flowAnalysisRepo.Update(analysis); err != nil {
		return wrappers.NewErrorBaseResult[*dtos.FlowAnalysisResponse](fmt.Sprintf("failed to update flow analysis: %v", err))
	}

	return wrappers.NewSuccessBaseResult(mappers.ToFlowAnalysisResponse(analysis))
}

func (s *analysisService) DeleteFlow(_ context.Context, flowAnalysisID uuid.UUID, claims *domservices.TokenClaims) wrappers.BaseResult[bool] {
	analysis, err := s.flowAnalysisRepo.GetByID(flowAnalysisID)
	if err != nil {
		return wrappers.NewErrorBaseResult[bool](fmt.Sprintf("failed to fetch flow analysis: %v", err))
	}
	if analysis == nil {
		return wrappers.NewErrorBaseResult[bool](ErrFlowAnalysisNotFound.Error())
	}

	// Admins may delete any record; technicians only their own trip samples.
	junction, err := s.waterBodyResearchRepo.GetByID(analysis.WaterBodyResearchID)
	if err != nil {
		return wrappers.NewErrorBaseResult[bool](fmt.Sprintf("failed to fetch sampling site: %v", err))
	}
	if junction == nil {
		return wrappers.NewErrorBaseResult[bool](ErrWaterBodyResearchNotFound.Error())
	}
	if err := canManageSamplingSite(claims, junction); err != nil {
		return wrappers.NewErrorBaseResult[bool](err.Error())
	}

	deleted, err := s.flowAnalysisRepo.Delete(flowAnalysisID)
	if err != nil {
		return wrappers.NewErrorBaseResult[bool](fmt.Sprintf("failed to delete flow analysis: %v", err))
	}

	return wrappers.NewSuccessBaseResult(deleted)
}

// getFlowForUpdate loads a flow analysis and enforces the technician
// ownership rules for updates (technicians may only edit their own trips).
func (s *analysisService) getFlowForUpdate(flowAnalysisID uuid.UUID, claims *domservices.TokenClaims) (*researchs.FlowAnalysis, error) {
	analysis, err := s.flowAnalysisRepo.GetByID(flowAnalysisID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch flow analysis: %v", err)
	}
	if analysis == nil {
		return nil, ErrFlowAnalysisNotFound
	}

	junction, err := s.waterBodyResearchRepo.GetByID(analysis.WaterBodyResearchID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch sampling site: %v", err)
	}
	if junction == nil {
		return nil, ErrWaterBodyResearchNotFound
	}

	// Updates are technician-owned operations (BDD §6: "their own existing
	// Flow Analysis").
	if claims == nil || claims.RoleName != enums.RoleTechnician {
		return nil, ErrTechnicianRequired
	}
	if claims.ResearcherID == nil || junction.FieldResearch.ResearcherID != *claims.ResearcherID {
		return nil, ErrTripForbidden
	}

	return analysis, nil
}

// ---------- Turbidity ----------

func (s *analysisService) RegisterTurbidity(_ context.Context, waterBodyResearchID uuid.UUID, claims *domservices.TokenClaims, request dtos.CreateTurbidityAnalysisRequest) wrappers.BaseResult[*dtos.TurbidityAnalysisResponse] {
	if claims == nil || claims.RoleName != enums.RoleTechnician {
		return wrappers.NewErrorBaseResult[*dtos.TurbidityAnalysisResponse](ErrTechnicianRequired.Error())
	}

	if _, err := verifyWaterBodyResearchAccess(s.waterBodyResearchRepo, waterBodyResearchID, claims); err != nil {
		return wrappers.NewErrorBaseResult[*dtos.TurbidityAnalysisResponse](err.Error())
	}

	if request.NTU < 0 {
		return wrappers.NewErrorBaseResult[*dtos.TurbidityAnalysisResponse](ErrInvalidNTU.Error())
	}

	analysis := &researchs.TurbidityAnalysis{
		ID:                  uuid.New(),
		WaterBodyResearchID: waterBodyResearchID,
		Date:                nowOr(request.Date),
		NTU:                 request.NTU,
	}

	if err := s.turbidityAnalysisRepo.Create(analysis); err != nil {
		return wrappers.NewErrorBaseResult[*dtos.TurbidityAnalysisResponse](fmt.Sprintf("failed to persist turbidity analysis: %v", err))
	}

	return wrappers.NewSuccessBaseResult(mappers.ToTurbidityAnalysisResponse(analysis))
}

func (s *analysisService) UpdateTurbidity(_ context.Context, turbidityAnalysisID uuid.UUID, claims *domservices.TokenClaims, request dtos.UpdateTurbidityAnalysisRequest) wrappers.BaseResult[*dtos.TurbidityAnalysisResponse] {
	analysis, err := s.getTurbidityForUpdate(turbidityAnalysisID, claims)
	if err != nil {
		return wrappers.NewErrorBaseResult[*dtos.TurbidityAnalysisResponse](err.Error())
	}

	if request.Date != nil {
		analysis.Date = *request.Date
	}
	if request.NTU != nil {
		if *request.NTU < 0 {
			return wrappers.NewErrorBaseResult[*dtos.TurbidityAnalysisResponse](ErrInvalidNTU.Error())
		}
		analysis.NTU = *request.NTU
	}

	if err := s.turbidityAnalysisRepo.Update(analysis); err != nil {
		return wrappers.NewErrorBaseResult[*dtos.TurbidityAnalysisResponse](fmt.Sprintf("failed to update turbidity analysis: %v", err))
	}

	return wrappers.NewSuccessBaseResult(mappers.ToTurbidityAnalysisResponse(analysis))
}

func (s *analysisService) DeleteTurbidity(_ context.Context, turbidityAnalysisID uuid.UUID, claims *domservices.TokenClaims) wrappers.BaseResult[bool] {
	analysis, err := s.turbidityAnalysisRepo.GetByID(turbidityAnalysisID)
	if err != nil {
		return wrappers.NewErrorBaseResult[bool](fmt.Sprintf("failed to fetch turbidity analysis: %v", err))
	}
	if analysis == nil {
		return wrappers.NewErrorBaseResult[bool](ErrTurbidityAnalysisNotFound.Error())
	}

	junction, err := s.waterBodyResearchRepo.GetByID(analysis.WaterBodyResearchID)
	if err != nil {
		return wrappers.NewErrorBaseResult[bool](fmt.Sprintf("failed to fetch sampling site: %v", err))
	}
	if junction == nil {
		return wrappers.NewErrorBaseResult[bool](ErrWaterBodyResearchNotFound.Error())
	}
	if err := canManageSamplingSite(claims, junction); err != nil {
		return wrappers.NewErrorBaseResult[bool](err.Error())
	}

	deleted, err := s.turbidityAnalysisRepo.Delete(turbidityAnalysisID)
	if err != nil {
		return wrappers.NewErrorBaseResult[bool](fmt.Sprintf("failed to delete turbidity analysis: %v", err))
	}

	return wrappers.NewSuccessBaseResult(deleted)
}

// getTurbidityForUpdate loads a turbidity analysis and enforces the
// technician ownership rules for updates.
func (s *analysisService) getTurbidityForUpdate(turbidityAnalysisID uuid.UUID, claims *domservices.TokenClaims) (*researchs.TurbidityAnalysis, error) {
	analysis, err := s.turbidityAnalysisRepo.GetByID(turbidityAnalysisID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch turbidity analysis: %v", err)
	}
	if analysis == nil {
		return nil, ErrTurbidityAnalysisNotFound
	}

	junction, err := s.waterBodyResearchRepo.GetByID(analysis.WaterBodyResearchID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch sampling site: %v", err)
	}
	if junction == nil {
		return nil, ErrWaterBodyResearchNotFound
	}

	if claims == nil || claims.RoleName != enums.RoleTechnician {
		return nil, ErrTechnicianRequired
	}
	if claims.ResearcherID == nil || junction.FieldResearch.ResearcherID != *claims.ResearcherID {
		return nil, ErrTripForbidden
	}

	return analysis, nil
}

// ---------- Listing ----------

func (s *analysisService) ListFlow(_ context.Context, waterBodyResearchID uuid.UUID, claims *domservices.TokenClaims) wrappers.BaseResult[[]*dtos.FlowAnalysisResponse] {
	// Admins bypass; technicians must own the trip (404/403 handled by the controller).
	if _, err := verifyWaterBodyResearchAccess(s.waterBodyResearchRepo, waterBodyResearchID, claims); err != nil {
		return wrappers.NewErrorBaseResult[[]*dtos.FlowAnalysisResponse](err.Error())
	}

	analyses, err := s.flowAnalysisRepo.GetByWaterBodyResearch(waterBodyResearchID)
	if err != nil {
		return wrappers.NewErrorBaseResult[[]*dtos.FlowAnalysisResponse](fmt.Sprintf("failed to list flow analyses: %v", err))
	}

	responses := make([]*dtos.FlowAnalysisResponse, 0, len(analyses))
	for _, analysis := range analyses {
		responses = append(responses, mappers.ToFlowAnalysisResponse(analysis))
	}
	return wrappers.NewSuccessBaseResult(responses)
}

func (s *analysisService) ListTurbidity(_ context.Context, waterBodyResearchID uuid.UUID, claims *domservices.TokenClaims) wrappers.BaseResult[[]*dtos.TurbidityAnalysisResponse] {
	if _, err := verifyWaterBodyResearchAccess(s.waterBodyResearchRepo, waterBodyResearchID, claims); err != nil {
		return wrappers.NewErrorBaseResult[[]*dtos.TurbidityAnalysisResponse](err.Error())
	}

	analyses, err := s.turbidityAnalysisRepo.GetByWaterBodyResearch(waterBodyResearchID)
	if err != nil {
		return wrappers.NewErrorBaseResult[[]*dtos.TurbidityAnalysisResponse](fmt.Sprintf("failed to list turbidity analyses: %v", err))
	}

	responses := make([]*dtos.TurbidityAnalysisResponse, 0, len(analyses))
	for _, analysis := range analyses {
		responses = append(responses, mappers.ToTurbidityAnalysisResponse(analysis))
	}
	return wrappers.NewSuccessBaseResult(responses)
}

// ---------- Helpers ----------

func nowOr(custom *time.Time) time.Time {
	if custom != nil {
		return *custom
	}
	return time.Now()
}
