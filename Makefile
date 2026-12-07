# files sidecar repository 의 test, build, release(docs/features.md). release 는 npm pack 으로 sidecar 폴더를 쓴다.
.PHONY: install test build release check-range install-hooks

GO_FLAGS ?=

# The recipes and the $(shell) calls that run on Windows run with cmd.exe as well as with sh: GNU Make for Windows runs them with
# sh when it finds sh in PATH and otherwise with cmd.exe or as a program, and the most ordinary Windows has no sh (S75-5). So they
# use no syntax of a POSIX shell, quote with double quotes, and run the tools through node and pnpm.
ifeq ($(OS),Windows_NT)
# Windows starts only a file whose name ends with an executable extension, so the executable is build/sok-files.exe (S75-5).
EXE := .exe
else
SYSTEM := $(shell uname -s)
endif
# The platform key of the release (core docs/spec/installation.md#sidecar-release).
PLATFORM := $(shell node -p "(process.platform === 'win32' ? 'windows' : process.platform) + '-' + process.arch")

ifeq ($(SYSTEM),Darwin)
# The oldest macOS that the sidecar runs on, the value of core (core Makefile MACOS_MINIMUM). cgo compiles every C object for it
# and the host linker links the executable for it; a test that starts go reads both values from its environment (S57).
MACOS_MINIMUM = 14.4
MACOS_ENV = CGO_CFLAGS="-O2 -g -mmacosx-version-min=$(MACOS_MINIMUM)" CGO_LDFLAGS="-O2 -g -mmacosx-version-min=$(MACOS_MINIMUM)"
PROCESS_IDENTITY_PKGCONFIG = $(shell node -e 'const path=require("node:path");const {createRequire}=require("node:module");const r=createRequire(path.join(process.cwd(),"package.json"));process.stdout.write(path.join(path.dirname(r.resolve("@soksak/native-process-identity-darwin/package.json")),"lib/pkgconfig"))')
PROCESS_IDENTITY_ENV = PKG_CONFIG_PATH="$(PROCESS_IDENTITY_PKGCONFIG)$(if $(PKG_CONFIG_PATH),:$(PKG_CONFIG_PATH))"
.PHONY: check-process-identity
check-process-identity:
	@node -e 'const fs=require("node:fs");const path=require("node:path");const {createRequire}=require("node:module");const r=createRequire(path.join(process.cwd(),"package.json"));const root=path.dirname(r.resolve("@soksak/native-process-identity-darwin/package.json"));for(const f of ["include/soksak_process_identity.h","lib/libsoksak-process-identity.a","lib/pkgconfig/soksak-process-identity.pc"]){if(!fs.existsSync(path.join(root,f)))throw new Error(`native process identity package is missing ${f}`)}'
test: check-process-identity
build: check-process-identity
endif

ifeq ($(SYSTEM),Linux)
# No Linux source uses cgo, so Go builds the Linux executable without cgo and it links no C library; a test that starts go reads
# the value from its environment (S67-1).
LINUX_ENV = CGO_ENABLED=0
endif

# Each go build and go test runs under scripts/check-link.mjs, which fails it when the linker reports an object built for a newer
# macOS than the executable declares (S57).
GO = $(PROCESS_IDENTITY_ENV) $(MACOS_ENV) $(LINUX_ENV) node scripts/check-link.mjs go

# node test 는 sidecar.json 이 선언한 값을 검사하고, sok-check events 는 kit release 의 event source check 와 event catalog 검사다.
# The installation stage (core docs/spec/plugins.md#repositories): it installs the locked dependencies; the tests, checks and packs consume them without installing.
install:
	pnpm install --frozen-lockfile

test:
	$(GO) test ./...
	$(MACOS_ENV) $(LINUX_ENV) node --test tests/
	pnpm exec sok-check events --config event-sources.json --catalog events.json
	pnpm exec sok-check docs
	pnpm exec sok-check commands

# sidecar.json 이 가리키는 build/sok-files 를 쓴다. Windows 에서는 build/sok-files.exe 다.
build:
	$(GO) build $(GO_FLAGS) -o build/sok-files$(EXE) ./src

# scripts/pack.mjs writes the npm pack file into OUT and names it with the platform key.
release: build
	$(if $(OUT),,@node -e "process.stderr.write('make release OUT=<folder>\n'); process.exit(2)")
	node scripts/pack.mjs "$(OUT)" "$(PLATFORM)"

# The commit messages and the checklist history of RANGE, because a published commit is kept.
# CI runs it on the commits since the previous release tag (core docs/spec/installation.md#release-checks).
# Example: make check-range RANGE=origin/main..HEAD
check-range:
	$(if $(RANGE),,@node -e "process.stderr.write('make check-range RANGE=<revision range>\n'); process.exit(2)")
	pnpm exec sok-check commits "$(RANGE)"
	pnpm exec sok-check docs --range "$(RANGE)"

# Sets this repository to use .githooks, which checks commit messages and records at commit time.
install-hooks:
	@git config core.hooksPath .githooks
