# Docker image deployment

Jenkins tests the Go app, builds a small static Linux image, pushes it anonymously to `ttl.sh/voiddev-uni-work-ai-assisted-devops-class:2h`, and connects to the `docker` VM over SSH using the Jenkins `target-ssh` credential. The remote container publishes port 4444 and the pipeline waits for its Docker health status to become `healthy`.

## Health checks and orchestration

The image's `HEALTHCHECK` runs BusyBox `wget` against the app's local `/` endpoint every 10 seconds. Docker records the result as the container's health status; a failed check marks it `unhealthy`, but does not itself restart the container.

For example, Docker Compose can use that signal to gate a dependent service with `depends_on: condition: service_healthy`. Compose waits for the dependency's health check to pass before starting the dependent service. This is a startup-ordering check, not a general remediation mechanism: Compose does not automatically restart a still-running container just because its health status becomes `unhealthy`.
