# glance-go image for ggvault (linux/amd64).
# Build with: docker build --platform linux/amd64 .
# The HEALTHCHECK calls the binary. This image has no curl.
# scripts/deploy-nas is what ships it. Do not deploy unless asked.

FROM golang:1.22-bookworm AS build
WORKDIR /src
COPY go.mod go.sum ./
COPY cmd ./cmd
COPY internal ./internal
COPY web ./web
ARG VERSION=dev
ARG GIT_HASH=
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -trimpath \
      -ldflags "-s -w -X github.com/hglattergotz/glance-go/internal/version.Version=${VERSION} -X github.com/hglattergotz/glance-go/internal/version.Commit=${GIT_HASH}" \
      -o /out/glance ./cmd/glance

FROM --platform=linux/amd64 gcr.io/distroless/static-debian12:nonroot
WORKDIR /usr/src/app
COPY --from=build /out/glance /usr/src/app/glance
VOLUME /usr/src/app/data
EXPOSE 3000
ENV HOST=0.0.0.0 \
    PORT=3000 \
    GLANCE_DATA_DIR=/usr/src/app/data \
    TZ=America/New_York
ENTRYPOINT ["/usr/src/app/glance"]
CMD ["serve", "--addr", "0.0.0.0:3000", "--data-dir", "/usr/src/app/data"]
HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
    CMD ["/usr/src/app/glance", "healthcheck", "--url", "http://127.0.0.1:3000/api/health"]
