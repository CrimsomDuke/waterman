-- +goose Up
-- SQL in this section is executed when the migration is applied.

-- 1. IS_PUBLISHED COLUMN ON WATER BODY RESEARCH (Review & Publishing workflow)
ALTER TABLE water_body_researches
    ADD COLUMN is_published BOOLEAN NOT NULL DEFAULT FALSE;

-- 2. WATER BODY MEDIA TABLE (Junction: WaterBody <-> MediaFile IDs handled by the MGS)
CREATE TABLE water_body_media (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    water_body_id UUID NOT NULL,
    media_id UUID NOT NULL,
    CONSTRAINT fk_wbm_water_body FOREIGN KEY (water_body_id) REFERENCES water_bodies(id) ON DELETE CASCADE,
    CONSTRAINT uq_wbm_water_body_media UNIQUE (water_body_id, media_id)
);

-- 3. RESEARCH MEDIA TABLE (Junction: WaterBodyResearch <-> MediaFile IDs handled by the MGS)
CREATE TABLE research_media (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    water_body_research_id UUID NOT NULL,
    media_id UUID NOT NULL,
    CONSTRAINT fk_rm_water_body_research FOREIGN KEY (water_body_research_id) REFERENCES water_body_researches(id) ON DELETE CASCADE,
    CONSTRAINT uq_rm_water_body_research_media UNIQUE (water_body_research_id, media_id)
);

-- INDEXES FOR PERFORMANCE (unique constraints already cover the leading FK columns)
CREATE INDEX idx_water_body_media_water_body_id ON water_body_media(water_body_id);
CREATE INDEX idx_research_media_water_body_research_id ON research_media(water_body_research_id);


-- +goose Down
-- SQL in this section is executed when the migration is rolled back.

DROP TABLE IF EXISTS research_media;
DROP TABLE IF EXISTS water_body_media;
ALTER TABLE water_body_researches
    DROP COLUMN IF EXISTS is_published;
