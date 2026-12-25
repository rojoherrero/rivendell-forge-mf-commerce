# syntax=docker/dockerfile:1

FROM docker.io/library/golang:1.27-alpine AS builder

WORKDIR /src
COPY go.mod ./
COPY cmd ./cmd
COPY internal ./internal
COPY web ./web
COPY scripts ./scripts

RUN sh ./scripts/build.sh

FROM docker.io/joseluisq/static-web-server:3.0.0-beta.6

COPY sws.toml /etc/sws.toml
COPY --from=builder /src/dist /public

USER 65532:65532
EXPOSE 8080
CMD ["--config-file", "/etc/sws.toml"]
