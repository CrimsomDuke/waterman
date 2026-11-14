package mappers

import (
	"github.com/google/uuid"

	"crimsomlabs.com/waterman/backend/internals/application/dtos"
	researchs "crimsomlabs.com/waterman/backend/internals/domain/models/researchs"
)

func ToFieldResearchResponse(fieldResearch *researchs.FieldResearch) *dtos.FieldResearchResponse {
	waterBodyIDs := make([]uuid.UUID, 0, len(fieldResearch.Researches))
	waterBodyResearches := make([]dtos.WaterBodyResearchSummary, 0, len(fieldResearch.Researches))
	for _, junction := range fieldResearch.Researches {
		waterBodyIDs = append(waterBodyIDs, junction.WaterBodyID)
		waterBodyResearches = append(waterBodyResearches, dtos.WaterBodyResearchSummary{
			ID:                 junction.ID,
			WaterBodyID:        junction.WaterBodyID,
			InformationArticle: junction.InformationArticle,
			IsPublished:        junction.IsPublished,
		})
	}

	return &dtos.FieldResearchResponse{
		ID:                  fieldResearch.ID,
		ResearcherID:        fieldResearch.ResearcherID,
		Name:                fieldResearch.Name,
		StartDate:           fieldResearch.StartDate,
		EndDate:             fieldResearch.EndDate,
		Description:         fieldResearch.Description,
		WaterBodyIDs:        waterBodyIDs,
		WaterBodyResearches: waterBodyResearches,
	}
}

func ToFieldResearchResponseList(fieldResearches []*researchs.FieldResearch) []*dtos.FieldResearchResponse {
	result := make([]*dtos.FieldResearchResponse, 0, len(fieldResearches))
	for _, fr := range fieldResearches {
		if fr != nil {
			result = append(result, ToFieldResearchResponse(fr))
		}
	}
	return result
}
