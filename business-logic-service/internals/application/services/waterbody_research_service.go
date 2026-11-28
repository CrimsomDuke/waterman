package services

import (
	"context"
	"fmt"
	"log"

	"github.com/google/uuid"

	"crimsomlabs.com/waterman/backend/internals/application/dtos"
	"crimsomlabs.com/waterman/backend/internals/application/mappers"
	researchs "crimsomlabs.com/waterman/backend/internals/domain/models/researchs"
	domrepos "crimsomlabs.com/waterman/backend/internals/domain/repositories"
	domservices "crimsomlabs.com/waterman/backend/internals/domain/services"
	"crimsomlabs.com/waterman/backend/internals/domain/utils/wrappers"
)

type IWaterBodyResearchService interface {
	// Media gallery for a sampling site (any authenticated user to read;
	// Admins manage any gallery while technicians manage only their own).
	GetMedia(ctx context.Context, waterBodyResearchID uuid.UUID, claims *domservices.TokenClaims) wrappers.BaseResult[*dtos.ResearchMediaListResponse]
	LinkMedia(ctx context.Context, waterBodyResearchID uuid.UUID, claims *domservices.TokenClaims, request dtos.LinkMediaRequest) wrappers.BaseResult[*dtos.ResearchMediaListResponse]
	UnlinkMedia(ctx context.Context, waterBodyResearchID, mediaID uuid.UUID, claims *domservices.TokenClaims) wrappers.BaseResult[bool]

	// Review & Publishing (Admin; enforced by the controller role guard).
	SetInformationArticle(ctx context.Context, waterBodyResearchID uuid.UUID, request dtos.SetInformationArticleRequest) wrappers.BaseResult[*dtos.WaterBodyResearchResponse]
	Publish(ctx context.Context, waterBodyResearchID uuid.UUID) wrappers.BaseResult[*dtos.WaterBodyResearchResponse]
	Unpublish(ctx context.Context, waterBodyResearchID uuid.UUID) wrappers.BaseResult[*dtos.WaterBodyResearchResponse]
}

type waterBodyResearchService struct {
	waterBodyResearchRepo domrepos.IWaterBodyResearchRepository
	mediaService          domservices.MediaService
	// mediaPublicURL is the base URL exposed to clients so they can consume the
	// media bytes directly from the MGS (the BLS never serves them).
	mediaPublicURL string
}

func NewWaterBodyResearchService(
	waterBodyResearchRepo domrepos.IWaterBodyResearchRepository,
	mediaService domservices.MediaService,
	mediaPublicURL string,
) IWaterBodyResearchService {
	return &waterBodyResearchService{
		waterBodyResearchRepo: waterBodyResearchRepo,
		mediaService:          mediaService,
		mediaPublicURL:        mediaPublicURL,
	}
}

func (s *waterBodyResearchService) GetMedia(ctx context.Context, waterBodyResearchID uuid.UUID, claims *domservices.TokenClaims) wrappers.BaseResult[*dtos.ResearchMediaListResponse] {
	if _, err := verifyWaterBodyResearchAccess(s.waterBodyResearchRepo, waterBodyResearchID, claims); err != nil {
		return wrappers.NewErrorBaseResult[*dtos.ResearchMediaListResponse](err.Error())
	}

	mediaIDs, err := s.waterBodyResearchRepo.GetMediaIDs(ctx, waterBodyResearchID)
	if err != nil {
		return wrappers.NewErrorBaseResult[*dtos.ResearchMediaListResponse](fmt.Sprintf("failed to fetch sampling-site media: %v", err))
	}

	return wrappers.NewSuccessBaseResult(mappers.ToResearchMediaListResponse(waterBodyResearchID, mediaIDs, s.buildMediaURL))
}

func (s *waterBodyResearchService) LinkMedia(ctx context.Context, waterBodyResearchID uuid.UUID, claims *domservices.TokenClaims, request dtos.LinkMediaRequest) wrappers.BaseResult[*dtos.ResearchMediaListResponse] {
	junction, err := s.waterBodyResearchRepo.GetByID(waterBodyResearchID)
	if err != nil {
		return wrappers.NewErrorBaseResult[*dtos.ResearchMediaListResponse](fmt.Sprintf("failed to fetch sampling site: %v", err))
	}
	if junction == nil {
		return wrappers.NewErrorBaseResult[*dtos.ResearchMediaListResponse](ErrWaterBodyResearchNotFound.Error())
	}
	if err := canManageSamplingSite(claims, junction); err != nil {
		return wrappers.NewErrorBaseResult[*dtos.ResearchMediaListResponse](err.Error())
	}

	items := make([]*researchs.ResearchMedia, 0, len(request.MediaIDs))
	for _, mediaID := range request.MediaIDs {
		items = append(items, &researchs.ResearchMedia{
			ID:                  uuid.New(),
			WaterBodyResearchID: waterBodyResearchID,
			MediaID:             mediaID,
		})
	}

	linkedIDs, err := s.waterBodyResearchRepo.AddMediaJunctions(ctx, items)
	if err != nil {
		return wrappers.NewErrorBaseResult[*dtos.ResearchMediaListResponse](fmt.Sprintf("failed to link media to the sampling site: %v", err))
	}

	return wrappers.NewSuccessBaseResult(mappers.ToResearchMediaListResponse(waterBodyResearchID, linkedIDs, s.buildMediaURL))
}

func (s *waterBodyResearchService) UnlinkMedia(ctx context.Context, waterBodyResearchID, mediaID uuid.UUID, claims *domservices.TokenClaims) wrappers.BaseResult[bool] {
	junction, err := s.waterBodyResearchRepo.GetByID(waterBodyResearchID)
	if err != nil {
		return wrappers.NewErrorBaseResult[bool](fmt.Sprintf("failed to fetch sampling site: %v", err))
	}
	if junction == nil {
		return wrappers.NewErrorBaseResult[bool](ErrWaterBodyResearchNotFound.Error())
	}
	if err := canManageSamplingSite(claims, junction); err != nil {
		return wrappers.NewErrorBaseResult[bool](err.Error())
	}

	// Media deletion ordering (NFR): remove the junction record from the
	// database first, and only then purge the file from the MGS.
	removed, err := s.waterBodyResearchRepo.RemoveMediaJunction(ctx, waterBodyResearchID, mediaID)
	if err != nil {
		return wrappers.NewErrorBaseResult[bool](fmt.Sprintf("failed to unlink media from the sampling site: %v", err))
	}
	if !removed {
		return wrappers.NewErrorBaseResult[bool](ErrMediaNotLinked.Error())
	}

	if err := s.mediaService.DeleteMediaFile(ctx, mediaID); err != nil {
		// The junction record is already gone; an orphaned MGS file is
		// acceptable per the Media Deletion Ordering NFR. Surface it in the
		// service log so it can be cleaned up manually.
		log.Printf("[WaterBodyResearchService] WARNING: failed to purge media %s from the MGS after unlinking (orphaned file): %v", mediaID, err)
		return wrappers.NewSuccessBaseResult(true)
	}

	return wrappers.NewSuccessBaseResult(true)
}

// buildMediaURL builds the MGS streaming URL for a media file. The MGS serves
// the binary content directly; the BLS only exposes references.
func (s *waterBodyResearchService) buildMediaURL(mediaID uuid.UUID) string {
	return fmt.Sprintf("%s/api/v1/media/%s", s.mediaPublicURL, mediaID)
}

// ---------- Review & Publishing (BDD §7, Admin-only) ----------

// SetInformationArticle updates the informative text attached to a junction
// record. Empty strings are allowed (clearing the article).
func (s *waterBodyResearchService) SetInformationArticle(_ context.Context, waterBodyResearchID uuid.UUID, request dtos.SetInformationArticleRequest) wrappers.BaseResult[*dtos.WaterBodyResearchResponse] {
	junction, err := s.waterBodyResearchRepo.GetByID(waterBodyResearchID)
	if err != nil {
		return wrappers.NewErrorBaseResult[*dtos.WaterBodyResearchResponse](fmt.Sprintf("failed to fetch sampling site: %v", err))
	}
	if junction == nil {
		return wrappers.NewErrorBaseResult[*dtos.WaterBodyResearchResponse](ErrWaterBodyResearchNotFound.Error())
	}

	if err := s.waterBodyResearchRepo.SetInformationArticle(waterBodyResearchID, request.InformationArticle); err != nil {
		return wrappers.NewErrorBaseResult[*dtos.WaterBodyResearchResponse](fmt.Sprintf("failed to update the information article: %v", err))
	}

	updated, err := s.waterBodyResearchRepo.GetByID(waterBodyResearchID)
	if err != nil {
		return wrappers.NewErrorBaseResult[*dtos.WaterBodyResearchResponse](fmt.Sprintf("failed to fetch sampling site: %v", err))
	}

	return wrappers.NewSuccessBaseResult(mappers.ToWaterBodyResearchResponse(updated))
}

// Publish flags a junction as published, requiring at least one attached
// Flow or Turbidity analysis (400 otherwise, BDD §7).
func (s *waterBodyResearchService) Publish(_ context.Context, waterBodyResearchID uuid.UUID) wrappers.BaseResult[*dtos.WaterBodyResearchResponse] {
	junction, err := s.waterBodyResearchRepo.GetByID(waterBodyResearchID)
	if err != nil {
		return wrappers.NewErrorBaseResult[*dtos.WaterBodyResearchResponse](fmt.Sprintf("failed to fetch sampling site: %v", err))
	}
	if junction == nil {
		return wrappers.NewErrorBaseResult[*dtos.WaterBodyResearchResponse](ErrWaterBodyResearchNotFound.Error())
	}

	hasAnalyses, err := s.waterBodyResearchRepo.HasAnalyses(waterBodyResearchID)
	if err != nil {
		return wrappers.NewErrorBaseResult[*dtos.WaterBodyResearchResponse](fmt.Sprintf("failed to verify analyses: %v", err))
	}
	if !hasAnalyses {
		return wrappers.NewErrorBaseResult[*dtos.WaterBodyResearchResponse](ErrResearchNotPublishable.Error())
	}

	if err := s.waterBodyResearchRepo.SetPublished(waterBodyResearchID, true); err != nil {
		return wrappers.NewErrorBaseResult[*dtos.WaterBodyResearchResponse](fmt.Sprintf("failed to publish the sampling site: %v", err))
	}

	updated, err := s.waterBodyResearchRepo.GetByID(waterBodyResearchID)
	if err != nil {
		return wrappers.NewErrorBaseResult[*dtos.WaterBodyResearchResponse](fmt.Sprintf("failed to fetch sampling site: %v", err))
	}

	return wrappers.NewSuccessBaseResult(mappers.ToWaterBodyResearchResponse(updated))
}

// Unpublish flags a previously published junction as not published,
// removing its analyses from the public portal (idempotent).
func (s *waterBodyResearchService) Unpublish(_ context.Context, waterBodyResearchID uuid.UUID) wrappers.BaseResult[*dtos.WaterBodyResearchResponse] {
	junction, err := s.waterBodyResearchRepo.GetByID(waterBodyResearchID)
	if err != nil {
		return wrappers.NewErrorBaseResult[*dtos.WaterBodyResearchResponse](fmt.Sprintf("failed to fetch sampling site: %v", err))
	}
	if junction == nil {
		return wrappers.NewErrorBaseResult[*dtos.WaterBodyResearchResponse](ErrWaterBodyResearchNotFound.Error())
	}

	if err := s.waterBodyResearchRepo.SetPublished(waterBodyResearchID, false); err != nil {
		return wrappers.NewErrorBaseResult[*dtos.WaterBodyResearchResponse](fmt.Sprintf("failed to unpublish the sampling site: %v", err))
	}

	updated, err := s.waterBodyResearchRepo.GetByID(waterBodyResearchID)
	if err != nil {
		return wrappers.NewErrorBaseResult[*dtos.WaterBodyResearchResponse](fmt.Sprintf("failed to fetch sampling site: %v", err))
	}

	return wrappers.NewSuccessBaseResult(mappers.ToWaterBodyResearchResponse(updated))
}
