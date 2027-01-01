---
name: gabo-contract-open-page
description: "Trigger: open page contract, open page adapter, reading.place, show a document in a tool, open a page in a tool pane. One operation, open page, that a tool adapter implements."
license: Apache-2.0
metadata:
  author: gabo-ai
  version: "1.0"
---
## Activation Contract

Load when writing the adapter that `reading.place` names in the global user file, or when gabo reads a document in a tool (intent 0049 S16, S19, D9). This contract states WHAT gabo asks of such an adapter: one operation. The adapter states HOW with that tool's own commands. Gabo is not tied to any tool: no tool name is compiled into gabo, and the person names their tool in their own file.

## Hard Rules

- An adapter is one skill folder. Its name is the value of `reading.place` in the global user file; a name that no skill provides is refused, and the person gets the link instead.
- Tool-specific behavior lives only in the adapter text, never in gabo's code. Orca is one example of a tool with an adapter; it is not required, and no other tool is preferred.
- Only the operation below is part of the contract. An adapter that needs more than one operation for a document is not valid for this contract.
- The adapter never approves a document, never writes to the repository, never commits, and never sends the page to another address than the one gabo gives it.
- Credentials never appear in the adapter text. The tool is reached through its own local login; gabo never reads a secret for it.
- With no adapter, or when the tool is not running or cannot open the page, gabo gives the reason and the link (S19). It does not try another tool by itself.

## Operations

### open page

Input: the address of one page that gabo serves on this machine (a random address on this machine, never on the network), and the title of the document. Output: exit 0 when the tool shows the page; otherwise a non-zero exit and one line saying why. The adapter text names the tool's own command that shows an address in a pane or window of that tool, and the values that command needs; it names no other operation.

Orca is one example: an adapter for Orca names Orca's own command for showing an address, and another tool follows the same one operation with its own command. Where the tool has no such command, the adapter says so and gabo gives the link.

## Output Contract

The adapter's result is the exit code and the one line of the operation. Gabo reports the result to the person: when the page opened, say where; when it did not, give the reason and the link.
