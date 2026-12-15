# ---------- Build ----------
FROM golang:1.27-alpine AS builder

WORKDIR /src

# Copy workspace module metadata first for better layer caching.
# GOWORK=off ensures the build uses the service's replace directive against /src.
COPY go.mod go.sum ./
COPY services/iam/go.mod services/iam/go.sum ./services/iam/
COPY services/todolist/go.mod services/todolist/go.sum ./services/todolist/

COPY pkg ./pkg
COPY services/todolist ./services/todolist

ENV GOWORK=off
WORKDIR /src/services/todolist

ARG BUILD_DIR=/usr/local/bin

RUN CGO_ENABLED=0 GOOS=linux \
    go build \
    -trimpath \
    -ldflags="-s -w" \
    -o ${BUILD_DIR}/todolist-server \
    ./cmd/server

RUN CGO_ENABLED=0 GOOS=linux \
    go build \
    -trimpath \
    -ldflags="-s -w" \
    -o ${BUILD_DIR}/todolist-migrater \
    ./cmd/migrate

# ---------- Runtime ----------
FROM alpine:3.22 AS server

ARG BUILD_DIR=/usr/local/bin
WORKDIR ${BUILD_DIR}

COPY --from=builder ${BUILD_DIR}/todolist-server ./server

RUN apk add --no-cache curl
RUN addgroup -S app && adduser -S app -G app

USER app

EXPOSE 8001

ENTRYPOINT ["./server"]

# ---------- Migration ----------
FROM alpine:3.22 AS migrate

ARG BUILD_DIR=/usr/local/bin
WORKDIR ${BUILD_DIR}

COPY --from=builder ${BUILD_DIR}/todolist-migrater ./migrate

RUN addgroup -S app && adduser -S app -G app

USER app

ENTRYPOINT ["./migrate"]
