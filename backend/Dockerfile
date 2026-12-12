FROM golang:1.27-alpine AS base
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

FROM base AS dev
RUN go install github.com/air-verse/air@v1.67.4
ENV BLOG_DIR=features/blog/posts-dev \
    CACHE_DIR=/tmp/homepage
COPY . .
EXPOSE 8080
CMD ["air", "-c", ".air.toml"]

FROM base AS build
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/api .

FROM alpine:3.25 AS prod
RUN adduser -S -D -H -u 1000 -s /sbin/nologin api
WORKDIR /app
COPY --from=build /out/api ./api
COPY projects.json ./
COPY features/blog/posts ./features/blog/posts
USER api
EXPOSE 8080
CMD ["./api"]
