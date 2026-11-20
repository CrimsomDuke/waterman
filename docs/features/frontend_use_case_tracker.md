# Waterman - Admin & Technician Frontend (SvelteKit)

## Context

This document tracks the implementation of the Admin and Technician SvelteKit frontend application for the "Waterman" system (Water Quality Control).
The frontend interacts with two decoupled backend microservices behind an Nginx Reverse Proxy:

1. **Business Logic Service (Waterman BLS):** Handles authentication (JWT), domain CRUD (users, locations, water bodies, field researches, flow/turbidity analyses), and reporting. All responses follow the `BaseResult<T>` JSON envelope (`{ Data, Success, ErrorMessage }`).

2. **Media Gateway Service (MGS):** Handles binary file uploads (`multipart/form-data`) and serves media assets (`MediaFile` records).

**Cross-Service Media Upload Flow:** When a user uploads images or videos to a Water Body or Field Research, a service in `lib/services` coordinates uploading the raw files via the MGS repository/API, collects the returned `MediaFile.ID` array, and passes those UUIDs to the Waterman BLS repository to persist the relationship.

## Non-Functional Requirements (NFRs)

* [x] **Layered Separation:** Components inside `routes/` must not make raw `fetch` calls directly; all data flows through `services` -> `repositories` -> `api` using `dtos` and `utils/wrappers`.
* [x] **API & Wrapper Setup:** Configure HTTP clients in `lib/api` using environment variables (`PUBLIC_WATERMAN_API_URL` and `PUBLIC_MGS_API_URL`) and map responses using `BaseResult<T>` in `lib/utils/wrappers`.
* [x] **Session & Token Interceptor:** Intercept `401 Unauthorized` responses in `lib/api`, clear expired tokens via the auth service, and redirect the user to `/auth/login`.
* [x] **Route-Level Role Guards:** Enforce client-side route protection in layout files so unauthenticated users are redirected to `/auth/login`, `ADMINISTRATOR` users are routed to `/admin`, and `TECHNICIAN` users are restricted from `/admin` and routed to `/technician`.
* [x] **Real-Time Client Previews:** Mirror backend mathematical formulas ($Q = A \times V$) and NTU turbidity classifications inside `lib/services` using Svelte `$derived` state to give immediate visual feedback in forms before submission.
* [x] **Interactive Maps:** Use map components (e.g., Leaflet) in Water Body views to pick and display geographic coordinates (`Lat`, `Long`).

## Behavior-Driven Development (BDD) Use Cases

### 1. Authentication & Route Protection (`routes/auth`)

* [x] **Scenario: User Login and Role-Based Redirect (Success)**
  * **Given** an unauthenticated user on `/auth/login`
  * **When** they submit valid username and password credentials
  * **Then** the auth service calls the login repository, stores the returned JWT, decodes the user's role, and redirects `ADMINISTRATOR` users to `/admin` and `TECHNICIAN` users to `/technician`.

* [x] **Scenario: User Login (Failure)**
  * **Given** an unauthenticated user on `/auth/login`
  * **When** they submit invalid credentials
  * **Then** the UI displays the `ErrorMessage` unwrapped from `BaseResult` without clearing the username input.

* [x] **Scenario: Protect Authenticated Routes**
  * **Given** an unauthenticated visitor or a user with an expired JWT
  * **When** they attempt to navigate directly to `/admin` or `/technician`
  * **Then** the layout guard aborts navigation and redirects them to `/auth/login`.

* [x] **Scenario: Enforce Role Isolation Between Admin and Technician**
  * **Given** an authenticated user with the `TECHNICIAN` role
  * **When** they attempt to navigate to any route under `/admin`
  * **Then** the admin layout guard blocks access and redirects them to `/technician`.

* [x] **Scenario: User Logout**
  * **Given** an authenticated Admin or Technician
  * **When** they trigger logout from the navigation bar
  * **Then** the auth service clears the JWT and user session state and redirects to `/auth/login`.

### 2. User Management (`routes/admin/users`)

* [x] **Scenario: View Users Directory**
  * **Given** an authenticated Admin on `/admin/users`
  * **When** the page loads
  * **Then** the user service fetches and renders a paginated table of users displaying their username, full name, role, creation date, and last login date.

* [x] **Scenario: Create New User (Admin or Technician)**
  * **Given** an authenticated Admin opening the "Create User" form
  * **When** they submit username, password, first name, last name, and select a Role (`ADMINISTRATOR` or `TECHNICIAN`)
  * **Then** the user service sends the DTO to the user repository, shows a success notification, and refreshes the users list.

* [x] **Scenario: Edit User Profile**
  * **Given** an authenticated Admin selecting an existing user to edit
  * **When** they modify the first name or last name and submit
  * **Then** the user service sends the update DTO and reflects the updated details in the table.

* [x] **Scenario: Delete or Deactivate User**
  * **Given** an authenticated Admin clicking delete on a user row
  * **When** they confirm the action
  * **Then** the user repository sends the delete request; if the BLS returns a domain restriction error (e.g., Technician linked to field trips), the UI displays the unwrapped `ErrorMessage`.

### 3. Location Hierarchy Management (`routes/admin/locations`)

* [x] **Scenario: Manage Departamentos**
  * **Given** an authenticated Admin on `/admin/locations`
  * **When** they view or submit a new Departamento name
  * **Then** the location service creates the Departamento via the repository and updates the Departamentos list.

* [x] **Scenario: Manage Municipios by Departamento**
  * **Given** an authenticated Admin who has selected a specific Departamento
  * **When** they view the Municipios panel or submit a new Municipio name
  * **Then** the location service filters the displayed Municipios by `DepartamentoID` and creates new ones linked to that parent.

* [x] **Scenario: Manage Communities by Municipio**
  * **Given** an authenticated Admin who has selected a specific Municipio
  * **When** they view the Communities panel or submit a new Community name
  * **Then** the location service filters the displayed Communities by `MunicipioID` and creates new ones linked to that parent.

### 4. Water Body & Media Gallery Management (`routes/admin/waterbodies`)

* [x] **Scenario: Create Water Body with Map Coordinates**
  * **Given** an authenticated Admin on the Water Bodies creation form
  * **When** they select a location via cascading dropdowns (Departamento -> Municipio -> Community), enter a name, select a category (`RIVER`, `STREAM`, `LAKE`, `WETLAND`), and pick coordinates (`Lat`/`Long`) on the map
  * **Then** the water body service submits the DTO to the repository and adds the new Water Body to the list.

* [x] **Scenario: Edit Water Body Details**
  * **Given** an authenticated Admin editing an existing Water Body
  * **When** they update its name, type, or map pin location and save
  * **Then** the water body service persists the changes and updates the UI.

* [x] **Scenario: Delete Water Body (With Guard Feedback)**
  * **Given** an authenticated Admin attempting to delete a Water Body
  * **When** they confirm deletion
  * **Then** the water body repository requests deletion and displays an alert with the backend `ErrorMessage` if linked research records prevent deletion.

* [x] **Scenario: Upload and Attach Multiple Images/Videos to Water Body**
  * **Given** an authenticated Admin viewing a Water Body's gallery manager
  * **When** they select multiple image or video files and click upload
  * **Then** the media coordination service uploads each file to MGS, collects the returned `MediaFile.ID`s, and calls the BLS repository to link them to the Water Body.

* [x] **Scenario: Remove Media from Water Body Gallery**
  * **Given** an authenticated Admin viewing a Water Body's existing media thumbnails
  * **When** they click remove on a specific image or video
  * **Then** the service calls the BLS unlink endpoint and removes the thumbnail from the gallery view.

### 5. Field Research Scheduling & Reporting (`routes/admin/schedule` & `routes/admin/reports`)

* [x] **Scenario: Schedule New Field Research Trip**
  * **Given** an authenticated Admin on `/admin/schedule`
  * **When** they enter a trip name, start date, optional end date, description, select an assigned Technician, and select one or more Water Bodies to evaluate
  * **Then** the research service creates the `FieldResearch` and links the selected Water Bodies (`WaterBodyResearch`).

* [x] **Scenario: Filter Field Research Trips (Admin)**
  * **Given** an authenticated Admin viewing the master list of Field Researches
  * **When** they apply filters for Departamento, Water Body, or Technician
  * **Then** the research repository queries the BLS with those filter parameters and updates the displayed trip list.

* [x] **Scenario: Edit or Delete Field Research (Handling Domain Lock)**
  * **Given** an authenticated Admin viewing a scheduled Field Research trip
  * **When** the trip has no recorded analyses, the Edit and Delete actions remain active; if the trip already has analyses (or the backend returns a `400 Bad Request` lock), the UI disables modification and informs the Admin that sampled trips cannot be altered.

* [x] **Scenario: Review Sampling Data and Write Informative Article**
  * **Given** an authenticated Admin inspecting a completed `WaterBodyResearch` record
  * **When** they review the Technician's turbidity and flow records and submit text in the `InformationArticle` editor
  * **Then** the research service saves the article via the BLS repository.

* [x] **Scenario: Publish Water Body Research**
  * **Given** an authenticated Admin reviewing a `WaterBodyResearch` with an informative article and verified samples
  * **When** they toggle the "Publish" switch
  * **Then** the research service updates `IsPublished` to `true` in the BLS and displays a "Published" status indicator.

* [x] **Scenario: View Community Analysis Report**
  * **Given** an authenticated Admin on `/admin/reports`
  * **When** they select a Community
  * **Then** the report service fetches and displays a summary of all Water Bodies and sampling analyses performed within that Community.

### 6. Field Sampling & Data Entry (`routes/technician`)

* [x] **Scenario: View Assigned Field Researches**
  * **Given** an authenticated Technician on `/technician`
  * **When** the page loads
  * **Then** the research service fetches and displays only the Field Research trips assigned to the logged-in Technician.

* [x] **Scenario: Register Flow Analysis with Live Calculation Preview**
  * **Given** an authenticated Technician recording a sample on an assigned `WaterBodyResearch`
  * **When** they input `WidthSampleSite` (m), `HeightSampleSite` (m), and `RecordedWaterSpeed` (m/s)
  * **Then** the calculation service dynamically previews the cross-sectional Area ($A = \text{width} \times \text{height}$) and Flow Rate ($Q = A \times V$ in $m^3/s$) in real time
  * **And** submits the measurement DTO to the repository upon confirmation.

* [x] **Scenario: Register Turbidity Analysis with Live Quality Badge Preview**
  * **Given** an authenticated Technician recording a turbidity measurement on an assigned `WaterBodyResearch`
  * **When** they input an `NTU` numeric value and sample date
  * **Then** the calculation service dynamically previews the corresponding water quality classification label (`< 1 NTU`: Very clear, `1-5 NTU`: Clear, `> 50 NTU`: Very turbid)
  * **And** persists the record via the repository upon submission.

* [x] **Scenario: Edit or Delete Own Sampling Measurements**
  * **Given** an authenticated Technician viewing previously recorded Flow or Turbidity entries in their active trip
  * **When** they edit a measurement value or delete an erroneous entry
  * **Then** the research service updates or removes the record via the repository and refreshes the trip's analysis list.

* [x] **Scenario: Upload Field Evidence Media (Images/Videos)**
  * **Given** an authenticated Technician documenting a sampling site
  * **When** they upload photos or videos of the sampling process
  * **Then** the media service uploads the files to MGS, retrieves their `MediaFile.ID`s, and attaches them to the `WaterBodyResearch` record via the BLS repository.