# syntax=docker/dockerfile:1

FROM gcr.io/distroless/static-debian12:latest

ARG VERSION=0.1.0-dev
ARG COMMIT=unknown
ARG BUILD_DATE=unknown
ARG TARGETPLATFORM

LABEL org.opencontainers.image.title="boxd" \
      org.opencontainers.image.description="boxd control plane and sing-box data plane" \
      org.opencontainers.image.source="https://github.com/xuthus5/boxd" \
      org.opencontainers.image.url="https://github.com/xuthus5/boxd" \
      org.opencontainers.image.licenses="Apache-2.0" \
      org.opencontainers.image.version="${VERSION}" \
      org.opencontainers.image.revision="${COMMIT}" \
      org.opencontainers.image.created="${BUILD_DATE}"

COPY ${TARGETPLATFORM}/boxd /usr/local/bin/boxd
COPY LICENSE NOTICE /licenses/

# TUN and route management require root plus NET_ADMIN. The default Mixed
# inbound can run without either when the container is not used for TUN.
USER 0:0
WORKDIR /var/lib/boxd
VOLUME ["/var/lib/boxd"]
EXPOSE 1080 7662
STOPSIGNAL SIGTERM

ENTRYPOINT ["/usr/local/bin/boxd"]
CMD ["-data-dir", "/var/lib/boxd", "-web", "-listen", "[::]:7662", "-start"]
