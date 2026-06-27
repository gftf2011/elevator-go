FROM golang:1.25-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -o /app/bin/api ./src/main/api

FROM alpine:3.22

RUN apk add --no-cache ca-certificates

COPY --from=builder /app/bin/api /usr/local/bin/api

EXPOSE 8080

ENTRYPOINT ["api"]
