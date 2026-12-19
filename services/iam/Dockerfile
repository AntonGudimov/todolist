# ---------- Build ----------
FROM golang:1.27-alpine AS builder

WORKDIR /src

# Each module resolves sibling libraries via relative replace directives.
ENV GOWORK=off

COPY libs/closer/go.mod libs/closer/go.mod
COPY libs/application/go.mod libs/application/go.mod
COPY libs/logging/go.mod libs/logging/go.mod
COPY libs/httpserver/go.mod libs/httpserver/go.mod
COPY libs/scheduler/go.mod libs/scheduler/go.mod
COPY services/iam/go.mod services/iam/go.sum services/iam/

WORKDIR /src/services/iam
RUN go mod download

WORKDIR /src
COPY libs/ libs/
COPY services/iam/ services/iam/

WORKDIR /src/services/iam

RUN CGO_ENABLED=0 GOOS=linux \
    go build \
    -trimpath \
    -ldflags="-s -w" \
    -o /usr/local/bin/iam-server \
    ./cmd/server

RUN CGO_ENABLED=0 GOOS=linux \
    go build \
    -trimpath \
    -ldflags="-s -w" \
    -o /usr/local/bin/iam-migrater \
    ./cmd/migrate

# ---------- Runtime ----------
FROM alpine:3.22 AS server

ARG BUILD_DIR=/usr/local/bin
WORKDIR ${BUILD_DIR}

COPY --from=builder ${BUILD_DIR}/iam-server ./server

RUN apk add --no-cache curl
RUN addgroup -S app && adduser -S app -G app

USER app

EXPOSE 8080

ENTRYPOINT ["./server"]

# ---------- Migration ----------
FROM alpine:3.22 AS migrate

ARG BUILD_DIR=/usr/local/bin
WORKDIR ${BUILD_DIR}

COPY --from=builder ${BUILD_DIR}/iam-migrater ./migrate

RUN addgroup -S app && adduser -S app -G app

USER app

ENTRYPOINT ["./migrate"]
