# Media Gateway Service (MGS) Integration Architecture

## Overview

The Business Logic Service (BLS - Waterman) is completely decoupled from binary file storage. All media files (images, videos) associated with Water Bodies or Field Researches are managed by the external Media Gateway Service (MGS). 

To interact with the MGS, the BLS implements an internal `MediaService` using the Onion Architecture pattern. The Domain layer defines the contract (interface), while the Infrastructure layer implements the HTTP communication using the provided environment configuration.

## Environment Configuration

The BLS requires the following environment variable to locate and communicate with the MGS:

*   `MEDIA_GATEWAY_URL`: The base URL of the MGS instance (e.g., `http://mgs_service:5000` in Docker Compose).

## 1. Domain Layer (The Contract)

The domain layer dictates *what* the application needs to do with media, without knowing *how* it happens over HTTP. This contract is defined in the `internals/domain/services` directory.

### Location: `internals/domain/services/media_service.go`

```go
package services

import (
	"context"
	"io"

	"github.com/google/uuid"
)

// MediaFileMetadata represents the metadata the MGS can report about a file
// it manages. NOTE: the current MGS upload endpoint only returns the file ID
// (plus an access URL); the remaining fields are filled by the callers when
// known and are not authoritative MGS data.
type MediaFileMetadata struct {
	ID            uuid.UUID `json:"id"`
	OriginalName  string    `json:"original_name"`
	MimeType      string    `json:"mime_type"`
	FileSizeBytes int64     `json:"file_size_bytes"`
	CreatedAt     string    `json:"created_at"`
}

// MediaService defines the required operations for interacting with the MGS.
type MediaService interface {
	// SaveMediaFile acts as a proxy for uploading files to the MGS. The BLS
	// never stores binaries: the stream is forwarded to the MGS and the
	// resulting MediaFile ID is returned (other fields may be empty).
	SaveMediaFile(ctx context.Context, fileStream io.Reader, filename, mimeType string) (*MediaFileMetadata, error)

	// DeleteMediaFile instructs the MGS to permanently remove a file. A file
	// that no longer exists on the MGS is treated as successfully removed.
	DeleteMediaFile(ctx context.Context, mediaID uuid.UUID) error
}
```

> NOTE (2026-11-08): `GetMediaFile` was intentionally removed from the
> contract. The MGS serves the binary content directly
> (`GET {MGS}/api/v1/media/{id}`), so the BLS only stores and exposes opaque
> UUID references plus client-facing MGS access URLs; it never fetches media
> on behalf of clients. Uploads are fully streamed (`io.Reader`) instead of
> buffering the bytes in memory.

## 2. Infrastructure Layer (The Implementation)

The infrastructure layer is responsible for the actual HTTP calls to the `MEDIA_GATEWAY_URL`. It implements the `MediaService` interface.

### Location: `internals/infrastructure/services/media_service_impl.go`

This struct will contain an HTTP client and the base URL injected from the environment variables.

*   **Initialization:** The service is instantiated during the application bootstrap phase, pulling `MEDIA_GATEWAY_URL` from the OS environment.
*   **Execution:** 
    *   `GetMediaFile`: Makes a `GET {MEDIA_GATEWAY_URL}/api/v1/media/{id}` request and unmarshals the response into `MediaFileDTO`.
    *   `DeleteMediaFile`: Makes a `DELETE {MEDIA_GATEWAY_URL}/api/v1/media/{id}` request.
    *   `SaveMediaFile`: Constructs a `multipart/form-data` payload and makes a `POST {MEDIA_GATEWAY_URL}/api/v1/media` request.

## 3. Application Layer Usage (Use Cases)

When a Controller receives a request to link or retrieve media for a Water Body, the Application service will orchestrate the data.

### Example Interaction Flow (Deleting a Water Body's Media)
1. The Admin requests to unlink and delete an image from a Water Body.
2. The `WaterBodyApplicationService` receives the request.
3. The Application Service calls `mediaService.DeleteMediaFile(ctx, mediaID)`.
4. If the MGS returns a 200 OK, the Application Service calls the Database Repository to delete the local junction record (e.g., `water_body_media` table).
5. The transaction commits, ensuring the BLS database and the external MGS stay in sync.