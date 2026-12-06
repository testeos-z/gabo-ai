// Manifest and tarball rules of the @gabo-ai/opencode package (intent 0038 S13; issue #1113).
import { describe, expect, test } from "bun:test";
import { readFileSync } from "node:fs";
import { join, resolve } from "node:path";

const pkgDir = resolve(import.meta.dir, "..");
const pkg = JSON.parse(readFileSync(join(pkgDir, "package.json"), "utf8"));

describe("package.json manifest (S13)", () => {
  test("is published as @gabo-ai/opencode", () => {
    expect(pkg.name).toBe("@gabo-ai/opencode");
    expect(pkg.private).toBeUndefined();
  });

  test("has a release version x.y.z", () => {
    expect(pkg.version).toMatch(/^\d+\.\d+\.\d+$/);
  });

  test("is MIT and points its repository at packages/opencode", () => {
    expect(pkg.license).toBe("MIT");
    expect(pkg.repository).toEqual({
      type: "git",
      url: "git+https://github.com/testeos-z/gabo-ai.git",
      directory: "packages/opencode",
    });
  });

  test("ships the plugin file and the README only", () => {
    expect(pkg.files).toEqual(["gabo-stage-gate.js", "README.md"]);
  });

  test("loads the plugin file as an ES module through main", () => {
    expect(pkg.main).toBe("./gabo-stage-gate.js");
    expect(pkg.type).toBe("module");
  });

  test("peers on @opencode/plugin 2.4.5, optional for the host", () => {
    expect(pkg.peerDependencies).toEqual({ "@opencode/plugin": "2.4.5" });
    expect(pkg.peerDependenciesMeta).toEqual({ "@opencode/plugin": { optional: true } });
  });

  test("runs bun test", () => {
    expect(pkg.scripts.test).toBe("bun test");
  });
});

describe("packed tarball", () => {
  test("holds the plugin, the README and the manifest, and no test", () => {
    const run = Bun.spawnSync(["bun", "pm", "pack", "--dry-run"], { cwd: pkgDir });
    expect(run.exitCode).toBe(0);
    const files = [...run.stdout.toString().matchAll(/^packed \S+ (.+)$/gm)].map((m) => m[1]).sort();
    expect(files).toContain("package.json");
    expect(files).toContain("gabo-stage-gate.js");
    expect(files).toContain("README.md");
    expect(files.some((f) => f.startsWith("test/"))).toBe(false);
  });
});
