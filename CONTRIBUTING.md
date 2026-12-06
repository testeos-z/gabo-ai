# Contributing to gabo-ai

Every change starts as an intent, is specified and planned, and lands on `dev` through a pull request that the reviewer checks.

## Intent

An intent is one change to gabo-ai. It lives in `docs/product/intents/<NNNN-slug>/` with `intent.md` (the problem and the outcome). The index is `docs/product/intents/README.md`. The owner opens intents; never create an intent folder by hand.

## Spec

`spec.md` in the intent folder holds the numbered requirements `S1` to `Sn`, each with acceptance criteria and its verification. The owner accepts the spec in its section 7 before a plan or any task is written.

## Plan

`plan.md` lists the ordered tasks, each linked to the `S#` it covers, with its test-first note and size. Tasks are tracked as GitHub issues.

## Pull request flow

1. Each task works in its own branch, cut from its intent branch (`<NNNN-slug>`), in its own worktree.
2. Test first: write the failing test, observe it fail, then implement until it passes.
3. Open a pull request into the intent branch with `Refs #<issue>` in its body. Do not use a closing keyword: the task issue closes after its merge.
4. The reviewer runs the checks in `gabo.yaml` and reads the diff. A clean head is merged into the intent branch only.
5. The intent branch lands on `dev` through one pull request, after its tasks are merged.

Commit messages use Conventional Commits.

## Branches

`dev` is the integration branch. Changes reach it only through their intent branch. `main` is the release branch: the owner merges `dev` into `main`, tags the release and publishes. Never push to `main` or `dev` directly, and never force-push a shared branch.
