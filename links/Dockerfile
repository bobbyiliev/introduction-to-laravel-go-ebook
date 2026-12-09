# Stage 1: build the CSS and JavaScript with Node.js.
FROM node:26-alpine AS assets
WORKDIR /src
COPY package.json package-lock.json ./
RUN npm ci
COPY . .
RUN npm run build

# Stage 2: build the Go binary.
FROM golang:1.27 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
# -s -w leaves out debug symbols, so the binary is about 15 MB smaller.
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o app .

# Stage 3: a small image that only runs the binary.
FROM alpine:3.25
RUN apk add --no-cache ca-certificates tzdata \
    && adduser -D -H -u 1000 links
WORKDIR /app
COPY --from=build /src/app ./app
COPY --from=assets /src/public ./public
COPY --chown=links:links storage ./storage
USER links
ENV APP_ENV=production \
    APP_DEBUG=false \
    SERVER_HOST=0.0.0.0 \
    SERVER_PORT=8000
EXPOSE 8000
ENTRYPOINT ["./app"]
