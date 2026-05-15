# namecount

Counts how many times each name appears in a file (one name per line).

## Build

```bash
go mod tidy
go build -o namecount .
```

## Usage
```
./namecount [flags] <file>
```

| Flag | Description |
|------|-------------|
| `-sort` | Sort by frequency descending (default: alphabetical) |
| `-top N` | Show only the top N results |


## Tests

```bash
go test ./...
```