# Per-change SDLC flow

Each change is one intent. The tracker is the global view. This chart shows the whole flow from the owner idea to the release: the directiva writes the spec and the plan, the main session runs the wave with one coder per task, the reviewer script checks each PR, and the owner decides the intent merge and the release. The four engines (Claude Code, Codex, OpenCode and Pi) are configured by `gabo init`.

```mermaid
flowchart TD
  subgraph spec["Spec"]
    idea([Owner: product idea])
    ctx["Assistant: context, PRD, TRD"]
    pm["gabo-pm: writes intent and spec.md"]
    accept{{"Owner accepts spec.md"}}
  end

  subgraph plan["Plan"]
    lead["gabo-dev-lead: writes plan.md"]
    tasks[("Task issues T### with blocked-by links")]
    block["Plan change: 1 issue + 1 PR, owner present: debate"]
    planrev["gabo-plan-reviewer: owner absent only"]
  end

  subgraph wave["Wave, one coder per task"]
    launch["gabo-cycle: claims intent, launches unblocked tasks"]
    coder["gabo-coder x N: worktree, test-first, PR to intent branch"]
  end

  subgraph review["Review and merge"]
    script["Reviewer script: checks, code read, VERDICT line"]
    merge["Intent branch: clean PRs merge; human-only paths: owner merges; external texts: management review"]
    report["Wave report: measures, questions"]
  end

  subgraph release["Release, owner decides"]
    intentpr["Intent PR: intent branch to dev, owner merges"]
    rel["Release decision: owner starts, steps of two"]
    bump["Version bump on dev: STABLE.FEAT.FIX, release notes, management review"]
    relpr["Release PR: dev into main, owner merges"]
    sync["Sync workflows: main into opencode/pkg-up and pi/pkg-up"]
    publish["Publish workflows: npm @gabo-ai/opencode and @gabo-ai/pi"]
    tag["Owner tags apps/cli/vX.Y.Z on main"]
    relcli["Release CLI workflow: signed archives, checksums.txt, GitHub release"]
  end

  idea -->|idea| ctx
  ctx -->|new change| pm
  pm -->|spec.md| accept
  accept -->|spec accepted| lead
  lead -->|creates T###| tasks
  tasks -->|unblocked| launch
  launch -->|one per task| coder
  coder -->|opens PR| script
  script -->|blocking: fix round, max 4| coder
  script -->|clean| merge
  coder -.->|outcome or question| launch
  launch -.->|1. relays question| lead
  lead -.->|2. critical change| block
  block -.->|3. owner absent| planrev
  planrev -.->|4. adjusts plan| lead
  launch -->|wave end| report
  report -->|all tasks merged| intentpr
  intentpr -->|owner merges to dev| bump
  rel -->|owner starts| bump
  bump -->|after management review| relpr
  relpr -->|merged to main| sync
  sync -->|main synced| publish
  publish -->|publish done| tag
  tag -->|pushes tag| relcli
```

## Reading the graph

- Runs as: the Assistant, gabo-cycle and Wave report run in the main session with skills and no subagent; gabo-pm, gabo-dev-lead, gabo-plan-reviewer and one gabo-coder per task are subagents; the Reviewer script is a separate process, not an agent; tracker, GitHub and CI items are not agents. Only the coders run in parallel; everything else stays in the main session unless a named reason holds (intent 0021).
- The subagents are `gabo-pm`, `gabo-dev-lead`, `gabo-plan-reviewer` and one `gabo-coder` per task. `gabo-cycle` is a skill run by the main session, and the reviewer is a script, not an agent.
- A coder question travels in its outcome to the main session, which relays it (dotted path). Only the task that depends on the answer is BLOCKED.
- Task PRs target the intent branch; only the intent PR goes to `dev`. The release from `dev` to `main` and the tag are the owner's decisions.
- Texts that leave the company (README, release notes) go to management review before merge.
