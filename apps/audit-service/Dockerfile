FROM golang:1.22-alpine AS build

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o audit-service ./cmd/server

FROM alpine:3.20
WORKDIR /app
COPY --from=build /app/audit-service .
EXPOSE 8081
CMD ["./audit-service"]
