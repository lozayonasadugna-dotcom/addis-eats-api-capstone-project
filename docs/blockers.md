# Blockers & Known Notes

- **Windows `-race` detector:** `go test -race ./...` requires `CGO_ENABLED=1` and a local C compiler (`gcc`). Using `go test -v ./...` locally on Windows 10.
- **Line endings:** `.gitattributes` enforces LF for Go and Markdown files to prevent CRLF warnings in Git Bash.
