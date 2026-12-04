// The check-push target runs the checks that a push needs, and the pre-push hook runs check-push on the pushed range (S38).
import test from "node:test";
import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { readFileSync } from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "..");

// Prints the recipe of a target without running it; the recipe lines name every command the target runs.
// MAKEFLAGS and RANGE come from an outer make (the pre-push hook passes RANGE), so they are removed to print the default range.
// A make run inside another make prints its directory, so the recipe is printed without it.
function recipe(target) {
  const env = { ...process.env };
  delete env.MAKEFLAGS;
  delete env.RANGE;
  const result = spawnSync("make", ["-n", "--no-print-directory", target], { cwd: root, encoding: "utf8", timeout: 30000, env });
  assert.equal(result.status, 0, `make -n ${target} failed: ${result.stderr}`);
  return result.stdout;
}

// A published commit is kept, so the push checks its message and the checklist history it records; CI runs the tests on
// the pushed commits.
test("make check-push runs the commit message check and the checklist history check of the pushed range (S53)", { timeout: 30000 }, () => {
  const commands = recipe("check-push");
  assert.deepEqual(commands.trim().split("\n"), [
    'pnpm exec sok-check commits "origin/main..HEAD"',
    'pnpm exec sok-check docs --range "origin/main..HEAD"',
  ]);
});

test("the pre-push hook runs make check-push on the pushed range (S38)", { timeout: 30000 }, () => {
  const hook = readFileSync(path.join(root, ".githooks", "pre-push"), "utf8");
  assert.match(hook, /make -C "\$root" check-push RANGE="\$base\.\.\$local_sha"/);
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
