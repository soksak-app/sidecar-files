# Files sidecar

[English](README.md)

`@soksak/sidecar-files`: 줄 단위 JSON으로 프로젝트 폴더 안의 디렉터리를 나열하고 감시하며, text 파일을 읽고 쓰고 감시한다. 프로토콜과 host 계약은 soksak core spec(`docs/spec/sidecars.md`)이 정한다.

```sh
make test                 # test
make build                # sidecar.json이 가리키는 실행 파일
make release OUT=<folder> SOK=<core>/target/debug/sok   # 이 platform의 release
make install-hooks                # clone 후 한 번: commit 때 commit message와 record를 검사
```

Checklist는 [docs/features.md](docs/features.md)다.

## Release

`main` push와 pull request는 `.github/workflows/ci.yml`의 검사를 실행하고, push는 아무것도 release하지 않는다. 사람이 로컬에서 확인한 뒤 `gh workflow run release.yml -R soksak-app/sidecar-files --ref main`으로 release를 시작한다. 그 run은 같은 검사를 실행하고, kit의 release gate는 원격에 tag가 없을 때만 `package.json`이 선언한 version을 release한다.
