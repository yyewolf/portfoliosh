# Build stage
FROM golang:1.25.4-alpine AS builder

# Install ca-certificates for HTTPS requests during build
RUN apk add --no-cache ca-certificates git

# Set working directory
WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build the application
# CGO_ENABLED=0 ensures a static binary
# -ldflags="-w -s" strips debug info to reduce binary size
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-w -s" \
    -o portfoliosh \
    .

# Final stage - scratch image
FROM scratch

# Copy ca-certificates from builder stage for TLS
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/

# Create a non-root user
# We can't use adduser in scratch, so we copy the passwd file from alpine
COPY --from=builder /etc/passwd /etc/passwd

# Copy the binary from builder stage
COPY --from=builder /app/portfoliosh /portfoliosh

# Create non-root user entry
# UID 65534 is typically 'nobody' user
USER 65534:65534

# Expose SSH port
EXPOSE 2222

# Run the application
ENTRYPOINT ["/portfoliosh"]
