FROM golang:1.24 AS build
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download || true

COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/git2consul-sync ./cmd/git2consul-sync

FROM gcr.io/distroless/static-debian12
COPY --from=build /out/git2consul-sync /usr/local/bin/git2consul-sync
ENTRYPOINT ["/usr/local/bin/git2consul-sync"]
