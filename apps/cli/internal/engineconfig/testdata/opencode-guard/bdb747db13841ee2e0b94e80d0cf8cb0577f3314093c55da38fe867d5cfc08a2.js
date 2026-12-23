// gabo stage-gate plugin for OpenCode (intent 0004 S10, D10; ported to the
// OpenCode 2.2.6 plugin shape by intent 0015 T17; the lock relay of intent 0028
// S3, S10, S12, S15), installed by the gabo-runtime-opencode build as
// .opencode/plugins/gabo-stage-gate.js. A thin connection layer: a plain
// default definition (`id` and `setup`) that loads no module from disk and
// needs no package.json. For each shell call and each edit, write or patch
// call, its `execute.before` hook sends the call to gabo, unchanged, with
// GABO_ENGINE=opencode and GABO_SESSION (main or child, see sessionOf), and
// applies gabo's exit:
//   shell call          -> gabo check --pre-command, with the tool-call JSON on stdin;
//   edit, write, patch  -> gabo check --pre-write <path...>;
//   0                   -> the call runs;
//   1 and 3             -> the call is blocked with gabo's output (a hook blocks a
//                          call by throwing; the message reaches the model); exit 3
//                          adds that OpenCode shows no prompt for an ask (probe
//                          item (d) is no);
//   other, or a signal  -> the call is blocked and the message names the failure;
//   gabo not on PATH    -> the call runs with one warning (gabo could not decide).
// After a successful write, edit or patch (execute.after) that touches a gabo
// path, it runs `gabo check` once in the project directory and appends the
// result to the tool result as a text item: gabo's lines on exit 1, one skipped
// warning on any other exit or a signal (intent 0038 S2, S3, D3). A failed call
// and a foreign path run nothing; a write is never undone or blocked there.
// Which calls block is gabo's decision; this file holds no rule.

// The OpenCode tools that write files.
const WRITE_TOOLS = new Set(["edit", "write", "patch"]);

// The OpenCode tool that runs a shell command.
const SHELL_TOOL = "shell";

// The engine gabo judges every call for (GABO_ENGINE).
const ENGINE = "opencode";

const NO_PROMPT = "OpenCode shows no prompt for an ask, so the call is blocked (intent 0028 S12)";

// Patch headers that name a file the patch writes; the same headers the Go
// hook mode reads from a Codex apply_patch.
const PATCH_HEADERS = ["*** Add File: ", "*** Update File: ", "*** Move to: "];

// The post-write check also reads deletions, as the Codex post-write hook does;
// the pre-write check keeps PATCH_HEADERS (intent 0038 T8 fix round 1).
const POST_WRITE_HEADERS = [...PATCH_HEADERS, "*** Delete File: "];

// The target paths of one call: `path` (OpenCode v2) or `filePath` (v1)
// for edit and write, the file headers of `patchText` for patch.
function targetPaths(tool, input, headers = PATCH_HEADERS) {
  if (!input) return [];
  if (tool === "patch") {
    const paths = [];
    for (const line of String(input.patchText ?? "").split("\n")) {
      for (const header of headers) {
        if (line.startsWith(header)) {
          const p = line.slice(header.length).trim();
          if (p) paths.push(p);
        }
      }
    }
    return paths;
  }
  const p = input.path ?? input.filePath;
  return typeof p === "string" && p !== "" ? [p] : [];
}

// The gabo hook mode that judges one call, its arguments and its stdin, or
// null when the call is not judged. The shell call goes as the tool-call JSON
// with no agent_id; its workdir goes with it when the call names one, so gabo
// reads the relative paths of the command from that folder (issue #1514).
function gaboCall(tool, input) {
  if (tool === SHELL_TOOL) {
    const toolInput = { command: input?.command };
    if (input?.workdir !== undefined && input?.workdir !== null) toolInput.workdir = input.workdir;
    return { kind: "command", args: ["check", "--pre-command"], stdin: JSON.stringify({ tool_input: toolInput }) };
  }
  if (!WRITE_TOOLS.has(tool)) return null;
  const paths = targetPaths(tool, input);
  if (paths.length === 0) return null;
  return { kind: "write", args: ["check", "--pre-write", ...paths], stdin: "" };
}

function warn(kind, problem) {
  console.warn(`gabo stage-gate warning: gabo check --pre-${kind} could not run (${problem}); the call is not gated`);
}

// How long the session lookup may take before the session counts as a child.
const SESSION_LOOKUP_MS = 2000;

// The session gabo judges a call for (GABO_SESSION): "main" only when the
// session is a root session (its lookup finds no parent) and the hook event names
// an owner agent: gabo-assistant, or an agent outside gabo's roles (build). Every
// other gabo agent (gabo-coder, gabo-pm, ...), a missing or non-string agent, a
// subagent, and a failed or slow lookup are "child". Known limit: a root session
// started by other means (opencode run with no role agent, a script) counts as
// main, as a claude -p session does for Claude Code.
function ownerAgent(agent) {
  if (typeof agent !== "string" || agent === "") return false;
  return agent === "gabo-assistant" || !agent.startsWith("gabo-");
}

async function sessionOf(ctx, event) {
  const sessionID = event?.sessionID;
  if (typeof sessionID !== "string" || sessionID === "") return "child";
  let timer;
  try {
    const info = await Promise.race([
      Promise.resolve().then(() => ctx.session.get({ sessionID })),
      new Promise((resolve) => {
        timer = setTimeout(() => resolve(null), SESSION_LOOKUP_MS);
      }),
    ]);
    if (!(info && typeof info === "object" && info.id === sessionID && info.parentID == null)) return "child";
    return ownerAgent(event?.agent) ? "main" : "child";
  } catch {
    return "child";
  } finally {
    clearTimeout(timer);
  }
}

// Runs gabo without blocking OpenCode's event loop; resolves with the exit
// status (null when a signal killed it), the signal, its output, or the spawn
// error. The call's stdin is closed after the input, so gabo sees its end.
// GABO_SESSION is always set, so an inherited value never reaches gabo.
function runGabo(spawn, args, stdin, cwd, session) {
  return new Promise((resolve) => {
    const child = spawn("gabo", args, { cwd, env: { ...process.env, GABO_ENGINE: ENGINE, GABO_SESSION: session } });
    let out = "";
    child.stdout.on("data", (d) => { out += d; });
    child.stderr.on("data", (d) => { out += d; });
    // gabo may exit before it reads its stdin; its exit status still decides.
    child.stdin.on("error", () => {});
    child.on("error", (error) => resolve({ error }));
    child.on("close", (status, signal) => resolve({ status, signal, out }));
    child.stdin.end(stdin);
  });
}

// The error a blocked call throws: each non-empty line on its own line.
function blockError(lines) {
  return new Error(lines.filter((line) => line !== "").join("\n"));
}

// The error for gabo's exit when it is not 0: 1 and 3 block with gabo's
// output; any other exit or a signal blocks and names the failure (S15).
function refusal(kind, result) {
  const out = result.out.trim();
  if (result.status === 1 || result.status === 3) {
    const lines = [out || `gabo check --pre-${kind} blocked the call without a message`];
    if (result.status === 3) lines.push(NO_PROMPT);
    return blockError(lines);
  }
  if (result.status === null) {
    return blockError([`gabo check --pre-${kind} was killed by signal ${result.signal ?? "unknown"}; the call is blocked`, out]);
  }
  return blockError([`gabo check --pre-${kind} failed (exit ${result.status}); the call is blocked`, out]);
}

// The gabo paths the post-write check judges: the rule of gabo-hook-filter.sh,
// the same as the Pi extension's isGaboPath. A path is relative to the project
// root or absolute inside it.
function isGaboPath(root, path) {
  let rel = path;
  if (rel.startsWith(`${root}/`)) rel = rel.slice(root.length + 1);
  else if (rel.startsWith("/")) return false;
  if (rel.startsWith("./")) rel = rel.slice(2);
  return (
    rel === "gabo.yaml" ||
    rel.startsWith(".gabo/") ||
    rel.startsWith(".claude/agents/") ||
    rel.startsWith(".claude/skills/") ||
    rel.startsWith("docs/product/")
  );
}

const POST_WRITE_CHECK = "gabo check (run after this write)";

function skippedNote(problem) {
  return `gabo stage-gate warning: post-write check skipped: gabo check could not run (${problem}). The write already happened.`;
}

// The note the post-write check adds to a write's result: none for exit 0 or
// when gabo is not on PATH; gabo's lines for exit 1; one skipped warning for
// any other exit or a signal. The write already happened and is never undone.
function postWriteNote(run) {
  if (run.error) {
    if (run.error.code === "ENOENT") return null;
    return skippedNote(`could not start: ${run.error.message ?? run.error}`);
  }
  if (run.status === 0) return null;
  if (run.status === 1) {
    const out = run.out.trim();
    return out ? `${POST_WRITE_CHECK} reported problems:\n${out}` : `${POST_WRITE_CHECK} exited 1 with no message`;
  }
  if (run.status === null) return skippedNote(`killed by signal ${run.signal ?? "unknown"}`);
  return skippedNote(`exit ${run.status}`);
}

export default {
  id: "gabo-stage-gate",
  async setup(ctx) {
    // The runtime hands over its built-in child_process module; nothing is loaded from disk.
    const { spawn } = process.getBuiltinModule("node:child_process");
    // `ctx.location.directory` is the project directory OpenCode started in.
    const cwd = ctx.location?.directory ?? process.cwd();
    ctx.tool.hook("execute.before", async (event) => {
      const call = gaboCall(event?.tool, event?.input);
      if (!call) return;
      const session = await sessionOf(ctx, event);
      const result = await runGabo(spawn, call.args, call.stdin, cwd, session);
      if (result.error) {
        if (result.error.code === "ENOENT") {
          warn(call.kind, "gabo not found on PATH");
          return;
        }
        throw blockError([`gabo check --pre-${call.kind} could not run (${result.error.message ?? result.error}); the call is blocked`]);
      }
      if (result.status === 0) return;
      throw refusal(call.kind, result);
    });
    const { existsSync } = process.getBuiltinModule("node:fs");
    ctx.tool.hook("execute.after", async (event) => {
      if (event?.status !== "completed" || !event.result) return;
      if (!WRITE_TOOLS.has(event.tool)) return;
      const root = cwd.replace(/\/+$/, "");
      if (!targetPaths(event.tool, event.input, POST_WRITE_HEADERS).some((p) => isGaboPath(root, p))) return;
      if (!existsSync(`${root}/.gabo/VERSION`)) return;
      const note = postWriteNote(await runGabo(spawn, ["check"], "", cwd, "child"));
      if (note === null) return;
      const content = Array.isArray(event.result.content) ? event.result.content : [];
      event.result.content = [...content, { type: "text", text: note }];
    });
  },
};
