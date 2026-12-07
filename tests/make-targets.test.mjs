// make check-range checks the commit messages and the checklist history of a range, and no git hook runs at a push (S71).
import test from "node:test";
import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { existsSync, readFileSync } from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "..");

// The environment of a make that these cases start. MAKEFLAGS and RANGE may come from an outer make, so they are removed. On
// Windows the recipes run in the most ordinary environment, whose PATH has no sh: GNU Make for Windows runs a recipe with sh when
// it finds sh in PATH and otherwise with cmd.exe or as a program, so every folder of PATH that holds sh.exe is removed, and the
// recipes must run without a POSIX shell (S75-5).
function makeEnvironment() {
  const env = { ...process.env };
  delete env.MAKEFLAGS;
  delete env.RANGE;
  if (process.platform === "win32") {
    const key = Object.keys(env).find((name) => name.toUpperCase() === "PATH");
    env[key] = env[key].split(path.delimiter).filter((folder) => folder && !existsSync(path.join(folder, "sh.exe"))).join(path.delimiter);
  }
  return env;
}

// Prints the recipe of a target without running it; the recipe lines name every command the target runs.
// A make run inside another make prints its directory, so the recipe is printed without it.
function recipe(target, variables = []) {
  const env = makeEnvironment();
  const result = spawnSync("make", ["-n", "--no-print-directory", ...variables, target], { cwd: root, encoding: "utf8", timeout: 30000, env });
  assert.equal(result.status, 0, `make -n ${target} failed: ${result.stderr}`);
  // GNU Make for Windows writes its output in text mode, which ends each line with CRLF; a recipe line holds no carriage return.
  return result.stdout.replace(/\r\n/g, "\n");
}

// A published commit is kept, so CI checks the message and the checklist history of each commit since the previous release tag
// (core docs/spec/installation.md#release-checks); make test runs the format check.
test("make check-range runs the commit message check and the checklist history check of RANGE (S53, S71)", { timeout: 30000 }, () => {
  const commands = recipe("check-range", ["RANGE=v0.0.1..HEAD"]).trim().split("\n");
  assert.deepEqual(commands, [
    'pnpm exec sok-check commits "v0.0.1..HEAD"',
    'pnpm exec sok-check docs --range "v0.0.1..HEAD"',
  ]);
});

test("make check-range without RANGE names its usage and fails (S71)", { timeout: 30000 }, () => {
  const env = makeEnvironment();
  const result = spawnSync("make", ["-s", "--no-print-directory", "check-range"], { cwd: root, encoding: "utf8", timeout: 25000, env });
  assert.equal(result.status, 2, result.stderr);
  assert.match(result.stderr, /^make check-range RANGE=<revision range>\n/);
});

test("no git hook runs at a push (S71)", { timeout: 30000 }, () => {
  assert.equal(existsSync(path.join(root, ".githooks", "pre-push")), false, "a pre-push hook runs checks at a push");
});

// The installation stage is make install (core docs/spec/plugins.md#repositories); the build and the tests consume what it installed.
test("make install installs the locked dependencies, and no other target installs (F275-files-sidecar)", { timeout: 30000 }, () => {
  assert.deepEqual(recipe("install").trim().split("\n"), ["pnpm install --frozen-lockfile"]);
  const makefile = readFileSync(path.join(root, "Makefile"), "utf8");
  assert.deepEqual(makefile.split("\n").filter((line) => /^[^\t#][^:=]*:(?!=).*\bnode_modules\b/.test(line)), [], "a target depends on node_modules");
});

// Returns the value of the variable name that a recipe line sets in the environment of its command, or undefined.
function environmentValue(line, name) {
  return line.match(new RegExp(`(?:^|\\s)${name}="([^"]*)"`))?.[1];
}

// The executable declares MACOS_MINIMUM as its oldest macOS, so cgo compiles every C object for that release and the host
// linker links for it; a C object compiled for the SDK default is newer than the executable declares (S57).
test("each go command of build and test compiles and links for MACOS_MINIMUM under the link check (S57)", {
  skip: process.platform !== "darwin",
  timeout: 30000,
}, () => {
  const definitions = readFileSync(path.join(root, "Makefile"), "utf8").split("\n").filter((line) => /^MACOS_MINIMUM\s*=/.test(line));
  assert.equal(definitions.length, 1, "the Makefile must define MACOS_MINIMUM once");
  const minimum = definitions[0].replace(/^MACOS_MINIMUM\s*=\s*/, "").trim();
  assert.match(minimum, /^\d+\.\d+$/, `MACOS_MINIMUM is ${JSON.stringify(minimum)}`);
  const flag = `-mmacosx-version-min=${minimum}`;
  for (const target of ["build", "test"]) {
    const lines = recipe(target).split("\n");
    const commands = lines.filter((line) => /\bgo (?:build|test)\b/.test(line));
    assert.notEqual(commands.length, 0, `make ${target} runs no go command`);
    // node --test runs tests that start go, which read the flags from the environment.
    if (target === "test") commands.push(lines.find((line) => line.includes("node --test tests/")));
    for (const command of commands) {
      for (const name of ["CGO_CFLAGS", "CGO_LDFLAGS"]) {
        const value = environmentValue(command, name);
        assert.ok(value?.split(" ").includes(flag), `make ${target} sets no ${name} with ${flag}: ${command}`);
      }
    }
    for (const command of commands.filter((line) => /\bgo (?:build|test)\b/.test(line))) {
      assert.match(command, /\bnode scripts\/check-link\.mjs go (?:build|test)\b/, `make ${target} runs go outside the link check: ${command}`);
    }
  }
});

// No Linux source uses cgo, so the Linux executable links no C library and runs without the C library of the host that built
// it; without CGO_ENABLED=0 a later import of a standard package that uses cgo would link that library without a failure (S67-1).
test("each go command of build and test runs without cgo on Linux (S67-1)", {
  skip: process.platform !== "linux",
  timeout: 30000,
}, () => {
  for (const target of ["build", "test"]) {
    const lines = recipe(target).split("\n");
    const commands = lines.filter((line) => /\bgo (?:build|test)\b/.test(line));
    assert.notEqual(commands.length, 0, `make ${target} runs no go command`);
    // node --test runs tests that start go, which read CGO_ENABLED from the environment.
    if (target === "test") commands.push(lines.find((line) => line.includes("node --test tests/")));
    for (const command of commands) {
      assert.equal(command.match(/(?:^|\s)CGO_ENABLED=(\S+)/)?.[1], "0", `make ${target} runs with cgo: ${command}`);
    }
  }
});

// Windows starts only a file whose name ends with an executable extension, so on Windows make build writes build/sok-files.exe;
// the Makefile names no shell, because the most ordinary Windows has none but cmd.exe (S75-5).
test("make build writes build/sok-files.exe on Windows, and the Makefile names no shell (S75-5)", {
  skip: process.platform !== "win32",
  timeout: 30000,
}, () => {
  const build = recipe("build").trim().split("\n");
  assert.equal(build.length, 1, `make build runs ${JSON.stringify(build)}`);
  assert.match(build[0], /^node scripts\/check-link\.mjs go build .*-o build\/sok-files\.exe \.\/src$/);
  assert.doesNotMatch(readFileSync(path.join(root, "Makefile"), "utf8"), /^\s*SHELL\s*:?=/m, "the Makefile must not name a shell");
});

// The checks of make test run on Windows without a POSIX shell: each line runs through the shell choice of make in an
// environment whose PATH has no sh. A path to the shell script of node_modules/.bin fails there, because make starts its .CMD
// twin with cmd.exe, which reads node_modules as the program (S75-5).
test("with no sh in PATH, each check line of make test runs on Windows (S75-5)", {
  skip: process.platform !== "win32",
  timeout: 300000,
}, () => {
  const lines = recipe("test").trim().split("\n").filter((line) => /\bsok-check\b/.test(line));
  assert.equal(lines.length, 3, `make test runs the checks ${JSON.stringify(lines)}`);
  lines.forEach((line, index) => {
    const result = spawnSync("make", ["-s", "--no-print-directory", "--eval", `probe-${index}: ; ${line}`, `probe-${index}`],
      { cwd: root, encoding: "utf8", timeout: 120000, env: makeEnvironment() });
    assert.equal(result.status, 0, `${line}\n${result.stdout}${result.stderr}`);
  });
});
