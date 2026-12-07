// Checks the workflows against core docs/spec/plugins.md: a person starts the release (gh workflow run release.yml --ref
// main), and ci.yml runs only when the release calls it or a person starts it (core docs/spec/installation.md#release-checks);
// the release runs ci.yml and the release gate, and writes the npm pack file of the built sidecar folder without a core
// release; no workflow checks out another repository, and the dependencies on core are the packed release files of the core
// release that package.json pins.
import assert from "node:assert/strict";
import { readdirSync, readFileSync } from "node:fs";
import { spawnSync } from "node:child_process";
import test from "node:test";

const read = (path) => readFileSync(new URL(`../${path}`, import.meta.url), "utf8");
const release = read(".github/workflows/release.yml");

test("a person starts the release, ci.yml runs only when the release calls it or a person starts it, and the release runs ci.yml and the release gate (S71)", { timeout: 1000 }, () => {
  assert.match(release, /^on:\n {2}workflow_dispatch:\n(?! )/m, "release.yml must start only on workflow_dispatch");
  assert.doesNotMatch(release, /^ {2}push:/m, "release.yml must not start on a push");
  assert.doesNotMatch(release, /^\s*tags:/m, "release.yml must not start on a pushed tag");
  assert.match(release, /^\s*uses: \.\/\.github\/workflows\/ci\.yml$/m, "release.yml must run ci.yml as its checks");
  assert.match(read(".github/workflows/ci.yml"), /^on:\n {2}workflow_call:\n {2}workflow_dispatch:\n(?! )/m, "ci.yml must start only when release.yml calls it or a person starts it");
  assert.doesNotMatch(read(".github/workflows/ci.yml"), /github\.event/, "no step of ci.yml may depend on the event that started it");
  assert.match(read(".github/workflows/ci.yml"), /^ +run: make check-range RANGE="\$\(git describe --tags --abbrev=0\)\.\.HEAD"$/m, "ci.yml must check the commits since the previous release tag");
  assert.match(release, /sok-check release package\.json docs\/features\.md/, "release.yml must run the release gate");
  assert.match(release, /git ls-remote origin refs\/heads\/main/, "the release must require the run commit to be the head of main");
  assert.match(release, /git ls-remote --tags origin "refs\/tags\/v\$VERSION"/, "the release must require the tag to be absent");
});

test("the release writes the npm pack file of the sidecar and downloads no core release", { timeout: 1000 }, () => {
  assert.match(release, /^\s*run: make release .*OUT=dist$/m, "release.yml must run make release with OUT=dist");
  for (const [pattern, what] of [[/gh release download/, "a release download"], [/CORE_RELEASE/, "a core release variable"],
    [/SOK=/, "a sok path"]]) {
    assert.doesNotMatch(release, pattern, `release.yml must not hold ${what}`);
  }
});

test("make release writes the npm pack file of . named with the platform into the folder that OUT names", { timeout: 30000 }, () => {
  const result = spawnSync("make", ["-n", "release", "OUT=/releases"], { cwd: new URL("..", import.meta.url), encoding: "utf8", timeout: 25000 });
  assert.equal(result.status, 0, result.stderr);
  // GNU make prints the directory lines of a recursive make, so the pack command is found by its program. GNU Make for Windows
  // ends each line with CRLF. The pack runs in scripts/pack.mjs, so the recipe holds no syntax of a POSIX shell and runs with
  // cmd.exe as well as with sh (S75-5).
  const pack = result.stdout.trim().split(/\r?\n/).find((line) => line.includes("scripts/pack.mjs")) ?? result.stdout;
  assert.match(pack, /^node scripts\/pack\.mjs "\/releases" "(?:darwin|linux|windows)-(?:arm64|x64)"$/, `make release runs ${JSON.stringify(pack)}`);
  const script = read("scripts/pack.mjs");
  assert.match(script, /"pack", "--silent", "--pack-destination"/, "scripts/pack.mjs must run npm pack into the folder");
  assert.match(script, /-\$\{platform\}\.tgz/, "scripts/pack.mjs must name the release with the platform");
  assert.doesNotMatch(read("Makefile"), /\bSOK\b|sidecar release/, "the Makefile must not name a sok");
});

test("the lockfile names no override and no link source", { timeout: 1000 }, () => {
  // An override or a link of a local checkout makes the frozen install of CI refuse the lockfile.
  assert.doesNotMatch(read("pnpm-lock.yaml"), /^overrides:|\blink:/m, "pnpm-lock.yaml must not name an override or a link");
});

test("no workflow checks out another repository", { timeout: 1000 }, () => {
  for (const file of readdirSync(new URL("../.github/workflows/", import.meta.url)).filter((name) => name.endsWith(".yml"))) {
    assert.doesNotMatch(read(`.github/workflows/${file}`), /^\s*repository:/m, `${file} checks out another repository`);
  }
});

test("the checks come from the kit releases, and the plugin API of core is no dependency", { timeout: 1000 }, () => {
  const manifest = JSON.parse(read("package.json"));
  assert.equal(manifest.devDependencies["@soksak/plugin-api"], undefined);
  for (const file of readdirSync(new URL("../tests/", import.meta.url), { recursive: true }).filter((name) => /\.(?:mjs|js)$/.test(name))) {
    assert.doesNotMatch(read(`tests/${file}`), /(?:\bfrom\s+|\bimport\s*\(\s*)["']@soksak\/plugin-api/, `tests/${file} imports the plugin API of core`);
  }
});

test("the native process identity is the packed release file of the core release that package.json pins", { timeout: 1000 }, () => {
  const manifest = JSON.parse(read("package.json"));
  const base = "https://github.com/soksak-app/core/releases/download/v0.0.25";
  assert.equal(manifest.optionalDependencies["@soksak/native-process-identity-darwin"],
    `${base}/soksak-native-process-identity-darwin-0.0.25.tgz`);
});


// Returns the text of each job of a workflow by its name: the lines under `jobs:` after the line `  <name>:`.
function jobs(text) {
  const result = {};
  let name;
  for (const line of text.slice(text.indexOf("\njobs:\n") + "\njobs:\n".length).split("\n")) {
    const header = line.match(/^ {2}([\w-]+):$/);
    if (header) {
      name = header[1];
      result[name] = "";
    } else if (name) {
      result[name] += `${line}\n`;
    }
  }
  return result;
}

// Core F1798-32 installs the starter bundle on Linux x64, which needs a linux-x64 release of this sidecar (S67-2).
test("the Linux job of ci.yml runs make test on Linux arm64 and Linux x64 (S67-2)", { timeout: 1000 }, () => {
  const linux = jobs(read(".github/workflows/ci.yml"))["test-linux"];
  assert.ok(linux, "ci.yml must have the job test-linux");
  assert.match(linux, /^ {4}runs-on: \$\{\{ matrix\.runner \}\}$/m, "test-linux must run on the runner of its matrix");
  assert.deepEqual(linux.match(/^ {8}runner: \[(.*)\]$/m)?.[1].split(", "), ["ubuntu-26.04-arm", "ubuntu-26.04"]);
  assert.match(linux, /^ {8}run: make test$/m, "test-linux must run make test");
});

test("release.yml packs darwin-arm64 and linux-x64 on their runners, and one job publishes every pack (S67-2)", { timeout: 1000 }, () => {
  const { pack, release: publish } = jobs(release);
  assert.ok(pack, "release.yml must have the job pack");
  assert.match(pack, /^ {4}needs: gate$/m);
  assert.match(pack, /^ {4}if: needs\.gate\.outputs\.release == 'true'$/m);
  assert.match(pack, /^ {4}runs-on: \$\{\{ matrix\.runner \}\}$/m, "pack must run on the runner of its matrix");
  assert.deepEqual([...pack.matchAll(/^ {10}- runner: (\S+)\n {12}platform: (\S+)$/gm)].map((match) => [match[1], match[2]]),
    [["macos-15", "darwin-arm64"], ["ubuntu-26.04", "linux-x64"], ["windows-latest", "windows-x64"]]);
  assert.match(pack, /^ {8}run: make release .*OUT=dist$/m, "pack must run make release with OUT=dist");
  assert.match(pack, /soksak-sidecar-files-\$VERSION-\$\{\{ matrix\.platform \}\}\.tgz/, "pack must require the pack of its platform");
  assert.match(pack, /uses: actions\/upload-artifact@v4\n {8}with:\n {10}name: release-\$\{\{ matrix\.platform \}\}\n {10}path: dist\/\*\n {10}if-no-files-found: error$/m);
  assert.doesNotMatch(pack, /softprops|contents: write/, "pack must publish nothing");
  assert.ok(publish, "release.yml must have the job release");
  assert.match(publish, /^ {4}needs: \[gate, pack\]$/m);
  assert.doesNotMatch(publish, /make release/, "release must publish the packs of the pack job");
  assert.match(publish, /uses: actions\/download-artifact@v4\n {8}with:\n {10}pattern: release-\*\n {10}merge-multiple: true\n {10}path: dist$/m);
  const head = publish.indexOf("git ls-remote origin refs/heads/main");
  assert.ok(head >= 0 && head < publish.indexOf("softprops/action-gh-release"), "release must require the head of main before it publishes");
  assert.match(publish, /^ {10}files: dist\/\*$/m);
});

// The Windows platform watches and reads the clock (S75-2, S75-3), so CI runs make test on Windows x64; the runner image has no GNU
// Make (S75-5).
test("the Windows job of ci.yml runs make test on Windows x64 with GNU Make and bash (S75-5)", { timeout: 1000 }, () => {
  const windows = jobs(read(".github/workflows/ci.yml"))["test-windows"];
  assert.ok(windows, "ci.yml must have the job test-windows");
  assert.match(windows, /^ {4}runs-on: windows-latest$/m);
  assert.match(windows, /^ {4}defaults:\n {6}run:\n {8}shell: bash$/m, "test-windows must run its commands with bash");
  const make = windows.indexOf("run: choco install make --no-progress");
  assert.ok(make >= 0 && make < windows.indexOf("run: make install"), "test-windows must install GNU Make before make install");
  assert.match(windows, /^ {8}run: make test$/m, "test-windows must run make test");
});

// The release packs windows-x64 on a Windows runner with the commands of the other runners (S75-6).
test("the pack job runs bash, and on Windows it installs GNU Make (S75-6)", { timeout: 1000 }, () => {
  const { pack } = jobs(release);
  assert.match(pack, /^ {4}defaults:\n {6}run:\n {8}shell: bash$/m, "pack must run its commands with bash");
  assert.match(pack, /- name: Install GNU Make\n {8}if: runner\.os == 'Windows'\n {8}run: choco install make --no-progress\n {6}- name: Install\n/);
});

// Git writes CRLF line ends on checkout where core.autocrlf is true, the default of Git for Windows, and the tests and the checks
// read the files with LF line ends, so .gitattributes sets LF line ends for every text file of every checkout (S75-5).
test(".gitattributes keeps LF line ends in every checkout (S75-5)", { timeout: 1000 }, () => {
  assert.match(read(".gitattributes"), /^\* text=auto eol=lf$/m);
});
