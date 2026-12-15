FROM golang:1.24-alpine AS build
WORKDIR /src

COPY go.mod go.sum* ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/server ./cmd/server

# Alpine вместо scratch: нужны tzdata для APP_TIMEZONE и wget для healthcheck.
FROM alpine:3.22
RUN apk add --no-cache tzdata wget \
    && adduser -D -H -u 10001 app

COPY --from=build /out/server /app/server

USER app
EXPOSE 8080
ENTRYPOINT ["/app/server"]
