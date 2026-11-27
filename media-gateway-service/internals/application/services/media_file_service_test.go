package services

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/uuid"

	"crimsomlabs.com/waterman/internals/domain/models"
	"crimsomlabs.com/waterman/internals/domain/repositories"
	"crimsomlabs.com/waterman/internals/domain/utils/wrappers"
)

// fakeMediaRepo is a minimal in-memory stand-in for the GORM repository.
type fakeMediaRepo struct {
	created   *models.MediaFile
	record    *models.MediaFile
	deleted   bool
	captured  *wrappers.SearchQuery
	listValue wrappers.PagedResult[*models.MediaFile]
}

func (f *fakeMediaRepo) Create(mediaFile *models.MediaFile) error {
	f.created = mediaFile
	return nil
}

func (f *fakeMediaRepo) GetByID(id string) (*models.MediaFile, error) {
	return f.record, nil
}

func (f *fakeMediaRepo) List(searchQuery *wrappers.SearchQuery) (wrappers.PagedResult[*models.MediaFile], error) {
	f.captured = searchQuery
	return f.listValue, nil
}

func (f *fakeMediaRepo) GetByIDs(ids []string) (wrappers.PagedResult[*models.MediaFile], error) {
	return f.listValue, nil
}

func (f *fakeMediaRepo) Update(id string, mediaFile *models.MediaFile) error {
	return nil
}

func (f *fakeMediaRepo) Delete(id string) error {
	f.deleted = true
	return nil
}

func newTestService(t *testing.T, repo repositories.IMediaFileRepository) (IMediaFileService, string) {
	t.Helper()
	storageDir := t.TempDir()
	return NewMediaFileService(repo, storageDir, "http://localhost:5001"), storageDir
}

func TestMediaFileServiceUploadStoresFileAndRecord(t *testing.T) {
	repo := &fakeMediaRepo{}
	service, storageDir := newTestService(t, repo)

	content := strings.NewReader("river photo bytes")
	result := service.Upload(content, "river.jpg", "image/jpeg", int64(len("river photo bytes")))

	if !result.Success {
		t.Fatalf("expected successful upload, got error: %v", result.ErrorMessage)
	}
	if result.Data.ID == "" {
		t.Fatal("expected a media ID in the response")
	}
	if _, err := uuid.Parse(result.Data.ID); err != nil {
		t.Errorf("expected a valid UUID media ID, got %q", result.Data.ID)
	}
	expectedURL := "http://localhost:5001/api/v1/media/" + result.Data.ID
	if result.Data.URL != expectedURL {
		t.Errorf("expected URL %q, got %q", expectedURL, result.Data.URL)
	}

	// The DB record must keep the client-facing metadata.
	if repo.created == nil {
		t.Fatal("expected the repository to receive a Create call")
	}
	if repo.created.OriginalName != "river.jpg" || repo.created.MimeType != "image/jpeg" {
		t.Errorf("unexpected record metadata: %+v", repo.created)
	}
	if repo.created.FileSizeBytes != int64(len("river photo bytes")) {
		t.Errorf("unexpected file size: %d", repo.created.FileSizeBytes)
	}

	// The binary must land on disk under the storage dir, named <id>.<ext>.
	if _, err := os.Stat(repo.created.StoragePath); err != nil {
		t.Fatalf("expected the uploaded file on disk at %s: %v", repo.created.StoragePath, err)
	}
	if !strings.HasPrefix(filepath.Base(repo.created.StoragePath), result.Data.ID) {
		t.Errorf("expected the stored file to be named after the media ID, got %s", filepath.Base(repo.created.StoragePath))
	}
	if !strings.HasPrefix(repo.created.StoragePath, storageDir) {
		t.Errorf("expected the file inside the storage dir %s, got %s", storageDir, repo.created.StoragePath)
	}
}

func TestMediaFileServiceUploadFailsWhenDiskUnwritable(t *testing.T) {
	repo := &fakeMediaRepo{}
	storageDir := t.TempDir()

	// A regular file used as directory makes os.Create fail.
	blocker := filepath.Join(storageDir, "blocker.txt")
	if err := os.WriteFile(blocker, []byte("x"), 0644); err != nil {
		t.Fatalf("failed to prepare blocker file: %v", err)
	}

	service := NewMediaFileService(repo, blocker, "http://localhost:5001")
	result := service.Upload(strings.NewReader("data"), "photo.png", "image/png", 4)

	if result.Success {
		t.Fatal("expected the upload to fail")
	}
	if result.ErrorMessage == nil || !strings.Contains(*result.ErrorMessage, "failed to create file on disk") {
		t.Errorf("unexpected error message: %v", result.ErrorMessage)
	}
	if repo.created != nil {
		t.Error("expected no DB record to be created on disk failure")
	}
}

func TestMediaFileServiceGetByID(t *testing.T) {
	repo := &fakeMediaRepo{}
	service, _ := newTestService(t, repo)

	repo.record = &models.MediaFile{ID: uuid.New(), OriginalName: "lake.jpg", MimeType: "image/jpeg"}

	found := service.GetByID(repo.record.ID.String())
	if !found.Success || found.Data == nil || found.Data.OriginalName != "lake.jpg" {
		t.Errorf("expected the stored record, got: %+v", found)
	}

	repo.record = nil
	missing := service.GetByID(uuid.New().String())
	if missing.Success || missing.ErrorMessage == nil || *missing.ErrorMessage != "media file not found" {
		t.Errorf("expected a 'media file not found' failure, got: %+v", missing)
	}
}

func TestMediaFileServiceDeleteRemovesFileFromDisk(t *testing.T) {
	repo := &fakeMediaRepo{}
	service, _ := newTestService(t, repo)

	// Upload first so a real file exists on disk.
	upload := service.Upload(strings.NewReader("data"), "photo.png", "image/png", 4)
	if !upload.Success {
		t.Fatalf("failed to prepare upload: %v", upload.ErrorMessage)
	}
	repo.record = repo.created

	deleted := service.Delete(upload.Data.ID)
	if !deleted.Success {
		t.Fatalf("expected successful delete, got: %v", deleted.ErrorMessage)
	}
	if !repo.deleted {
		t.Error("expected the repository Delete call")
	}
	if _, err := os.Stat(repo.created.StoragePath); !os.IsNotExist(err) {
		t.Error("expected the file to be removed from disk")
	}
}

func TestMediaFileServiceListPassesQueryThrough(t *testing.T) {
	repo := &fakeMediaRepo{}
	service, _ := newTestService(t, repo)

	repo.listValue = wrappers.PagedResult[*models.MediaFile]{
		Data:       []*models.MediaFile{{ID: uuid.New()}},
		TotalCount: 42,
		PageNumber: 3,
		PageSize:   20,
		Success:    true,
	}

	result := service.List(wrappers.NewSearchQuery("river", 3, 20))
	if !result.Success || result.TotalCount != 42 || result.PageNumber != 3 || result.PageSize != 20 {
		t.Errorf("unexpected paged result: %+v", result)
	}
	if repo.captured == nil || repo.captured.SearchTerm != "river" {
		t.Errorf("expected the search query to reach the repository, got %+v", repo.captured)
	}

	// A nil query must not panic: the service supplies the defaults.
	defaulted := service.List(nil)
	if !defaulted.Success || defaulted.PageNumber != 3 {
		t.Errorf("expected passthrough of the repo result, got %+v", defaulted)
	}
}
