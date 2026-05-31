
ARG FLUENT_BIT_IMAGE=cr.fluentbit.io/fluent/fluent-bit:latest
FROM ${FLUENT_BIT_IMAGE} AS fluent-bit

FROM golang:1.26-bookworm AS producer-builder

WORKDIR /src/producer
COPY producer/go.mod producer/go.sum ./
RUN go mod download
COPY producer/ ./
RUN CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -o /out/producer .

FROM debian:trixie-slim

RUN apt-get update \
    && apt-get install -y --no-install-recommends \
        bash \
        ca-certificates \
        cron \
        libcurl4 \
        libpq5 \
        libsasl2-2 \
        libyaml-0-2 \
        logrotate \
    && rm -rf /var/lib/apt/lists/*

COPY --from=fluent-bit /fluent-bit /fluent-bit
COPY fluent-bit/fluent-bit/ /fluent-bit/etc/
COPY fluent-bit/cron.d/producer-logrotate /etc/cron.d/producer-logrotate
COPY fluent-bit/logrotate/producer.logrotate.conf /etc/logrotate.d/producer
COPY --from=producer-builder /out/producer /app/producer

RUN chmod 0755 /app/producer \
    && chmod 0644 /etc/cron.d/producer-logrotate /etc/logrotate.d/producer \
    && mkdir -p /logs /fluent-bit/state /fluent-bit-host-logs

CMD ["/bin/bash", "-lc", "\
set -euo pipefail; \
touch /logs/producer.log /fluent-bit-host-logs/fluent-bit.log; \
/fluent-bit/bin/fluent-bit -c /fluent-bit/etc/fluent-bit.conf & \
fluent_bit_pid=$!; \
/usr/sbin/cron; \
(while true; do /usr/sbin/logrotate -s /fluent-bit/state/logrotate.status -f /etc/logrotate.d/producer >> /proc/1/fd/1 2>> /proc/1/fd/2 || true; sleep ${LOGROTATE_FORCE_INTERVAL_SECONDS:-10}; done) & \
rotate_pid=$!; \
cleanup() { \
  if [[ -n ${producer_pid:-} ]]; then kill -TERM \"$producer_pid\" 2>/dev/null || true; wait \"$producer_pid\" 2>/dev/null || true; fi; \
  sleep ${PIPELINE_DRAIN_WAIT:-4}; \
  kill -TERM \"$rotate_pid\" 2>/dev/null || true; wait \"$rotate_pid\" 2>/dev/null || true; \
  kill -TERM \"$fluent_bit_pid\" 2>/dev/null || true; wait \"$fluent_bit_pid\" 2>/dev/null || true; \
}; \
trap cleanup TERM INT; \
/app/producer >> /logs/producer.log 2>&1 & \
producer_pid=$!; \
wait \"$producer_pid\"; \
cleanup \
"]
