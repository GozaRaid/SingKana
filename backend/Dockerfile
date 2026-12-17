# syntax=docker/dockerfile:1

FROM golang:1.26-alpine AS base
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

# ---- dev: hot reload with air (source is bind-mounted at /app) ----
FROM base AS dev
RUN go install github.com/air-verse/air@latest
COPY . .
EXPOSE 8080
CMD ["air", "-c", ".air.toml"]

# ---- build: static binary ----
FROM base AS build
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/backend .

# ---- prod: distroless, non-root ----
FROM gcr.io/distroless/static-debian12:nonroot AS prod
COPY --from=build /out/backend /backend
USER nonroot:nonroot
EXPOSE 8080
HEALTHCHECK --interval=15s --timeout=5s --start-period=20s --retries=3 CMD ["/backend", "healthcheck"]
ENTRYPOINT ["/backend"]
