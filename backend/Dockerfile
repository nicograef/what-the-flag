# The app answers GET /api/health on port 8080; the production Compose files poll its healthcheck.

# The tag repeats the minor of the `go` directive in go.mod and carries that minor's newest patch.
# The image sets GOTOOLCHAIN=local, so a patch tag would refuse the module once `go get` raises the directive.
FROM golang:1.27-alpine AS build
WORKDIR /src

# Dependencies alone, keyed on the two files that pin them: a source edit rebuilds nothing here.
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod \
    go mod download

# CGO_ENABLED=0 links statically, so the binary needs no libc from the runtime image.
COPY . .
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -trimpath -ldflags="-s" -o /out/app ./cmd/what-the-flag

# Alpine rather than distroless: its busybox wget probes the health endpoint, so the app needs no probe flag.
FROM alpine:3.25
RUN adduser -D -H -u 10001 app
COPY --from=build /out/app /usr/local/bin/app
# The embedded dataset is ODbL data built partly from Unicode CLDR and Wiktionary, so the image carries these three
# licences, the code licence and NOTICE, each at the repo path NOTICE names. `root` is the repo root,
# a named build context that docker-compose.yml and release.yml pass in.
COPY --from=root LICENSE NOTICE /usr/share/doc/what-the-flag/
COPY --from=root data/LICENSE /usr/share/doc/what-the-flag/data/LICENSE
COPY --from=root data/sources/cldr/LICENSE /usr/share/doc/what-the-flag/data/sources/cldr/LICENSE
COPY --from=root data/sources/wiktionary/LICENSE /usr/share/doc/what-the-flag/data/sources/wiktionary/LICENSE
USER app

EXPOSE 8080
HEALTHCHECK --interval=10s --timeout=3s --start-period=5s --retries=5 \
  CMD wget -qO- http://127.0.0.1:8080/api/health >/dev/null 2>&1 || exit 1
ENTRYPOINT ["/usr/local/bin/app"]
