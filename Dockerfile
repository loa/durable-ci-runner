# syntax=docker/dockerfile:1

FROM --platform=$BUILDPLATFORM golang:1.22-alpine AS build
ARG TARGETOS
ARG TARGETARCH
WORKDIR /src
COPY go.mod ./
COPY *.go ./
RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} \
    go build -trimpath -ldflags="-s -w" -o /out/webhook .

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/webhook /webhook
USER nonroot:nonroot
EXPOSE 8080
LABEL org.opencontainers.image.source="https://github.com/loa/persistent-ci-runner" \
      org.opencontainers.image.description="GitHub webhook receiver that logs deliveries" \
      org.opencontainers.image.licenses="Apache-2.0"
ENTRYPOINT ["/webhook"]
