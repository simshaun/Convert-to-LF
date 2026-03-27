# Convert-to-LF

A small utility for converting line endings to LF on all (non-binary) files in a directory.

# Building:

1. Install Go
2. Run `go build -ldflags="-s -w" -o lf.exe`
3. If it complains, run `go mod init lf && go mod tidy` and then the build command again.
4. Place lf.exe in a directory in PATH