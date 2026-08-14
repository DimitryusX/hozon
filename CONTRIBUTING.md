# Contributing

## Layout

- `hozon-cli/` — CLI (`hozon`)
- `hozon-web/` — server (`hozon-server`) + stub page

## Development

Go 1.25+.

```bash
cd hozon-web && go test ./... && go build -o bin/hozon-server ./cmd/hozon-server
cd ../hozon-cli && go test ./... && go build -o bin/hozon ./cmd/hozon
```

```bash
gofmt -w .
go vet ./...
```

Do not commit `.env`, `bin/`, `dist/`, or `data/`.

Keep PRs focused; update the root [README](./README.md) when user-facing behavior changes.
