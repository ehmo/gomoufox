FROM golang:1.26.12-bookworm@sha256:d82c8c8dab5c865232fec0667bc1d1e7796800739ec1cac0c9ba88dd744adeb0 AS build

ARG VERSION=dev
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -trimpath \
    -buildvcs=false \
    -ldflags "-s -w -buildid= -X github.com/ehmo/gomoufox/internal/buildinfo.Version=${VERSION}" \
    -o /out/gomoufox \
    ./cmd/gomoufox

FROM mcr.microsoft.com/playwright:v1.62.1-noble@sha256:dcc5531e97840b9b5e794f2814476b21571c5124a3fca2267d73041f56e7580e

ARG VERSION=dev
LABEL org.opencontainers.image.title="gomoufox" \
      org.opencontainers.image.description="Guarded Camoufox browser daemon" \
      org.opencontainers.image.source="https://github.com/ehmo/gomoufox" \
      org.opencontainers.image.version="${VERSION}" \
      org.opencontainers.image.licenses="MIT"

ENV HOME=/opt/gomoufox \
    XDG_CACHE_HOME=/opt/gomoufox/.cache

COPY --from=build --chown=pwuser:pwuser /out/gomoufox /usr/local/bin/gomoufox

RUN install -d -o pwuser -g pwuser \
      /opt/gomoufox \
      /opt/gomoufox/.cache \
      /opt/gomoufox/.cache/fontconfig \
      /opt/gomoufox/.camoufox \
    && install -d -m 0700 -o pwuser -g pwuser /opt/gomoufox/sessions

USER pwuser
RUN gomoufox install \
    && gomoufox doctor

EXPOSE 3741

ENTRYPOINT ["gomoufox"]
CMD ["serve", "--bind", "0.0.0.0", "--session-dir", "/opt/gomoufox/sessions"]
