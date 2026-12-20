# linuxwasm2go

The Linux kernel that [unkernel](https://github.com/pithings/unkernel) builds
for WebAssembly, translated into Go by
[wasm2go](https://github.com/goccy/wasm2go): the Go module
`github.com/goccy/linuxwasm2go`.

Every file of the module but this repository's own (`Makefile`, `README.md`,
`SECURITY.md`, `LICENSE`, `.gitignore`, `.github/workflows/ci.yml`) comes from
a release of
[linux-wasm](https://github.com/goccy/linux-wasm), which builds it in CI and
attests it. `linux_wasm2go.sha256` is the release's manifest of those files.

Each package below the root (`base`, `p0`, ...) is a Go module of its own,
with its `go.mod` in its directory and its import path as its module path:
the go command takes no module larger than 500 MiB, and the translated kernel
is larger than that. A program requires `github.com/goccy/linuxwasm2go`, and
`go mod tidy` adds the others.

## Updating

Set `LINUX_WASM_VERSION` in the `Makefile` to the linux-wasm release, then:

```sh
make bundle   # download the release's bundle, replace the bundle in place, and verify it
make build    # build every package of every module
```

Once the update is merged, tag it in every module at once, with the
linux-wasm release's version, and push the tags:

```sh
make tags     # v0.3.0, base/v0.3.0, p0/v0.3.0, ...
git push origin --tags
```

## Verifying

```sh
make verify
```

- `verify-release` — every file the manifest lists matches its digest.
- `verify-complete` — the tracked files are the manifest's and the
  repository's own, and nothing else.
- `verify-attestation` — every file is a subject of the SLSA build-provenance
  attestation of the release, signed by linux-wasm's `release.yml` for the tag
  `LINUX_WASM_VERSION` on a GitHub-hosted runner, checked offline with
  `gh attestation verify --bundle`.

CI runs `make verify` and `make build` on every push and pull request.

## License

GPL-2.0-only (`LICENSE`), as the Linux kernel it is translated from; the
initramfs it carries (`initrd.cpio`) holds software under the licenses listed
in unkernel's `THIRD-PARTY.md`.
