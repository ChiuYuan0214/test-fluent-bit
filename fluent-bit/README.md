# Fluent Bit local test

This local setup tails `./logs/records.log` and demonstrates:

- multi-file Fluent Bit config with `@INCLUDE`
- Tail input SQLite offset DB under `./state/records.db`
- filesystem buffering under `./state/storage`
- DLQ rejected chunks under `./state/storage/rejected`
- Fluent Bit runtime logs under `./runtime-logs/fluent-bit.log`
- metrics endpoint on `http://127.0.0.1:2020`
- optional full-copy file output under `./backup/app-records.jsonl`

## Start

```bash
mkdir -p logs state runtime-logs backup
touch logs/records.log
docker compose up --build
```

## Generate logs

In another terminal:

```bash
./scripts/generate-logs.sh
```

Or append manually:

```bash
echo '{"level":"info","message":"manual test"}' >> logs/records.log
```

## Check metrics

```bash
curl http://127.0.0.1:2020/api/v1/metrics/prometheus
curl http://127.0.0.1:2020/api/v1/storage
```

Useful metrics to inspect:

- `fluentbit_input_ingestion_paused`
- `fluentbit_output_retries_total`
- `fluentbit_output_retries_failed_total`
- `fluentbit_output_dropped_records_total`
- `fluentbit_storage_fs_chunks`
- `fluentbit_storage_fs_chunks_busy`

## Simulate copytruncate rotate

```bash
./scripts/copytruncate-rotate.sh
```

## Enable HTTP output test

```bash
mv fluent-bit/outputs/http.conf.disabled fluent-bit/outputs/http.conf
docker compose restart fluent-bit
```

By default it sends to `host.docker.internal:8080/ingest`.
