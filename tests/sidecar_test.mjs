import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import test from "node:test";

const read = (path) => JSON.parse(readFileSync(new URL(`../${path}`, import.meta.url), "utf8"));

// The application validates the format of sidecar.json when it installs the release (core docs/spec/installation.md); this
// test checks the values that this repository declares.
test("sidecar.json declares the message form, the address and the events of the sidecar, and the package publishes its executable", { timeout: 5000 }, () => {
  const declared = read("sidecar.json");
  const sidecar = declared;
  assert.deepEqual(sidecar.message, { form: "json-object", operationField: "operation" });
  // Core refuses hostReadOperations, which only its removed plugin host read.
  assert.equal(Object.hasOwn(declared, "hostReadOperations"), false);
  assert.equal(sidecar.displayName, "soksak://sidecar/files");
  const pkg = read("package.json");
  assert.ok(pkg.files.includes("sidecar.json"));
  assert.ok(pkg.files.includes(sidecar.executable));
  // Windows starts only a file whose name ends with an executable extension, so the Windows build writes the executable with .exe
  // and the package publishes that file (S75-5).
  assert.ok(pkg.files.includes(`${sidecar.executable}.exe`));
  // The release packs the event catalog that the manifest names.
  assert.equal(sidecar.events, "events.json");
  assert.ok(pkg.files.includes(sidecar.events));
  // build 는 Makefile 의 build 목표가 sidecar.json 이 가리키는 실행 파일로 쓴다. EXE 는 Windows 에서 .exe 다.
  const makefile = readFileSync(new URL("../Makefile", import.meta.url), "utf8");
  assert.ok(makefile.includes(`-o ${sidecar.executable}$(EXE) `), "make build must write the executable of sidecar.json with $(EXE)");
  const windows = makefile.slice(makefile.indexOf("ifeq ($(OS),Windows_NT)\n"));
  assert.match(windows.slice(0, windows.indexOf("\nendif\n")), /^EXE := \.exe$/m, "EXE must be .exe on Windows");
});
