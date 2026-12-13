FROM golang:1.26-alpine AS minio-build
RUN CGO_ENABLED=0 GOMAXPROCS=4 go install github.com/minio/minio@RELEASE.2025-10-15T17-29-55Z

FROM alpine:3.22 AS minio
RUN adduser -D minio && mkdir /data && chown minio /data
COPY --from=minio-build /go/bin/minio /usr/local/bin/minio
USER minio
EXPOSE 9000
ENTRYPOINT ["/usr/local/bin/minio"]

FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -o /go-microservice .

FROM alpine:3.22 AS app
RUN adduser -D -H app
COPY --from=build /go-microservice /usr/local/bin/go-microservice
USER app
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/go-microservice"]
