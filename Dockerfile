# --- Build stage: compile a static binary -----------------------------------
FROM golang:1.26-bookworm AS build

# VERSION is the version reported by -version (v-prefixed tag or dev).
ARG VERSION=dev

# mautrix >= 0.34 imports the experimental encoding/json/v2, which Go 1.26
# only exposes when the jsonv2 experiment is enabled (same env as CI and
# flake.nix).
ENV GOEXPERIMENT=jsonv2

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -trimpath \
    -ldflags="-s -w -X main.version=${VERSION#v}" \
    -o /out/mmbridge ./cmd/mmbridge

# --- Runtime stage: distroless static, no Go toolchain ----------------------
# The image bundles CA certificates, which is all the daemon needs at
# runtime: TLS to the homeserver and to the Mojang session APIs. It runs as
# an unprivileged nonroot user; the configuration file and the Minecraft
# log it tails are bind mounts supplied at run time.
FROM gcr.io/distroless/static-debian12:nonroot

COPY --from=build /out/mmbridge /usr/local/bin/mmbridge

ENTRYPOINT [ "/usr/local/bin/mmbridge" ]
