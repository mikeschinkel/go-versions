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

### [2026-12-01] Cite a decision only within the case it was made for
While implementing go-versions E-2707, I said ED-1671 (go-cliutil's command registry: a registry type, a default filled from init(), and no setter) ruled out a Set*Registry function for replacing go-versions' default scheme and syntax registries in tests. Mike pointed out that ED-1671 was made for a similar but different case in go-cliutil E-2544, and that it probably shouldn't have been an architectural decision at all, because it is too specific to that task. Before citing a decision as a constraint, check that it was made for the case at hand. Don't stretch it to a neighbouring design, and when the fit is unclear, ask.
- **Project**: go-versions

### [2026-12-02] Don't ask before a plan edit just because it clears approval
While preparing the go-versions v0.1.0 release (E-2719), I asked Mike whether to reword plan item P4 (check the tag without the module proxy), pointing out that the edit would clear the item's approval. He had already asked for the change. He said: 'YES, change it. Asking me because it clears approval just wastes time.' When Mike has asked for a plan change, make it. Losing approval is not a reason to ask him again; he re-approves on his own.
- **Project**: go-versions
