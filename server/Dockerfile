# Build stage
FROM golang:1.23-alpine AS builder
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -o /server ./cmd/server

# Run stage
FROM alpine:3.19
RUN apk --no-cache add ca-certificates
WORKDIR /

COPY --from=builder /server /server

ENV PORT=8080
ENV STORAGE_PATH=/data

EXPOSE 8080

ENTRYPOINT ["/server"]
