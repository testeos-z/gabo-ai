// tool_call relay of the credentials lock (intent 0038 S5, plan T5): read,
// write, edit and bash on a credential path are relayed to gabo before they
// run; gabo's decision is scripted here (the rule itself is tested in Go).
import { afterAll, beforeEach, describe, expect, test } from "bun:test";
import { mkdirSync, mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";
import { fakeGabo, fakePi, tool } from "./fake-pi";

const pkgDir = resolve(import.meta.dir, "..");
const extension = join(pkgDir, "extensions", "gabo.ts");

const scratch = mkdtempSync(join(tmpdir(), "gabo-pi-credentials-"));
afterAll(() => rmSync(scratch, { recursive: true, force: true }));

const savedPath = process.env.PATH;
let caseDir = "";
let project = "";
let gabo: ReturnType<typeof fakeGabo>;
let caseNo = 0;

beforeEach(() => {
  caseDir = join(scratch, `case-${++caseNo}`);
  project = join(caseDir, "project");
  mkdirSync(project, { recursive: true });
  gabo = fakeGabo(join(caseDir, "bin"));
  process.env.PATH = join(caseDir, "bin");
});
afterAll(() => {
  process.env.PATH = savedPath;
});

const tools = [tool("read"), tool("bash"), tool("edit"), tool("write")];
const CREDENTIAL_LINE = "✗ a coder read of the credential path .env is blocked (the credentials lock)";

function call(toolName: string, input: Record<string, unknown>) {
  return { type: "tool_call", toolCallId: "call-1", toolName, input };
}

async function callTool(event: ReturnType<typeof call>) {
  const mod = await import(extension);
  const fake = fakePi(tools);
  await mod.default(fake.pi);
  const { notified, results } = await fake.fire(event, project);
  expect(results.length).toBe(1);
  return { notified, result: results[0] };
}

const gaboProject = () => writeFileSync(join(project, "gabo.yaml"), "repo:\n  name: x/y\n");
const isBlocked = (result: unknown) => (result as { block?: boolean } | undefined)?.block === true;

describe("tool_call on read in a gabo project (S5, D7)", () => {
  test("runs gabo check --pre-write once with the read operation and the path as target", async () => {
    gaboProject();
    gabo.respond('{"notify":[],"block":null}');
    await callTool(call("read", { path: ".env" }));
    expect(gabo.file("calls")).toBe("1\n");
    expect(gabo.file("argv")).toBe("check\n--pre-write\n");
    expect(gabo.file("cwd")?.trim()).toBe(project);
    expect(JSON.parse(gabo.file("stdin") ?? "null")).toEqual({
      gabo_facts: 1,
      event: "tool_call",
      engine: "pi",
      tools: ["read", "bash", "edit", "write"],
      package_version: JSON.parse(await Bun.file(join(pkgDir, "package.json")).text()).version,
      target_paths: [".env"],
      operation: "read",
    });
  });

  test("a read of a credential path is blocked before it runs, with gabo's credentials line unchanged", async () => {
    gaboProject();
    gabo.respond(JSON.stringify({ notify: [], block: { reason: CREDENTIAL_LINE } }), 1);
    const { result, notified } = await callTool(call("read", { path: ".env" }));
    expect(result).toEqual({ block: true, reason: CREDENTIAL_LINE });
    expect(notified).toEqual([]);
  });

  test("a read of an unrelated path runs as today: no block, nothing shown", async () => {
    gaboProject();
    gabo.respond('{"notify":[],"block":null}');
    const { result, notified } = await callTool(call("read", { path: "src/main.go" }));
    expect(isBlocked(result)).toBe(false);
    expect(notified).toEqual([]);
  });

  test("a read when gabo is missing from PATH runs with one warning", async () => {
    gaboProject();
    process.env.PATH = join(caseDir, "empty");
    const { result, notified } = await callTool(call("read", { path: ".env" }));
    expect(isBlocked(result)).toBe(false);
    expect(notified.length).toBe(1);
    expect(notified[0].type).toBe("warning");
  });

  test("a read when gabo fails blocks and names the failure", async () => {
    gaboProject();
    gabo.respondKilled();
    const { result } = await callTool(call("read", { path: ".env" }));
    expect(isBlocked(result)).toBe(true);
    expect((result as { reason: string }).reason).toContain("killed by SIGKILL");
  });

  test("a read outside a gabo project does not run gabo", async () => {
    gabo.respond('{"notify":[],"block":{"reason":"x"}}', 1);
    const { result } = await callTool(call("read", { path: ".env" }));
    expect(gabo.file("calls")).toBeUndefined();
    expect(isBlocked(result)).toBe(false);
  });
});

describe("credentials lock on write, edit and bash (S5)", () => {
  test("a write to a credential path is blocked with gabo's credentials line", async () => {
    gaboProject();
    const line = "✗ a coder write to the credential path .env is blocked (the credentials lock)";
    gabo.respond(JSON.stringify({ notify: [], block: { reason: line } }), 1);
    const { result } = await callTool(call("write", { path: ".env", content: "K=1\n" }));
    expect(result).toEqual({ block: true, reason: line });
  });

  test("an edit of a credential path is blocked with gabo's credentials line", async () => {
    gaboProject();
    const line = "✗ a coder write to the credential path .env is blocked (the credentials lock)";
    gabo.respond(JSON.stringify({ notify: [], block: { reason: line } }), 1);
    const { result } = await callTool(call("edit", { path: ".env", edits: [{ oldText: "a", newText: "b" }] }));
    expect(result).toEqual({ block: true, reason: line });
  });

  test("a bash command that reads a credential path is blocked with gabo's credentials line", async () => {
    gaboProject();
    const line = "✗ a coder read of the credential path .env is blocked (the credentials lock)";
    gabo.respond(line, 1);
    const { result } = await callTool(call("bash", { command: "cat .env" }));
    expect(gabo.file("argv")).toBe("check\n--pre-command\n");
    expect(result).toEqual({ block: true, reason: line });
  });
});
