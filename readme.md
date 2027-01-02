# Setup

```bash

# install go: https://go.dev/doc/install
# create module
go mod init github.com/sunkensocks/chirpy

# compile and run
go build -o out && ./out
# compile and run w/o saving the binary
go run .
```

# Tests
```bash
curl -vX POST -H "Content-Type: application/json" --data-binary @tests/chirp_valid.json http://localhost:8080/api/validate_chirp
curl -vX POST -H "Content-Type: application/json" --data-binary @tests/chirp_too_long.json http://localhost:8080/api/validate_chirp
```