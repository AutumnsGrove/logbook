# Two build stages and one small run stage: the box pulls the image and compiles nothing.

FROM --platform=$BUILDPLATFORM node:26-alpine AS web
WORKDIR /src/web
# Node 25 and later no longer ship corepack, so pnpm is installed directly at a pinned version.
RUN npm install -g pnpm@10.32.1
COPY web/package.json web/pnpm-lock.yaml ./
RUN pnpm install --frozen-lockfile
COPY web/ ./
RUN pnpm run build

FROM --platform=$BUILDPLATFORM golang:1.27.5-trixie AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=web /src/web/build ./internal/webui/dist
# An empty data directory owned by nonroot, so a bare `docker run` can write.
RUN mkdir /out && mkdir /out/data
ARG TARGETOS=linux
ARG TARGETARCH=arm64
ARG VERSION=dev
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build \
      -trimpath -buildvcs=false \
      -ldflags "-s -w -X github.com/AutumnsGrove/logbook/internal/version.Version=${VERSION}" \
      -o /out/logbook ./cmd/logbook

FROM gcr.io/distroless/static-debian12:nonroot
ARG VERSION=dev
LABEL org.opencontainers.image.title="Logbook" \
      org.opencontainers.image.description="To-dos, habits and when you last did things." \
      org.opencontainers.image.version="${VERSION}" \
      org.opencontainers.image.source="https://github.com/AutumnsGrove/logbook"
COPY --from=build /out/logbook /logbook
COPY --from=build --chown=nonroot:nonroot /out/data /data
ENV LOGBOOK_DATA_DIR=/data LOGBOOK_UPDATE_DIR=/update-signal
# Loopback only; `tailscale serve` on the host is the way in.
EXPOSE 8906
USER nonroot:nonroot
HEALTHCHECK --interval=10s --timeout=5s --start-period=5s CMD ["/logbook", "healthcheck"]
ENTRYPOINT ["/logbook"]
CMD ["serve"]
