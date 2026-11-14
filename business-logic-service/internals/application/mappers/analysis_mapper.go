package mappers

import (
	"github.com/google/uuid"

	"crimsomlabs.com/waterman/backend/internals/application/dtos"
	researchs "crimsomlabs.com/waterman/backend/internals/domain/models/researchs"
)

func ToFlowAnalysisResponse(analysis *researchs.FlowAnalysis) *dtos.FlowAnalysisResponse {
	return &dtos.FlowAnalysisResponse{
		ID:                  analysis.ID,
		WaterBodyResearchID: analysis.WaterBodyResearchID,
		Date:                analysis.Date,
		RecordedWaterSpeed:  analysis.RecordedWaterSpeed,
		WidthSampleSite:     analysis.WidthSampleSite,
		HeightSampleSite:    analysis.HeightSampleSite,
		SampleSiteSection:   analysis.SampleSiteSection,
		CalculatedFlowQ:     analysis.CalculatedFlowQ,
	}
}

func ToTurbidityAnalysisResponse(analysis *researchs.TurbidityAnalysis) *dtos.TurbidityAnalysisResponse {
	return &dtos.TurbidityAnalysisResponse{
		ID:                  analysis.ID,
		WaterBodyResearchID: analysis.WaterBodyResearchID,
		Date:                analysis.Date,
		NTU:                 analysis.NTU,
		QualityStatus:       analysis.GetQualityStatus(),
	}
}

// ToWaterBodyResearchResponse maps a junction record after a review or
// publish operation.
func ToWaterBodyResearchResponse(junction *researchs.WaterBodyResearch) *dtos.WaterBodyResearchResponse {
	return &dtos.WaterBodyResearchResponse{
		ID:                 junction.ID,
		WaterBodyID:        junction.WaterBodyID,
		FieldResearchID:    junction.FieldResearchID,
		InformationArticle: junction.InformationArticle,
		IsPublished:        junction.IsPublished,
	}
}

func ToResearchMediaListResponse(waterBodyResearchID uuid.UUID, mediaIDs []uuid.UUID, mediaURLBuilder func(uuid.UUID) string) *dtos.ResearchMediaListResponse {
	if mediaIDs == nil {
		mediaIDs = []uuid.UUID{}
	}
	media := make([]dtos.ResearchMediaItemResponse, 0, len(mediaIDs))
	for _, mediaID := range mediaIDs {
		url := ""
		if mediaURLBuilder != nil {
			url = mediaURLBuilder(mediaID)
		}
		media = append(media, dtos.ResearchMediaItemResponse{
			ID:  mediaID,
			URL: url,
		})
	}
	return &dtos.ResearchMediaListResponse{
		WaterBodyResearchID: waterBodyResearchID,
		MediaIDs:            mediaIDs,
		Media:               media,
	}
}
