FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
COPY vendor ./vendor
COPY cmd ./cmd
COPY internal ./internal
RUN --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -mod=vendor -o /out/service ./cmd/service && \
    CGO_ENABLED=0 go build -mod=vendor -o /out/cert ./cmd/cert

FROM scratch AS cert
COPY --from=build /out/cert /usr/local/bin/cert
ENTRYPOINT ["/usr/local/bin/cert"]

FROM scratch AS service
COPY --from=build /out/service /usr/local/bin/service
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/service"]
