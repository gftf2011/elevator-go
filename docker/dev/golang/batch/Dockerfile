FROM golang:1.25-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -o /app/bin/batch ./src/main/batch

FROM alpine:3.22

RUN apk add --no-cache ca-certificates

COPY --from=builder /app/bin/batch /usr/local/bin/batch

ENTRYPOINT ["batch"]
