# ndu

Use t.TempDir for directory tests. Keep file sizes deterministic and do not scan user directories.

Check both the Go version from go.mod and stable with GOTOOLCHAIN=local.

```sh
go test -mod=readonly -count=1 ./...
tempdir=$(mktemp -d)
go build -mod=readonly -o "$tempdir/" ./...
git status --short
```

Keep generated binaries out of Git. Review dependency updates manually.
