FROM golang:1.25.1-alpine AS builder

RUN apk add --no-cache ca-certificates

WORKDIR /app

COPY ./backend/go.mod ./backend/go.sum ./

RUN go mod download

COPY ./backend .

RUN go build -o /go/bin/api ./cmd/api

FROM alpine:3

RUN apk --no-cache add ca-certificates tzdata

RUN adduser -D -s /bin/sh appuser

WORKDIR /app

COPY --from=builder /go/bin/api .

COPY ./backend/demo_ratings.json .

RUN chown appuser:appuser api

USER appuser

CMD ["./api"]
