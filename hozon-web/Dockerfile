FROM golang:1.25-alpine AS build
WORKDIR /src
RUN apk add --no-cache git ca-certificates
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /out/hozon-server ./cmd/hozon-server

FROM alpine:3.21
RUN apk add --no-cache ca-certificates
WORKDIR /app
COPY --from=build /out/hozon-server /usr/local/bin/hozon-server
RUN mkdir -p /data
ENV HOZON_SERVER_ADDR=:8080 \
    HOZON_DATABASE_PATH=/data/hozon.db \
    HOZON_DATA_DIR=/data \
    HOZON_MAX_UPLOAD_SIZE=10737418240 \
    HOZON_TOKEN_TTL=0 \
    HOZON_PROJECT_URL=https://github.com/DimitryusX/hozon
EXPOSE 8080
VOLUME ["/data"]
CMD ["hozon-server"]
