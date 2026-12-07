# Install

TRUSS is one program, `truss`. It runs on Linux, macOS and Windows (amd64 and arm64). Nothing runs
in the background until you start it.

## Download a release

1. Open [GitHub Releases](https://github.com/afri-bit/truss/releases/latest) and download the
   archive for your system: `truss_<version>_<os>_<arch>.tar.gz` (Linux, macOS) or `.zip` (Windows).
   `<os>` is `linux`, `darwin` or `windows`; `<arch>` is `amd64` or `arm64`.
2. Check it against `checksums.txt` from the same release:

   ```bash
   sha256sum -c --ignore-missing checksums.txt     # macOS: shasum -a 256 -c ...
   ```

3. Unpack it and put `truss` in a folder on your `PATH`, for example `~/.local/bin`:

   ```bash
   tar -xzf truss_<version>_<os>_<arch>.tar.gz
   install -m 755 truss_*/truss ~/.local/bin/truss
   ```

## Install with Go

You need Go 1.27.3 or newer.

```bash
go install github.com/afri-bit/truss/cmd/truss@latest
```

The program lands in `$(go env GOPATH)/bin` (usually `~/go/bin`). Make sure that folder is on
your `PATH`.

## Build from a checkout

```bash
git clone https://github.com/afri-bit/truss.git
cd truss
bash scripts/install-local.sh          # builds and installs to ~/.local/bin
```

Give another folder as an argument (`bash scripts/install-local.sh /usr/local/bin`) or set `BINDIR`.
On Windows, build with `go build -o truss.exe ./cmd/truss` and move the file yourself.

## Check it

```console
$ truss version
0.3.0
```

If the shell says `command not found`, the folder you installed to is not on your `PATH`. `which -a truss`
(`where truss` on Windows) lists every copy it finds.

## Update

Install the new version over the old one. If the daemon is running, restart it so it uses the new
program: `truss daemon stop && truss daemon start`.

## Next

[Quick start](getting-started.md): a project and a first flow in five minutes.
