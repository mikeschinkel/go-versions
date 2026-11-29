# Lessons Learned

A capture log of corrections, newest last. Entries are appended by
`endless lesson write`, which commits this file on the main checkout as it
writes — so recording a lesson never waits on a task landing, and never
dirties a worktree.

## Format

```
### [YYYY-MM-DD] One-line summary
<the lesson — what went wrong, why, and the rule that replaces it>
- **Project**: <project>
```

---

## Entries

### [2026-11-29] Argument order: item being parsed comes first
While discussing the go-versions API for E-2707 (Version struct holding dt.Version plus a Scheme), I wrote Parse(scheme, dt.Version). Mike corrected it: the item to parse always comes first, as Parse(dt.Version, scheme); the only exception is a context.Context, which leads. Applies to parse/constructor signatures I propose in Mike's Go code.
- **Project**: go-versions
