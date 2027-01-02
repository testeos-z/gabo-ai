// The session of the Pi relay (issues #1514 and #1744): sessionOf judges a Pi
// session as main only when every marker of a main session holds, and fails
// closed to child on any other reading. Its env and argv are passed in, so no
// test depends on the process that runs it.
import { describe, expect, test } from "bun:test";
import { sessionOf } from "../extensions/gabo";

const tui = { mode: "tui" };

describe("sessionOf: main", () => {
  test("tui main", () => {
    expect(sessionOf(tui, {}, [])).toBe("main");
  });
  test("rpc main", () => {
    expect(sessionOf({ mode: "rpc" }, {}, [])).toBe("main");
  });
  test("empty gentle-pi child marker is not a child", () => {
    expect(sessionOf(tui, { GENTLE_PI_AGENTS_CHILD: "" }, [])).toBe("main");
  });
  test("empty GABO_TASK and GABO_OUTCOME_FILE are not a coder", () => {
    expect(sessionOf(tui, { GABO_TASK: "", GABO_OUTCOME_FILE: "" }, [])).toBe("main");
  });
  test("owner agent gabo-assistant by file name", () => {
    expect(sessionOf(tui, {}, ["--append-system-prompt", "/x/.pi/agents/gabo-assistant.md"])).toBe("main");
  });
  test("owner agent gabo-assistant by text", () => {
    expect(sessionOf(tui, {}, ["--append-system-prompt", "You are gabo-assistant (The owner's single point of contact)."])).toBe("main");
  });
  test("a non-gabo file under a path that holds /gabo-ai/ is main", () => {
    expect(sessionOf(tui, {}, ["--append-system-prompt", "/home/u/gabo-ai/AGENTS.md"])).toBe("main");
  });
  test("a project folder in the path is not a role: only the basename counts", () => {
    expect(sessionOf(tui, {}, ["--system-prompt", "/home/u/gabo-ai/gabo-assistant.md"])).toBe("main");
  });
});

describe("sessionOf: child", () => {
  test("gentle-pi child in rpc", () => {
    expect(sessionOf({ mode: "rpc" }, { GENTLE_PI_AGENTS_CHILD: "1" }, [])).toBe("child");
  });
  test("any non-empty gentle-pi marker is a child", () => {
    expect(sessionOf(tui, { GENTLE_PI_AGENTS_CHILD: "true" }, [])).toBe("child");
  });
  test("GABO_TASK marks a coder", () => {
    expect(sessionOf(tui, { GABO_TASK: "1744" }, [])).toBe("child");
  });
  test("GABO_OUTCOME_FILE marks a coder", () => {
    expect(sessionOf(tui, { GABO_OUTCOME_FILE: "/tmp/outcome.toon" }, [])).toBe("child");
  });
  test("print mode is headless", () => {
    expect(sessionOf({ mode: "print" }, {}, [])).toBe("child");
  });
  test("json mode is headless", () => {
    expect(sessionOf({ mode: "json" }, {}, [])).toBe("child");
  });
  test("a missing mode is a child", () => {
    expect(sessionOf({}, {}, [])).toBe("child");
  });
  test("an unknown mode is a child", () => {
    expect(sessionOf({ mode: "daemon" }, {}, [])).toBe("child");
  });
  test("a gabo-coder role file is a child", () => {
    expect(sessionOf(tui, {}, ["--append-system-prompt", "/x/.pi/agents/gabo-coder.md"])).toBe("child");
  });
  test("a gabo-coder role text is a child", () => {
    expect(sessionOf(tui, {}, ["--append-system-prompt", "You are gabo-coder (Coder for one task)."])).toBe("child");
  });
  test("the --flag=value form names the role", () => {
    expect(sessionOf(tui, {}, ["--system-prompt=/x/gabo-reviewer.md"])).toBe("child");
  });
  test("a later role in a repeated flag makes a child", () => {
    expect(
      sessionOf(tui, {}, ["--append-system-prompt", "/x/gabo-assistant.md", "--append-system-prompt", "/x/gabo-coder.md"]),
    ).toBe("child");
  });
  test("a file named gabo-ai.md reads as role ai, so it is a child (fail closed)", () => {
    expect(sessionOf(tui, {}, ["--system-prompt", "/home/u/notes/gabo-ai.md"])).toBe("child");
  });
  test("a malformed argv fails closed", () => {
    expect(sessionOf(tui, {}, null as unknown as string[])).toBe("child");
  });
});
