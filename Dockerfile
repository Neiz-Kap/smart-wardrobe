# 1. Nuxt SPA
FROM node:24-alpine AS web
WORKDIR /src/web
RUN npm install -g pnpm@11
COPY web/package.json web/pnpm-lock.yaml web/pnpm-workspace.yaml ./
RUN pnpm install --frozen-lockfile
COPY web/ ./
RUN pnpm generate && cp .output/public/200.html .output/public/index.html

# 2. Go binary with the SPA embedded
FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd/ cmd/
COPY internal/ internal/
COPY --from=web /src/web/.output/public/ internal/webui/dist/
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/smart-laundry ./cmd/smart-laundry \
 && mkdir -p /out/data/uploads

# 3. Runtime: distroless, non-root
FROM gcr.io/distroless/static-debian12:nonroot
WORKDIR /app
COPY --from=build /out/smart-laundry /app/smart-laundry
COPY --from=build --chown=65532:65532 /out/data /data
ENV SL_ADDR=:8080 \
    SL_DB_PATH=/data/smart-laundry.db \
    SL_UPLOAD_DIR=/data/uploads
EXPOSE 8080
VOLUME ["/data"]
USER nonroot:nonroot
ENTRYPOINT ["/app/smart-laundry"]
