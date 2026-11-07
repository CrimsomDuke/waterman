-- +goose Up
CREATE TABLE media_files (
    id UUID PRIMARY KEY,
    original_name VARCHAR(255) NOT NULL,
    mime_type VARCHAR(100) NOT NULL,
    file_size_bytes BIGINT NOT NULL,
    storage_path VARCHAR(500) NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_media_files_created_at ON media_files(created_at);


-- +goose Down
DROP INDEX IF EXISTS idx_media_files_created_at;
DROP TABLE IF EXISTS media_files;