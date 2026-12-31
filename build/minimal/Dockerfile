FROM --platform=${BUILDPLATFORM:-linux/amd64} golang:1.27.5-bookworm@sha256:d545147393d9f53226bb60624f0f53a6173493c9d3eb456ec800e15b9152036e AS builder
WORKDIR /app

ARG TARGETOS
ARG TARGETARCH

ARG NAME
ARG VERSION
ENV IMAGE_TYPE=minimal

COPY go.mod /app/go.mod
COPY go.sum /app/go.sum
RUN go mod download

COPY ./ ./
# Keep compiler scratch data out of exported layers; retain the module download layer.
RUN --mount=type=cache,target=/root/.cache/go-build,id=go-1.26.1-${TARGETOS}-${TARGETARCH} \
    OS=${TARGETOS} ARCH=${TARGETARCH} make build

FROM flanksource/base-image:0.12.2@sha256:b67f9fd43b29bd702205a7d8b5abcc40a142926d8ec0bdde633f8e5da86a301d
ARG TARGETARCH

WORKDIR /app


RUN apt-get update && \
  apt-get upgrade -y && \
  apt-get install -y \
    xz-utils libpq5 \
    --no-install-recommends  && \
    rm -Rf /var/lib/apt/lists/* && \
    apt-get clean

RUN mkdir -p /opt/database && \
  (groupmod -n canary ubuntu 2>/dev/null || groupadd --gid 1000 canary) && \
  (usermod -l canary -d /var/lib/canary -m ubuntu 2>/dev/null || useradd canary --uid 1000 -g canary -m -d /var/lib/canary) && \
  chown -R 1000:1000 /opt/database && chown -R 1000:1000 /app

RUN apt-get update && apt-get install -y xz-utils wget libpq5 file && apt-get clean && rm -rf /var/lib/apt/lists/*
USER canary:canary

COPY --from=builder /app/.bin/canary-checker /app

RUN --mount=type=secret,id=GITHUB_TOKEN,env=GITHUB_TOKEN \
    deps install postgrest@v14.4 --bin-dir /app/.bin

RUN --mount=type=secret,id=GITHUB_TOKEN,env=GITHUB_TOKEN \
    /app/canary-checker go-offline
RUN /app/.bin/postgrest --version

ENTRYPOINT ["/app/canary-checker"]
