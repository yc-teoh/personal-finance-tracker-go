FROM golang:1.26-alpine AS build

WORKDIR /

# Cache Go module downloads
COPY go.mod go.sum ./
RUN go mod download && go mod verify

# Copy source and build
COPY . .

# Build a statically linked binary
# CGO_ENABLED=0 removes C library dependencies
# -ldflags strips debug info for a smaller binary
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
  -ldflags="-s -w"\
  -o /server

# Stage 2: Minimal production image
FROM scratch

# CA certificates for outbound HTTPS calls
# COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/

# Copy the binary
COPY --from=build /server /server

EXPOSE 8080

ENTRYPOINT ["/server"]
