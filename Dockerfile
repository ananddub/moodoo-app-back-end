FROM golang:1.24-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go install github.com/swaggo/swag/cmd/swag@latest && \
    swag init -g cmd/main.go --output docs --parseInternal --parseDependency
RUN apk add --no-cache curl && \
    curl -s -X POST "https://converter.swagger.io/api/convert" \
    -H "Content-Type: application/json" \
    -d @docs/swagger.json > docs/openapi3.json
RUN CGO_ENABLED=0 GOOS=linux go install github.com/pressly/goose/v3/cmd/goose@v3.26.0
RUN CGO_ENABLED=0 GOOS=linux go build -o server ./cmd/main.go


FROM alpine:3.21

WORKDIR /app

COPY --from=builder /app/server .
COPY --from=builder /app/go.mod .
COPY --from=builder /app/fga ./fga
COPY --from=builder /app/docs ./docs
COPY --from=builder /app/sql/migrations ./sql/migrations
COPY --from=builder /go/bin/goose /usr/local/bin/goose

ENV GOOSE_DRIVER=postgres
ENV GOOSE_MIGRATION_DIR=/app/sql/migrations

EXPOSE 8080

CMD ["sh", "-c", "goose up && exec ./server"]
