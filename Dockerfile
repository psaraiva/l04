FROM golang:1.24-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /l04 .

FROM alpine:3.19

RUN addgroup -S appgroup && adduser -S appuser -G appgroup

WORKDIR /app/

COPY --from=builder /l04 .

RUN chown appuser:appgroup /app/l04
USER appuser

EXPOSE 8080

CMD ["./l04"]