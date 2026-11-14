# Waterman - Business Logic Service (Backend)

## Context for AI Agents

This document tracks the implementation of the backend APIs for the "Waterman" system (Water Quality Control).
The backend ecosystem consists of two microservices:

1. **Media Gateway Service (MGS):** Already built and running independently. Acts as an object storage service. It stores files and returns a `MediaFile` record (ID, original_name, mime_type, file_size_bytes, storage_path, created_at). It does not use polymorphic fields or know about Waterman entities. 

2. **Business Logic Service (Waterman):** The focus of this tracker. Built in Go, using GORM, PostgreSQL, and Gin. It handles core domain logic, flow/turbidity calculations, user management, and JWT authentication. 

**Cross-Service Media Flow:** To attach images/videos to a Water Body (or to a sampling research), the client frontend sends the raw file(s) to the **Waterman service**, which acts as a proxy: it streams the file to the MGS (`POST {MEDIA_GATEWAY_URL}/api/v1/media`). The current MGS upload response only carries the new `MediaFile.ID` (plus an access URL); it does not return full metadata. Waterman then stores the `MediaFile.ID`s in its junction tables (e.g., `water_body_media`, `research_media`) to maintain the relationship. Media files themselves are **served directly by the MGS** (`GET {MGS}/api/v1/media/{id}` streams the bytes); the clients consume MGS URLs for display/download. Waterman never persists or processes binary content.

**Checklist Convention:** Once a scenario is implemented, change its `- [ ]` checkbox to `- [x]` and optionally append a short completion note, e.g. `- [x] **Scenario: ...** (done 2026-11-08, commit abc123)`. Never rewrite or delete the Given/When/Then text of a scenario.

## Non-Functional Requirements (NFRs)

- [x] **Authentication:** Handled via JSON Web Tokens (JWT). Passwords must be hashed using bcrypt before storage. (done 2026-11-08)
- [x] **Authorization:** A JWT validation middleware must intercept protected routes. It must inject the UserID and Role (Admin vs. Technician) into the Gin context. The token must also carry the `ResearcherID` claim (for Technicians) so the Application layer can enforce trip ownership checks without extra queries. (done 2026-11-08)
- [x] **Calculated Fields:** Domain logic (like Flow Q = A*V and NTU categorization) must be executed in the Application layer before persisting to the Database. (done 2026-11-08; §6: the analysis service invokes FlowAnalysis.CalculateFlow()/GetQualityStatus() in the Application layer before persisting; verified live with recalculated updates)
- [x] **Soft Deletes / Restrictions:** Enforce strict domain rules (e.g., cannot delete field trips if they have samples). (done 2026-11-08; technician deletion, water body deletion and field research edit/delete restrictions all enforced and verified)
- [x] **Service Decoupling:** Waterman must not store or process binary file content itself. It only accepts multipart uploads proxied straight through to the MGS (via its Infrastructure `MediaService` HTTP client), and thereafter only stores UUID references to files managed by the MGS. (done 2026-11-08)
- [x] **Media Deletion Ordering:** When removing media relationships, junction records are always deleted from the Waterman database FIRST, and only afterwards is the file purged from the MGS. Orphaned files in the MGS are acceptable and can be cleaned up manually. (done 2026-11-08; verified with a live MGS purge)

## Behavior-Driven Development (BDD) Use Cases

### 1. Authentication & Security

- [x] **Scenario: Token Generation (Login)** (done 2026-11-08)
  - **Given** a registered user with a valid username and password
  - **When** they request to login via the authentication endpoint
  - **Then** the system verifies the bcrypt password hash against the database
  - **And** generates a signed JWT containing their UserID and Role
  - **And** returns the token to the client.

- [x] **Scenario: Reject Invalid Login** (done 2026-11-08)
  - **Given** a user attempting to login
  - **When** they provide an incorrect password or non-existent username
  - **Then** the system rejects the request with a 401 Unauthorized status.

- [x] **Scenario: Middleware Token Validation (Success)** (done 2026-11-08)
  - **Given** a client making a request to a protected endpoint
  - **When** they include a valid, unexpired JWT in the Authorization header
  - **Then** the middleware decodes the token, attaches the user context to the request, and proceeds.

- [x] **Scenario: Middleware Token Validation (Failure)** (done 2026-11-08)
  - **Given** a client making a request to a protected endpoint
  - **When** they include an expired, malformed, or missing JWT
  - **Then** the middleware aborts the request with a 401 Unauthorized status.

### 2. User & Role Management (Admin)

- [x] **Scenario: Seed Initial Admin User** (done 2026-11-08)
  - **Given** a fresh deployment with an empty users table
  - **When** the service starts (bootstrap phase)
  - **Then** the system creates the base Roles and an initial Admin user, whose credentials are provided via environment configuration
  - **And** no duplicate is created if the Admin already exists.

- [x] **Scenario: Create Admin User** (done 2026-11-08)
  - **Given** an authenticated Admin
  - **When** they submit a payload to create a new Admin user
  - **Then** the system hashes the password and persists the new User with the Admin RoleID.

- [x] **Scenario: Create Technician User** (done 2026-11-08)
  - **Given** an authenticated Admin
  - **When** they submit a payload to create a new Technician user
  - **Then** the system hashes the password, persists the User with the Technician RoleID, and creates an associated Researcher record.

- [x] **Scenario: List All Users** (done 2026-11-08)
  - **Given** an authenticated Admin
  - **When** they request the list of users
  - **Then** the system returns a paginated list of all users, omitting password hashes.

- [x] **Scenario: Update User Profile** (done 2026-11-08)
  - **Given** an authenticated Admin
  - **When** they submit an update for a user's first name or last name
  - **Then** the system updates the User record and the associated Researcher record (if applicable).

- [x] **Scenario: Expose Researcher ID on User Payloads** (done 2026-11-08; researcher_id returned on Create, GetByID, List and Update; key point: Researchers are never created via a dedicated endpoint — creating a Technician user via POST /users auto-creates the associated Researcher record)
  - **Given** an Admin consuming the users API (e.g. to build a technician picker)
  - **When** they create, retrieve or list Technician users
  - **Then** the payload includes the `researcher_id` of the Researcher record auto-created along the Technician (omitted for Admins).

- [x] **Scenario: Filter Users by Role** (done 2026-11-08; GET /users?role=TECHNICIAN|ADMINISTRATOR, invalid values rejected with 400)
  - **Given** an authenticated Admin
  - **When** they request the list of users with a `role` query parameter
  - **Then** the system returns only the users whose role matches the requested role.

- [x] **Scenario: Deactivate/Delete User** (done 2026-11-08)
  - **Given** an authenticated Admin
  - **When** they request to delete or deactivate a user
  - **Then** the system restricts deletion if the user is a Technician linked to existing FieldResearches, or safely deletes/deactivates them otherwise.

### 3. Location Management (Admin)

- [x] **Scenario: Create Departamento** (done 2026-11-08)
  - **Given** an authenticated Admin
  - **When** they submit a valid name for a Departamento
  - **Then** the system creates and returns the new Departamento.

- [x] **Scenario: List Departamentos** (done 2026-11-08)
  - **Given** an authenticated Admin
  - **When** they request all Departamentos
  - **Then** the system returns a list of Departamentos.

- [x] **Scenario: Create Municipio** (done 2026-11-08)
  - **Given** an authenticated Admin
  - **When** they submit a Municipio payload including a valid DepartamentoID
  - **Then** the system creates the Municipio linked to the Departamento.

- [x] **Scenario: List Municipios by Departamento** (done 2026-11-08)
  - **Given** an authenticated Admin
  - **When** they request Municipios filtered by a specific DepartamentoID
  - **Then** the system returns the filtered list of Municipios.

- [x] **Scenario: Create Community** (done 2026-11-08)
  - **Given** an authenticated Admin
  - **When** they submit a Community payload including a valid MunicipioID
  - **Then** the system creates the Community linked to the Municipio.

- [x] **Scenario: List Communities by Municipio** (done 2026-11-08)
  - **Given** an authenticated Admin
  - **When** they request Communities filtered by a specific MunicipioID
  - **Then** the system returns the filtered list of Communities.

### 4. Water Body Management (Admin)

- [x] **Scenario: Proxy-Upload Media File** (done 2026-11-08)
  - **Given** any authenticated user (Admin or Technician)
  - **When** they submit a multipart upload to `POST /api/v1/media` through the Waterman service
  - **Then** the file is streamed straight to the MGS, which stores it and returns the new MediaFile ID
  - **And** the Waterman service returns the ID along with the client-provided file descriptor (name, mime type, size), never storing the bytes.

- [x] **Scenario: Reject Proxy-Upload when MGS is Unreachable** (done 2026-11-08; verified live by stopping the MGS: returns 500 "failed to store file on the Media Gateway Service: failed to reach the MGS: ... connection refused"; fast-fail before persisting anything, and the gallery read stays 200 since it only touches BLS junction data)
  - **Given** any authenticated user
  - **When** they submit a multipart upload while the MGS is down or unreachable
  - **Then** the Waterman service returns a 500 status with an explanatory error and no binary content is stored anywhere.

- [x] **Scenario: Create Water Body** (done 2026-11-08)
  - **Given** an authenticated Admin
  - **When** they submit a Water Body payload (Name, Type, Coordinates, CommunityID)
  - **Then** the system validates the WaterBodyType (River, Lake, Stream, Wetland)
  - **And** persists the new Water Body.

- [x] **Scenario: List Water Bodies** (done 2026-11-08)
  - **Given** an authenticated Admin
  - **When** they request the list of all Water Bodies
  - **Then** the system returns a paginated list of Water Bodies.

- [x] **Scenario: Update Water Body Details** (done 2026-11-08)
  - **Given** an authenticated Admin
  - **When** they submit updated coordinates or types for an existing Water Body
  - **Then** the system updates and returns the modified Water Body.

- [x] **Scenario: Delete Water Body** (done 2026-11-08)
  - **Given** an authenticated Admin
  - **When** they request to delete a Water Body
  - **Then** the system restricts deletion if the Water Body is linked to any WaterBodyResearch, or deletes it if unlinked.

- [x] **Scenario: Link Media Gallery to Water Body** (done 2026-11-08)
  - **Given** an authenticated Admin
  - **When** they submit a payload containing MediaFile IDs (previously uploaded through the BLS proxy to the Media Gateway Service) to associate with a Water Body
  - **Then** the system validates the Water Body exists
  - **And** creates junction records linking the Water Body ID to the external MediaFile IDs (stored as opaque UUIDs; no extra MGS existence check is performed).

- [x] **Scenario: Unlink Media from Water Body** (done 2026-11-08; junction deleted first, then live MGS purge verified)
  - **Given** an authenticated Admin
  - **When** they request to remove a specific MediaFile ID from a Water Body gallery
  - **Then** the system deletes the junction record first
  - **And** only after the database deletion succeeds, it purges the file from the MGS.

- [x] **Scenario: List Water Body Media Gallery** (done 2026-11-08; GET /water-bodies/:id/media, available to any authenticated user; returns opaque MediaFile IDs plus access URLs pointing at the MGS, which serves the bytes directly)
  - **Given** an authenticated user (Admin or Technician)
  - **When** they request the media gallery of a Water Body
  - **Then** the system returns the linked MediaFile IDs and their MGS access URLs
  - **And** the Waterman service never reads nor streams the binary content itself.
  - **And** the request is rejected with 404 when the Water Body does not exist.

- [x] **Scenario: Retrieve Water Body by ID** (done 2026-11-08; GET /water-bodies/:id, available to any authenticated user; 404 on unknown ID, 400 on malformed ID)
  - **Given** an authenticated user (Admin or Technician)
  - **When** they request an existing Water Body by ID
  - **Then** the system returns the Water Body details.
  - **And** the request is rejected with 404 when the Water Body does not exist.

### 5. Field Research Scheduling (Admin)

- [x] **Scenario: Create Field Research Trip** (done 2026-11-08; admin submits the technician's User ID, resolved to its Researcher record)
  - **Given** an authenticated Admin
  - **When** they submit a Field Research payload (Name, Start Date, TechnicianID)
  - **Then** the system verifies the TechnicianID exists
  - **And** persists the new Field Research trip.

- [x] **Scenario: Assign Water Body to Field Research** (done 2026-11-08; duplicates rejected with 400)
  - **Given** an authenticated Admin
  - **When** they link a Water Body to a Field Research trip
  - **Then** the system creates a junction record in WaterBodyResearch.

- [x] **Scenario: Update Field Research (Unrestricted)** (done 2026-11-08)
  - **Given** an authenticated Admin
  - **When** they attempt to update dates or description of a Field Research trip that has NO sampling analyses attached
  - **Then** the system successfully applies the updates.

- [x] **Scenario: Update Field Research (Restricted)** (done 2026-11-08)
  - **Given** an authenticated Admin
  - **When** they attempt to update a Field Research trip that HAS existing Turbidity or Flow analyses
  - **Then** the system blocks the update and returns a 400 Bad Request indicating the domain rule violation.

- [x] **Scenario: Delete Field Research (Unrestricted)** (done 2026-11-08)
  - **Given** an authenticated Admin
  - **When** they attempt to delete a Field Research trip with NO sampling analyses
  - **Then** the system deletes the trip and its associated empty WaterBodyResearch junction records.

- [x] **Scenario: Delete Field Research (Restricted)** (done 2026-11-08)
  - **Given** an authenticated Admin
  - **When** they attempt to delete a Field Research trip that HAS existing Turbidity or Flow analyses
  - **Then** the system blocks the deletion and returns a 400 Bad Request.

- [x] **Scenario: List All Field Researches (Admin)** (done 2026-11-08; filters: Departamento, Water Body, Technician, search)
  - **Given** an authenticated Admin
  - **When** they request a list of Field Researches
  - **Then** the system returns all trips, optionally filtered by Departamento, Water Body, or Technician.

- [x] **Scenario: Retrieve Field Research by ID** (done 2026-11-08; GET /field-researches/:id, Admin-only; includes researcher_id and the assigned water_body_ids; 404 on unknown ID, 403 for non-Admins)
  - **Given** an authenticated Admin
  - **When** they request an existing Field Research by ID
  - **Then** the system returns the trip details, its Researcher and its assigned Water Bodies.
  - **And** the request is rejected with 404 when the trip does not exist.

### 6. Sampling & Analyses (Technician)

- [x] **Scenario: View Assigned Field Researches (Technician)** (done 2026-11-08; GET /field-researches is role-aware: Technicians get ONLY their own trips via the JWT ResearcherID claim, which overrides any client-provided technicianId filter)
  - **Given** an authenticated Technician
  - **When** they request their Field Researches
  - **Then** the system uses their JWT context to return ONLY trips assigned to their specific ResearcherID.

- [x] **Scenario: Register Flow Analysis** (done 2026-11-08; POST /water-body-researches/:id/flow-analyses; verified Area=4.5, FlowQ=9 for speed=2/width=3/height=1.5; admin 403, foreign technician 403, non-existent site 404, negative measurements 400)
  - **Given** an authenticated Technician
  - **When** they submit a Flow Analysis payload (RecordedWaterSpeed, WidthSampleSite, HeightSampleSite) for a specific WaterBodyResearchID
  - **Then** the system verifies the WaterBodyResearch belongs to a Field Research trip assigned to the Technician's ResearcherID (rejecting with 403 Forbidden otherwise)
  - **And** calculates SampleSiteSection (Area = Width * Height)
  - **And** calculates CalculatedFlowQ (Q = Area * Speed)
  - **And** persists the record.

- [x] **Scenario: Update Flow Analysis** (done 2026-11-08; PUT /analyses/flow/:analysisId; verified recalc (speed 2→4, depth 1.5→2 → Area=6, FlowQ=24); admin/non-owner updates rejected with 403)
  - **Given** an authenticated Technician
  - **When** they submit updated measurements for their own existing Flow Analysis
  - **Then** the system recalculates Area and FlowQ before persisting the updates.

- [x] **Scenario: Delete Flow Analysis** (done 2026-11-08; DELETE /analyses/flow/:analysisId; owner 200, re-delete 404, other technician 403, Admin may delete any record)
  - **Given** an authenticated Technician or Admin
  - **When** they request to delete their own specific Flow Analysis record
  - **Then** the system removes the record from the database.

- [x] **Scenario: Register Turbidity Analysis** (done 2026-11-08; POST /water-body-researches/:id/turbidity-analyses; response includes the textual quality_status from the NTU bracket rules; NTU=60 -> "Agua muy turbia"; negative NTU 400, admin 403)
  - **Given** an authenticated Technician
  - **When** they submit a Turbidity Analysis payload (NTU value, Date) for a specific WaterBodyResearchID
  - **Then** the system verifies the WaterBodyResearch belongs to a Field Research trip assigned to the Technician's ResearcherID (rejecting with 403 Forbidden otherwise)
  - **And** validates the NTU payload (non-negative numeric value) and persists the record.

- [x] **Scenario: Update Turbidity Analysis** (done 2026-11-08; PUT /analyses/turbidity/:analysisId; owner recorrects NTU; foreign technician updates rejected 403)
  - **Given** an authenticated Technician
  - **When** they submit a corrected NTU value for their own existing Turbidity Analysis
  - **Then** the system updates the record.

- [x] **Scenario: Delete Turbidity Analysis** (done 2026-11-08; DELETE /analyses/turbidity/:analysisId; Admin may delete any record 200, re-delete 404)
  - **Given** an authenticated Technician or Admin
  - **When** they request to delete their own specific Turbidity Analysis record
  - **Then** the system removes the record from the database.

- [x] **Scenario: Link Media Gallery to Sampling/Analysis** (done 2026-11-08; POST /water-body-researches/:id/media; opaque UUIDs, no MGS existence check; owner links 201, foreign technician 403; gallery readable at GET /water-body-researches/:id/media with MGS access URLs)
  - **Given** an authenticated Technician
  - **When** they submit a payload containing MediaFile IDs (previously uploaded through the BLS proxy to the Media Gateway Service) to associate with their field data (their own WaterBodyResearch)
  - **Then** the system creates junction records mapping the WaterBodyResearch ID to the external MediaFile IDs (stored as opaque UUIDs; no extra MGS existence check is performed).

- [x] **Scenario: Unlink Media from Sampling/Analysis** (done 2026-11-08; DELETE /water-body-researches/:id/media/:mediaId; verified with a live MGS: file served 200 before unlink, gone (404) after the junction-first purge)
  - **Given** an authenticated Technician or Admin
  - **When** they request to remove a specific MediaFile ID from their own WaterBodyResearch gallery
  - **Then** the system deletes the junction record first
  - **And** only after the database deletion succeeds, it purges the file from the MGS.

### 7. Review & Publishing (Admin)

- [x] **Scenario: Add Information Article** (done 2026-11-08; PUT /water-body-researches/:id/article, Admin-only (technicians 403); response returns the junction with its article and publish state)
  - **Given** an authenticated Admin
  - **When** they submit an informative text article for a specific WaterBodyResearch
  - **Then** the system updates the InformationArticle field on the junction record.

- [x] **Scenario: Publish Water Body Research** (done 2026-11-08; PUT /water-body-researches/:id/publish; verified live: junction WITHOUT analyses -> 400 "has no attached analyses and cannot be published", junction WITH analyses -> is_published=true)
  - **Given** an authenticated Admin
  - **When** they flag a WaterBodyResearch as published
  - **Then** the system verifies the WaterBodyResearch has at least ONE attached Flow or Turbidity analysis (rejecting with a 400 Bad Request otherwise)
  - **And** sets IsPublished to true, making its attached analyses visible on the public portal.

- [x] **Scenario: Unpublish Water Body Research** (done 2026-11-08; PUT /water-body-researches/:id/unpublish; verified live: public list drops the water body and its details return 404)
  - **Given** an authenticated Admin
  - **When** they flag a previously published WaterBodyResearch as unpublished
  - **Then** the system sets IsPublished to false, removing its attached analyses from the public portal.

### 8. Public Portal (Read-Only)

- [x] **Scenario: List Public Water Bodies** (done 2026-11-08; GET /api/v1/public/water-bodies, unauthenticated; simple non-paginated list ordered by name; each item carries quality_status/latest_ntu/latest_sample_date from the most recent PUBLISHED turbidity (DISTINCT ON query), the published-research count and the main gallery media with MGS URLs)
  - **Given** an unauthenticated public user
  - **When** they request the public landing page data
  - **Then** the system returns a list of Water Bodies that have at least one published WaterBodyResearch
  - **And** dynamically calculates and includes the textual Quality Status (e.g., "Agua muy clara") based on the most recent published NTU value.
  - **And** includes the associated MediaFile IDs for the Water Body's main gallery.

- [x] **Scenario: View Public Water Body Details** (done 2026-11-08; GET /api/v1/public/water-bodies/:id, unauthenticated; returns information article + date-sorted history of published Flow and Turbidity analyses per junction, main gallery and sampling media (from PUBLISHED trips only); 404 for unknown or unpublished water bodies)
  - **Given** an unauthenticated public user
  - **When** they request details for a specific Water Body ID
  - **Then** the system returns the Water Body details, the information article, and a history of all published Flow and Turbidity analyses.
  - **And** includes the associated MediaFile IDs for any images/videos taken during the technical sampling trips.
