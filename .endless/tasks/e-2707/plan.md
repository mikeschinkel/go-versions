# E-2707 plan: scheme-aware Version and Constraint

go-versions' first release. One package, `versions`, at the module root
(`github.com/mikeschinkel/go-versions`).

## Types

**Version** is a struct with unexported fields: the `dt.Version` text, its
`Scheme`, and the scheme's `SchemeDetail` value. Only parsing sets them:
`Parse(v dt.Version, scheme Scheme) (Version, error)`. It offers these accessors:
- `String()`, which returns the text exactly as it was parsed;
- `Scheme()` and `Detail()`;
- `Major()`, `Minor()` and `Patch()`, which are dt.Version's positions;
- `IsZero()`.

It also has `Compare(other) (int, error)` and `Equal(other) bool`. The zero
Version has a nil scheme: every method that can fail returns `ErrZeroVersion`.
Comparing Versions of different schemes returns `ErrSchemeMismatch`. Two
schemes are the same when their `Name()` is the same.

**Compare** returns the scheme's own precedence. Two vendor builds of the same
release compare 0, as do two SemVer versions that differ only in `+build`. A
scheme whose own rules order these, as PEP 440 orders local versions, follows
those rules. `Equal` compares the text and the scheme.

**Sort and Max.** `Sort([]Version) error` and `Max([]Version) (Version, error)`
are package functions over plain slices. They check that every element has the
same scheme first, and break Compare ties by text so the result is
deterministic. A doc comment records that a `Versions` collection type was
considered, why plain-slice functions were chosen, and what would justify adding
a collection type.

**Scheme** is an exported interface. Through it, each scheme:
- names itself;
- parses a dt.Version into its SchemeDetail;
- compares two details;
- gives the default grammar what it needs: its default minimum component count,
  which wildcard spellings it accepts, whether a version is a pre-release (or a
  git dev build), and how a qualifier (vendor mark) matches.

The built-in schemes are zero-size struct types, `versions.Git{}`,
`versions.SemVer{}` and `versions.PEP440{}`, so that a generic `Typed[S]` layer
can be added later. Each scheme lives in its own file with its own tests.

**Registries** follow ED-1671. Each is a registry type with `New…`, a default
registry that init() fills, and a package-level `Register…` that writes into the
default. `Register` only records; `Validate` reports duplicates and malformed
names.
- `SchemeRegistry` and `DefaultSchemeRegistry()` hold schemes by name.
- `SyntaxRegistry` and `DefaultSyntaxRegistry()` hold prefixed constraint
  syntaxes by letters-only prefix. Each syntax is bound to one scheme.

The prefix `vers` is documented as reserved for package-url's vers syntax.

**Constraint** comes from `ParseConstraint(s string, scheme Scheme, args *ConstraintArgs) (Constraint, error)`.
`ConstraintArgs` holds the minimum component count (0 means the scheme's default)
and both registries (nil means the defaults). A Constraint offers:
- `String()`, which returns `s` exactly;
- `Scheme()`;
- `Match(v Version) (bool, error)`, which errors on a zero Version or a Version
  of another scheme.

The zero Constraint errors from `Match`.

## Constraint syntaxes

A constraint without a prefix uses the **default grammar** (ED-1679), under the
scheme the caller passes:
- A bare complete version means exactly that version. There is no `=`.
- `>`, `>=`, `<` and `<=` take a complete version.
- A comma means AND, and `||` means OR.
- A trailing wildcard covers the remaining components. The scheme decides which
  spellings it accepts; git, SemVer and PEP 440 accept only `*`.
- An operand with fewer components than the minimum is rejected, never padded.
  The minimum is the scheme's default (git 3, SemVer 3, PEP 440 1) unless
  `ConstraintArgs` overrides it.

Vendor builds (Q2 option D):
- An unqualified exact operand matches any vendor build of that release.
- A qualified operand matches only that qualifier.
- A qualifier ending in `*` matches by pattern.
- A qualifier with `>` or `<` is an error.

Pre-releases (Q3 option B): a pre-release satisfies a constraint only when an
operand in the same `||` alternative names a pre-release of the same
major.minor.patch. A git dev build follows the same rule.

A prefixed constraint (`<letters>:<body>`) is parsed by the registered syntax.
Its scheme must be the one the caller passed, or parsing fails with
`ErrSchemeMismatch`. An unknown prefix fails with `ErrUnknownSyntax`. Four
syntaxes ship:

| Prefix | Syntax | Scheme |
|---|---|---|
| `git:` | default grammar | git |
| `semver:` | default grammar | SemVer |
| `pep440:` | PEP 440 version specifiers | PEP 440 |
| `npm:` | node-semver ranges | SemVer |

- **PEP 440 specifiers:** `~=`, `==`, `!=`, `<`, `<=`, `>`, `>=`, `===`,
  `==X.*` and `!=X.*`, with comma meaning AND. Pre-releases are excluded unless a
  clause names one. A public version specifier matches any local version.
- **node-semver ranges:** `^`, `~`, `x`/`X`/`*`, hyphen ranges, partial
  versions, `=`, space meaning AND, and `||`. Pre-releases follow npm's rule.

## Schemes

- **git** orders `2.46.0.rc0 < 2.46.0.rc1 < 2.46.0 < 2.46.0.12.gabc1234 < 2.46.1`.
  - `.rcN` and `-rcN` are pre-releases, compared by number.
  - A dev build (`.N.gHASH`, optional `.dirty`) sorts after its base, by N;
    the hash and `.dirty` don't affect order.
  - `.windows.N` and ` (Apple Git-N)` are vendor builds of the release.
  - A fourth number (`1.8.5.6`) is a release number, and missing trailing
    numbers order as zero.
- **SemVer 2.0.0** follows §11 precedence. It needs exactly three numbers with
  no leading zeros and allows an optional leading `v`. Build metadata never
  affects precedence. Numeric pre-release identifiers are compared as digit
  strings, by length first.
- **PEP 440** accepts every form pypa normalises and orders by pypa's `cmpkey`:
  epoch, release with trailing zeros dropped, pre, post, dev, local.
  Post-releases are releases.

The doc comment of each scheme's type documents its ordering, and the README
summarises it. Tests check each scheme against its own rules: SemVer's §11
sequence, pypa's ordering cases, the git sequence above, and the MIT vers-spec
vectors where they cover npm or pypi. They also check that Compare is
transitive and consistent over each scheme's vector set.

## JSON

- **Version** marshals to
  `{"scheme","text","major","minor","patch","detail":{…}}`. The scheme defines
  the shape of `detail`.
  - `UnmarshalJSON` finds the scheme by name in `DefaultSchemeRegistry` and
    parses `text`.
  - `major`, `minor`, `patch` and `detail` are optional on input, but any that
    are present must agree with `text`.
  - A zero Version marshals to `null`, and `null` decodes to a zero Version.
- **Constraint** marshals to `{"scheme","text"}` and decodes through both
  default registries.

There are no `MarshalText` and `UnmarshalText` methods.

## Repo

- `go.mod` says `go 1.27.0` and requires a published go-dt that includes E-2708.
  Until that release exists, local builds use `go.work`.
- Tests live in a `test/` module, which may `replace ../`.
- doterr comes in as a synced copy of `doterr.go`. The package's sentinels are
  in `errors.go`.
- The repo also gets:
  - a justfile, with `test`, `lint`, `vet`, `tidy` and `work`;
  - CI `test.yml` and `release.yml` modelled on go-dt's, with Go 1.27, no
    `GOEXPERIMENT`, and release notes that exclude `.endless`;
  - golangci-lint v2.15.0, with the module linting clean;
  - `/bin/` gitignored, an MIT `LICENSE`, a README, and `AGENTS.md` imported
    from `CLAUDE.md`.
