# Build context is the repository root (go.mod lives there):
#   services build -f applications/catalog/Dockerfile -t buybikeshop/catalog .
FROM golang:1.27.1 AS build

WORKDIR /build

# dependencies first: this layer is cached until go.mod/go.sum change
COPY go.mod go.sum ./
RUN go mod download

COPY libs ./libs
COPY applications/catalog ./applications/catalog

ARG VERSION=dev
RUN CGO_ENABLED=0 GOOS=linux go build \
    -trimpath \
    -ldflags "-s -w -X buybikeshop/applications/catalog/app/bootstrap.Version=${VERSION}" \
    -o /out/catalog ./applications/catalog/app

FROM alpine:3.22
RUN apk --no-cache add ca-certificates \
    && adduser -D -H -u 10001 catalog

COPY --from=build /out/catalog /usr/local/bin/catalog

USER catalog

# 8080 - REST API, 9090 - admin (/metrics, /healthz)
EXPOSE 8080 9090

ENTRYPOINT ["catalog"]
CMD ["serve"]
