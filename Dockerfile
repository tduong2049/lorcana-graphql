### First stage for building binary
FROM golang:1.27-alpine AS build

WORKDIR /src

# Get dependencies
COPY go.mod go.sum ./
RUN go mod download

# Copy over files required for building.
COPY cmd ./cmd
COPY internal ./internal

# Build for specific operating system and architecture
ARG TARGETOS TARGETARCH

# Remove local paths and debug symbols from binary build.
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build \
    -trimpath \
    -ldflags="-s -w" \
    -o /out/server ./cmd/server

### Second stage for copying over binary and any runtime files.
### Then, run application.
FROM alpine:3.25

WORKDIR /app

# Copy the binary from the build stage into this stage's app directory.
COPY --from=build /out/server /app/server

# Create and use a non-root group and user.
RUN addgroup -S nonroot && \
    adduser -S -G nonroot nonroot

USER nonroot

EXPOSE 1937

ENTRYPOINT ["/app/server"]