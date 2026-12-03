variable "IMAGE" {
  default = "ghcr.io/loa/durable-ci-runner"
}

variable "TAG" {
  default = "latest"
}

group "default" {
  targets = ["webhook"]
}

target "webhook" {
  context    = "."
  dockerfile = "Dockerfile"
  platforms  = ["linux/amd64", "linux/arm64"]
  tags = [
    "${IMAGE}:${TAG}",
    "${IMAGE}:latest",
  ]
}
