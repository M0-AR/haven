# syntax=docker/dockerfile:1
FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/haven ./cmd/haven

FROM alpine:3.25
LABEL org.opencontainers.image.title="Haven" \
      org.opencontainers.image.description="Data residency vault for AI" \
      org.opencontainers.image.source="https://github.com/M0-AR/haven" \
      org.opencontainers.image.licenses="Proprietary"
RUN apk add --no-cache ca-certificates tzdata \
    && addgroup -S -g 10001 haven \
    && adduser -S -D -H -u 10001 -G haven haven \
    && mkdir -p /data \
    && chown -R haven:haven /data
COPY --from=build /out/haven /usr/local/bin/haven
COPY deploy/docker-entrypoint.sh /usr/local/bin/docker-entrypoint.sh
RUN chmod 0755 /usr/local/bin/docker-entrypoint.sh
USER haven
VOLUME ["/data"]
EXPOSE 8080
ENTRYPOINT ["docker-entrypoint.sh"]
CMD ["serve"]
