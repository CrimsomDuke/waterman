# Waterman Admin Frontend — Quick Overview

A study guide on how the SvelteKit frontend is wired up so far. Not exhaustive — just enough to navigate the code with confidence.

## 1. Big picture

```txt
Browser (SvelteKit, client-side only)
        │  fetch (same-origin /api/v1)
        ▼
Vite dev proxy ──► Waterman BLS  (Go/Gin, :5000)  ──► MGS (:5001) for uploads/media
        (prod: Nginx does the same job)
```

- The app talks **only** to the BLS, which wraps everything in `BaseResult<T>`.
- Media *bytes* live in the MGS. The BLS proxies uploads to it and returns
  ready-to-use MGS URLs, so the browser never needs to upload to the MGS directly.
- **No CORS is configured on either backend**, so in dev the frontend uses a
  same-origin Vite proxy (`vite.config.ts` → `/api/v1` → `localhost:5000`).
  Set the `PUBLIC_*` env vars to empty for this to work (that's the default).

## 2. Folder map (`waterman-admin/src`)

```txt
routes/            pages + layouts (UI only — never fetch here directly)
lib/api/           HTTP clients (transport only)
lib/repositories/  one module per backend resource (users, locations…)
lib/services/      reactive business logic (.svelte.ts = Svelte 5 runes)
lib/dtos/          TypeScript mirrors of the Go request/response structs
lib/utils/         jwt.ts decoder + wrappers/ (BaseResult, PagedResult, SearchQuery)
lib/components/    shared UI (Sidebar)
lib/assets/        favicon + waterman.css (palette over Bootstrap)
```

Request flow for a page: **component → service → repository → api client → BLS**.
Each layer only knows the one below it. All data crosses layers as typed DTOs.

## 3. The response envelope

Every BLS/MGS JSON answer is PascalCase (Go structs have no `json` tags):

```json
{ "Data": ..., "Success": true, "ErrorMessage": null }
```

List endpoints answer with `PagedResult<T>`: `Data` is the page array plus
`TotalCount`, `PageNumber`, `PageSize`. Query params are camelCase:
`searchTerm`, `pageNumber`, `pageSize`.

`lib/api/client.ts` unwraps all of this: successful calls return `Data`
directly; failures throw `ApiError(ErrorMessage)`. Pages only ever handle
`ApiError`, via the `getErrorMessage()` helper.

## 4. Session & auth (how login works)

1. `POST /api/v1/auth/login` with `{ username, password }` (lowercase fields!)
   → `{ token, user }`.
2. The JWT payload carries the identity: `user_id`, `role`
   (`ADMINISTRATOR` / `TECHNICIAN`), `researcher_id` (technicians only), `exp`.
   There is **no `/me` endpoint** — everything is decoded from the token
   (`lib/utils/jwt.ts`) plus the response body.
3. `lib/services/session.svelte.ts` is the single reactive session store
   (`$state`), persisted in `localStorage` under `waterman.session`.
   Expired sessions are discarded on load.
4. `lib/services/auth.svelte.ts` has `login()`, `logout()` and
   `homePathForRole()` (`/admin` vs `/technician`).
5. **401 interceptor**: any API call answered with 401 clears the session and
   redirects to `/auth/login` (inside `client.ts`).

## 5. Route guards

`+layout.ts` sets `ssr = false` (the whole portal is client-side, so the
localStorage-based guards are safe).

| Route | Guard behaviour |
|---|---|
| `/` | sends visitors to `/auth/login` or their role's home |
| `/admin/*` layout | not authenticated → `/auth/login`; `TECHNICIAN` → `/technician` |
| `/technician/*` layout | not authenticated → `/auth/login`; `ADMINISTRATOR` → `/admin` |
| `/auth/login` | on success redirects by role; on failure shows `ErrorMessage` and keeps the username |

Guards are `$effect` blocks in the layouts, so they re-run whenever the
session changes (covers logout and token expiry).

## 6. Layout & styling (per ui-spec)

- **Bootstrap 5.3** (npm package) handles layout/spacing; global styles come
  from `lib/assets/waterman.css` (palette: `#95dfff` primary, `#3994b6`
  secondary, etc. — Bootstrap's CSS variables are re-pointed there).
  `<style>` blocks in components only when strictly necessary.
- `lib/components/Sidebar.svelte` = the app shell: "Waterman BOLIVIA" title,
  `USERNAME (role)` line, nav items (active state via `page.url`), logout.
- Modals are plain Bootstrap markup toggled by Svelte state — no bootstrap.js.

## 7. Users module (the first full CRUD vertical)

- `lib/repositories/users.ts` → `/api/v1/users` (`GET` list + `role` filter,
  `POST`, `PUT /:id`, `DELETE /:id`).
- `lib/services/users.svelte.ts` → `usersStore`: paginated list state, search
  term, role filter, and create/update/delete actions that return the error
  message (or `null` on success) so pages can render backend domain errors,
  e.g. deleting a technician linked to field trips.
- `routes/admin/users/+page.svelte` → table (username, name, role, created,
  last login), search + role filter, pagination, and create/edit/delete modals.
  The BLS only allows editing `first_name`/`last_name` after creation.

## 8. Running it

```bash
cd waterman-admin
npm run dev     # http://localhost:5173 — needs BLS on :5000
npm run check   # svelte-check (type safety)
```

Dev needs no `.env` values (empty = same-origin through the proxy). Public env
vars are declared Kit-3 style in `src/env.ts` with `defineEnvVars` and read
via `import { ... } from '$app/env/public'` — **not** `$env/dynamic/public`
(that's deprecated in Kit 3).

## 9. The other modules (quick reference)

| Module | Route | Layers | Notes |
|---|---|---|---|
| Locations | `/admin/locations` | `locations.svelte.ts` → `repositories/locations.ts` | Three linked panels; municipio/community lists REQUIRE the parent filter (`departamentoId`/`municipioId`). No update/delete in the backend. |
| Water bodies | `/admin/waterbodies` | `waterbodies.svelte.ts` → `repositories/waterbodies.ts` | Create/edit with cascading dropdowns + `MapPicker.svelte` (Leaflet, click/drag to set Lat/Long). Delete surfaces domain-lock errors. |
| Media gallery | inside water bodies | `media.svelte.ts` (coordination) | Upload via BLS proxy (`POST /api/v1/media`, field `file`) → collect MediaFile IDs → `linkMedia({media_ids})`. Unlink removes the thumbnail. |
| Schedule | `/admin/schedule` | `schedule.svelte.ts` → `fieldresearch.ts` + `analyses.ts` | Filters (Departamento/Water body/Technician), create/edit/delete, Review modal: assign water bodies, write `information_article`, publish/unpublish. Domain locks (sampled trips) surface as backend errors. |
| Reports | `/admin/reports` | page + `repositories/public.ts` | Client-side aggregation from the public portal endpoint: pick a Community → water body summaries with `quality_status`, `latest_ntu`, published count. |
| Technician | `/technician`, `/technician/[id]` | `technician.svelte.ts` → `analyses.ts` | Trip list (auto-scoped by the JWT), sampling cards per water body research: flow form previews A = w×h and Q = A×V, turbidity form previews the exact backend NTU labels (mirrored in `calculations.ts`), server-fetched records editable/deletable, evidence gallery upload/remove. |

## 10. Analyses history (now wired end-to-end)

The BLS exposes `GET /water-body-researches/:id/flow-analyses` and
`.../turbidity-analyses` (owner technician or any admin). The technician cards
and the admin Review modal both fetch real, persistent sample lists through
`analysesRepository.listFlow/listTurbidity`; mutations refresh the list from
the server afterwards.

## 11. Remaining known gaps

- **No dedicated report endpoint** — `/admin/reports` aggregates the public
  summaries client-side.
- Location hierarchy has no update/delete routes.
- Backend error messages (e.g. `invalid username or password`) are returned
  in English by the BLS; only static UI text is localized.

## 12. Language

The entire UI is in **Spanish** (`<html lang="es">`): navigation, tables,
forms, modals, previews and validation messages. Dates render with the
`es-BO` locale. Water body categories display as Río / Arroyo / Lago /
Humedal while sending the `RIVER/STREAM/LAKE/WETLAND` enums to the API.

## 13. What's done vs pending

**Done:** everything — foundation, auth, users, locations, water bodies +
media, schedule + article/publish + sample review, community report,
technician sampling with live previews, evidence uploads, analyses history,
plus UI polish: toasts (`toast.svelte.ts` + `Toasts.svelte`), loading
skeletons (`LoadingRows.svelte`), server-side pagination via `Pager.svelte`
(10 per page in users, water bodies, schedule and the three location
panels), search on water bodies, and community/municipio names in the water
body table (shared hierarchy index in `locationsStore`).

**Remaining ideas:** tests (`calculations.ts` + one store), lean comment
pass on older files, and the optional backend items (English error
messages, location update/delete, server-side report endpoint).
