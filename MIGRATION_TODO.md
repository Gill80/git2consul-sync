# Migration TODO

## Priority 1
- [ ] Run `go test ./...`
- [ ] Run `go build ./...`
- [ ] Identify broken imports
- [ ] Identify orphaned legacy packages

## Priority 2
- [ ] Reconnect old repository logic into `internal/git`
- [ ] Reconnect old kv logic into `internal/consul`
- [ ] Reconnect old watcher logic into `internal/webhook`
- [ ] Reconnect old runner logic into `internal/app`

## Priority 3
- [ ] Add real dry-run on sync path
- [ ] Add health endpoints
- [ ] Add Prometheus metrics
- [ ] Replace remaining legacy logging if needed
