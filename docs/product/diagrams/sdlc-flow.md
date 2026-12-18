# Per-change SDLC flow

Each change is one intent. The tracker is the global view. This chart is the simplified flow: four lanes, from the owner idea to the release.

```mermaid
flowchart TD
  subgraph owner["Owner (person)"]
    idea(["Idea"])
    accept{{"Accepts spec"}}
    merges["Merges and releases"]
  end

  subgraph main["Main session (skills)"]
    assistant["Assistant: single contact, wave report"]
  end

  subgraph sub["Subagents"]
    planrev["Plan reviewer: fresh context, owner absent"]
    directiva["Directiva: gabo-pm, gabo-dev-lead"]
    workers["Workers x N: profile per task: built-in or custom; 1 per task, PR"]
  end

  subgraph ci["Script, GitHub and CI"]
    reviewer["Reviewer script: checks, code read"]
    intent["Intent branch: clean PRs merge into dev"]
    release["Release: npm packages, signed CLI"]
  end

  idea -->|idea| assistant
  assistant -->|new change| directiva
  directiva -->|spec.md| accept
  accept -->|plan, tasks| directiva
  assistant -->|wave: launches tasks| workers
  assistant -.->|critical question| planrev
  workers -->|opens PR| reviewer
  reviewer -.->|fix round, max 4| workers
  reviewer -->|clean merge| intent
  intent -->|intent PR| merges
  merges -->|release| release
```

## Reading the graph

- Each worker is gabo-worker-<profile>, one per task; built-in profiles are coder, docs, design and math, and the assistant can propose a custom profile, which the owner approves before it is built (gabo-workers skill).
- Runs as: the Assistant runs in the main session with skills and no subagent. Directiva (gabo-pm, gabo-dev-lead), the Plan reviewer and the Workers are subagents. The Reviewer script is a separate process, not an agent. Tracker, GitHub and CI items are not agents.
- Only the workers run in parallel; everything else stays in the main session unless a named reason holds (intent 0021).
- Management reviews texts that leave the company before merge. Human-only paths merge only with the owner.
