package services

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"

	"github.com/google/uuid"

	"crimsomlabs.com/waterman/backend/internals/application/dtos"
	"crimsomlabs.com/waterman/backend/internals/application/mappers"
	"crimsomlabs.com/waterman/backend/internals/domain/enums"
	waterbodies "crimsomlabs.com/waterman/backend/internals/domain/models/waterbodies"
	domrepos "crimsomlabs.com/waterman/backend/internals/domain/repositories"
	domservices "crimsomlabs.com/waterman/backend/internals/domain/services"
	"crimsomlabs.com/waterman/backend/internals/domain/utils/wrappers"
)

// Sentinel errors used to map application outcomes to HTTP status codes.
var (
	ErrWaterBodyNotFound    = errors.New("water body not found")
	ErrInvalidWaterBodyType = errors.New("invalid water body type; allowed values: RIVER, STREAM, LAKE, WETLAND")
	ErrWaterBodyLinked      = errors.New("water body is linked to sampling researches and cannot be deleted")
	ErrMediaNotLinked       = errors.New("media file is not linked to this water body")
)

type IWaterBodyService interface {
	GetByID(id uuid.UUID) wrappers.BaseResult[*dtos.WaterBodyResponse]
	Create(request dtos.CreateWaterBodyRequest) wrappers.BaseResult[*dtos.WaterBodyResponse]
	List(searchQuery *wrappers.SearchQuery) wrappers.PagedResult[*dtos.WaterBodyResponse]
	Update(id uuid.UUID, request dtos.UpdateWaterBodyRequest) wrappers.BaseResult[*dtos.WaterBodyResponse]
	Delete(id uuid.UUID) wrappers.BaseResult[bool]

	// Media gallery management (coordinates with the MGS).
	GetMedia(ctx context.Context, waterBodyID uuid.UUID) wrappers.BaseResult[*dtos.WaterBodyMediaListResponse]
	LinkMedia(ctx context.Context, waterBodyID uuid.UUID, request dtos.LinkMediaRequest) wrappers.BaseResult[*dtos.WaterBodyMediaListResponse]
	UnlinkMedia(ctx context.Context, waterBodyID, mediaID uuid.UUID) wrappers.BaseResult[bool]
}

type waterBodyService struct {
	waterBodyRepo domrepos.IWaterBodyRepository
	locationRepo  domrepos.ILocationRepository
	mediaService  domservices.MediaService
	// mediaPublicURL is the base URL exposed to clients so they can consume the
	// media bytes directly from the MGS (the BLS never serves them).
	mediaPublicURL string
}

func NewWaterBodyService(
	waterBodyRepo domrepos.IWaterBodyRepository,
	locationRepo domrepos.ILocationRepository,
	mediaService domservices.MediaService,
	mediaPublicURL string,
) IWaterBodyService {
	return &waterBodyService{
		waterBodyRepo:  waterBodyRepo,
		locationRepo:   locationRepo,
		mediaService:   mediaService,
		mediaPublicURL: strings.TrimRight(mediaPublicURL, "/"),
	}
}

func (s *waterBodyService) GetByID(id uuid.UUID) wrappers.BaseResult[*dtos.WaterBodyResponse] {
	waterBody, err := s.waterBodyRepo.GetByID(id)
	if err != nil {
		return wrappers.NewErrorBaseResult[*dtos.WaterBodyResponse](fmt.Sprintf("failed to fetch water body: %v", err))
	}
	if waterBody == nil {
		return wrappers.NewErrorBaseResult[*dtos.WaterBodyResponse](ErrWaterBodyNotFound.Error())
	}

	return wrappers.NewSuccessBaseResult(mappers.ToWaterBodyResponse(waterBody))
}

func (s *waterBodyService) Create(request dtos.CreateWaterBodyRequest) wrappers.BaseResult[*dtos.WaterBodyResponse] {
	waterBodyType, err := validateWaterBodyType(request.Type)
	if err != nil {
		return wrappers.NewErrorBaseResult[*dtos.WaterBodyResponse](err.Error())
	}

	if request.Name == "" {
		return wrappers.NewErrorBaseResult[*dtos.WaterBodyResponse]("name is required")
	}

	// The Community must exist before linking the Water Body.
	community, err := s.locationRepo.GetCommunityByID(request.CommunityID)
	if err != nil {
		return wrappers.NewErrorBaseResult[*dtos.WaterBodyResponse](fmt.Sprintf("failed to fetch community: %v", err))
	}
	if community == nil {
		return wrappers.NewErrorBaseResult[*dtos.WaterBodyResponse](ErrCommunityNotFound.Error())
	}

	waterBody := &waterbodies.WaterBody{
		ID:          uuid.New(),
		CommunityID: request.CommunityID,
		Name:        request.Name,
		Type:        waterBodyType,
		Long:        request.Long,
		Lat:         request.Lat,
		Width:       request.Width,
		Height:      request.Height,
	}

	if err := s.waterBodyRepo.Create(waterBody); err != nil {
		return wrappers.NewErrorBaseResult[*dtos.WaterBodyResponse](fmt.Sprintf("failed to persist water body: %v", err))
	}

	return wrappers.NewSuccessBaseResult(mappers.ToWaterBodyResponse(waterBody))
}

func (s *waterBodyService) List(searchQuery *wrappers.SearchQuery) wrappers.PagedResult[*dtos.WaterBodyResponse] {
	if searchQuery == nil {
		searchQuery = wrappers.NewSearchQuery("", 1, 10)
	}

	result, err := s.waterBodyRepo.List(searchQuery)
	if err != nil {
		return wrappers.NewErrorPagedResult[*dtos.WaterBodyResponse](searchQuery.PageNumber, searchQuery.PageSize, err.Error())
	}

	return wrappers.NewPagedResult(
		mappers.ToWaterBodyResponseList(result.Data),
		result.TotalCount,
		result.PageNumber,
		result.PageSize,
		result.Success,
		nil,
	)
}

func (s *waterBodyService) Update(id uuid.UUID, request dtos.UpdateWaterBodyRequest) wrappers.BaseResult[*dtos.WaterBodyResponse] {
	waterBody, err := s.waterBodyRepo.GetByID(id)
	if err != nil {
		return wrappers.NewErrorBaseResult[*dtos.WaterBodyResponse](fmt.Sprintf("failed to fetch water body: %v", err))
	}
	if waterBody == nil {
		return wrappers.NewErrorBaseResult[*dtos.WaterBodyResponse](ErrWaterBodyNotFound.Error())
	}

	if request.Name != nil && *request.Name != "" {
		waterBody.Name = *request.Name
	}
	if request.Type != nil {
		waterBodyType, err := validateWaterBodyType(*request.Type)
		if err != nil {
			return wrappers.NewErrorBaseResult[*dtos.WaterBodyResponse](err.Error())
		}
		waterBody.Type = waterBodyType
	}
	if request.Long != nil {
		waterBody.Long = *request.Long
	}
	if request.Lat != nil {
		waterBody.Lat = *request.Lat
	}
	if request.Width != nil {
		waterBody.Width = request.Width
	}
	if request.Height != nil {
		waterBody.Height = request.Height
	}
	if request.CommunityID != nil {
		community, err := s.locationRepo.GetCommunityByID(*request.CommunityID)
		if err != nil {
			return wrappers.NewErrorBaseResult[*dtos.WaterBodyResponse](fmt.Sprintf("failed to fetch community: %v", err))
		}
		if community == nil {
			return wrappers.NewErrorBaseResult[*dtos.WaterBodyResponse](ErrCommunityNotFound.Error())
		}
		waterBody.CommunityID = *request.CommunityID
	}

	if err := s.waterBodyRepo.Update(waterBody); err != nil {
		return wrappers.NewErrorBaseResult[*dtos.WaterBodyResponse](fmt.Sprintf("failed to update water body: %v", err))
	}

	return wrappers.NewSuccessBaseResult(mappers.ToWaterBodyResponse(waterBody))
}

func (s *waterBodyService) Delete(id uuid.UUID) wrappers.BaseResult[bool] {
	waterBody, err := s.waterBodyRepo.GetByID(id)
	if err != nil {
		return wrappers.NewErrorBaseResult[bool](fmt.Sprintf("failed to fetch water body: %v", err))
	}
	if waterBody == nil {
		return wrappers.NewErrorBaseResult[bool](ErrWaterBodyNotFound.Error())
	}

	// Data integrity rule: a Water Body linked to any WaterBodyResearch
	// trace cannot be deleted.
	linked, err := s.waterBodyRepo.HasResearches(id)
	if err != nil {
		return wrappers.NewErrorBaseResult[bool](fmt.Sprintf("failed to verify water body researches: %v", err))
	}
	if linked {
		return wrappers.NewErrorBaseResult[bool](ErrWaterBodyLinked.Error())
	}

	if err := s.waterBodyRepo.Delete(id); err != nil {
		return wrappers.NewErrorBaseResult[bool](fmt.Sprintf("failed to delete water body: %v", err))
	}

	return wrappers.NewSuccessBaseResult(true)
}

func (s *waterBodyService) GetMedia(ctx context.Context, waterBodyID uuid.UUID) wrappers.BaseResult[*dtos.WaterBodyMediaListResponse] {
	waterBody, err := s.waterBodyRepo.GetByID(waterBodyID)
	if err != nil {
		return wrappers.NewErrorBaseResult[*dtos.WaterBodyMediaListResponse](fmt.Sprintf("failed to fetch water body: %v", err))
	}
	if waterBody == nil {
		return wrappers.NewErrorBaseResult[*dtos.WaterBodyMediaListResponse](ErrWaterBodyNotFound.Error())
	}

	mediaIDs, err := s.waterBodyRepo.GetMediaIDs(ctx, waterBodyID)
	if err != nil {
		return wrappers.NewErrorBaseResult[*dtos.WaterBodyMediaListResponse](fmt.Sprintf("failed to fetch water body media: %v", err))
	}

	return wrappers.NewSuccessBaseResult(s.buildMediaListResponse(waterBodyID, mediaIDs))
}

// buildMediaURL builds the MGS streaming URL for a media file. The MGS serves
// the binary content directly; the BLS only exposes references.
func (s *waterBodyService) buildMediaURL(mediaID uuid.UUID) string {
	return fmt.Sprintf("%s/api/v1/media/%s", s.mediaPublicURL, mediaID)
}

func (s *waterBodyService) LinkMedia(ctx context.Context, waterBodyID uuid.UUID, request dtos.LinkMediaRequest) wrappers.BaseResult[*dtos.WaterBodyMediaListResponse] {
	waterBody, err := s.waterBodyRepo.GetByID(waterBodyID)
	if err != nil {
		return wrappers.NewErrorBaseResult[*dtos.WaterBodyMediaListResponse](fmt.Sprintf("failed to fetch water body: %v", err))
	}
	if waterBody == nil {
		return wrappers.NewErrorBaseResult[*dtos.WaterBodyMediaListResponse](ErrWaterBodyNotFound.Error())
	}

	junctions := make([]*waterbodies.WaterBodyMedia, 0, len(request.MediaIDs))
	for _, mediaID := range request.MediaIDs {
		junctions = append(junctions, &waterbodies.WaterBodyMedia{
			ID:          uuid.New(),
			WaterBodyID: waterBodyID,
			MediaID:     mediaID,
		})
	}

	linkedIDs, err := s.waterBodyRepo.AddMediaJunctions(ctx, junctions)
	if err != nil {
		return wrappers.NewErrorBaseResult[*dtos.WaterBodyMediaListResponse](fmt.Sprintf("failed to link media to water body: %v", err))
	}

	return wrappers.NewSuccessBaseResult(s.buildMediaListResponse(waterBodyID, linkedIDs))
}

// buildMediaListResponse assembles the gallery DTO: the raw opaque media IDs
// plus the MGS access URL for each entry.
func (s *waterBodyService) buildMediaListResponse(waterBodyID uuid.UUID, mediaIDs []uuid.UUID) *dtos.WaterBodyMediaListResponse {
	if mediaIDs == nil {
		mediaIDs = []uuid.UUID{}
	}
	media := make([]dtos.WaterBodyMediaItemResponse, 0, len(mediaIDs))
	for _, mediaID := range mediaIDs {
		media = append(media, dtos.WaterBodyMediaItemResponse{
			ID:  mediaID,
			URL: s.buildMediaURL(mediaID),
		})
	}
	return &dtos.WaterBodyMediaListResponse{
		WaterBodyID: waterBodyID,
		MediaIDs:    mediaIDs,
		Media:       media,
	}
}

func (s *waterBodyService) UnlinkMedia(ctx context.Context, waterBodyID, mediaID uuid.UUID) wrappers.BaseResult[bool] {
	waterBody, err := s.waterBodyRepo.GetByID(waterBodyID)
	if err != nil {
		return wrappers.NewErrorBaseResult[bool](fmt.Sprintf("failed to fetch water body: %v", err))
	}
	if waterBody == nil {
		return wrappers.NewErrorBaseResult[bool](ErrWaterBodyNotFound.Error())
	}

	// Media deletion ordering (NFR): remove the junction record from the
	// database first, and only then purge the file from the MGS.
	removed, err := s.waterBodyRepo.RemoveMediaJunction(ctx, waterBodyID, mediaID)
	if err != nil {
		return wrappers.NewErrorBaseResult[bool](fmt.Sprintf("failed to unlink media from water body: %v", err))
	}
	if !removed {
		return wrappers.NewErrorBaseResult[bool](ErrMediaNotLinked.Error())
	}

	if err := s.mediaService.DeleteMediaFile(ctx, mediaID); err != nil {
		// The junction record is already gone; an orphaned MGS file is
		// acceptable per the Media Deletion Ordering NFR. Surface it in the
		// service log so it can be cleaned up manually.
		log.Printf("[WaterBodyService] WARNING: failed to purge media %s from the MGS after unlinking (orphaned file): %v", mediaID, err)
		return wrappers.NewSuccessBaseResult(true)
	}

	return wrappers.NewSuccessBaseResult(true)
}

func validateWaterBodyType(rawType string) (enums.WaterBodyType, error) {
	validated := enums.WaterBodyType(strings.ToUpper(strings.TrimSpace(rawType)))
	switch validated {
	case enums.TypeRiver, enums.TypeStream, enums.TypeLake, enums.TypeWetland:
		return validated, nil
	default:
		return "", ErrInvalidWaterBodyType
	}
}
