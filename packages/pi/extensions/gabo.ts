// gabo extension for Pi (intent 0003, intent 0028). A thin connection layer
// (TRD 2, D9): it collects the session facts or one tool call, pipes it to
// gabo unchanged and applies what gabo returns. Every rule, comparison and
// message text lives in Go; this file decides nothing about tools, paths or
// commands. It writes no file (S8), and it reads no list of gentle-pi's: Pi's
// own handlers keep their guards, and a call is blocked when either blocks it.
//
//   session_start (T6): in a gabo project (gabo.yaml in the working
//   directory) run gabo once with the session facts and show each returned
//   notification unchanged; gabo missing or failing -> one warning.
//   tool_call write and edit (T7): run `gabo check --pre-write` once with the
//   session facts plus the call's input.path, unchanged, as the one target
//   path; gabo's block becomes { block: true, reason } with gabo's reason.
//   tool_call read (intent 0038 S5, D7): run `gabo check --pre-write` once
//   with the session facts, the call's input.path as the one target and
//   operation "read", unchanged; only the credentials lock judges a read.
//   tool_call bash (T12, intent 0028 S3): run `gabo check --pre-command` once
//   with the tool-call JSON, unchanged; gabo's text becomes the block reason.
//   tool_result write and edit (intent 0038 T6): after a successful write to a
//   gabo path, run `gabo check` once in the project root with no mode; exit 1
//   appends its lines to the tool result, any other exit appends one warning.
//   The write is never undone.
//
// Every run carries GABO_ENGINE=pi (S16) and GABO_SESSION=main|child, set by
// sessionOf (issue #1744): the relay never passes an inherited GABO_SESSION on.
// A Pi session is main only when no child marker is set, it is a tui or rpc
// session and it runs no other gabo role than gabo-assistant; every other
// reading is child. Known limit: a Pi session started interactively or in rpc
// mode by other means, without a marker, counts as main.
// The exit mapping of a judged call
// is the one of the Claude Code relay (intent 0028 S10, S12, S15): 0 runs the
// call; 1 blocks it with gabo's text; 3 is an ask Pi cannot show (probe item
// (d) is no), so it blocks as 1 and says so; any other exit, a signal or a
// failed spawn blocks the call and names the failure. gabo not on PATH runs
// the call with one warning.
import { spawn } from "node:child_process";
import { existsSync, readFileSync } from "node:fs";
import { join } from "node:path";
import type {
  ExtensionAPI,
  ExtensionContext,
  ToolCallEvent,
  ToolCallEventResult,
  ToolResultEvent,
  ToolResultEventResult,
} from "@earendil-works/pi-coding-agent";

export type GaboEvent = "session_start" | "tool_call";

// The session the relay declares to gabo (GABO_SESSION): main only for the
// owner's Pi main session, child for everything else.
export type GaboSession = "main" | "child";

// The two hook modes this relay calls: the file tool (session facts on stdin)
// and the shell tool (the tool-call JSON on stdin).
export type GaboMode = "pre-write" | "pre-command";

export interface GaboFacts {
  gabo_facts: 1;
  event: GaboEvent;
  engine: "pi";
  tools: string[];
  package_version: string;
  target_paths?: string[];
  operation?: "read";
}

export interface GaboNotification {
  level: string;
  text: string;
}

export interface GaboResult {
  notify: GaboNotification[];
  block: { reason: string } | null;
}

// What one gabo run came to: absent (not on PATH), failed (an exit other than
// 0, 1 or 3, a signal, the timeout or a spawn error, each named in problem),
// or ran, with its exit code and stdout.
export type GaboRun =
  | { kind: "absent"; problem: string }
  | { kind: "failed"; problem: string }
  | { kind: "ran"; code: number; out: string; err: string };

const GABO_TIMEOUT_MS = 30_000;
const GABO_ENGINE = "pi";
const NO_PROMPT = "gabo extension: Pi shows no prompt for an ask, so the call is blocked (intent 0028 S12)";

let packageVersionCache: string | undefined;

// The version of this package, read from its own package.json.
export function packageVersion(): string {
  packageVersionCache ??= String(JSON.parse(readFileSync(new URL("../package.json", import.meta.url), "utf8")).version);
  return packageVersionCache;
}

// A gabo project has gabo.yaml in the working directory (S4).
export function isGaboProject(cwd: string): boolean {
  return existsSync(join(cwd, "gabo.yaml"));
}

// The session facts every invocation sends (D9): the names of every
// registered tool and the package version, unfiltered.
export function sessionFacts(pi: ExtensionAPI, event: GaboEvent): GaboFacts {
  return {
    gabo_facts: 1,
    event,
    engine: "pi",
    tools: pi.getAllTools().map((t) => t.name),
    package_version: packageVersion(),
  };
}

// Runs `gabo check --<mode>` in cwd with stdin, GABO_ENGINE=pi, GABO_SESSION
// and the rest of the environment (GABO_TASK and GABO_OUTCOME_FILE pass
// through, S16). Exit 0,
// 1 or 3 is a run with its stdout; any other outcome is a failed run.
export function runGabo(cwd: string, mode: GaboMode | undefined, stdin: string, session: GaboSession): Promise<GaboRun> {
  return new Promise((resolve) => {
    let stdout = "";
    let stderr = "";
    let settled = false;
    const done = (run: GaboRun) => {
      if (!settled) {
        settled = true;
        resolve(run);
      }
    };
    let child;
    try {
      child = spawn("gabo", mode === undefined ? ["check"] : ["check", `--${mode}`], {
        cwd,
        env: { ...process.env, GABO_ENGINE, GABO_SESSION: session },
        stdio: ["pipe", "pipe", "pipe"],
        timeout: GABO_TIMEOUT_MS,
      });
    } catch (err) {
      done(spawnProblem(err));
      return;
    }
    child.on("error", (err) => done(spawnProblem(err)));
    child.stdout?.setEncoding("utf8");
    child.stdout?.on("data", (chunk: string) => {
      stdout += chunk;
    });
    child.stderr?.setEncoding("utf8");
    child.stderr?.on("data", (chunk: string) => {
      stderr += chunk;
    });
    child.stdin?.on("error", () => undefined);
    child.on("close", (code, signal) => {
      if (code === 0 || code === 1 || code === 3) {
        done({ kind: "ran", code, out: stdout, err: stderr });
      } else {
        done({ kind: "failed", problem: code === null ? `killed by ${signal}` : `exit ${code}` });
      }
    });
    child.stdin?.end(stdin);
  });
}

// The environment markers of a coder or a child session (gentle-pi sets the
// first in its subagents; gabo sets the other two for a coder).
const CHILD_MARKERS = ["GENTLE_PI_AGENTS_CHILD", "GABO_TASK", "GABO_OUTCOME_FILE"] as const;

// The roles a Pi session may name with --append-system-prompt or
// --system-prompt: only gabo-assistant is the owner's main session.
const MAIN_ROLE = "assistant";
const ROLE_FLAGS = new Set(["--append-system-prompt", "--system-prompt"]);
const ROLE_FILE = /^gabo-([A-Za-z0-9_-]+)\.md$/;
const ROLE_TEXT = /You are gabo-([A-Za-z0-9_-]+)/g;

// Whether one flag value names a gabo role other than gabo-assistant: by the
// basename of a file (gabo-<role>.md) or by the text of the prompt
// (You are gabo-<role>). The basename, never the path: a project folder may
// itself be called gabo-ai.
function namesCoderRole(value: string): boolean {
  const base = value.split(/[\\/]/).pop() ?? "";
  const file = ROLE_FILE.exec(base);
  if (file && file[1] !== MAIN_ROLE) return true;
  for (const m of value.matchAll(ROLE_TEXT)) {
    if (m[1] !== MAIN_ROLE) return true;
  }
  return false;
}

// Whether argv names a gabo role other than gabo-assistant, in either form of
// a role flag: the value as the next item, or --flag=value. A repeated flag
// counts every value.
function argvNamesCoderRole(argv: readonly string[]): boolean {
  for (let i = 0; i < argv.length; i++) {
    const arg = argv[i];
    const eq = arg.indexOf("=");
    const flag = eq === -1 ? arg : arg.slice(0, eq);
    if (!ROLE_FLAGS.has(flag)) continue;
    const value = eq === -1 ? argv[i + 1] : arg.slice(eq + 1);
    if (typeof value === "string" && namesCoderRole(value)) return true;
  }
  return false;
}

// The session of this Pi process (issues #1514, #1744), fail-closed: "main"
// only when every marker of the owner's main session holds, and "child" for
// any other reading, including an error while reading it. ctx.mode must be
// "tui" or "rpc" (print, json, a missing or other mode are headless); no env
// marker of a child may be set; and argv names no gabo role but gabo-assistant.
export function sessionOf(
  ctx: { readonly mode?: unknown },
  env: Record<string, string | undefined> = process.env,
  argv: readonly string[] = process.argv,
): GaboSession {
  try {
    if (ctx.mode !== "tui" && ctx.mode !== "rpc") return "child";
    for (const key of CHILD_MARKERS) {
      if (env[key]) return "child";
    }
    if (argvNamesCoderRole(argv)) return "child";
    return "main";
  } catch {
    return "child";
  }
}

function spawnProblem(err: unknown): GaboRun {
  const code = (err as { code?: string })?.code;
  return code === "ENOENT"
    ? { kind: "absent", problem: "gabo not found on PATH" }
    : { kind: "failed", problem: String((err as Error)?.message ?? err) };
}

function parseResult(stdout: string): GaboResult | undefined {
  try {
    const parsed = JSON.parse(stdout);
    if (!parsed || !Array.isArray(parsed.notify)) return undefined;
    return { notify: parsed.notify, block: parsed.block ?? null };
  } catch {
    return undefined;
  }
}

// The one warning shown when gabo could not decide a call that runs anyway
// (intent 0001 S7).
export function warnGaboUnavailable(ctx: ExtensionContext, mode: GaboMode, problem: string): void {
  ctx.ui.notify(`gabo extension warning: gabo check --${mode} could not run (${problem}); gabo's checks skipped`, "warning");
}

// Shows each notification gabo returned, text and level unchanged.
export function showNotifications(ctx: ExtensionContext, result: GaboResult): void {
  for (const n of result.notify) ctx.ui.notify(n.text, n.level as "info" | "warning" | "error");
}

// The reason of a blocked call when gabo exits 1 or 3 (S3, S12): gabo's text
// unchanged, or one generic line when it gave none; exit 3 adds the no-prompt
// line.
function blockReason(mode: GaboMode, code: number, text: string): string {
  const lines = [text || `gabo extension: gabo check --${mode} blocked the call without a message`];
  if (code === 3) lines.push(NO_PROMPT);
  return lines.join("\n");
}

// The reason of a blocked call when gabo fails (S15): the failure, named.
function failureReason(mode: GaboMode, problem: string): string {
  return `gabo extension: gabo check --${mode} failed (${problem}); the call is blocked`;
}

// Pi's file-writing tools whose target gabo judges (S5, S6).
const WRITE_TOOLS = new Set(["write", "edit"]);

// Pi's shell tool, whose command gabo judges (intent 0028 S3).
const SHELL_TOOL = "bash";

// Pi's file-reading tool, relayed for the credentials lock only (intent 0038 S5).
const READ_TOOL = "read";

// The verdict on one file call (write, edit or read): exit 0 runs it, a block
// is gabo's reason, a failure blocks it and names the failure, a missing gabo
// runs it with one warning.
function judgeFile(ctx: ExtensionContext, run: GaboRun): ToolCallEventResult | undefined {
  if (run.kind === "absent") {
    warnGaboUnavailable(ctx, "pre-write", run.problem);
    return undefined;
  }
  if (run.kind === "failed") return { block: true, reason: failureReason("pre-write", run.problem) };
  const result = parseResult(run.out);
  if (run.code === 0) {
    if (result) showNotifications(ctx, result);
    else warnGaboUnavailable(ctx, "pre-write", "unreadable output");
    return undefined;
  }
  if (result) showNotifications(ctx, result);
  const reason = typeof result?.block?.reason === "string" ? result.block.reason : "";
  return { block: true, reason: blockReason("pre-write", run.code, reason) };
}

// The verdict on one shell call: exit 0 runs it, gabo's text blocks it, a
// failure blocks it and names the failure, a missing gabo runs it with one
// warning.
function judgeShell(ctx: ExtensionContext, run: GaboRun): ToolCallEventResult | undefined {
  if (run.kind === "absent") {
    warnGaboUnavailable(ctx, "pre-command", run.problem);
    return undefined;
  }
  if (run.kind === "failed") return { block: true, reason: failureReason("pre-command", run.problem) };
  if (run.code === 0) return undefined;
  return { block: true, reason: blockReason("pre-command", run.code, run.out.replace(/\n+$/, "")) };
}

// Relays one read, write, edit or bash call to gabo and applies gabo's answer.
// Which calls block is gabo's decision, not this one; a call this relay allows
// returns no result, so Pi's other handlers, gentle-pi's among them, still
// decide it.
export async function onToolCall(
  pi: ExtensionAPI,
  event: ToolCallEvent,
  ctx: ExtensionContext,
): Promise<ToolCallEventResult | undefined> {
  if (!isGaboProject(ctx.cwd)) return undefined;
  if (event.toolName === SHELL_TOOL) {
    const call = JSON.stringify({ tool_name: event.toolName, tool_input: event.input });
    return judgeShell(ctx, await runGabo(ctx.cwd, "pre-command", call, sessionOf(ctx)));
  }
  if (event.toolName === READ_TOOL) {
    const path = event.input.path;
    if (typeof path !== "string") return undefined;
    const facts = { ...sessionFacts(pi, "tool_call"), target_paths: [path], operation: "read" as const };
    return judgeFile(ctx, await runGabo(ctx.cwd, "pre-write", JSON.stringify(facts), sessionOf(ctx)));
  }
  if (!WRITE_TOOLS.has(event.toolName)) return undefined;
  const facts = { ...sessionFacts(pi, "tool_call"), target_paths: [event.input.path as string] };
  return judgeFile(ctx, await runGabo(ctx.cwd, "pre-write", JSON.stringify(facts), sessionOf(ctx)));
}

// tool_result after a write or edit (intent 0038 S1, S3, D3; plan T6): the
// post-write check of the Claude Code and Codex hooks, on Pi. After a
// successful write or edit to a gabo path, gabo check runs once in the project
// root. Exit 1 appends its lines to the tool result; any other exit appends one
// warning. The write itself is never undone or blocked here.

// The gabo paths the post-write check judges: the rule of gabo-hook-filter.sh.
// A path is relative to the project root or absolute inside it.
export function isGaboPath(root: string, path: string): boolean {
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

function appendText(event: ToolResultEvent, text: string): ToolResultEventResult {
  return { content: [...event.content, { type: "text", text }] };
}

function postWriteSkipped(problem: string): string {
  return `gabo extension warning: post-write check skipped: gabo check could not run (${problem}).`;
}

// The verdict after a write: exit 0 leaves the result unchanged, exit 1 appends
// gabo's lines, any other exit or a failed run appends one warning. A missing
// gabo adds nothing (S1).
function judgePostWrite(event: ToolResultEvent, run: GaboRun): ToolResultEventResult | undefined {
  if (run.kind === "absent") return undefined;
  if (run.kind === "failed") return appendText(event, postWriteSkipped(run.problem));
  if (run.code === 0) return undefined;
  if (run.code === 1) {
    const out = [run.out, run.err].filter((s) => s.length > 0).join("\n").replace(/\n+$/, "");
    return appendText(
      event,
      out ? `gabo check (run after this write) reported problems:\n${out}` : "gabo check (run after this write) exited 1 with no message",
    );
  }
  return appendText(event, postWriteSkipped(`exit ${run.code}`));
}

// Judges one completed write or edit. A failed call, a tool other than write or
// edit, a path that is not a gabo path, a project without the gabo version marker runs
// nothing.
export async function onToolResult(
  event: ToolResultEvent,
  ctx: ExtensionContext,
): Promise<ToolResultEventResult | undefined> {
  if (event.isError || !WRITE_TOOLS.has(event.toolName)) return undefined;
  const path = event.input.path;
  if (typeof path !== "string") return undefined;
  if (!existsSync(join(ctx.cwd, ".gabo", "VERSION"))) return undefined;
  if (!isGaboPath(ctx.cwd, path)) return undefined;
  return judgePostWrite(event, await runGabo(ctx.cwd, undefined, "", sessionOf(ctx)));
}

export default function gabo(pi: ExtensionAPI): void {
  pi.on("session_start", async (_event, ctx) => {
    if (!isGaboProject(ctx.cwd)) return;
    const run = await runGabo(ctx.cwd, "pre-write", JSON.stringify(sessionFacts(pi, "session_start")), sessionOf(ctx));
    const result = run.kind === "ran" ? parseResult(run.out) : undefined;
    if (result) showNotifications(ctx, result);
    else warnGaboUnavailable(ctx, "pre-write", run.kind === "ran" ? "unreadable output" : run.problem);
  });
  pi.on("tool_call", (event, ctx) => onToolCall(pi, event, ctx));
  pi.on("tool_result", (event, ctx) => onToolResult(event, ctx));
}
