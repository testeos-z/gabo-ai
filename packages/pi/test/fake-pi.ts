// Fake Pi engine API for the extension tests (intent 0003, plan TRD 11).
// It mirrors the parts of Pi 1.4.0 dist/core/extensions/types.d.ts the gabo
// extension may use: ExtensionAPI.on and getAllTools (ToolInfo), the
// ExtensionContext passed to handlers (cwd, mode, hasUI, ui.notify) and the
// handlers' return values (ToolCallEventResult). Any other ExtensionAPI
// member throws, so an unexpected use fails the test.
import { chmodSync, mkdirSync, readFileSync, writeFileSync } from "node:fs";
import { join } from "node:path";

// Pi 1.4.0: ToolInfo = Pick<ToolDefinition, "name" | "description" |
// "parameters" | ...> & { exposure; sourceInfo; ... }.
export interface FakeToolInfo {
  name: string;
  description: string;
  parameters: unknown;
  exposure: "direct" | "model-only" | "codemode" | "deferred" | "hidden";
  sourceInfo: { path: string; source: string; scope: string; origin: string };
}

// Pi 1.4.0: ExtensionUIContext.notify(message, type?: "info" | "warning" | "error").
export interface Notified {
  message: string;
  type: string | undefined;
}

type Handler = (event: unknown, ctx: unknown) => unknown;

export function tool(name: string): FakeToolInfo {
  return {
    name,
    description: `${name} tool`,
    parameters: { type: "object", properties: {} },
    exposure: "direct",
    sourceInfo: { path: `<builtin:${name}>`, source: "builtin", scope: "user", origin: "builtin" },
  };
}

export function fakePi(tools: FakeToolInfo[]) {
  const handlers = new Map<string, Handler[]>();
  const used: string[] = [];
  const api = {
    on(event: string, handler: Handler): () => void {
      used.push(`on:${event}`);
      handlers.set(event, [...(handlers.get(event) ?? []), handler]);
      return () => undefined;
    },
    getAllTools(): FakeToolInfo[] {
      used.push("getAllTools");
      return tools;
    },
  };
  const pi = new Proxy(api, {
    get(target, key) {
      if (key in target) return target[key as keyof typeof target];
      if (key === "then") return undefined;
      throw new Error(`fake ExtensionAPI: ${String(key)} is not faked`);
    },
  });

  // Fires an event the way Pi does: every handler in order, awaited. Returns
  // what the handlers showed and what each returned (Pi 1.4.0: a tool_call
  // handler may return a ToolCallEventResult { block?, reason? }).
  async function fire(
    event: { type: string } & Record<string, unknown>,
    cwd: string,
    mode: string | null = "tui",
  ): Promise<{ notified: Notified[]; results: unknown[] }> {
    const notified: Notified[] = [];
    const results: unknown[] = [];
    const ctx = {
      cwd,
      mode: mode ?? undefined,
      hasUI: true,
      ui: { notify: (message: string, type?: string) => notified.push({ message, type }) },
    };
    for (const handler of handlers.get(event.type) ?? []) results.push(await handler(event, ctx));
    return { notified, results };
  }

  async function emit(event: { type: string } & Record<string, unknown>, cwd: string): Promise<Notified[]> {
    return (await fire(event, cwd)).notified;
  }

  return { pi, handlers, used, emit, fire };
}

// A fake `gabo` executable in its own bin dir. Each run records its argv,
// stdin, working directory, GABO_ENGINE and GABO_SESSION in the bin dir (never in the
// project), prints the configured stdout and exits with the configured code,
// or kills itself with SIGKILL after respondKilled().
export function fakeGabo(binDir: string) {
  mkdirSync(binDir, { recursive: true });
  const script = join(binDir, "gabo");
  writeFileSync(
    script,
    [
      "#!/bin/sh",
      "PATH=/usr/bin:/bin",
      'd="$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)"',
      'n=$(( $(cat "$d/calls" 2>/dev/null || echo 0) + 1 ))',
      'echo "$n" > "$d/calls"',
      'printf "%s\\n" "$@" > "$d/argv"',
      'cat > "$d/stdin"',
      'pwd > "$d/cwd"',
      'printf "%s" "${GABO_ENGINE-unset}" > "$d/engine"',
      'printf "%s" "${GABO_TASK-unset}" > "$d/task"',
      'printf "%s" "${GABO_OUTCOME_FILE-unset}" > "$d/outcome"',
      'printf "%s" "${GABO_SESSION-unset}" > "$d/session"',
      '[ -f "$d/killed" ] && kill -KILL $$',
      'cat "$d/out" 2>/dev/null',
      'exit "$(cat "$d/code" 2>/dev/null || echo 0)"',
      "",
    ].join("\n"),
  );
  chmodSync(script, 0o755);
  return {
    respond(stdout: string, code = 0) {
      writeFileSync(join(binDir, "out"), stdout);
      writeFileSync(join(binDir, "code"), String(code));
    },
    respondKilled() {
      writeFileSync(join(binDir, "killed"), "");
    },
    file(name: "calls" | "argv" | "stdin" | "cwd" | "engine" | "task" | "outcome" | "session"): string | undefined {
      try {
        return readFileSync(join(binDir, name), "utf8");
      } catch {
        return undefined;
      }
    },
  };
}
