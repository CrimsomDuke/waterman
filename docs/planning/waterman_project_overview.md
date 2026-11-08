# Waterman - Project Context and Overview

## System Objective
"Waterman" is a centralized water quality control and tracking system. Its primary goal is to manage, supervise, and store data related to water sampling (turbidity and flow rate) across various geographic locations (departments, municipalities, and communities). The system ensures strict data traceability by associating every field sample with the technician who collected it and the exact geographical coordinates of the water body.

The project also includes a public-facing component designed to raise environmental awareness by displaying the current health status of local water bodies based on the latest technical samples.

## System Architecture
The backend is designed using a microservices approach, orchestrated behind an Nginx Reverse Proxy / Load Balancer. 

1. **Business Logic Service (Waterman BLS):** The core service handling domain logic, relational data, scientific calculations, and user management.
2. **Media Gateway Service (MGS):** An independent object-storage microservice responsible for handling binary files (images/videos of water bodies and sample sites). The BLS only stores UUID references to files managed by the MGS.
3. **Frontend Applications:** 
   - **Admin/Technician Portal:** A secure portal for system management and data entry.
   - **Public Portal:** A read-only application for the general public to view water body statuses.

## Technical Stack (Backend)
- **Language:** Go (Golang)
- **Architecture Pattern:** Onion Architecture (Domain, Application, Infrastructure, Presentation layers)
- **Web Framework:** Gin HTTP framework
- **Database:** PostgreSQL (Relational)
- **ORM:** GORM
- **Migrations:** Goose (embedded via `//go:embed`)
- **Authentication:** JSON Web Tokens (JWT) with bcrypt password hashing
- **Deployment:** Docker & Docker Compose (Multi-stage builds)

## Core Domain Entities
- **Users & Roles:** Two distinct roles exist: Administrators (manage master data, users, and publish reports) and Technicians (assigned to field trips to record physical samples).
- **Location Hierarchy:** Departamentos -> Municipios -> Communities -> Water Bodies.
- **Water Bodies:** Categorized as Rivers, Streams, Lakes, or Wetlands. Associated with GPS coordinates and media galleries.
- **Field Researches (Salidas de Campo):** Scheduled trips assigned to a specific Technician to visit one or multiple Water Bodies.
- **Analyses (Samples):**
  - **Flow Analysis (Caudal):** Calculates water flow using the formula Q = A * V (where Area A = width * depth).
  - **Turbidity Analysis:** Records NTU values. The system automatically categorizes the water's safety status based on strict NTU brackets (e.g., < 1 NTU is very clear, > 50 NTU is highly turbid).

## Key Business Rules
1. **Separation of Concerns:** The Business Logic Service must never process binary files directly; it interfaces with the MGS via an HTTP client implemented in the Infrastructure layer.
2. **Data Integrity:** Field Research trips cannot be edited or deleted if they already have associated sampling analyses (Flow or Turbidity) attached to them.
3. **Calculations in Application Layer:** Formulas for flow rate and string categorizations for turbidity must be processed by the backend domain/application layer before being saved or served to the client.