# Reading a planning document (intent 0049 S16 to S19, D8 to D10)

Load this file when the person asks to read, open or approve an intent, spec, plan or proof document, or when a planning record says one is ready to read. Load it before the first `gabo read` of the session. The program `gabo read` serves the page and keeps the exact version; this file says what you do around it. Run `gabo read --help` for the flags.

## The two answers

- Read `reading.languages` and `reading.place` in the global user file, never in `gabo.yaml`.
- If an answer is missing, ask both questions in one message, at setup, or at the first document, with no value chosen in advance. Write the answers through `gabo-config-writer`, then run `gabo check`. When both answers are saved, no question is asked.
- The places are `browser` (the person's own browser), a tool they use (the skill name of an `open page` adapter, see `gabo-contract-open-page`), `link` (the link only, no page) or `chat` (the document in the chat).
- Each person keeps their own answers and can change either one at any time. Use the new answer for the next document.

## Opening a document

The documents are `intent.md`, `spec.md`, `plan.md` and `proof.md` of an intent folder. One call opens one document; any other file is refused.

1. Read the file the person means. That text is the exact version you will show.
2. For the places `browser`, `link` and an adapter, translate it into each language in `reading.languages` that is not the language of the original (see Translations).
3. Run `gabo read <document>`, with one `--translation <language>=<file>` for each accepted translation, in the background. The command serves the page until it is closed, so it does not return. Read the `link:` line from its output. Read its `note:` lines too: they say why a place failed or why a language is not offered, and you pass that reason to the person. It keeps running until it is closed with `--close` (step 5). If the output has no `link:` line, the command gave the document for the chat instead (a remote or cloud session): show that output in the chat; do not open the document again for it. The approval and the close below still apply.
4. Use the place:
   - `browser`: the program opens the page itself. Print the link. Never call a tool for it.
   - an adapter name: run that skill's `open page` operation with the address that `gabo read` printed, and the title from the document's first heading, then print the link too.
   - `link`: print the link only.
   - `chat`: run `gabo read <document> --chat` instead of step 3, and show the document in the chat, with the version it keeps.
5. When the person is done, or the page has closed, run `gabo read <document> --close`. Then delete the `mktemp -d` directory of your translations: the program deletes its own copies, not your drafts.

A page holds one document. To read another, open it with its own call.

## When the place does not work

- If the place fails (the adapter exits non-zero, or the browser does not open), give the person the reason and the link. The assistant does not try another tool by itself.
- If the person cannot reach the link, as in a remote or cloud session or with no browser, show the document and its question in the chat: `gabo read <document> --chat`. The page is never opened to the network to solve it.
- Keep the reason to one line. Do not try to repair the tool.

## Translations

- Write each translation yourself from the open version of the file. Translate the text of headings and cells, and keep the number, level and order of headings and rows. Ids, code, numbers and quotes are not translated.
- Write translations only in a `mktemp -d` directory. They are never in the repository. The program keeps the accepted copies outside the repository, and they are deleted when the page closes.
- The program checks the structure against the original. A translation that lacks, adds or reorders a heading, row or id, or that changes a code block, number or quote, is refused: its language is not offered, and the page gives the reason. Tell the person which language was left out and why.
- The chat place takes no translation: `--chat` refuses `--translation`, so the chat shows the original only.
- Every translation says that the original decides. If the person asks about a difference in meaning, send them to the original.

## Approval

- Write an approval only with `gabo read <document> --approve`, and only after an explicit yes. The page button is the other route.
- One rule, with one reading: gabo approves a document only when the person says yes to approving that document, in this conversation, while the document is open. An explicit yes says that the person accepts this exact document, for example "yes, I accept this spec".
- Any other answer is not an approval: a question, silence, "looks nice", a yes to something else, a yes given before the document opened or after it closed, and any unclear answer. After an unclear answer, write nothing: the assistant asks again once with the same question. If it is still unclear, the document keeps waiting.
- An agent never approves for the person. Do not run `--approve` on your own judgment, from a planning record, or because a return says the document is accepted.
- A plan is approved together with its proof document. Open both first, at the versions the person reads; the row goes into the plan's Acceptance record, and the proof document keeps its own status.
- An intent and a spec already accepted have no approval. A spec with the status `Draft (partly accepted: <what is left>)` is approved in the chat, for what is left.
- If the file changed after it was opened, `--approve` is refused and nothing is written. Say so and offer to open the document again.
- An approval commits, pushes and merges nothing. Record the channel the program reports: `page` or `chat`.

## Owner absent

- When the owner is absent (no person is in the session to answer, as in an unattended wave run), open nothing: no page, no `--chat`, no tool call and no `--approve`. Nothing opens, and the document waits: the assistant says in the chat and in the close summary that it waits.
- A page that nobody closes ends by itself after 12 hours, and nothing is approved. A document that still waits still waits.