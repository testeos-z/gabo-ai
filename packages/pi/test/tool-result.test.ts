// tool_result handler of the gabo extension (intent 0038: S1, S3, D3, S12; plan
// task T6). A fake ExtensionAPI (Pi 1.4.0 shape) and a fake `gabo` on PATH that
// records its argv, cwd and call count. gabo's answer is scripted; the rules of
// the gabo path follow plugins/claude-code/scripts/gabo-hook-filter.sh.
import { afterAll, afterEach, beforeEach, describe, expect, test } from "bun:test";
import { mkdirSync, mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";
import { fakeGabo, fakePi, tool } from "./fake-pi";

const pkgDir = resolve(import.meta.dir, "..");
const extension = join(pkgDir, "extensions", "gabo.ts");

const scratch = mkdtempSync(join(tmpdir(), "gabo-pi-tool-result-"));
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
afterEach(() => {
  process.env.PATH = savedPath;
});

const tools = [tool("read"), tool("bash"), tool("edit"), tool("write")];

// Pi 1.4.0 ToolResultEvent: the call's input, its content and isError.
function resultEvent(toolName: string, input: Record<string, unknown>, text = "Successfully wrote the file.", isError = false) {
  return { type: "tool_result", toolCallId: "call-1", toolName, input, content: [{ type: "text", text }], isError };
}

async function fireResult(event: ReturnType<typeof resultEvent>) {
  const mod = await import(extension);
  const fake = fakePi(tools);
  await mod.default(fake.pi);
  const { results } = await fake.fire(event, project);
  return { results, fake };
}

// The text of a tool result handler's returned content, joined by newlines.
function textOf(result: unknown): string {
  const content = (result as { content?: { type: string; text: string }[] } | undefined)?.content ?? [];
  return content.map((c) => c.text).join("\n");
}

const gaboProject = () => {
  mkdirSync(join(project, ".gabo"), { recursive: true });
  writeFileSync(join(project, ".gabo", "VERSION"), "0.6.0\n");
};

describe("tool_result after a write or edit in a gabo project (S1, S3, D3)", () => {
  test("registers one tool_result handler", async () => {
    const mod = await import(extension);
    const fake = fakePi(tools);
    await mod.default(fake.pi);
    expect(fake.handlers.get("tool_result")?.length).toBe(1);
  });

  test("a successful write to a gabo path runs gabo check once, from the project root", async () => {
    gaboProject();
    gabo.respond("", 0);
    await fireResult(resultEvent("write", { path: "docs/product/intents/0038-x/plan.md" }));
    expect(gabo.file("calls")).toBe("1\n");
    expect(gabo.file("argv")).toBe("check\n");
    expect(gabo.file("cwd")?.trim()).toBe(project);
    expect(gabo.file("engine")).toBe("pi");
  });

  test("a successful edit to an absolute gabo path inside the project runs gabo check once (D3)", async () => {
    gaboProject();
    gabo.respond("", 0);
    await fireResult(resultEvent("edit", { path: join(project, ".claude", "skills", "x", "SKILL.md"), edits: [] }));
    expect(gabo.file("calls")).toBe("1\n");
  });

  test("exit 0 leaves the tool result unchanged (S1)", async () => {
    gaboProject();
    gabo.respond("", 0);
    const { results } = await fireResult(resultEvent("write", { path: "gabo.yaml" }));
    expect(results[0]).toBeUndefined();
    expect(gabo.file("calls")).toBe("1\n");
  });

  test("exit 1 appends gabo's failing lines, naming gabo check, and never says the write was reverted or blocked (S3)", async () => {
    gaboProject();
    gabo.respond("✗ docs/product/intents/0038-x/plan.md: the spec is not accepted\n", 1);
    const { results } = await fireResult(resultEvent("write", { path: "docs/product/intents/0038-x/plan.md" }));
    const text = textOf(results[0]);
    expect(text).toContain("Successfully wrote the file.");
    expect(text).toContain("gabo check");
    expect(text).toContain("✗ docs/product/intents/0038-x/plan.md: the spec is not accepted");
    expect(text).not.toMatch(/revert|block/i);
    expect((results[0] as { isError?: boolean }).isError).toBeUndefined();
  });

  test("exit 1 with no output appends one line naming gabo check (S3)", async () => {
    gaboProject();
    gabo.respond("", 1);
    const { results } = await fireResult(resultEvent("edit", { path: "gabo.yaml", edits: [] }));
    expect(textOf(results[0])).toContain("gabo check");
    expect(textOf(results[0]).split("\n").length).toBeGreaterThan(1);
  });

  for (const code of [2, 3]) {
    test(`exit ${code} appends one warning that the post-write check was skipped and why (S3)`, async () => {
      gaboProject();
      gabo.respond("internal error\n", code);
      const { results } = await fireResult(resultEvent("write", { path: "gabo.yaml" }));
      const text = textOf(results[0]);
      expect(text).toContain("Successfully wrote the file.");
      expect(text).toContain("post-write check skipped");
      expect(text).toContain(`exit ${code}`);
      expect(text.match(/post-write check skipped/g)?.length).toBe(1);
      expect(text).not.toMatch(/revert|block/i);
    });
  }

  test("a failed write runs nothing and changes nothing", async () => {
    gaboProject();
    gabo.respond("", 1);
    const { results } = await fireResult(resultEvent("write", { path: "gabo.yaml" }, "boom", true));
    expect(results[0]).toBeUndefined();
    expect(gabo.file("calls")).toBeUndefined();
  });

  for (const path of ["src/app.ts", "docs/other.md", "../x/docs/product/a.md", "/etc/hosts", "./README.md"]) {
    test(`a write to a non-gabo path ${path} runs nothing (S1)`, async () => {
      gaboProject();
      gabo.respond("", 1);
      const { results } = await fireResult(resultEvent("write", { path }));
      expect(results[0]).toBeUndefined();
      expect(gabo.file("calls")).toBeUndefined();
    });
  }

  test("a bash result runs nothing (only write and edit are judged after the write)", async () => {
    gaboProject();
    gabo.respond("", 1);
    const { results } = await fireResult(resultEvent("bash", { command: "ls" }));
    expect(results[0]).toBeUndefined();
    expect(gabo.file("calls")).toBeUndefined();
  });

  test("a write without a string path runs nothing", async () => {
    gaboProject();
    gabo.respond("", 1);
    const { results } = await fireResult(resultEvent("write", {}));
    expect(results[0]).toBeUndefined();
    expect(gabo.file("calls")).toBeUndefined();
  });

  test("no .gabo/VERSION runs nothing", async () => {
    gabo.respond("", 1);
    const { results } = await fireResult(resultEvent("write", { path: "gabo.yaml" }));
    expect(results[0]).toBeUndefined();
    expect(gabo.file("calls")).toBeUndefined();
  });

  test("gabo missing from PATH runs nothing and adds nothing", async () => {
    gaboProject();
    process.env.PATH = join(caseDir, "no-gabo-here");
    mkdirSync(process.env.PATH, { recursive: true });
    const { results } = await fireResult(resultEvent("write", { path: "gabo.yaml" }));
    expect(results[0]).toBeUndefined();
  });
});
