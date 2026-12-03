# persistent-ci-runner

Small HTTP service that accepts GitHub webhooks and writes one structured log line per delivery to stdout.

## Run locally

Requires Go 1.22 or newer.

```bash
go run .
```

The process listens on port **8080**.

```bash
curl -sS localhost:8080/healthz

curl -sS -X POST localhost:8080/github/webhook \
  -H 'X-GitHub-Event: ping' \
  -H 'X-GitHub-Delivery: test-1' \
  -H 'Content-Type: application/json' \
  -d '{"zen":"keep it logically awesome"}'
```

`POST /github/webhook` returns 200. The log line includes `X-GitHub-Event`, `X-GitHub-Delivery`, and the request body. Other methods on `/github/webhook` return 405. `GET /healthz` returns 200. If `X-Hub-Signature-256` is present the log records that a signature was sent; unsigned requests are still accepted. Request bodies larger than 10 MiB are rejected with 413.

## Container image

The image is multi-stage. The final stage is distroless, runs as the non-root `nonroot` user, and listens on port 8080.

Build and publish `linux/amd64` and `linux/arm64` to GHCR:

```bash
docker buildx build \
  --platform linux/amd64,linux/arm64 \
  -t ghcr.io/loa/persistent-ci-runner:latest \
  --push \
  .
```

The same build is described in `docker-bake.hcl`. `TAG` defaults to `latest` and can be set to add a second tag (the `latest` tag is always included):

```bash
docker buildx bake --push
TAG="$(git rev-parse HEAD)" docker buildx bake --push
```

Log in first when pushing: `echo "$GITHUB_TOKEN" | docker login ghcr.io -u USERNAME --password-stdin`.

To build both platforms without pushing, omit `--push`. A single platform can be loaded into the local Docker engine:

```bash
docker buildx bake --set webhook.platform=linux/amd64 --load
docker run --rm -p 8080:8080 ghcr.io/loa/persistent-ci-runner:latest
```

`.github/workflows/image.yml` uses [docker/build-push-action](https://github.com/docker/build-push-action) to build and push `linux/amd64` and `linux/arm64` to `ghcr.io/loa/persistent-ci-runner` on pushes to `main`, tagging `latest` and the commit SHA. `docker-bake.hcl` remains the local buildx bake definition.
