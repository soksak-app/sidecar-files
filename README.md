# Files sidecar

[한국어](README.ko.md)

`@soksak/sidecar-files`: lists and watches directories, and reads, writes and watches text files, inside a project folder over line-delimited JSON. The protocol and the host contract are defined in the soksak core specification (`docs/spec/sidecars.md`).

```sh
make test                 # tests
make build                # the executable that sidecar.json names
make release OUT=<folder> SOK=<core>/target/debug/sok   # the release for this platform
make install-hooks                # once after cloning: check commit messages and records at commit time
```

The checklist is [docs/features.md](docs/features.md).

## Release

A push to `main` and a pull request run the checks of `.github/workflows/ci.yml`, and a push releases nothing. A person starts a release after verifying it locally with `gh workflow run release.yml -R soksak-app/sidecar-files --ref main`; the run runs the same checks, and the release gate of the kit releases the version that `package.json` declares only when the remote has no tag of it.
