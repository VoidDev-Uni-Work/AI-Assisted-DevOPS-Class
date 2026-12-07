# Build a static Go binary, then copy only the runtime artifacts into a small image.
FROM golang:1.27.3 AS build

WORKDIR /src
COPY go.mod ./
COPY *.go ./
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/main .

# BusyBox supplies wget for Docker's HEALTHCHECK; the application image stays minimal.
FROM busybox:1.36.1-musl AS healthcheck

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/main /main
COPY --from=healthcheck /bin/busybox /busybox

EXPOSE 4444
HEALTHCHECK --interval=10s --timeout=2s --start-period=5s --retries=3 CMD ["/busybox", "wget", "-qO-", "http://localhost:4444/"]

ENTRYPOINT ["/main"]
