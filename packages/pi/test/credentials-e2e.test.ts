// End-to-end of the credentials relay (intent 0038 S5, plan T5): the real gabo
// binary, built from this branch, judges a read of a fictitious .env through the
// Pi extension. Only the relay is Pi's; the decision is gabo's.
import { spawnSync } from "node:child_process";
import { copyFileSync, mkdirSync, mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";
import { afterAll, beforeAll, expect, test } from "bun:test";
import { fakePi, tool } from "./fake-pi";

const pkgDir = resolve(import.meta.dir, "..");
const repoRoot = resolve(pkgDir, "..", "..");
const extension = join(pkgDir, "extensions", "gabo.ts");

const scratch = mkdtempSync(join(tmpdir(), "gabo-pi-credentials-e2e-"));
const binDir = join(scratch, "bin");
const project = join(scratch, "project");
const savedPath = process.env.PATH;
const savedHome = process.env.HOME;
const savedXdg = process.env.XDG_CONFIG_HOME;

beforeAll(() => {
  mkdirSync(binDir, { recursive: true });
  const build = spawnSync("go", ["-C", join(repoRoot, "apps", "cli"), "build", "-o", join(binDir, "gabo"), "./cmd/gabo"], {
    encoding: "utf8",
  });
  if (build.status !== 0) throw new Error(`go build failed: ${build.stderr}`);
  mkdirSync(project, { recursive: true });
  // A valid project config (the repository's own gabo.yaml), and a scratch home
  // so the user's global gabo config cannot change the verdict.
  copyFileSync(join(repoRoot, "gabo.yaml"), join(project, "gabo.yaml"));
  process.env.HOME = join(scratch, "home");
  process.env.XDG_CONFIG_HOME = join(scratch, "home", ".config");
  writeFileSync(join(project, ".env"), "FAKE_TOKEN=not-a-secret\n");
  writeFileSync(join(project, "README.md"), "# fixture\n");
  process.env.PATH = binDir;
}, 240_000);

afterAll(() => {
  process.env.PATH = savedPath;
  process.env.HOME = savedHome;
  if (savedXdg === undefined) delete process.env.XDG_CONFIG_HOME;
  else process.env.XDG_CONFIG_HOME = savedXdg;
  rmSync(scratch, { recursive: true, force: true });
});

test("the real binary blocks a read of a fictitious .env with the credentials lock and lets an unrelated read run", async () => {
  const mod = await import(extension);
  const fake = fakePi([tool("read"), tool("bash"), tool("edit"), tool("write")]);
  await mod.default(fake.pi);

  const blocked = await fake.fire({ type: "tool_call", toolCallId: "c1", toolName: "read", input: { path: ".env" } }, project);
  const verdict = blocked.results[0] as { block?: boolean; reason?: string } | undefined;
  expect(verdict?.block).toBe(true);
  expect(verdict?.reason).toContain("credentials lock");
  expect(verdict?.reason).toContain(".env");

  const allowed = await fake.fire({ type: "tool_call", toolCallId: "c2", toolName: "read", input: { path: "README.md" } }, project);
  expect(allowed.results[0]).toBeUndefined();
}, 60_000);
