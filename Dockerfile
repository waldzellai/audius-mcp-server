FROM golang:1.21-alpine AS builder

WORKDIR /app

# Initialize go module
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the server
RUN go build -o audius-mcp-server main.go

# Final stage
FROM alpine:latest
RUN apk --no-cache add ca-certificates

WORKDIR /app

COPY --from=builder /app/audius-mcp-server .

# MCP server listens on port 8080
EXPOSE 8080

# Run the server
ENTRYPOINT ["./audius-mcp-server"]