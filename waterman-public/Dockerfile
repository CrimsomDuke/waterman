# ---- Stage 1: build the static site ----
FROM node:22-alpine AS build
WORKDIR /app

COPY package*.json ./
RUN npm ci

COPY . .

# Build-time API prefixes (default to Nginx-relative paths)
ARG VITE_WATERMAN_API_URL=""
ARG VITE_MGS_API_URL="/media"
ENV VITE_WATERMAN_API_URL=$VITE_WATERMAN_API_URL
ENV VITE_MGS_API_URL=$VITE_MGS_API_URL

RUN npm run build

# ---- Stage 2: serve with Nginx ----
FROM nginx:alpine

COPY --from=build /app/dist /usr/share/nginx/html
# The official Nginx image entrypoint runs envsubst over /etc/nginx/templates/*.template
COPY nginx.conf /etc/nginx/templates/default.conf.template

ENV INSTANCE_NAME=PUBLICO-LOCAL
EXPOSE 80
