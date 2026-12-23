# The UI toolchain: checks and the dev server run in it, node_modules come from the checkout
FROM node:22-trixie-slim AS frontend-dev
WORKDIR /src/frontend

# The Go toolchain with the check tools; Debian because `go test -race` needs gcc
FROM golang:1.27.5-bookworm AS dev
COPY --from=golangci/golangci-lint:v2.16.0 /usr/bin/golangci-lint /usr/local/bin/golangci-lint
RUN apt-get update && apt-get install -y --no-install-recommends shellcheck && rm -rf /var/lib/apt/lists/*
WORKDIR /src

# The UI does not depend on the target platform, so it is built once on the build machine
FROM --platform=$BUILDPLATFORM node:22-trixie-slim AS frontend
WORKDIR /src/frontend
COPY frontend/package.json frontend/package-lock.json ./
RUN npm ci
COPY frontend/ ./
RUN npm run build

FROM --platform=$BUILDPLATFORM golang:1.27.5-bookworm AS build
ARG TARGETOS
ARG TARGETARCH
ARG VERSION=dev
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd/ ./cmd/
COPY internal/ ./internal/
COPY frontend/embed.go ./frontend/
COPY --from=frontend /src/frontend/dist/ ./frontend/dist/
RUN --mount=type=cache,target=/root/.cache/go-build CGO_ENABLED=0 GOOS="$TARGETOS" GOARCH="$TARGETARCH" \
    go build -trimpath -buildvcs=false \
    -ldflags "-s -w -X github.com/bdumitrua/application-tracker-go/internal/version.Version=$VERSION" \
    -o /out/tracker ./cmd/tracker && mkdir /out/data

# Only the binary, for the release files
FROM scratch AS binary
COPY --from=build /out/tracker /tracker

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/tracker /tracker
# A new volume takes the owner of this folder, so the tracker may write to it
COPY --from=build --chown=65532:65532 --chmod=700 /out/data /data
USER 65532:65532
ENV TRACKER_LISTEN=0.0.0.0:8080 TRACKER_DATA=/data
VOLUME /data
EXPOSE 8080
HEALTHCHECK --interval=10s --timeout=4s CMD ["/tracker", "healthcheck"]
ENTRYPOINT ["/tracker"]
CMD ["serve"]
