package mappers

import (
	"crimsomlabs.com/waterman/backend/internals/application/dtos"
	waterbodies "crimsomlabs.com/waterman/backend/internals/domain/models/waterbodies"
)

func ToWaterBodyResponse(waterBody *waterbodies.WaterBody) *dtos.WaterBodyResponse {
	return &dtos.WaterBodyResponse{
		ID:          waterBody.ID,
		CommunityID: waterBody.CommunityID,
		Name:        waterBody.Name,
		Type:        string(waterBody.Type),
		Long:        waterBody.Long,
		Lat:         waterBody.Lat,
		Width:       waterBody.Width,
		Height:      waterBody.Height,
	}
}

func ToWaterBodyResponseList(waterBodies []*waterbodies.WaterBody) []*dtos.WaterBodyResponse {
	result := make([]*dtos.WaterBodyResponse, 0, len(waterBodies))
	for _, wb := range waterBodies {
		if wb != nil {
			result = append(result, ToWaterBodyResponse(wb))
		}
	}
	return result
}
