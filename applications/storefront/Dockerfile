# Build context is the repository root (go.mod lives there):
#   services build -f applications/storefront/Dockerfile -t buybikeshop/storefront .
FROM golang:1.27.1 AS build

WORKDIR /build

# dependencies first: this layer is cached until go.mod/go.sum change
COPY go.mod go.sum ./
RUN go mod download

COPY libs ./libs
COPY applications/storefront ./applications/storefront

# keep *_templ.go in sync with *.templ even if someone forgot to regenerate
RUN go tool templ generate -path ./applications/storefront

ARG VERSION=dev
RUN CGO_ENABLED=0 GOOS=linux go build \
    -trimpath \
    -ldflags "-s -w -X buybikeshop/applications/storefront/app/bootstrap.Version=${VERSION}" \
    -o /out/storefront ./applications/storefront/app

FROM alpine:3.22
RUN apk --no-cache add ca-certificates \
    && adduser -D -H -u 10001 storefront

COPY --from=build /out/storefront /usr/local/bin/storefront

USER storefront

# 8080 - web, 9090 - admin (/metrics, /healthz)
EXPOSE 8080 9090

ENTRYPOINT ["storefront"]
CMD ["serve"]
