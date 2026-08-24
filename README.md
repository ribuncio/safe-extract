# safe-extract

Safe Tar Extractor reads a tar bundle and writes regular files and directories under a destination root. It rejects absolute paths, parent traversal, link entries, and archives that exceed configured file or byte limits.

## Quick start

```
go run . bundle.tar --dir out/
```

Expected summary for a small archive:

```
extracted 12 files in 3 dirs (48213 bytes) to out
```

The optional `--url` flag fetches an http(s) archive to a temporary file before extraction. The download path is capped at 256 MiB.

## How it works

`ExtractReader` walks `archive/tar` entries. Each name is cleaned with `path.Clean`, then checked for empty, absolute, or parent segments. The final target is joined under the destination and verified again with `filepath.Rel`.

Only `TypeReg` and `TypeDir` entries are accepted. Symlinks, hardlinks, devices, and sparse metadata are rejected. `writeLimited` copies each file through an `io.LimitReader` and aborts when the total byte budget is exceeded.

## Options

| Flag | Default | Meaning |
| --- | --- | --- |
| `--dir` | `.` | destination root |
| `--url` | empty | optional http(s) archive source |
| `--max-files` | `10000` | maximum regular files |
| `--max-bytes` | `1073741824` | maximum total uncompressed bytes |
| `--quiet` | `false` | suppress the summary line |

Exit status is `1` for unsafe archives, unsupported entries, transport failures, and limit violations. A clean extraction prints one summary line.

## Output and limits

A traversal attempt stops the extraction with an error like:

```
safeextract: unsafe archive path: "../escape.txt"
```

Files already written before a later entry fails are left in place; run against a fresh directory when atomicity matters. The byte limit applies to file payloads, not tar headers.

## Development

```
git clone https://github.com/ribuncio/safe-extract
cd safe-extract
go test ./...
go vet ./...
```

The package uses only the Go standard library and has no cgo dependencies. Tests build in-memory tar streams for traversal, link, and limit cases.

## Limitations

The extractor does not preserve ownership, ACLs, extended attributes, or timestamps. It does not extract symlinks or hardlinks, and it is not a general-purpose tar implementation. Directory entries are counted separately from regular files.

## License

MIT. See `LICENSE`.
