package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"

	domservices "crimsomlabs.com/waterman/backend/internals/domain/services"
)

const (
	mgsEndpointMedia   = "/api/v1/media"
	mgsUploadFileField = "file"
	httpClientTimeout  = 60 * time.Second
)

// mgsEnvelope mirrors the MGS BaseResult[T] response wrapper
// (fields are PascalCase because no json tags are defined on it).
type mgsEnvelope[T any] struct {
	Data         T       `json:"Data"`
	Success      bool    `json:"Success"`
	ErrorMessage *string `json:"ErrorMessage"`
}

// mgsUploadResponse mirrors the MGS UploadMediaResponse DTO. The current MGS
// exposes only these two fields on upload; full metadata is not available.
type mgsUploadResponse struct {
	ID  string `json:"id"`
	URL string `json:"url"`
}

type mgsMediaService struct {
	baseURL string
	client  *http.Client
}

// NewMediaService creates the infrastructure HTTP client that talks to the
// Media Gateway Service, implementing the MediaService contract.
func NewMediaService(mediaGatewayURL string) domservices.MediaService {
	return &mgsMediaService{
		baseURL: strings.TrimRight(mediaGatewayURL, "/"),
		client:  &http.Client{Timeout: httpClientTimeout},
	}
}

func (s *mgsMediaService) SaveMediaFile(ctx context.Context, fileStream io.Reader, filename, mimeType string) (*domservices.MediaFileMetadata, error) {
	// Generate the boundary upfront so the Content-Type header is known before
	// the request starts, allowing a fully streamed (non-buffered) body.
	boundary := "wf" + strings.ReplaceAll(uuid.New().String(), "-", "")

	pr, pw := io.Pipe()
	go func() {
		writer := multipart.NewWriter(pw)
		if err := writer.SetBoundary(boundary); err != nil {
			pw.CloseWithError(err)
			return
		}
		part, err := writer.CreateFormFile(mgsUploadFileField, filepath.Base(filename))
		if err != nil {
			pw.CloseWithError(err)
			return
		}
		if _, err = io.Copy(part, fileStream); err != nil {
			pw.CloseWithError(err)
			return
		}
		if err := writer.Close(); err != nil {
			pw.CloseWithError(err)
			return
		}
		pw.Close() // EOF signals the request body is complete
	}()

	uploadURL := fmt.Sprintf("%s%s", s.baseURL, mgsEndpointMedia)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, uploadURL, pr)
	if err != nil {
		return nil, fmt.Errorf("failed to build MGS upload request: %w", err)
	}
	req.Header.Set("Content-Type", "multipart/form-data; boundary="+boundary)

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to reach the MGS: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return nil, fmt.Errorf("MGS upload failed with status %d: %s", resp.StatusCode, string(body))
	}

	var uploadEnvelope mgsEnvelope[mgsUploadResponse]
	if err := json.NewDecoder(resp.Body).Decode(&uploadEnvelope); err != nil {
		return nil, fmt.Errorf("failed to decode MGS upload response: %w", err)
	}
	if !uploadEnvelope.Success {
		return nil, errors.New("MGS upload was not successful")
	}

	mediaID, err := uuid.Parse(uploadEnvelope.Data.ID)
	if err != nil {
		return nil, fmt.Errorf("MGS returned a malformed media ID: %w", err)
	}

	// The current MGS upload response only carries the ID (and an access URL);
	// the rest of the metadata is unknown to the BLS.
	return &domservices.MediaFileMetadata{ID: mediaID}, nil
}

func (s *mgsMediaService) DeleteMediaFile(ctx context.Context, mediaID uuid.UUID) error {
	deleteURL := fmt.Sprintf("%s%s/%s", s.baseURL, mgsEndpointMedia, mediaID)
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, deleteURL, nil)
	if err != nil {
		return fmt.Errorf("failed to build MGS delete request: %w", err)
	}

	resp, err := s.client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to reach the MGS: %w", err)
	}
	defer resp.Body.Close()

	// 200: deleted. 404: already gone (idempotent purge); both are success.
	if resp.StatusCode == http.StatusNotFound {
		return nil
	}
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return fmt.Errorf("MGS delete failed with status %d: %s", resp.StatusCode, string(body))
	}

	return nil
}
