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

# Build a static library for database migrations
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
  -o /app/bin/migrate ./migrate

# Stage 2: Production image with shell access.
FROM alpine:3.24 AS runtime

RUN apk --no-cache add ca-certificates tzdata

RUN addgroup -S appgroup && adduser -S appuser -G appgroup

# CA certificates for outbound HTTPS calls
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/

# Copy the binary
COPY --from=build /server /server

# Database migrations
COPY --from=build /app/bin/migrate .

COPY entrypoint.sh .
RUN chmod +x entrypoint.sh

USER appuser
EXPOSE 8080

ENTRYPOINT ["./entrypoint.sh"]
