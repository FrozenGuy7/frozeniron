Build requirements:

  - Docker
  - internet connection

Preparing (build toolchain docker image, takes a while):

```shell
make prepare
```

Build:

```shell
make release
```

Grab `frozeniron-<OS>-amd64` binary in main directory.

### Dockerless build:

Alternatively, you'll need: 
  - CMake
  - Make
  - C++23 compiler
  - Go >= v1.24.5

Building hook:

```shell
cd hook
# directory name is important, see hook/embed.go
mkdir cmake-build-release-docker-mingw15
cd cmake-build-release-docker-mingw15
cmake ..
make
```

Building installer for your current platform:

```shell
go build .
```

Consult Makefile for more options.

### Native Windows build (MSYS2)

No Docker needed. Install [MSYS2](https://www.msys2.org/) and [Go](https://go.dev/dl/) (version from `go.mod` or
newer), then add the UCRT64 toolchain from an MSYS2 shell:

```shell
pacman -S --needed git mingw-w64-ucrt-x86_64-gcc mingw-w64-ucrt-x86_64-cmake mingw-w64-ucrt-x86_64-ninja
```

From Git Bash or MSYS2, in the repository root:

```shell
./scripts/build-windows.sh
```

It builds `dinput8.dll`, runs `go generate`, and writes `frozeniron-windows-amd64.exe` and `frozeniron-linux-amd64` to
the repository root (`SKIP_LINUX=1` skips the Linux one). If MSYS2 isn't in `C:\msys64`, set `MSYS2_ROOT`; if Go isn't
on `PATH` or in `%LOCALAPPDATA%\Programs\go`, set `GO_BIN_DIR`. CI runs the same script.

### Checks

CI runs these on every pull request; run them before pushing:

```shell
pacman -S --needed mingw-w64-ucrt-x86_64-lua51   # once, from an MSYS2 shell
./scripts/check-lua.sh                           # Lua 5.1 syntax check of moddata/, then the Dynamite stub test
CGO_ENABLED=0 go vet ./...                       # after a build: needs the generated embedded files
CGO_ENABLED=0 go test ./...
```
