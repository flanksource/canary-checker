FROM --platform=${BUILDPLATFORM:-linux/amd64} golang:1.27.5-bookworm@sha256:d545147393d9f53226bb60624f0f53a6173493c9d3eb456ec800e15b9152036e AS builder
WORKDIR /app

ARG TARGETOS
ARG TARGETARCH

ARG NAME
ARG VERSION
ENV IMAGE_TYPE=slim

COPY go.mod /app/go.mod
COPY go.sum /app/go.sum
RUN go mod download

COPY ./ ./
# Keep compiler scratch data out of exported layers; retain the module download layer.
RUN --mount=type=cache,target=/root/.cache/go-build,id=go-1.26.1-${TARGETOS}-${TARGETARCH} \
    OS=${TARGETOS} ARCH=${TARGETARCH} make build

FROM ubuntu:noble@sha256:541f4bc68ba6724c7bbf055e3f8e9fd1be134f690a5521a22e7904249ed82f09 AS base
WORKDIR /app
ARG TARGETARCH
ENV DEBIAN_FRONTEND=noninteractive
ENV LC_ALL=en_US.UTF-8
ENV LANG=en_US.UTF-8

RUN apt-get update && \
  apt-get upgrade -y && \
  apt-get install -y \
    curl wget less \
    unzip zip gnupg2 bzip2  \
    locales locales-all tzdata \
    apt-transport-https ca-certificates lsb-release git python3-crcmod python3-openssl \
    jq yq \
    xz-utils libpq5 \
    --no-install-recommends  && \
    locale-gen en_US.UTF-8 && \
    update-locale LANG=en_US.UTF-8 && \
    rm -Rf /var/lib/apt/lists/* && \
    apt-get clean


RUN mkdir -p /opt/database && \
  (groupmod -n canary ubuntu 2>/dev/null || groupadd --gid 1000 canary) && \
  (usermod -l canary -d /var/lib/canary -m ubuntu 2>/dev/null || useradd canary --uid 1000 -g canary -m -d /var/lib/canary) && \
  chown -R 1000:1000 /opt/database && chown -R 1000:1000 /app

RUN curl -sL https://github.com/flanksource/deps/releases/latest/download/deps-linux-${TARGETARCH}.tar.gz -o deps-linux-${TARGETARCH}.tar.gz  && \
  tar -xzf deps-linux-${TARGETARCH}.tar.gz -C /usr/bin && \
  rm deps-linux-${TARGETARCH}.tar.gz && \
  chmod +x /usr/bin/deps

USER canary:canary

COPY --from=builder /app/.bin/canary-checker /app

RUN --mount=type=secret,id=GITHUB_TOKEN,env=GITHUB_TOKEN \
    deps --no-progress install  postgrest@v14.4  --bin-dir /app/.bin

RUN --mount=type=secret,id=GITHUB_TOKEN,env=GITHUB_TOKEN \
    /app/canary-checker go-offline

RUN /app/.bin/postgrest --version

ENTRYPOINT ["/app/canary-checker"]
