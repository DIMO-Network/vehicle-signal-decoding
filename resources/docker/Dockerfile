FROM --platform=$BUILDPLATFORM golang:1.27 AS build
# Runs on the build machine and cross-compiles for the target platform,
# so an arm64 image builds without emulation.
ARG TARGETOS
ARG TARGETARCH
ENV GOOS=$TARGETOS GOARCH=$TARGETARCH
RUN useradd -u 10001 dimo

WORKDIR /go/src/github.com/DIMO-Network/vehicle-signal-decoding/
COPY . /go/src/github.com/DIMO-Network/vehicle-signal-decoding/

ENV CGO_ENABLED=0
ENV GOOS=linux
ENV GOFLAGS=-mod=vendor

RUN ls
RUN go mod tidy
RUN go mod vendor
RUN make install

FROM busybox AS package

LABEL maintainer="DIMO <hello@dimo.zone>"

WORKDIR /

COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=build /etc/passwd /etc/passwd
COPY --from=build /go/src/github.com/DIMO-Network/vehicle-signal-decoding/target/bin/vehicle-signal-decoding .
COPY --from=build /go/src/github.com/DIMO-Network/vehicle-signal-decoding/internal/infrastructure/db/migrations ./internal/infrastructure/db/migrations

USER dimo

EXPOSE 8080
EXPOSE 8888

CMD /vehicle-signal-decoding
