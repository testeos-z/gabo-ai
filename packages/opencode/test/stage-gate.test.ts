// Unit tests of the OpenCode stage-gate plugin shipped as @gabo-ai/opencode,
// with a stubbed gabo on PATH (intent 0038 S2, S3, S13; issue #1113).
import { afterEach, beforeEach, describe, expect, spyOn, test } from "bun:test";
import { chmodSync, mkdirSync, mkdtempSync, readFileSync, realpathSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import plugin from "../gabo-stage-gate.js";

const NO_PROMPT = "OpenCode shows no prompt for an ask";

// The stub logs every invocation (cwd, GABO_ENGINE, argv, stdin) and answers
// with FAKE_GABO_OUT and FAKE_GABO_EXIT; "signal" kills the stub with SIGTERM.
const FAKE_GABO = `#!/bin/sh
{
  printf 'cwd=%s\\n' "$(pwd)"
  printf 'engine=%s\\n' "$GABO_ENGINE"
  printf 'session=%s\\n' "$GABO_SESSION"
  for a in "$@"; do printf 'arg=%s\\n' "$a"; done
  printf 'stdin=%s\\n' "$(cat)"
  printf -- '--\\n'
} >> "$FAKE_GABO_LOG"
printf '%s' "$FAKE_GABO_OUT"
if [ "$FAKE_GABO_EXIT" = signal ]; then kill -TERM $$; fi
exit "$FAKE_GABO_EXIT"
`;

type Call = { cwd: string; engine: string; session: string; args: string[]; stdin: string };
type Handler = (event: any) => Promise<void>;

let root: string;
let real: string;
let bin: string;
let logFile: string;
let savedPath: string | undefined;

beforeEach(() => {
  root = mkdtempSync(join(tmpdir(), "gabo-opencode-plugin-"));
  real = realpathSync(root);
  bin = join(root, "bin");
  mkdirSync(bin);
  writeFileSync(join(bin, "gabo"), FAKE_GABO);
  chmodSync(join(bin, "gabo"), 0o755);
  logFile = join(root, "gabo.log");
  writeFileSync(logFile, "");
  mkdirSync(join(root, ".gabo"));
  writeFileSync(join(root, ".gabo", "VERSION"), "0.10.0\n");
  savedPath = process.env.PATH;
  process.env.PATH = `${bin}:${savedPath}`;
  process.env.FAKE_GABO_LOG = logFile;
  process.env.FAKE_GABO_OUT = "";
  process.env.FAKE_GABO_EXIT = "0";
});

afterEach(() => {
  process.env.PATH = savedPath;
  delete process.env.FAKE_GABO_LOG;
  delete process.env.FAKE_GABO_OUT;
  delete process.env.FAKE_GABO_EXIT;
  rmSync(root, { recursive: true, force: true });
});

async function hooks(): Promise<Record<string, Handler>> {
  const registered: Record<string, Handler> = {};
  await plugin.setup({ location: { directory: root }, tool: { hook: (name: string, fn: Handler) => { registered[name] = fn; } } });
  return registered;
}

function calls(): Call[] {
  return readFileSync(logFile, "utf8")
    .split("--\n")
    .filter((block) => block.trim() !== "")
    .map((block) => {
      const lines = block.split("\n").filter((line) => line !== "");
      const field = (prefix: string) => lines.filter((line) => line.startsWith(prefix)).map((line) => line.slice(prefix.length));
      return { cwd: field("cwd=")[0], engine: field("engine=")[0], session: field("session=")[0], args: field("arg="), stdin: field("stdin=")[0] ?? "" };
    });
}

async function failure(promise: Promise<unknown>): Promise<Error> {
  const error = await promise.then(
    () => undefined,
    (e: unknown) => e,
  );
  expect(error).toBeInstanceOf(Error);
  return error as Error;
}

describe("stable definition", () => {
  test("declares the id gabo-stage-gate, a setup function and the two hooks", async () => {
    expect(plugin.id).toBe("gabo-stage-gate");
    expect(typeof plugin.setup).toBe("function");
    const registered: string[] = [];
    await plugin.setup({ location: { directory: root }, tool: { hook: (name: string) => { registered.push(name); } } });
    expect(registered).toEqual(["execute.before", "execute.after"]);
  });
});

describe("execute.before on a shell call (gabo check --pre-command)", () => {
  test("exit 0 lets the call run and sends the tool-call JSON to gabo", async () => {
    const h = await hooks();
    await h["execute.before"]({ tool: "shell", input: { command: "ls -la" } });
    const [call] = calls();
    expect(call.args).toEqual(["check", "--pre-command"]);
    expect(JSON.parse(call.stdin)).toEqual({ tool_input: { command: "ls -la" } });
    expect(call.engine).toBe("opencode");
    expect(call.cwd).toBe(real);
  });

  test("exit 1 blocks the call and the error carries gabo's output", async () => {
    process.env.FAKE_GABO_EXIT = "1";
    process.env.FAKE_GABO_OUT = "blocked by shell_guard\n";
    const h = await hooks();
    const error = await failure(h["execute.before"]({ tool: "shell", input: { command: "rm -rf /" } }));
    expect(error.message).toBe("blocked by shell_guard");
  });

  test("exit 3 blocks the call with gabo's output and says no prompt is shown", async () => {
    process.env.FAKE_GABO_EXIT = "3";
    process.env.FAKE_GABO_OUT = "ask: confirm the command\n";
    const h = await hooks();
    const error = await failure(h["execute.before"]({ tool: "shell", input: { command: "git push" } }));
    expect(error.message).toContain("ask: confirm the command");
    expect(error.message).toContain(NO_PROMPT);
  });

  test("any other exit blocks the call and names the failure", async () => {
    process.env.FAKE_GABO_EXIT = "2";
    process.env.FAKE_GABO_OUT = "usage error\n";
    const h = await hooks();
    const error = await failure(h["execute.before"]({ tool: "shell", input: { command: "ls" } }));
    expect(error.message).toContain("failed (exit 2); the call is blocked");
    expect(error.message).toContain("usage error");
  });

  test("a signal blocks the call and names the signal", async () => {
    process.env.FAKE_GABO_EXIT = "signal";
    const h = await hooks();
    const error = await failure(h["execute.before"]({ tool: "shell", input: { command: "ls" } }));
    expect(error.message).toContain("killed by signal SIGTERM");
  });

  test("gabo missing from PATH warns once and lets the call run", async () => {
    const empty = join(root, "empty");
    mkdirSync(empty);
    process.env.PATH = empty;
    const warn = spyOn(console, "warn").mockImplementation(() => {});
    try {
      const h = await hooks();
      await h["execute.before"]({ tool: "shell", input: { command: "ls" } });
      expect(warn).toHaveBeenCalledTimes(1);
    } finally {
      warn.mockRestore();
    }
  });
});

describe("execute.before on edit, write and patch (gabo check --pre-write)", () => {
  test("exit 0 lets a write run and passes its path to gabo", async () => {
    const h = await hooks();
    await h["execute.before"]({ tool: "write", input: { path: "notes.txt", content: "x" } });
    const [call] = calls();
    expect(call.args).toEqual(["check", "--pre-write", "notes.txt"]);
    expect(call.engine).toBe("opencode");
  });

  test("an edit takes the v1 filePath field", async () => {
    const h = await hooks();
    await h["execute.before"]({ tool: "edit", input: { filePath: "src/a.ts" } });
    expect(calls()[0].args).toEqual(["check", "--pre-write", "src/a.ts"]);
  });

  test("a patch passes every file header it writes to gabo", async () => {
    const h = await hooks();
    const patchText = "*** Begin Patch\n*** Update File: a.txt\n@@\n-x\n+y\n*** Add File: sub/b.txt\n+z\n*** End Patch";
    await h["execute.before"]({ tool: "patch", input: { patchText } });
    expect(calls()[0].args).toEqual(["check", "--pre-write", "a.txt", "sub/b.txt"]);
  });

  test("exit 1 blocks the write with gabo's output", async () => {
    process.env.FAKE_GABO_EXIT = "1";
    process.env.FAKE_GABO_OUT = "locked: notes.txt\n";
    const h = await hooks();
    const error = await failure(h["execute.before"]({ tool: "write", input: { path: "notes.txt" } }));
    expect(error.message).toBe("locked: notes.txt");
  });

  test("any other exit blocks the write", async () => {
    process.env.FAKE_GABO_EXIT = "4";
    const h = await hooks();
    const error = await failure(h["execute.before"]({ tool: "edit", input: { path: "notes.txt" } }));
    expect(error.message).toContain("failed (exit 4); the call is blocked");
  });

  test("a tool that writes nothing runs no gabo check", async () => {
    const h = await hooks();
    await h["execute.before"]({ tool: "read", input: { path: "notes.txt" } });
    expect(calls()).toEqual([]);
  });
});

describe("execute.after on a successful write to a gabo path (gabo check)", () => {
  const write = {
    tool: "write",
    status: "completed",
    input: { path: ".gabo/skills/x/SKILL.md" },
    result: { content: [{ type: "text", text: "Wrote file" }] },
  };

  test("a successful write to a gabo path runs gabo check once", async () => {
    const h = await hooks();
    await h["execute.after"](structuredClone(write));
    expect(calls().map((c) => c.args)).toEqual([["check"]]);
  });

  test("a patch touching several gabo files runs gabo check once", async () => {
    const h = await hooks();
    const patch = {
      tool: "patch",
      status: "completed",
      input: { patchText: "*** Begin Patch\n*** Update File: gabo.yaml\n*** Add File: docs/product/x.md\n*** End Patch" },
      result: { content: [] },
    };
    await h["execute.after"](patch);
    expect(calls().map((c) => c.args)).toEqual([["check"]]);
  });

  test("exit 1 appends gabo's diagnostic to the tool result", async () => {
    process.env.FAKE_GABO_EXIT = "1";
    process.env.FAKE_GABO_OUT = "gabo.yaml: missing repo.name\n";
    const h = await hooks();
    const event = structuredClone(write);
    await h["execute.after"](event);
    const text = event.result.content.at(-1).text;
    expect(text).toContain("gabo check (run after this write) reported problems");
    expect(text).toContain("gabo.yaml: missing repo.name");
    expect(text).not.toMatch(/reverted|blocked|undone/i);
  });

  test("a failed call runs nothing", async () => {
    const h = await hooks();
    await h["execute.after"]({ ...structuredClone(write), status: "error" });
    expect(calls()).toEqual([]);
  });

  test("a path outside gabo runs nothing", async () => {
    const h = await hooks();
    await h["execute.after"]({ ...structuredClone(write), input: { path: "src/index.ts" } });
    expect(calls()).toEqual([]);
  });

  test("a project without .gabo/VERSION runs nothing", async () => {
    rmSync(join(root, ".gabo", "VERSION"));
    const h = await hooks();
    await h["execute.after"](structuredClone(write));
    expect(calls()).toEqual([]);
  });

  test("any other exit adds one skipped warning that says the write already happened", async () => {
    process.env.FAKE_GABO_EXIT = "2";
    const h = await hooks();
    const event = structuredClone(write);
    await h["execute.after"](event);
    const notes = event.result.content.slice(1);
    expect(notes.length).toBe(1);
    expect(notes[0].text).toContain("post-write check skipped");
    expect(notes[0].text).toContain("exit 2");
    expect(notes[0].text).toContain("The write already happened");
  });
});

// A session stub: `get` answers the session lookup the plugin makes (issue #1514).
function ctxWithSession(get: ((input: { sessionID: string }) => Promise<unknown> | unknown) | undefined) {
  return {
    location: { directory: root },
    tool: { hook: (name: string, fn: Handler) => { hooksRegistered[name] = fn; } },
    ...(get === undefined ? {} : { session: { get } }),
  };
}

let hooksRegistered: Record<string, Handler> = {};

async function hooksFor(get: ((input: { sessionID: string }) => Promise<unknown> | unknown) | undefined): Promise<Record<string, Handler>> {
  hooksRegistered = {};
  await plugin.setup(ctxWithSession(get));
  return hooksRegistered;
}

describe("session declared to gabo (issue #1514)", () => {
  test("a main session is declared main when get returns its own session with no parent", async () => {
    const h = await hooksFor(async () => ({ id: "s1" }));
    await h["execute.before"]({ tool: "shell", input: { command: "ls" }, sessionID: "s1", agent: "build" });
    expect(calls()[0].session).toBe("main");
  });

  test("parentID null is a main session; parentID set or empty is a child", async () => {
    let h = await hooksFor(async () => ({ id: "s1", parentID: null }));
    await h["execute.before"]({ tool: "shell", input: { command: "ls" }, sessionID: "s1", agent: "build" });
    h = await hooksFor(async () => ({ id: "s1", parentID: "p1" }));
    await h["execute.before"]({ tool: "shell", input: { command: "ls" }, sessionID: "s1", agent: "build" });
    h = await hooksFor(async () => ({ id: "s1", parentID: "" }));
    await h["execute.before"]({ tool: "shell", input: { command: "ls" }, sessionID: "s1", agent: "build" });
    expect(calls().map((c) => c.session)).toEqual(["main", "child", "child"]);
  });

  test("a subagent session with a parent is a child", async () => {
    const h = await hooksFor(async () => ({ id: "s2", parentID: "s1" }));
    await h["execute.before"]({ tool: "shell", input: { command: "ls" }, sessionID: "s2" });
    expect(calls()[0].session).toBe("child");
  });

  test("a lookup that throws is a child, and the gabo call still runs", async () => {
    const h = await hooksFor(async () => { throw new Error("boom"); });
    await h["execute.before"]({ tool: "shell", input: { command: "ls" }, sessionID: "s1" });
    expect(calls()).toHaveLength(1);
    expect(calls()[0].session).toBe("child");
  });

  test("a missing lookup is a child, and the gabo call still runs", async () => {
    const h = await hooksFor(undefined);
    await h["execute.before"]({ tool: "shell", input: { command: "ls" }, sessionID: "s1" });
    expect(calls()).toHaveLength(1);
    expect(calls()[0].session).toBe("child");
  });

  test("an answer with another id is a child", async () => {
    const h = await hooksFor(async () => ({ id: "other" }));
    await h["execute.before"]({ tool: "shell", input: { command: "ls" }, sessionID: "s1" });
    expect(calls()[0].session).toBe("child");
  });

  test("an inherited GABO_SESSION=main never passes through", async () => {
    process.env.GABO_SESSION = "main";
    try {
      const h = await hooksFor(async () => ({ id: "s2", parentID: "s1" }));
      await h["execute.before"]({ tool: "shell", input: { command: "ls" }, sessionID: "s2" });
      const h2 = await hooksFor(undefined);
      await h2["execute.before"]({ tool: "shell", input: { command: "ls" }, sessionID: "s2" });
      expect(calls().map((c) => c.session)).toEqual(["child", "child"]);
    } finally {
      delete process.env.GABO_SESSION;
    }
  });

  test("a write from the main session is declared main", async () => {
    const h = await hooksFor(async () => ({ id: "s1" }));
    await h["execute.before"]({ tool: "write", input: { path: ".claude/agents/x.md" }, sessionID: "s1", agent: "build" });
    const [call] = calls();
    expect(call.args).toEqual(["check", "--pre-write", ".claude/agents/x.md"]);
    expect(call.session).toBe("main");
  });

  test("a write from a subagent is declared child", async () => {
    const h = await hooksFor(async () => ({ id: "s2", parentID: "s1" }));
    await h["execute.before"]({ tool: "edit", input: { path: ".claude/agents/x.md" }, sessionID: "s2" });
    expect(calls()[0].session).toBe("child");
  });

  test("the post-write check is declared child too", async () => {
    const h = await hooksFor(async () => ({ id: "s1" }));
    await h["execute.after"]({ status: "completed", tool: "write", input: { path: "gabo.yaml" }, result: { content: [] } });
    const [call] = calls();
    expect(call.args).toEqual(["check"]);
    expect(call.session).toBe("child");
  });
});

describe("workdir of a shell call (issue #1514)", () => {
  test("a workdir is forwarded in tool_input", async () => {
    const h = await hooksFor(undefined);
    await h["execute.before"]({ tool: "shell", input: { command: "rm x.md", workdir: "/tmp" }, sessionID: "s1" });
    expect(JSON.parse(calls()[0].stdin)).toEqual({ tool_input: { command: "rm x.md", workdir: "/tmp" } });
  });

  test("a relative workdir is forwarded as it is", async () => {
    const h = await hooksFor(undefined);
    await h["execute.before"]({ tool: "shell", input: { command: "rm x.md", workdir: ".claude/agents" }, sessionID: "s1" });
    expect(JSON.parse(calls()[0].stdin)).toEqual({ tool_input: { command: "rm x.md", workdir: ".claude/agents" } });
  });

  test("no workdir leaves tool_input as before", async () => {
    const h = await hooksFor(undefined);
    await h["execute.before"]({ tool: "shell", input: { command: "ls" }, sessionID: "s1" });
    expect(JSON.parse(calls()[0].stdin)).toEqual({ tool_input: { command: "ls" } });
  });
});

// C1 (issue #1514): a root session is main only when its hook event names an
// owner agent: gabo-assistant, or an agent outside gabo's roles. Any other
// gabo- agent, a missing or non-string agent, and a root session that no lookup
// can confirm stay child.
describe("main needs an owner agent (issue #1514, C1)", () => {
  test.each([
    ["gabo-assistant", "main"],
    ["build", "main"],
    ["gabo-worker-coder", "child"],
    ["gabo-coder", "child"],
    ["gabo-pm", "child"],
    ["", "child"],
    [42, "child"],
    [undefined, "child"],
  ])("a root session with agent %p is %s, for a shell call and a write", async (agent, want) => {
    const h = await hooksFor(async () => ({ id: "s1" }));
    await h["execute.before"]({ tool: "shell", input: { command: "ls" }, sessionID: "s1", agent });
    await h["execute.before"]({ tool: "edit", input: { path: ".claude/agents/x.md" }, sessionID: "s1", agent });
    expect(calls().map((c) => c.session)).toEqual([want, want]);
  });
});
