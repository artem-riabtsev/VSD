FROM golang:1.25.3 AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /room-booking-service ./cmd/main.go

FROM alpine:3.19
WORKDIR /
COPY --from=builder /room-booking-service /room-booking-service
RUN apk --no-cache add ca-certificates wget
EXPOSE 8080
ENTRYPOINT ["/room-booking-service"]