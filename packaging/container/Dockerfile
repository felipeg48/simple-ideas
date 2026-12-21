# syntax=docker/dockerfile:1
FROM --platform=$BUILDPLATFORM golang:1.26-alpine AS build
ARG TARGETOS
ARG TARGETARCH
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -ldflags='-s -w' -o /si ./cmd/si
RUN cd /go/pkg/mod && find . -type f \( -iname 'LICENSE*' -o -iname 'NOTICE*' \) \
    -exec sh -c 'for f do mkdir -p "/licenses/go/$(dirname "$f")"; cp "$f" "/licenses/go/$f"; done' sh {} +

FROM --platform=$BUILDPLATFORM node:22-alpine AS js-licenses
WORKDIR /studio
COPY web/studio/package.json web/studio/package-lock.json ./
RUN npm ci --ignore-scripts && \
    cd /studio && find node_modules -type f \( -iname 'LICENSE*' -o -iname 'NOTICE*' \) \
    -exec sh -c 'for f do mkdir -p "/licenses/javascript/$(dirname "$f")"; cp "$f" "/licenses/javascript/$f"; done' sh {} +
RUN npm pack xterm@5.3.0 --pack-destination /tmp --silent >/dev/null && \
    mkdir -p /licenses/xterm && tar -xzf /tmp/xterm-5.3.0.tgz -C /licenses/xterm package/LICENSE

FROM alpine:3.22
RUN apk add --no-cache ca-certificates git openssh-client && \
    addgroup -g 1000 si && adduser -D -u 1000 -G si si
COPY --from=build /si /usr/local/bin/si
COPY --from=build /licenses/go/ /usr/share/licenses/si/go/
COPY --from=js-licenses /licenses/javascript/ /usr/share/licenses/si/javascript/
COPY --from=js-licenses /licenses/xterm/package/LICENSE /usr/share/licenses/si/xterm/LICENSE
COPY LICENSE /usr/share/licenses/si/LICENSE
COPY internal/assets/web/THREE-LICENSE /usr/share/licenses/si/three.js/LICENSE
COPY internal/assets/web/fonts/ /usr/share/licenses/si/fonts/
COPY packaging/container/NOTICE /usr/share/licenses/si/NOTICE
USER si:si
WORKDIR /workspace
ENV HOME=/home/si SI_STUDIO_CONTAINER=1 SI_STUDIO_PUBLIC_PORT=8734
EXPOSE 7070
# the MCP Registry checks this name against server.json (si mcp, DST-3)
LABEL io.modelcontextprotocol.server.name="io.github.felipeg48/simple-ideas"
ENTRYPOINT ["/usr/local/bin/si"]
CMD ["--web", "/workspace", "--addr", "0.0.0.0:7070", "--no-open"]
