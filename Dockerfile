# --- Builder Stage ---
# Use the official Golang image to build the application
FROM golang:1.22-alpine AS builder

WORKDIR /app

# Copy go.mod and go.sum files to download dependencies
COPY go.mod ./
RUN go mod download

# Copy the source code
COPY . .

# Build the application, creating a static binary.
# CGO_ENABLED=0 is important for creating a static binary for scratch images.
# -ldflags="-w -s" strips debug information, reducing the binary size.
RUN CGO_ENABLED=0 go build -ldflags="-w -s" -o /agent main.go

# --- Final Stage ---
# Use a minimal 'scratch' image which contains nothing but our binary
FROM scratch

# Copy the built binary from the builder stage
COPY --from=builder /agent /agent

# Set the binary as the entrypoint
ENTRYPOINT ["/agent"]