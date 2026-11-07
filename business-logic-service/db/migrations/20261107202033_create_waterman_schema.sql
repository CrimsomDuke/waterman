-- +goose Up
-- SQL in this section is executed when the migration is applied.

-- Enable UUID extension if not enabled
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- 1. ROLES TABLE
CREATE TABLE roles (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    role_name VARCHAR(50) NOT NULL UNIQUE
);

-- 2. USERS TABLE
CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    role_id UUID NOT NULL,
    username VARCHAR(100) NOT NULL UNIQUE,
    first_name VARCHAR(100) NOT NULL,
    last_name VARCHAR(100) NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    creation_date TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    last_login_date TIMESTAMPTZ NULL,
    CONSTRAINT fk_users_role FOREIGN KEY (role_id) REFERENCES roles(id) ON DELETE RESTRICT
);

-- 3. RESEARCHERS TABLE
CREATE TABLE researchers (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL,
    first_name VARCHAR(100) NOT NULL,
    last_name VARCHAR(100) NOT NULL,
    CONSTRAINT fk_researchers_user FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

-- 4. DEPARTAMENTOS TABLE
CREATE TABLE departamentos (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(150) NOT NULL
);

-- 5. MUNICIPIOS TABLE
CREATE TABLE municipios (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    departamento_id UUID NOT NULL,
    name VARCHAR(150) NOT NULL,
    CONSTRAINT fk_municipios_departamento FOREIGN KEY (departamento_id) REFERENCES departamentos(id) ON DELETE CASCADE
);

-- 6. COMMUNITIES TABLE
CREATE TABLE communities (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    municipio_id UUID NOT NULL,
    name VARCHAR(150) NOT NULL,
    CONSTRAINT fk_communities_municipio FOREIGN KEY (municipio_id) REFERENCES municipios(id) ON DELETE CASCADE
);

-- 7. WATER BODIES TABLE
CREATE TABLE water_bodies (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    community_id UUID NOT NULL,
    name VARCHAR(150) NOT NULL,
    type VARCHAR(50) NOT NULL,
    long NUMERIC(10, 7) NOT NULL,
    lat NUMERIC(10, 7) NOT NULL,
    width NUMERIC(10, 2) NULL,
    height NUMERIC(10, 2) NULL,
    CONSTRAINT fk_water_bodies_community FOREIGN KEY (community_id) REFERENCES communities(id) ON DELETE RESTRICT
);

-- 8. FIELD RESEARCH TABLE (Salidas de Campo)
CREATE TABLE field_researches (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    researcher_id UUID NOT NULL,
    name VARCHAR(200) NOT NULL,
    start_date TIMESTAMPTZ NOT NULL,
    end_date TIMESTAMPTZ NULL,
    description TEXT NULL,
    CONSTRAINT fk_field_researches_researcher FOREIGN KEY (researcher_id) REFERENCES researchers(id) ON DELETE RESTRICT
);

-- 9. WATER BODY RESEARCH TABLE (Junction table for sampling trip)
CREATE TABLE water_body_researches (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    water_body_id UUID NOT NULL,
    field_research_id UUID NOT NULL,
    information_article TEXT NULL,
    CONSTRAINT fk_wbr_water_body FOREIGN KEY (water_body_id) REFERENCES water_bodies(id) ON DELETE RESTRICT,
    CONSTRAINT fk_wbr_field_research FOREIGN KEY (field_research_id) REFERENCES field_researches(id) ON DELETE CASCADE
);

-- 10. TURBIDITY ANALYSIS TABLE (Análisis de Turbidez)
CREATE TABLE turbidity_analyses (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    water_body_research_id UUID NOT NULL,
    date TIMESTAMPTZ NOT NULL,
    ntu NUMERIC(8, 2) NOT NULL,
    CONSTRAINT fk_turbidity_wbr FOREIGN KEY (water_body_research_id) REFERENCES water_body_researches(id) ON DELETE CASCADE
);

-- 11. FLOW ANALYSIS TABLE (Análisis de Caudal: Q = A * V)
CREATE TABLE flow_analyses (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    water_body_research_id UUID NOT NULL,
    date TIMESTAMPTZ NOT NULL,
    recorded_water_speed NUMERIC(8, 2) NOT NULL,
    width_sample_site NUMERIC(8, 2) NOT NULL,
    height_sample_site NUMERIC(8, 2) NOT NULL,
    sample_site_section NUMERIC(8, 2) NOT NULL,
    calculated_flow_q NUMERIC(10, 3) NOT NULL,
    CONSTRAINT fk_flow_wbr FOREIGN KEY (water_body_research_id) REFERENCES water_body_researches(id) ON DELETE CASCADE
);

-- INDEXES FOR PERFORMANCE
CREATE INDEX idx_users_role_id ON users(role_id);
CREATE INDEX idx_researchers_user_id ON researchers(user_id);
CREATE INDEX idx_municipios_departamento_id ON municipios(departamento_id);
CREATE INDEX idx_communities_municipio_id ON communities(municipio_id);
CREATE INDEX idx_water_bodies_community_id ON water_bodies(community_id);
CREATE INDEX idx_field_researches_researcher_id ON field_researches(researcher_id);
CREATE INDEX idx_wbr_water_body_id ON water_body_researches(water_body_id);
CREATE INDEX idx_wbr_field_research_id ON water_body_researches(field_research_id);
CREATE INDEX idx_turbidity_wbr_id ON turbidity_analyses(water_body_research_id);
CREATE INDEX idx_flow_wbr_id ON flow_analyses(water_body_research_id);


-- +goose Down
-- SQL in this section is executed when the migration is rolled back.

DROP TABLE IF EXISTS flow_analyses;
DROP TABLE IF EXISTS turbidity_analyses;
DROP TABLE IF EXISTS water_body_researches;
DROP TABLE IF EXISTS field_researches;
DROP TABLE IF EXISTS water_bodies;
DROP TABLE IF EXISTS communities;
DROP TABLE IF EXISTS municipios;
DROP TABLE IF EXISTS departamentos;
DROP TABLE IF EXISTS researchers;
DROP TABLE IF EXISTS users;
DROP TABLE IF EXISTS roles;