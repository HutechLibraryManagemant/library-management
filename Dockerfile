# Bước 1: build Vue
FROM node:22-alpine AS web
WORKDIR /src/web
COPY web/package.json web/package-lock.json ./
RUN npm ci
COPY web/ ./
RUN npm run build

# Bước 2: build Go, nhúng bản build của Vue
FROM golang:1.25-alpine AS api
WORKDIR /src/api
COPY api/go.mod api/go.sum ./
RUN go mod download
COPY api/ ./
COPY --from=web /src/web/dist ./web/dist
RUN CGO_ENABLED=0 go build -buildvcs=false -o /out/server ./cmd/server

# Bước 3: image chạy, chỉ chứa một file binary
FROM alpine:3.22
RUN adduser -D app
USER app
COPY --from=api /out/server /usr/local/bin/server
EXPOSE 8080
ENTRYPOINT ["server"]
