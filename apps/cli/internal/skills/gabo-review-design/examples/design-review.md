# Design review fixture

Task: change the Button and Card components to the token rules of DESIGN.md (fixture, not a real repository).

Rule ids that apply: T1, T2, A3

- T1: pass. Evidence: web/src/Button.tsx:12 reads its colour from the token
- T2: fail. Evidence: web/src/Card.tsx:40 hard-codes #333 where T2 requires a token
- A3: pass. Evidence: screenshot kept in a mktemp -d directory, focus ring visible
