# Changelog

[한국어](CHANGELOG.ko.md)

## Unreleased
- S76: The version is 0.0.17, so the release run publishes S75, the Windows x64 build, with the `darwin-arm64`, `linux-x64` and `windows-x64` packs.
- S75-1: The Go tests compile for Windows: the POSIX cases of the file operations (umask, inode, mode bits, extended attributes, FIFOs) run under the constraint `unix` in `tests/posix_test.go` and `tests/executable_test.go`, the process tests build `sok-files.exe` on Windows, and the event source test runs the program of the kit with node from a file path.
- S75-2: Windows watches a directory with `ReadDirectoryChangesW` and a regular file with `ReadDirectoryChangesW` on its folder, keeping the records that name the file; a read that lost its records is reported as a change, and a stop returns without waiting, so a change callback can stop a watch. The watch and policy watch cases pass on Windows x64.
- S75-3: Windows reads `mono_ns` from `QueryUnbiasedInterruptTimePrecise` in nanoseconds, the clock of core `docs/spec/logging.md#event`.
- S75-4: Windows returns `not implemented on windows` for `SetProcessDisplayName`, the LaunchServices registration of macOS; the comment and the spec state why.
- S75-5: On Windows the recipes of the Makefile need no POSIX shell and run with cmd.exe as well as with sh, and `make build` writes `build/sok-files.exe`, which the package publishes; CI runs `make test` on `windows-latest`, and `.gitattributes` keeps LF line ends in every checkout.
- S75-6: The release workflow packs `soksak-sidecar-files-<version>-windows-x64.tgz` on `windows-latest`.
- S75-1: On Windows a request path that starts with `/` or `\` or names a volume fails with `must be relative to the root`, and the event log creates its folder and files with the protected access list of the current user and renames its open file at the rotation.
- S75-7: On Windows `executable: true` gives the protected access list of 0755, a created file or folder takes the list of its folder, and `createFolder` creates the missing parents of a path.
- S75-1: The sidecar reads the log policy and the files of `read` and `readBytes` with an open that shares deletion on Windows, so a rename over the file by the host or an editor does not fail while the sidecar reads it.
- S75-1: On Windows the sidecar moves its event log generations with a rename of POSIX semantics, which replaces a file that another process holds open; a file system that refuses it fails the rename with its error.
- S75-8: `sidecar.json` keeps `executable: "build/sok-files"` for every platform; on Windows the host starts `build/sok-files.exe` (core `docs/spec/sidecars.md#executable-file`).
- S74: The version is 0.0.16, so the release run publishes S70: the sidecar ends through one cleanup on `SIGTERM` and on the end of its input, which stores `sidecar.files.exit`, ends every watch and flushes the event file. S69 and S71 change only how a release and its checks start.
- S69: A push to main runs only the checks; a person starts a release with `gh workflow run release.yml -R soksak-app/sidecar-files --ref main`.
- S68: Version 0.0.15 is released with the `darwin-arm64` and `linux-x64` packs; its release run is the first CI run of S67-2 on Linux x64, and it passed.
- S67-3: `src/platform/linux/unsupported.go` holds the Linux `SetProcessDisplayName`, which returns `not implemented on linux`, as `unsupported.go` of Windows holds its operations; `watch.go` holds the inotify watch only. The behavior is unchanged.
- S67-2: The `test-linux` job of `ci.yml` runs `make test` on `ubuntu-26.04-arm` and `ubuntu-26.04`. The `pack` job of `release.yml` runs `make release` on `macos-15` for `darwin-arm64` and on `ubuntu-26.04` for `linux-x64`, requires the pack name of its platform and uploads the pack; the `release` job requires the head of `main` and the absence of the tag, downloads every pack and publishes them with the tag. Red: the two S67-2 cases of `tests/workflows.test.mjs` failed with `test-linux must run on the runner of its matrix` and `release.yml must have the job pack`. Green: the nine cases of the file pass, and on Linux x86_64 `make release` writes `soksak-sidecar-files-0.0.14-linux-x64.tgz`, whose static executable lists a folder and reports a file created in a watched folder.
- S67-1: On Linux, `make build` and `make test` run Go with `CGO_ENABLED=0`, so the Linux executable links no C library. Red: `each go command of build and test runs without cgo on Linux (S67-1)` failed with `make build runs with cgo`. Green: it passes, and `make build` writes a statically linked x86-64 executable.
- S63: Version 0.0.14 is released.
- S66: The package.json repository field is https://github.com/soksak-app/sidecar-files, the form that the registry requires.

- S65-1: A grant `git` request runs `git status` with `--no-optional-locks`, so it leaves `.git/index` unchanged.
- S65-2: `TestEachGitCallIsAnEventWithItsResult` expects the `--no-optional-locks` flag that S65-1 added to the grant `git` status, so the test passes on the code.
- S65: A request with the `grant` member reads only: `list`, `read`, `readBytes` and `git` run, and any other operation fails with `grant request refuses operation <operation>` before it runs. The manifest declares `grant: true`.
- S65: Grant requests refuse a `read` or `readBytes` path that leaves the granted folder through `..` or a symbolic link, and a `readBytes` of a file above 33554432 bytes, with the same texts as a project request (`tests/grant_containment_test.go`).
- S65: `list` follows a symbolic link only to a target inside the root and reports a link whose target lies outside the root as itself. A folder with more than 10000 direct entries fails `list` with `list has more than 10000 entries`.
- S65: The grant is validated by the Go tests of its refusals, containment, byte and entry limits, and `git` status, and by the host window check of core F1230 (F1230-2-2 and F1739), which passes on the three hosts.

- S64: Each entry of `list` carries `modified`, the modification time in milliseconds since the Unix epoch; a symbolic link with a target carries the time of its target. A view can order the files newest first. Two cases in `tests/serve_test.go` cover files, a folder, a link with a target and a link without one.
- S63: The version is 0.0.14, which releases the listing times (S64), the grant (S65) and the https repository form (S66) on top of 0.0.13.- S62: `write` takes an optional boolean `executable`. `true` sets the mode of the written file to 0755 exactly, for a new file and for an existing file, after the `expect` check and before any byte is written. Without the member the behaviour is unchanged, and a non-boolean `executable` fails with `write executable must be a boolean`. Five cases in `tests/executable_test.go` cover a new file under a restrictive umask, an existing file, the unchanged mode without the member, the refusal of a non-boolean value and a changed file.
- S61: The candidate is 0.0.12, which carries `createFolder` (S58), the members of `write` and `writeBytes` (S59) and the `sidecar.json` members of the specification (S60).
- S60: The spec states that `sidecar.json` declares no operation list and that its `message.operationField` selects the operation, replacing the stale sentence about four host operations. The documentation change has no behavior change.
- S59: The spec of `write` and `writeBytes` states the members that they require, the refusal text of each absent member and the SHA-256 rule of `expect`. The code and tests already refuse these requests, so no behavior changes.
- S58: `{operation: "createFolder"}` creates `root/path` and its missing parent folders with mode 0777 under the umask. An existing folder answers success, an existing non-folder fails with `not a folder: <path>`, and the path rules of `list` apply. Five cases in `tests/folder_test.go` cover the mode, idempotence, refusal, paths that leave the root and symbolic links.
- S57: cgo compiles every C object and the host linker links the sidecar for macOS 14.4, the `MACOS_MINIMUM` of the Makefile, and `make build` and `make test` fail when the linker reports an object built for a newer macOS.
- S56: The existing in-place writer has a `WritableFile` operation boundary. Nine real-file cases cover partial writes, truncate, sync and close failures, combined errors and successful completion. Ten controlled mutations prove that the assertions reject lost errors, false versions, missing cleanup and changed bytes. Focused read/write, mutation, documentation and event checks pass on macOS.
- S55: The comment of the policy test names `docs/spec/cases/log-contract/policy/cases.json`, the core file that its golden cases copy.
- S53: The push check and CI run the checklist history check `sok-check docs --range` of kit 0.0.14 on the pushed range, after the commit message check.
- F474-sidecar-files: The release run published v0.0.11, and the registry lists it.
- F474-sidecar-files: The candidate is 0.0.11, which carries the checks and the command names of F463 to F472.
- F472-sidecar-files: The names of the commands state what they do, and `sok-check commands` holds them.
- S54: The event file opens with schema 3, the number of the core event contract, so `sok debug query` reads it.
- F468-sidecar-files: The repository runs `soksak-check docs` and `soksak-check events` of the kit with `event-sources.json`.
- F466-sidecar-files: The repository pins the kit release that reports a citation of a local build log or a temporary log.
- F467-sidecar-files: The repository pins `@soksak/kit`.
- F463-sidecar-files: The repository uses the checks kit and its one executable `soksak-check`.
- S52: The lockfile names no local link, so the frozen installation of the hosted jobs passes.
- S51: The repository uses the records kit 0.0.6, whose release gate accepts a closed item with a `Closed:` reason.
- S50: The version is 0.0.10.
- F355-3-4-files-sidecar: The checks come from the records kit and events kit releases instead of the plugin API of core, and the sidecar test checks the values of `sidecar.json` without `validateSidecar`. Red: `the checks come from the kit releases, and the plugin API of core is no dependency` failed. Green: it passes, and `make test` passes.
- F355-4-files-sidecar-2: The make release test reads the `npm pack` line of `make -n release`, because GNU make prints directory lines after it on Linux.
- F355-4-files-sidecar-1: The lockfile holds no override and no link of a local development folder, which the frozen install of CI refuses, and a test fails on either.
- F355-4-files-sidecar: `make release OUT=<folder>` writes the release with `npm pack`, which keeps the execute bit, and release.yml no longer downloads the sok of a core release, because core installs the `npm pack` file of a sidecar and has no `sok sidecar release`. The dependencies on core are pinned to the core release `v0.0.25`.
- S49: Version 0.0.9 carries S48.
- S48: `sidecar.json` declares no `hostReadOperations`, which core refuses from the release that holds F332-4-7.
- S37: v0.0.8 is published and the registry lists it.
- F272-files-sidecar: A push to `main` releases the declared version through `soksak-release-gate` when its tag is absent, with the `sok` of the core release `v0.0.21`, and the dependencies on core are the packed release files of that release; no workflow checks out core.
- S47: Version 0.0.8 requires core 0.0.21. On core 0.0.20 a fresh selection of this version fails with `sidecar.json: unknown field displayName`, because that core reads only the earlier fields of `sidecar.json`; an installation that already uses an earlier version keeps it. A core 0.0.20 installation updates the application to 0.0.21 first.

- S46: The sidecar pins the core revision whose process identity package registers the process with its display name, so LaunchServices lists the sidecar with its display name from its first listing.
- S41-1: A fresh frozen install on the macOS runner of `ci.yml` resolves the pinned native process-identity Git dependency, runs its `prepare`, and the sidecar builds and passes its tests with it.
- S7: The CI and release workflows are complete: `release.yml` published the releases `v0.0.3` to `v0.0.6` from their tags, and `ci.yml` tests `main` on macOS and Linux.
- S13: A watched regular file on Linux is a supported watch, as S18.5.2 requires, and not an unimplemented operation; the Linux run of S34 confirms it.
- S34: `TestWatchReportsAChangedFileContent` and the policy reload tests pass on Linux in the `test-linux` job of `ci.yml` (`ubuntu-26.04-arm`).
- S45: The specification of `watch` states the message `{error: text}` without `id` that the sidecar sends when a watch fails after it started or does not stop as the input closes.
- F275-files-sidecar: `make install` installs the locked dependencies; the tests, checks and builds no longer install.
- F274-1-files-sidecar: The make target test prints a recipe without the directory lines of a nested make.
- F274-files-sidecar: The pre-push hook checks only the commit messages that a push publishes; CI runs the tests and checks.
- S44: Approve only the native process-identity Git dependency build in the
  tracked pnpm workspace policy. Red: without approval, a clean frozen install
  omitted the optional package payload and the Files consumer failed with
  `MODULE_NOT_FOUND`. Green: the approved install ran `prepare: make`; the
  consumer passed 1/1 and found the header (526 bytes), static library
  (3568 bytes) and pkg-config file (337 bytes). The Darwin sidecar package
  build remains open under S41-1.

- S43: Pin the plugin API and Darwin process-identity package to the same
  fetchable public core commit and use it for the release CLI build. The
  canonical lock resolves both as version 0.0.21. Red: the unchanged manifest
  consumer removed the required `displayName` before calling the current SDK
  validator. Green: the consumer validates the full `sidecar.json`; the
  manifest owner and developer-linked native-package consumer pass 1/1 each,
  and the SDK event census/catalog check passes for 22 sources and 16 events.
  The external frozen install and Darwin package build remain under S41-1; public
  v0.0.8 remains unpublished.

- S41-2: Verify the installed Darwin native process-identity package through public package resolution and its build files. The owning consumer passes and the standard sidecar build succeeds on macOS arm64. Replace the remote-install fixture that omitted local overrides; keep local workspace/lock overrides uncommitted and external Git-ref installation acceptance open under S41-1.

- F239-77-files-sidecar: Complete local schema-3 catalog acceptance with the matching installed diagnostic cohort. The current SDK checks 22 sources with zero pending rules and 16 events; both host installations contain the exact source catalog and pass application log audits. Public publication remains separate.

- F239-77-files-sidecar: Convert the sidecar event catalog to schema 3 JSON
  Schema while preserving event names, classes, levels and field requirements.
  Red: the current core reader reported schema-2 and compact-field findings.
  Green: current-core catalog reporting has zero findings for 16 declarations
  and 18 emit sites; the focused class and field-shape Go tests pass 2/2.
  Runtime acceptance requires a fresh install with the schema-3 core and package
  cohort.

- S42: The Files sidecar embeds `sidecar.json` and registers its declared process identity without reading a host environment variable. Red: the live-process test started the unchanged executable without that variable, which reported it as required and had no LaunchServices name. Green: the startup and live-process tests pass with the variable absent and with a conflicting value; `make test` passes, and the sidecar builds as a Mach-O arm64 executable on macOS arm64. No release was published.
- S41: The files sidecar requires `sidecar.json.displayName`, receives it as `SOKSAK_SIDECAR_DISPLAY_NAME`, and registers the exact LaunchServices name before runtime initialization while retaining its first start record. Red: the unchanged entry point accepted a missing value, and a real child had no LaunchServices entry. Green: both owning tests pass; scoped Go, manifest, records checks and the local version 0.0.8 build pass on macOS arm64.

- S40: An invalid request line is refused and the files sidecar keeps running: a line that names its surface is answered with its error on that surface, and a line without a readable surface is logged and skipped. Red: the test `TestAnInvalidRequestIsRefusedAndTheSidecarKeepsRunning` failed with `serve: invalid request` when the sidecar exited on the first invalid line. Green: the test passes and the next request is answered.
- S39: The make-targets test clears `MAKEFLAGS` and `RANGE` from the environment of the child make, so the default range is printed inside the pre-push hook. Red: with `RANGE` set, the default range assertion failed. Green: the test passes with and without `RANGE`.
- S38: The pre-push hook runs `make push-check`, which runs `make test` and the commit message check of the pushed range, as the ci workflow does. Red: `tests/make-targets.test.mjs` failed on the missing recipe and the missing hook. Green: 2 of 2 tests pass, and `make push-check` passes.
- S36: The `log.dropped` record carries `channel` and `queued` as the core catalog declares them (F212.1-2-2-3-1). The emitter and `events.json` already had both from S26; this entry records the Red check, in which removing them from the emitted line failed the golden field tests, and its restoration.
- S35: The tree test `TestDirectoryDetailFollowsTheRankOfItsDescendantStatuses` checks the directory detail against the rank of its descendant statuses (deleted, modified, added, renamed, untracked). The code matches the rank, so the test is a pin. A mutation that ranked `renamed` above `deleted` failed the test.
- F238-d-16: add the host-read-only `snapshot`, `expand`, `collapse` and `select` tree operations. The sidecar owns the visible rows, per-path git details, selection, expanded directories and route generations; each reply carries a full snapshot and echoes the request `cids`. Closing a session, changing the root and restarting the process reset the matching in-memory route state.
- S34: `TestWatchReportsAChangedFileContent` now runs on Linux as well as macOS; Linux execution and policy-reload validation remain pending.
- S31: The process writes one record as its first action, before any setup: the text record `<UTC time> info sidecar files: started` on the standard error, which the host stores as a record of the layer `sidecar`, so the time from the spawn of the process to its first own record is visible. The record goes to the standard error and not to the event file, because the file of the contract starts with `log.open`. A clean run now writes exactly that record on its standard error.

- S30: A failed write stores its pending loss records at the next write. Before, a loss of a failed debug write was stored only when a later debug event arrived, and a loss of a failed main write only when a later main event arrived, so a failed write followed only by Close left a range of seq neither stored nor named.

- S29: A failed write keeps each loss that its batch holds. Each `log.dropped` line of the batch is recorded again with its own channel and reason, and the other lines are recorded as the failed write, one record for each run of consecutive seq. Before, a failed main-file batch that held a debug loss merged the losses into one record of the channel `other`.

- S27: Losses are counted per channel and reason; each `log.dropped` names its channel (`other` for error, warn and info, `debug` for debug and trace) and is stored in the main file. A failed write of the debug file is recorded with the channel debug.

- S28: The writer releases the queue charge of each event it writes or counts as lost, so the queue accepts events again after the writer writes them; before, the queue refused every event after its first bound of events for the life of the process.

- S26: `log.dropped` declares and writes `queued`, the largest queue depth at the refusals that the record counts, and `events.json` declares it as core does; `tests/fixtures/log-contract/base-dropped.json` is copied from the core catalog.

- S25: new commits are authored as `min-0-max <max@blue.tools>`; `.mailmap` maps the former name `min-median-max`, and published commits are not rewritten.

- S24: version 0.0.6 releases the default policy of errors (S23).
- S23: The default policy stores only `error` in every class, before the first policy and while no `log-policy.json` exists, so `warn`, `info`, `debug` and `trace` events are refused. The golden cases `tests/fixtures/policy/cases.json` are copied from core.
- S21: `make hooks` sets `.githooks` as the hook folder, so a commit whose message breaks the commit form or the term rules, or whose records break the record rules, is refused when it is made.
- S20: `make test` runs the record check `soksak-records`, and CI checks the form of each pushed commit message with `soksak-commits`.
- S19: `@soksak/plugin-api` comes from the core release tag `v0.0.11` instead of a commit, and the release workflow builds `sok` from that release.
- F1: the event catalog names the sidecar `files` and declares the `log.*` events in the form of the base, and the writer stores the class of every line, an event outside the catalog as undeclared, and the channel other on log.dropped.
- F2: the writer stores debug and trace in `files-<boot>.debug.jsonl`, which it creates with the first line of its channel; one seq counts across both files and each rotates by its generations.
- S18.5.2: the sidecar reads `log-policy.json` in the parent folder of `--log-dir` when it starts and watches it through the file system events of the platform: a creation, a write, a replacement and a rename put its policy in force, a removal restores the default policy, an empty file waits, and a refused file is reported once as `error: log policy: <text>`. The inotify watch of a regular file reports writes.
- S18.5.1: the writer reads the policy by the rules of core (`events.ParsePolicy`), gates each event of the catalog by its class and level before its fields are built, and stores `log.policy` (first policy and each change) and `log.gated` (exact counts of the events the gate did not build); `tests/fixtures/policy/cases.json` is the copy of the golden cases that core owns.
- S18.4: `events.json` declares the events of the sidecar and `sidecar.json` names it in `events`; `make test` runs the census and the catalog check of `soksak-events` with `census.json`; `@soksak/plugin-api` resolves from a core commit that has the command.
- S18.3: `Serve` stores `sidecar.files.request` (operation, result, `micros`, `error` as `<code>: <text>`), the watch events and `sidecar.files.git` with the `cids` of the request, and each reply line carries the `cids` of its request beside `surface` and `body`.
- S18.2: every goroutine starts through `src/routine`, which records a panic as `sidecar.files.panic` and ends the process with status 2; `main` takes `--log-dir` and stores `sidecar.files.start`, `sidecar.files.failure` and `sidecar.files.exit` instead of only printing the failure.
- S18.1: the event writer (`src/events`) stores `files-<boot>.jsonl` in schema 2 with microsecond `ts_us`, `mono_ns`, `cids`, a bounded queue, `log.dropped`, rotation and a flush with a deadline; the platform reads the monotonic clock.
- S17: the documents and comments call plugins, sidecars and releases by those words.

- F238-d-16: add host-read-only `snapshot`, `expand`, `collapse`, and `select` tree operations. The sidecar owns visible rows, per-path git details, selection, expanded directories, and route generations; each reply carries a full fresh snapshot and echoes request `cids`. Session close, root change, and process restart reset the appropriate in-memory route state.
