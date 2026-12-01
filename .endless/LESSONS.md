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

### [2026-12-01] Justify library design options by general use, not the first caller
While planning go-versions E-2707 (scheme-aware Version and constraints), I recommended which scheme an unprefixed constraint uses by pointing at go-binaries, the first caller. Mike asked whether I was optimizing for our pending use cases rather than for general use. For a published library's API choices, weigh options by how they serve any caller; name the first caller's needs as a check on the design, not as the reason for it.
- **Project**: go-versions
