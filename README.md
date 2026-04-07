# FORUM

## Installation Notes

The package **github.com/mattn/go-sqlite3** requires the following in the environment:
- a C toolchain installed (gcc/clang)
- CGO_ENABLED=1
- SQLite development headers (e.g. install libsqlite3-dev on Debian/Ubuntu)

For Ubuntu / WSL in Windows

1. Install the toolchain.
    ```
    sudo apt update
    sudo apt install build-essential libsqlite3-dev
    ```
2. Make sure it builds using the toolchain.
    ```
    go env -w CGO_ENABLED=1
    ```
3. Optionally check and verify environment variables
    ```
    go env CGO_ENABLED GOOS GOARCH CC
    which gcc
    ```