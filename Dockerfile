# Stage 1: The build environment
FROM golang:1.24.5-alpine AS builder

# Set the necessary environment variables
ENV CGO_ENABLED=0
ENV GOOS=linux
ENV GOARCH=amd64

# Set the working directory inside the container
WORKDIR /app

# Copy go.mod and go.sum and download dependencies.
# This is a Docker layer cache optimization.
COPY go.mod go.sum ./
RUN go mod download

# Copy the entire source code
COPY . .

# Generate the Swagger docs
RUN go install github.com/swaggo/swag/cmd/swag@latest
RUN swag init

# Build the Go application into a static binary
RUN go build -o /app/server .


# Stage 2: The final production image
FROM alpine:latest

# Set the working directory
WORKDIR /app

# Copy the compiled binary from the builder stage
COPY --from=builder /app/server .

# Copy the generated Swagger docs from the builder stage
COPY --from=builder /app/docs ./docs

# Copy the configuration file or directory
# This assumes you have a config.yaml, config.json, or .env file
# If your config is in a directory, change to: COPY config ./config
COPY .env .
COPY ./configs .

# Expose the port the application will run on
EXPOSE 8080

# Define the command to run the application
ENTRYPOINT ["/app/server", "run"]