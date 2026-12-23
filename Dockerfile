FROM golang:1.24-alpine AS build

WORKDIR /src
COPY go.mod ./
COPY cmd ./cmd
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/tlp-bridge ./cmd/server

FROM alpine:3.21
RUN adduser -D -u 10001 appuser
WORKDIR /app
COPY --from=build /out/tlp-bridge /app/tlp-bridge

USER appuser
ENV HOST=0.0.0.0
ENV PORT=3456
ENV PUBLIC_BASE_URL=https://tlp-dev.5dlabs.ai
EXPOSE 3456

HEALTHCHECK --interval=30s --timeout=3s --start-period=5s \
  CMD wget -qO- http://127.0.0.1:3456/health || exit 1

ENTRYPOINT ["/app/tlp-bridge"]
