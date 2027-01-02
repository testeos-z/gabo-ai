// The relay sends GABO_SESSION with every gabo run (issues #1514 and #1744):
// the value gabo reads is "main" for the owner's Pi main session and "child"
// for every other reading, for write, edit, read, bash and the session start.
// A fake `gabo` records the value it was run with. The test clears the env
// markers itself, because it may run inside a coder session.
import { afterAll, afterEach, beforeEach, expect, test } from "bun:test";
import { mkdirSync, mkdtempSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";
import { fakeGabo, fakePi, tool } from "./fake-pi";

const extension = join(resolve(import.meta.dir, ".."), "extensions", "gabo.ts");
const scratch = mkdtempSync(join(tmpdir(), "gabo-pi-session-relay-"));
afterAll(() => rmSync(scratch, { recursive: true, force: true }));

const MARKERS = ["GENTLE_PI_AGENTS_CHILD", "GABO_TASK", "GABO_OUTCOME_FILE", "GABO_SESSION"] as const;
const saved: Record<string, string | undefined> = {};
const savedPath = process.env.PATH;
let caseDir = "";
let project = "";
let gabo: ReturnType<typeof fakeGabo>;
let caseNo = 0;

beforeEach(() => {
  for (const k of MARKERS) {
    saved[k] = process.env[k];
    delete process.env[k];
  }
  caseDir = join(scratch, `case-${++caseNo}`);
  project = join(caseDir, "project");
  mkdirSync(project, { recursive: true });
  // A gabo.yaml makes the working directory a gabo project, so the relay runs gabo.
  Bun.write(join(project, "gabo.yaml"), "version: 1\n");
  gabo = fakeGabo(join(caseDir, "bin"));
  process.env.PATH = join(caseDir, "bin");
});
afterEach(() => {
  process.env.PATH = savedPath;
  for (const k of MARKERS) {
    if (saved[k] === undefined) delete process.env[k];
    else process.env[k] = saved[k];
  }
});

const tools = [tool("read"), tool("bash"), tool("edit"), tool("write")];

async function sessionSeenBy(event: Record<string, unknown>, mode: string | null = "tui"): Promise<string | undefined> {
  const mod = await import(extension);
  const fake = fakePi(tools);
  await mod.default(fake.pi);
  await fake.fire(event, project, mode);
  return gabo.file("session");
}

const write = { type: "tool_call", toolCallId: "c", toolName: "write", input: { path: "x.md", content: "x" } };
const edit = { type: "tool_call", toolCallId: "c", toolName: "edit", input: { path: "x.md", edits: [] } };
const read = { type: "tool_call", toolCallId: "c", toolName: "read", input: { path: "x.md" } };
const bash = { type: "tool_call", toolCallId: "c", toolName: "bash", input: { command: "ls" } };
const start = { type: "session_start" };

for (const [name, event] of [
  ["write", write],
  ["edit", edit],
  ["read", read],
  ["bash", bash],
  ["session_start", start],
] as const) {
  test(`${name}: the owner's tui main session is main`, async () => {
    expect(await sessionSeenBy(event, "tui")).toBe("main");
  });
  test(`${name}: a gentle-pi child in rpc is child`, async () => {
    process.env.GENTLE_PI_AGENTS_CHILD = "1";
    expect(await sessionSeenBy(event, "rpc")).toBe("child");
  });
}

test("rpc main session is main", async () => {
  expect(await sessionSeenBy(write, "rpc")).toBe("main");
});
test("GABO_TASK marks a coder", async () => {
  process.env.GABO_TASK = "1744";
  expect(await sessionSeenBy(write, "tui")).toBe("child");
});
test("GABO_OUTCOME_FILE marks a coder", async () => {
  process.env.GABO_OUTCOME_FILE = "/tmp/outcome.toon";
  expect(await sessionSeenBy(bash, "tui")).toBe("child");
});
test("print mode is child", async () => {
  expect(await sessionSeenBy(write, "print")).toBe("child");
});
test("json mode is child", async () => {
  expect(await sessionSeenBy(write, "json")).toBe("child");
});
test("a missing mode is child", async () => {
  expect(await sessionSeenBy(write, null)).toBe("child");
});
test("an inherited GABO_SESSION=main in a child stays child", async () => {
  process.env.GABO_SESSION = "main";
  process.env.GENTLE_PI_AGENTS_CHILD = "1";
  expect(await sessionSeenBy(write, "rpc")).toBe("child");
});
test("an inherited GABO_SESSION=main without a marker is main, the value is the relay's", async () => {
  process.env.GABO_SESSION = "child";
  expect(await sessionSeenBy(write, "tui")).toBe("main");
});
