# Build context is the repository root (go.mod lives there):
#   services build -f applications/order/Dockerfile -t buybikeshop/order .
FROM golang:1.27.1 AS build

WORKDIR /build

# dependencies first: this layer is cached until go.mod/go.sum change
COPY go.mod go.sum ./
RUN go mod download

COPY libs ./libs
COPY applications/order ./applications/order

ARG VERSION=dev
RUN CGO_ENABLED=0 GOOS=linux go build \
    -trimpath \
    -ldflags "-s -w -X buybikeshop/applications/order/app/bootstrap.Version=${VERSION}" \
    -o /out/order ./applications/order/app

FROM alpine:3.22
RUN apk --no-cache add ca-certificates \
    && adduser -D -H -u 10001 order

COPY --from=build /out/order /usr/local/bin/order

USER order

# 8080 - REST API, 9090 - admin (/metrics, /healthz)
EXPOSE 8080 9090

ENTRYPOINT ["order"]
CMD ["serve"]
