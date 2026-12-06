// Shape of the OpenCode package publish workflow and its sync (intent 0038 S13,
// issue #1115). GitHub runs the workflows; these tests pin what they may do
// without running them. The Pi workflow has no such test, so these follow
// publish-pi.yml step by step.
import { describe, expect, test } from "bun:test";
import { readFileSync } from "node:fs";
import { join, resolve } from "node:path";

const repoRoot = resolve(import.meta.dir, "..", "..", "..");
const raw = (rel: string) => readFileSync(join(repoRoot, rel), "utf8");
const parse = (name: string): any => Bun.YAML.parse(raw(join(".github", "workflows", name)));

describe("publish-opencode.yml", () => {
  const doc = parse("publish-opencode.yml");
  const on = doc.on ?? doc[true];
  const steps: any[] = doc.jobs.publish.steps;
  const step = (name: string) => steps.find((s) => s.name === name);

  test("publishes only from opencode/pkg-up, when packages/opencode changes", () => {
    expect(on.push.branches).toEqual(["opencode/pkg-up"]);
    expect(on.push.paths).toEqual(["packages/opencode/**"]);
    expect(on).toHaveProperty("workflow_dispatch");
    expect(doc.jobs.publish.if).toBe("github.ref == 'refs/heads/opencode/pkg-up'");
  });

  test("keeps the permissions and concurrency shape of publish-pi.yml", () => {
    expect(doc.permissions).toEqual({ contents: "read" });
    expect(doc.concurrency).toEqual({ group: "publish-opencode-${{ github.ref }}", "cancel-in-progress": false });
    expect(doc.jobs.publish["runs-on"]).toBe("ubuntu-latest");
  });

  test("installs, tests the package and reads its name and version", () => {
    expect(steps.map((s) => s.uses).filter(Boolean)).toEqual(["actions/checkout@v4", "oven-sh/setup-bun@v2"]);
    expect(step("Install dependencies").run).toBe("bun install --frozen-lockfile");
    const unit = steps.find((s) => s.run === "bun test");
    expect(unit["working-directory"]).toBe("packages/opencode");
    const pkg = step("Read name and version");
    expect(pkg["working-directory"]).toBe("packages/opencode");
    expect(pkg.run).toContain('require("./package.json").name');
    expect(pkg.run).toContain('require("./package.json").version');
  });

  test("decides through the Pi publish-decision script, called by path, before any publish", () => {
    const check = step("Check whether the version is published");
    expect(check.run).toBe('bash packages/pi/scripts/publish-decision.sh "$NAME" "$VERSION"');
    expect(check.env).toEqual({
      NAME: "${{ steps.pkg.outputs.name }}",
      VERSION: "${{ steps.pkg.outputs.version }}",
    });
  });

  test("checks the token and publishes with NPM_TOKEN only when the version is not on npm", () => {
    const whoami = step("Check the registry token");
    const publish = step("Publish to npm");
    for (const s of [whoami, publish]) {
      expect(s.if).toBe("steps.check.outputs.published == 'false'");
      expect(s["working-directory"]).toBe("packages/opencode");
      expect(s.env).toEqual({ NPM_CONFIG_TOKEN: "${{ secrets.NPM_TOKEN }}" });
    }
    expect(whoami.run).toBe("bun pm whoami");
    expect(publish.run).toBe("bun publish --access public");
  });

  test("names no secret but NPM_TOKEN and never runs npm publish", () => {
    const text = raw(join(".github", "workflows", "publish-opencode.yml"));
    expect([...new Set([...text.matchAll(/secrets\.(\w+)/g)].map((m) => m[1]))]).toEqual(["NPM_TOKEN"]);
    expect(text).not.toMatch(/\bnpm publish\b/);
  });
});

describe("sync-opencode-pkg-up.yml", () => {
  const doc = parse("sync-opencode-pkg-up.yml");
  const on = doc.on ?? doc[true];

  test("runs on pushes to main and merges through the package script", () => {
    expect(on.push.branches).toEqual(["main"]);
    expect(doc.permissions).toEqual({ contents: "write", actions: "write" });
    expect(doc.concurrency.group).toBe("sync-opencode-pkg-up");
    const sync = doc.jobs.sync.steps.find((s: any) => s.name === "Merge main into opencode/pkg-up");
    expect(sync.run).toContain("bash packages/opencode/scripts/sync-pkg-up.sh");
  });

  test("dispatches the publish workflow on opencode/pkg-up", () => {
    const dispatch = doc.jobs.sync.steps.find((s: any) => s.name === "Dispatch the OpenCode package publish");
    expect(dispatch.run).toBe('gh workflow run publish-opencode.yml --ref opencode/pkg-up --repo "$GITHUB_REPOSITORY"');
  });
});

describe("packages/opencode/README.md", () => {
  test("states how the owner places workflow edits on opencode/pkg-up by hand", () => {
    const readme = raw("packages/opencode/README.md");
    expect(readme).toContain("## Updating workflows on `opencode/pkg-up`");
    expect(readme).toContain("git checkout origin/main -- .github/workflows");
  });
});
