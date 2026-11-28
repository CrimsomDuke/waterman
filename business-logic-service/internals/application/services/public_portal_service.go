package services

import (
	"context"
	"fmt"
	"sort"

	"github.com/google/uuid"

	"crimsomlabs.com/waterman/backend/internals/application/dtos"
	"crimsomlabs.com/waterman/backend/internals/application/mappers"
	researchs "crimsomlabs.com/waterman/backend/internals/domain/models/researchs"
	domrepos "crimsomlabs.com/waterman/backend/internals/domain/repositories"
	"crimsomlabs.com/waterman/backend/internals/domain/utils/wrappers"
)

// IPublicPortalService backs the unauthenticated, read-only public portal.
// It only ever exposes water bodies with published WaterBodyResearch
// records and their attached analyses.
type IPublicPortalService interface {
	ListWaterBodies(ctx context.Context) wrappers.BaseResult[[]dtos.PublicWaterBodySummary]
	GetWaterBody(ctx context.Context, waterBodyID uuid.UUID) wrappers.BaseResult[*dtos.PublicWaterBodyDetails]
}

type publicPortalService struct {
	publicPortalRepo domrepos.IPublicPortalRepository
	waterBodyRepo    domrepos.IWaterBodyRepository
	// mediaPublicURL is the base URL exposed to clients so they can consume the
	// media bytes directly from the MGS (the BLS never serves them).
	mediaPublicURL string
}

func NewPublicPortalService(
	publicPortalRepo domrepos.IPublicPortalRepository,
	waterBodyRepo domrepos.IWaterBodyRepository,
	mediaPublicURL string,
) IPublicPortalService {
	return &publicPortalService{
		publicPortalRepo: publicPortalRepo,
		waterBodyRepo:    waterBodyRepo,
		mediaPublicURL:   mediaPublicURL,
	}
}

func (s *publicPortalService) ListWaterBodies(ctx context.Context) wrappers.BaseResult[[]dtos.PublicWaterBodySummary] {
	waterBodies, err := s.publicPortalRepo.ListPublishedWaterBodies()
	if err != nil {
		return wrappers.NewErrorBaseResult[[]dtos.PublicWaterBodySummary](fmt.Sprintf("failed to list published water bodies: %v", err))
	}

	// One query for the latest published turbidity per water body, used to
	// derive the textual quality status.
	latestTurbidity, err := s.publicPortalRepo.GetLatestPublishedTurbidityByWaterBody()
	if err != nil {
		return wrappers.NewErrorBaseResult[[]dtos.PublicWaterBodySummary](fmt.Sprintf("failed to fetch quality statuses: %v", err))
	}

	// One query for the published-research count per water body.
	publishedCounts, err := s.publicPortalRepo.GetPublishedCountsByWaterBody()
	if err != nil {
		return wrappers.NewErrorBaseResult[[]dtos.PublicWaterBodySummary](fmt.Sprintf("failed to fetch published counts: %v", err))
	}

	// One query for the location hint (Community, Municipio) per water body.
	waterBodyIDs := make([]uuid.UUID, 0, len(waterBodies))
	for i := range waterBodies {
		waterBodyIDs = append(waterBodyIDs, waterBodies[i].ID)
	}
	locationNames, err := s.publicPortalRepo.GetLocationNamesByWaterBody(waterBodyIDs)
	if err != nil {
		return wrappers.NewErrorBaseResult[[]dtos.PublicWaterBodySummary](fmt.Sprintf("failed to fetch location names: %v", err))
	}

	summaries := make([]dtos.PublicWaterBodySummary, 0, len(waterBodies))
	for i := range waterBodies {
		wb := &waterBodies[i]

		mediaIDs, err := s.waterBodyRepo.GetMediaIDs(ctx, wb.ID)
		if err != nil {
			return wrappers.NewErrorBaseResult[[]dtos.PublicWaterBodySummary](fmt.Sprintf("failed to fetch water body media: %v", err))
		}

		summary := dtos.PublicWaterBodySummary{
			ID:                     wb.ID,
			CommunityID:            wb.CommunityID,
			Name:                   wb.Name,
			Type:                   string(wb.Type),
			LocationName:           locationNames[wb.ID],
			Long:                   wb.Long,
			Lat:                    wb.Lat,
			Width:                  wb.Width,
			Height:                 wb.Height,
			PublishedResearchCount: int(publishedCounts[wb.ID]),
			Media:                  s.buildMediaList(mediaIDs),
		}

		if latest := latestTurbidity[wb.ID]; latest != nil {
			ntu := latest.NTU
			date := latest.Date
			summary.QualityStatus = latest.GetQualityStatus()
			summary.LatestNTU = &ntu
			summary.LatestSampleDate = &date
		}

		summaries = append(summaries, summary)
	}

	return wrappers.NewSuccessBaseResult(summaries)
}

func (s *publicPortalService) GetWaterBody(ctx context.Context, waterBodyID uuid.UUID) wrappers.BaseResult[*dtos.PublicWaterBodyDetails] {
	waterBody, err := s.waterBodyRepo.GetByID(waterBodyID)
	if err != nil {
		return wrappers.NewErrorBaseResult[*dtos.PublicWaterBodyDetails](fmt.Sprintf("failed to fetch water body: %v", err))
	}
	if waterBody == nil {
		return wrappers.NewErrorBaseResult[*dtos.PublicWaterBodyDetails](ErrWaterBodyNotFound.Error())
	}

	junctions, err := s.publicPortalRepo.GetPublishedResearches(waterBodyID)
	if err != nil {
		return wrappers.NewErrorBaseResult[*dtos.PublicWaterBodyDetails](fmt.Sprintf("failed to fetch published researches: %v", err))
	}
	if len(junctions) == 0 {
		return wrappers.NewErrorBaseResult[*dtos.PublicWaterBodyDetails](ErrWaterBodyNotPublished.Error())
	}

	// Sampling media: images/videos taken during the PUBLISHED trips only.
	junctionIDs := make([]uuid.UUID, 0, len(junctions))
	for _, junction := range junctions {
		junctionIDs = append(junctionIDs, junction.ID)
	}
	samplingMediaIDs, err := s.publicPortalRepo.GetSamplingMediaIDs(ctx, junctionIDs)
	if err != nil {
		return wrappers.NewErrorBaseResult[*dtos.PublicWaterBodyDetails](fmt.Sprintf("failed to fetch sampling media: %v", err))
	}

	// Main gallery media of the water body itself.
	mediaIDs, err := s.waterBodyRepo.GetMediaIDs(ctx, waterBodyID)
	if err != nil {
		return wrappers.NewErrorBaseResult[*dtos.PublicWaterBodyDetails](fmt.Sprintf("failed to fetch water body media: %v", err))
	}

	// Location hint (Community, Municipio) for the detail header.
	locationNames, err := s.publicPortalRepo.GetLocationNamesByWaterBody([]uuid.UUID{waterBodyID})
	if err != nil {
		return wrappers.NewErrorBaseResult[*dtos.PublicWaterBodyDetails](fmt.Sprintf("failed to fetch location names: %v", err))
	}

	details := &dtos.PublicWaterBodyDetails{
		ID:            waterBody.ID,
		CommunityID:   waterBody.CommunityID,
		Name:          waterBody.Name,
		Type:          string(waterBody.Type),
		LocationName:  locationNames[waterBodyID],
		Long:          waterBody.Long,
		Lat:           waterBody.Lat,
		Width:         waterBody.Width,
		Height:        waterBody.Height,
		Media:         s.buildMediaList(mediaIDs),
		SamplingMedia: s.buildMediaList(samplingMediaIDs),
	}

	for i := range junctions {
		details.PublishedResearches = append(details.PublishedResearches, dtos.PublicPublishedResearch{
			ID:                 junctions[i].ID,
			InformationArticle: junctions[i].InformationArticle,
			FlowAnalyses:       sortFlowByDate(junctions[i].FlowAnalyses),
			TurbidityAnalyses:  sortTurbidityByDate(junctions[i].TurbidityAnalyses),
		})
	}

	return wrappers.NewSuccessBaseResult(details)
}

func sortFlowByDate(analyses []researchs.FlowAnalysis) []dtos.FlowAnalysisResponse {
	result := make([]dtos.FlowAnalysisResponse, 0, len(analyses))
	for i := range analyses {
		result = append(result, *mappers.ToFlowAnalysisResponse(&analyses[i]))
	}
	sort.Slice(result, func(a, b int) bool {
		return result[a].Date.Before(result[b].Date)
	})
	return result
}

func sortTurbidityByDate(analyses []researchs.TurbidityAnalysis) []dtos.TurbidityAnalysisResponse {
	result := make([]dtos.TurbidityAnalysisResponse, 0, len(analyses))
	for i := range analyses {
		result = append(result, *mappers.ToTurbidityAnalysisResponse(&analyses[i]))
	}
	sort.Slice(result, func(a, b int) bool {
		return result[a].Date.Before(result[b].Date)
	})
	return result
}

// buildMediaList maps opaque media IDs into gallery items with MGS access URLs.
func (s *publicPortalService) buildMediaList(mediaIDs []uuid.UUID) []dtos.WaterBodyMediaItemResponse {
	if mediaIDs == nil {
		mediaIDs = []uuid.UUID{}
	}
	items := make([]dtos.WaterBodyMediaItemResponse, 0, len(mediaIDs))
	for _, mediaID := range mediaIDs {
		items = append(items, dtos.WaterBodyMediaItemResponse{
			ID:  mediaID,
			URL: fmt.Sprintf("%s/api/v1/media/%s", s.mediaPublicURL, mediaID),
		})
	}
	return items
}
