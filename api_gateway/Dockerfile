FROM golang:1.24-alpine AS builder
WORKDIR /app

COPY api_gateway/go.mod  ./
COPY api_gateway/go.sum  ./

COPY analisys_service/     /analisys_service/
COPY file_service/         /file_service/

COPY common_library/   /common_library/

RUN go mod download

COPY api_gateway/ ./
RUN CGO_ENABLED=0 GOOS=linux go build -o /server ./cmd/server/main.go

FROM alpine:latest
WORKDIR /app
COPY --from=builder /server ./

EXPOSE 8080
CMD ["./server"]
