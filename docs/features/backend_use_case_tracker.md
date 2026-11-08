# Waterman - Business Logic Service (Backend)

## Context for AI Agents

This document tracks the implementation of the backend APIs for the "Waterman" system (Water Quality Control).
The backend ecosystem consists of two microservices:

1. **Media Gateway Service (MGS):** Already built and running independently. Acts as an object storage service. It stores files and returns a `MediaFile` record (ID, original_name, mime_type, file_size_bytes, storage_path, created_at). It does not use polymorphic fields or know about Waterman entities. 

2. **Business Logic Service (Waterman):** The focus of this tracker. Built in Go, using GORM, PostgreSQL, and Gin. It handles core domain logic, flow/turbidity calculations, user management, and JWT authentication. 

**Cross-Service Media Flow:** To attach images/videos to a Water Body, the client frontend first uploads the raw files to the MGS. The MGS returns the new `MediaFile.ID`s. The client then sends a payload containing these IDs to the Waterman service, which stores them in a junction table (e.g., `water_body_media`) to maintain the relationship.

## Non-Functional Requirements (NFRs)

- [ ] **Authentication:** Handled via JSON Web Tokens (JWT). Passwords must be hashed using bcrypt before storage.
- [ ] **Authorization:** A JWT validation middleware must intercept protected routes. It must inject the UserID and Role (Admin vs. Technician) into the Gin context.
- [ ] **Calculated Fields:** Domain logic (like Flow Q = A*V and NTU categorization) must be executed in the Application layer before persisting to the Database.
- [ ] **Soft Deletes / Restrictions:** Enforce strict domain rules (e.g., cannot delete field trips if they have samples).
- [ ] **Service Decoupling:** Waterman must not process binary file uploads directly. It only stores UUID references to files managed by the MGS.

## Behavior-Driven Development (BDD) Use Cases

### 1. Authentication & Security

- [ ] **Scenario: Token Generation (Login)**
  - **Given** a registered user with a valid username and password
  - **When** they request to login via the authentication endpoint
  - **Then** the system verifies the bcrypt password hash against the database
  - **And** generates a signed JWT containing their UserID and Role
  - **And** returns the token to the client.

- [ ] **Scenario: Reject Invalid Login**
  - **Given** a user attempting to login
  - **When** they provide an incorrect password or non-existent username
  - **Then** the system rejects the request with a 401 Unauthorized status.

- [ ] **Scenario: Middleware Token Validation (Success)**
  - **Given** a client making a request to a protected endpoint
  - **When** they include a valid, unexpired JWT in the Authorization header
  - **Then** the middleware decodes the token, attaches the user context to the request, and proceeds.

- [ ] **Scenario: Middleware Token Validation (Failure)**
  - **Given** a client making a request to a protected endpoint
  - **When** they include an expired, malformed, or missing JWT
  - **Then** the middleware aborts the request with a 401 Unauthorized status.

### 2. User & Role Management (Admin)

- [ ] **Scenario: Create Admin User**
  - **Given** an authenticated Admin
  - **When** they submit a payload to create a new Admin user
  - **Then** the system hashes the password and persists the new User with the Admin RoleID.

- [ ] **Scenario: Create Technician User**
  - **Given** an authenticated Admin
  - **When** they submit a payload to create a new Technician user
  - **Then** the system hashes the password, persists the User with the Technician RoleID, and creates an associated Researcher record.

- [ ] **Scenario: List All Users**
  - **Given** an authenticated Admin
  - **When** they request the list of users
  - **Then** the system returns a paginated list of all users, omitting password hashes.

- [ ] **Scenario: Update User Profile**
  - **Given** an authenticated Admin
  - **When** they submit an update for a user's first name or last name
  - **Then** the system updates the User record and the associated Researcher record (if applicable).

- [ ] **Scenario: Deactivate/Delete User**
  - **Given** an authenticated Admin
  - **When** they request to delete or deactivate a user
  - **Then** the system restricts deletion if the user is a Technician linked to existing FieldResearches, or safely deletes/deactivates them otherwise.

### 3. Location Management (Admin)

- [ ] **Scenario: Create Departamento**
  - **Given** an authenticated Admin
  - **When** they submit a valid name for a Departamento
  - **Then** the system creates and returns the new Departamento.

- [ ] **Scenario: List Departamentos**
  - **Given** an authenticated Admin
  - **When** they request all Departamentos
  - **Then** the system returns a list of Departamentos.

- [ ] **Scenario: Create Municipio**
  - **Given** an authenticated Admin
  - **When** they submit a Municipio payload including a valid DepartamentoID
  - **Then** the system creates the Municipio linked to the Departamento.

- [ ] **Scenario: List Municipios by Departamento**
  - **Given** an authenticated Admin
  - **When** they request Municipios filtered by a specific DepartamentoID
  - **Then** the system returns the filtered list of Municipios.

- [ ] **Scenario: Create Community**
  - **Given** an authenticated Admin
  - **When** they submit a Community payload including a valid MunicipioID
  - **Then** the system creates the Community linked to the Municipio.

- [ ] **Scenario: List Communities by Municipio**
  - **Given** an authenticated Admin
  - **When** they request Communities filtered by a specific MunicipioID
  - **Then** the system returns the filtered list of Communities.

### 4. Water Body Management (Admin)

- [ ] **Scenario: Create Water Body**
  - **Given** an authenticated Admin
  - **When** they submit a Water Body payload (Name, Type, Coordinates, CommunityID)
  - **Then** the system validates the WaterBodyType (River, Lake, Stream, Wetland)
  - **And** persists the new Water Body.

- [ ] **Scenario: List Water Bodies**
  - **Given** an authenticated Admin
  - **When** they request the list of all Water Bodies
  - **Then** the system returns a paginated list of Water Bodies.

- [ ] **Scenario: Update Water Body Details**
  - **Given** an authenticated Admin
  - **When** they submit updated coordinates or types for an existing Water Body
  - **Then** the system updates and returns the modified Water Body.

- [ ] **Scenario: Delete Water Body**
  - **Given** an authenticated Admin
  - **When** they request to delete a Water Body
  - **Then** the system restricts deletion if the Water Body is linked to any WaterBodyResearch, or deletes it if unlinked.

- [ ] **Scenario: Link Media Gallery to Water Body**
  - **Given** an authenticated Admin
  - **When** they submit an array of MediaFile IDs (generated by the Media Gateway Service) to associate with a Water Body
  - **Then** the system validates the Water Body exists
  - **And** creates junction records linking the Water Body ID to the external MediaFile IDs.

- [ ] **Scenario: Unlink Media from Water Body**
  - **Given** an authenticated Admin
  - **When** they request to remove a specific MediaFile ID from a Water Body gallery
  - **Then** the system deletes the junction record (without deleting the actual file in the MGS).

### 5. Field Research Scheduling (Admin)

- [ ] **Scenario: Create Field Research Trip**
  - **Given** an authenticated Admin
  - **When** they submit a Field Research payload (Name, Start Date, TechnicianID)
  - **Then** the system verifies the TechnicianID exists
  - **And** persists the new Field Research trip.

- [ ] **Scenario: Assign Water Body to Field Research**
  - **Given** an authenticated Admin
  - **When** they link a Water Body to a Field Research trip
  - **Then** the system creates a junction record in WaterBodyResearch.

- [ ] **Scenario: Update Field Research (Unrestricted)**
  - **Given** an authenticated Admin
  - **When** they attempt to update dates or description of a Field Research trip that has NO sampling analyses attached
  - **Then** the system successfully applies the updates.

- [ ] **Scenario: Update Field Research (Restricted)**
  - **Given** an authenticated Admin
  - **When** they attempt to update a Field Research trip that HAS existing Turbidity or Flow analyses
  - **Then** the system blocks the update and returns a 400 Bad Request indicating the domain rule violation.

- [ ] **Scenario: Delete Field Research (Unrestricted)**
  - **Given** an authenticated Admin
  - **When** they attempt to delete a Field Research trip with NO sampling analyses
  - **Then** the system deletes the trip and its associated empty WaterBodyResearch junction records.

- [ ] **Scenario: Delete Field Research (Restricted)**
  - **Given** an authenticated Admin
  - **When** they attempt to delete a Field Research trip that HAS existing Turbidity or Flow analyses
  - **Then** the system blocks the deletion and returns a 400 Bad Request.

- [ ] **Scenario: List All Field Researches (Admin)**
  - **Given** an authenticated Admin
  - **When** they request a list of Field Researches
  - **Then** the system returns all trips, optionally filtered by Departamento, Water Body, or Technician.

### 6. Sampling & Analyses (Technician)

- [ ] **Scenario: View Assigned Field Researches (Technician)**
  - **Given** an authenticated Technician
  - **When** they request their Field Researches
  - **Then** the system uses their JWT context to return ONLY trips assigned to their specific ResearcherID.

- [ ] **Scenario: Register Flow Analysis**
  - **Given** an authenticated Technician
  - **When** they submit a Flow Analysis payload (RecordedWaterSpeed, WidthSampleSite, HeightSampleSite) for a specific WaterBodyResearchID
  - **Then** the system calculates SampleSiteSection (Area = Width * Height)
  - **And** calculates CalculatedFlowQ (Q = Area * Speed)
  - **And** persists the record.

- [ ] **Scenario: Update Flow Analysis**
  - **Given** an authenticated Technician
  - **When** they submit updated measurements for an existing Flow Analysis
  - **Then** the system recalculates Area and FlowQ before persisting the updates.

- [ ] **Scenario: Delete Flow Analysis**
  - **Given** an authenticated Technician or Admin
  - **When** they request to delete a specific Flow Analysis record
  - **Then** the system removes the record from the database.

- [ ] **Scenario: Register Turbidity Analysis**
  - **Given** an authenticated Technician
  - **When** they submit a Turbidity Analysis payload (NTU value, Date) for a specific WaterBodyResearchID
  - **Then** the system validates the NTU payload and persists the record.

- [ ] **Scenario: Update Turbidity Analysis**
  - **Given** an authenticated Technician
  - **When** they submit a corrected NTU value for an existing Turbidity Analysis
  - **Then** the system updates the record.

- [ ] **Scenario: Delete Turbidity Analysis**
  - **Given** an authenticated Technician or Admin
  - **When** they request to delete a specific Turbidity Analysis record
  - **Then** the system removes the record from the database.

- [ ] **Scenario: Link Media Gallery to Sampling/Analysis**
  - **Given** an authenticated Technician
  - **When** they submit an array of MediaFile IDs to associate with their field data (WaterBodyResearch)
  - **Then** the system creates junction records mapping the WaterBodyResearch ID to the external MediaFile IDs.

### 7. Review & Publishing (Admin)

- [ ] **Scenario: Add Information Article**
  - **Given** an authenticated Admin
  - **When** they submit an informative text article for a specific WaterBodyResearch
  - **Then** the system updates the InformationArticle field on the junction record.

- [ ] **Scenario: Publish Water Body Research**
  - **Given** an authenticated Admin
  - **When** they flag a WaterBodyResearch as published
  - **Then** the system sets IsPublished to true, making its attached analyses visible on the public portal.

### 8. Public Portal (Read-Only)

- [ ] **Scenario: List Public Water Bodies**
  - **Given** an unauthenticated public user
  - **When** they request the public landing page data
  - **Then** the system returns a list of Water Bodies that have at least one published WaterBodyResearch
  - **And** dynamically calculates and includes the textual Quality Status (e.g., "Agua muy clara") based on the most recent published NTU value.
  - **And** includes the associated MediaFile IDs for the Water Body's main gallery.

- [ ] **Scenario: View Public Water Body Details**
  - **Given** an unauthenticated public user
  - **When** they request details for a specific Water Body ID
  - **Then** the system returns the Water Body details, the information article, and a history of all published Flow and Turbidity analyses.
  - **And** includes the associated MediaFile IDs for any images/videos taken during the technical sampling trips.