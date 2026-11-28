# Specification: `waterman-public` (Public Water Conservation & Monitoring Portal)

## 1. Goal & Domain Context
Build `waterman-public`, a lightweight, read-only, open-access public web portal designed to raise environmental awareness about water body conservation. Citizens can browse a gallery of monitored water bodies (seeing each water body's cover image, name, type, and conservation/quality status derived from its latest field sampling) and click any water body to inspect its full image/video media gallery alongside its historical technical sampling records (turbidity and water flow metrics).

## 2. Tech Stack & Architecture Constraints
- **Directory:** `./waterman-public`
- **Build & Package Tooling:** `npm` + `vite` (lightweight static build outputting to `dist/`)
- **Dependencies (installed via `npm`):**
  - `alpinejs` (reactive state & DOM binding — imported and initialized via `Alpine.start()` in `src/main.js`)
  - `bootstrap` + `bootstrap-icons` (responsive layout, cards, badges, modals, and tables — imported directly in `src/main.js`)
- **Language:** Spanish (`lang="es"`) for all UI copy, labels, statuses, and empty/error states.
- **Zero Auth / Read-Only:** No login, no JWT tokens, no write operations. All API calls target unauthenticated public `GET` endpoints.
- **API & Media Routing (Nginx Reverse-Proxy Ready):**
  - Base API prefix: `import.meta.env.VITE_WATERMAN_API_URL || ''` (calls `/api/v1/...` directly as relative paths so Nginx routes `/api/` to the Business Logic Service without CORS issues).
  - Media prefix: `import.meta.env.VITE_MGS_API_URL || '/media'` (resolves media file URLs through Nginx `/media/`).
- **Load-Balancer Node Identification:**
  - Read an optional `/node-info.json` endpoint (or `X-Served-By` response header) on page load and display a subtle badge in the footer (e.g., `Nodo: PUBLICO-A` / `PUBLICO-B`) to visually demonstrate Nginx round-robin load balancing and failover.

## 3. Project Structure
Create the following clean structure inside `./waterman-public`:
```text
waterman-public/
├── index.html
├── package.json
├── vite.config.js
├── Dockerfile
├── nginx.conf
└── src/
    ├── main.js          # Imports Bootstrap CSS/JS, Alpine.js, custom styles, and registers Alpine data store
    ├── style.css        # Clean environmental water-conservation palette & card hover polish
    └── api.js           # Fetch wrappers for water bodies, field researches, and media files
```
### 4. Functional Requirements & Behavior-Driven Use Cases (BDD)

### UC-PUB-01: Water Bodies Gallery & Filtering

Given a visitor opens the public portal (/),

When the page loads,

Then it displays an environmental awareness hero banner (explaining the importance of monitoring and preserving local water bodies) and fetches the list of water bodies from the backend (GET /api/v1/public/water-bodies or fallback to GET /api/v1/water-bodies if public routes share the path — inspect ./business-logic-service routes first to match the exact endpoint and JSON response shape!).

And each water body renders as a Bootstrap card displaying:

Cover image (resolved via MGS media URL, with a clean SVG/icon fallback if no image exists).

Water body Name (name).

Water body Type (type / water_body_type, e.g., Río, Laguna, Embalse, Quebrada).

Location name (if available).

Current Status Badge, automatically derived from its latest technical sampling record (e.g., Óptimo / Aceptable / Alerta / Sin muestreos, color-coded with Bootstrap contextual badges based on turbidity NTU thresholds or status field).

And visitors can filter the gallery in real time (via Alpine.js) by:

Search text (water body name or location).

Water body type dropdown.

Status filter dropdown.

### UC-PUB-02: Water Body Detail View (Media Gallery + Technical Sampling History)

Given a visitor clicks on a water body card ("Ver detalles y muestreos"),

When the detail view opens (as a full-width Bootstrap modal or dedicated inline detail section with a "Volver a la galería" button),

Then the app fetches the water body's associated field researches/samplings (including turbidity analysis, flow analysis Q=A×VQ=A×V, and attached media items) from the backend (inspect ./business-logic-service and ./media-gateway-service endpoints to use the exact existing routes).

And displays two clear sections:

Galería Multimedia (Imágenes y Videos):

Displays all photos (<img>) and videos (<video controls>) linked to the water body and its field researches, distinguishing media types by MIME type or file extension (.mp4, .webm, video/* vs image/*).

Clicking an image opens a clean lightbox/preview view.

Historial de Registros Técnicos:

Chronological table (newest first) showing:

Sampling Date (research_date / created_at).

Derived Water Status badge.

Turbidity Analysis: Turbidity value (NTU), water temperature, pH/observations (matching exact backend DTO fields).

Flow Analysis: Cross-sectional area (AA), velocity (VV), and calculated discharge flow (Q=A×VQ=A×V in m3/sm3/s).

Researcher / technical notes (if publicly exposed).

### UC-PUB-03: Loading, Empty, and Error States

While API requests are in flight, display Bootstrap placeholders/spinners.

If no water bodies match filters or no sampling records exist for a water body, display a friendly Spanish empty state message.

If the backend is unreachable, display a non-intrusive Bootstrap alert banner.

## 5. Docker & Nginx Deployment Files

Include production-ready container files inside ./waterman-public:

    nginx.conf:

        Serves /usr/share/nginx/html on port 80 with SPA fallback (try_files $uri $uri/ /index.html;).

        Exposes a dynamic /node-info.json location returning {"node": "${INSTANCE_NAME}"} (populated at container startup via envsubst using the INSTANCE_NAME env var, defaulting to PUBLICO-LOCAL).

    Dockerfile (Multi-Stage):

        Stage 1 (node:22-alpine): Copies package*.json, runs npm ci (or npm install), copies source files, accepts build args VITE_WATERMAN_API_URL and VITE_MGS_API_URL, and runs npm run build.

        Stage 2 (nginx:alpine): Copies /app/dist to /usr/share/nginx/html and copies nginx.conf to /etc/nginx/templates/default.conf.template (so Nginx's official entrypoint automatically substitutes ${INSTANCE_NAME} at container boot).

## 6. Agent Execution Steps

Inspect Backend Contracts First: Read the router and DTO definitions in ./business-logic-service and ./media-gateway-service to verify the exact public GET routes, query parameters, JSON property names (e.g., Data vs data, snake_case fields), and media URL format before writing src/api.js.

Initialize Project: Create package.json, vite.config.js, index.html, and src/* inside ./waterman-public, and run npm install + npm run build locally to verify zero build or bundling errors.

Create Container Files: Write Dockerfile and nginx.conf inside ./waterman-public ready to be wired into the root docker-compose.yml (waterman_public_a and waterman_public_b).