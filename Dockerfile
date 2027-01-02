# Taskiem: one binary that runs any role (spec 15.4), with the web app.
#
#   docker build -t taskiem:dev --build-arg VERSION=$(git describe --always) .
#
# Behind a TLS-inspecting proxy, pass its CA as a build secret (never stored
# in a layer) and the proxy as the usual build arguments:
#   docker build --secret id=extra_ca,src=/path/ca.pem --build-arg HTTPS_PROXY=... .
#
# Base images are pinned by digest (the tag is kept for people and for
# Dependabot, which moves both), so CI's smoke tests and the signed release
# build from the same bases.

# Web app (M3e): built once, served by the API from /web.
FROM node:22-alpine@sha256:fe4f6d74e20370acb04ad889077d14d0f64a9c8ea6a42bc60cddf1e844699914 AS web
WORKDIR /src
RUN corepack enable
COPY package.json pnpm-lock.yaml pnpm-workspace.yaml ./
COPY web/package.json web/
COPY sdk/package.json sdk/
RUN --mount=type=secret,id=extra_ca \
    if [ -s /run/secrets/extra_ca ]; then export NODE_EXTRA_CA_CERTS=/run/secrets/extra_ca; fi; \
    pnpm install --frozen-lockfile
COPY web web
COPY sdk sdk
# What the developers' page shows (web/src/pages/Developers.tsx).
COPY docs/contracts/app-v1.md docs/contracts/
COPY examples/company-app examples/company-app
RUN pnpm --filter @taskiem/web build

FROM golang:1.26@sha256:32e4116251cf38ec753a68834050bf4c973d3fd6678ffc02a0d932d1bcd4b0f3 AS build
WORKDIR /src
COPY go.mod go.sum ./
COPY third_party third_party
RUN --mount=type=secret,id=extra_ca \
    if [ -s /run/secrets/extra_ca ]; then cat /etc/ssl/certs/ca-certificates.crt /run/secrets/extra_ca > /tmp/ca.pem; export SSL_CERT_FILE=/tmp/ca.pem; fi; \
    go mod download
COPY . .
ARG VERSION=dev
# nodynamic: the WebP decoder (gen2brain/webp) would otherwise dlopen libwebp
# through purego, which makes the binary dynamically linked and unable to
# start in the distroless static image ("exec /taskiem: no such file").
RUN CGO_ENABLED=0 go build -trimpath -tags nodynamic -ldflags "-s -w -X main.version=${VERSION}" -o /out/taskiem ./cmd/taskiem
# The container-step supervisor, copied into sandbox Pods by their init container (docs/container-steps.md).
RUN CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o /out/taskiem-shim ./cmd/taskiem-shim
RUN mkdir -p /out/archive /out/anchors

FROM gcr.io/distroless/static-debian12:nonroot@sha256:afa5c872c891853ca7fcf1f12c3edb23f7eeef36189728842dd51042ff57f7ab
COPY --from=build /out/taskiem /taskiem
COPY --from=build /out/taskiem-shim /taskiem-shim
COPY --from=web /src/web/dist /web
COPY --from=build /src/deploy/plans.yaml /etc/taskiem/plans.yaml
# The one-VM deployment kit of this release: servers take it from here on an
# upgrade or a rollback (deploy/vm/taskiem-vps sync_kit, docs/vm.md#releases).
COPY deploy/vm /usr/share/taskiem/vm
COPY --from=build --chown=nonroot:nonroot /out/archive /var/lib/taskiem/archive
COPY --from=build --chown=nonroot:nonroot /out/anchors /var/lib/taskiem/anchors
ENV TASKIEM_WEB_DIR=/web TASKIEM_BILLING_PLANS=/etc/taskiem/plans.yaml
USER nonroot:nonroot
EXPOSE 8080 8081 9090
ENTRYPOINT ["/taskiem"]
