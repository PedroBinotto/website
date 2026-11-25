FROM golang:1.26.2-alpine AS builder

RUN apk add --no-cache git gcc musl-dev make curl

RUN go install github.com/a-h/templ/cmd/templ@v0.3.960
RUN go install github.com/sqlc-dev/sqlc/cmd/sqlc@v1.31.1

RUN curl -sLO https://github.com/tailwindlabs/tailwindcss/releases/download/v3.4.16/tailwindcss-linux-x64 \
  && chmod +x tailwindcss-linux-x64 \
  && mv tailwindcss-linux-x64 /usr/local/bin/tailwindcss

WORKDIR /app

COPY go.mod go.sum ./

RUN go mod download

COPY . .

RUN make css
RUN make build

FROM alpine:3.19

RUN apk --no-cache add ca-certificates

WORKDIR /app

COPY --from=builder /app/app .
COPY --from=builder /app/css ./css
COPY --from=builder /app/public ./public
COPY --from=builder /app/static ./static

EXPOSE 8080

ENV GO_ENV=production

CMD ["./app"]
