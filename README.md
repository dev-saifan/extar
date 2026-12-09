# extar

A tiny, zero-dependency wrapper around `tar` that eliminates flag memorization while preserving full native `tar` power.

## Features

- **Human-readable commands:** Use `compress` / `c`, `extract` / `x`, and `list` / `l` instead of `-cvf` or `-xvf`.
- **Smart Zstd defaults:** Omitting an output filename automatically creates `<name>.tar.zst`.
- **Auto-compression:** Automatically detects `.tar.zst`, `.tar.gz`, `.tar.xz`, `.tar.bz2`, `.tar.lz4`, and `.tar`.
- **Full pass-through:** Extra flags pass directly to `tar` (or use `extar raw` for unrestricted native `tar` access).

## Usage

### Compress
```bash
# Auto-creates folder.tar.zst
extar compress folder/
extar c folder/

# Specify a custom archive name or format
extar c file1.txt file2.txt backup.tar.zst
extar c project/ release.tar.xz
```

### Extract
```bash
extar extract backup.tar.zst
extar x backup.tar.zst

# Pass native tar flags directly
extar x backup.tar.zst -C /tmp --strip-components=1
```

### List Contents
```bash
extar list backup.tar.zst
extar l backup.tar.zst
```

### Raw Pass-Through
```bash
extar raw --diff -f backup.tar.zst
extar r --help
```

## Installation

### Download Prebuilt Binaries
Grab the latest **ELF** (Linux), **Mach-O** (macOS), or **`.exe`** (Windows) binary from the [Releases](../../releases) page and place it in your `PATH`.

### Build from Source
Requires Go 1.21+ and system `tar`:
```bash
git clone https://github.com/dev-saifan/extar.git
cd extar
go build -ldflags="-s -w" -o extar .
sudo mv extar /usr/local/bin/
```
