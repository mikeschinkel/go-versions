# go-versions

Scheme-aware software versions and version constraints for Go, built on
[go-dt](https://github.com/mikeschinkel/go-dt)'s `dt.Version`.

Version ordering differs from one scheme to the next. SemVer orders pre-release
words lexically. PEP 440 puts dev releases before alphas and adds epochs and
post-releases. git has release candidates, dev builds and vendor builds. No
single ordering can be right for all of them, so each scheme here owns its
ordering, and comparing versions of two schemes is an error.

```go
v, err := versions.Parse(dtVersion, versions.Git{})
c, err := versions.ParseConstraint(">=2.45.0, <3.0.0", versions.Git{}, nil)
ok, err := c.Match(v)
```

## Versions

`versions.Version` holds a `dt.Version`, its `Scheme` and the scheme's parsed
detail. Only `Parse(v dt.Version, scheme Scheme)` sets them.
- `String()` returns the text as written.
- `Compare` orders two versions of one scheme.
- `Sort` and `Max` work on a `[]Version` of one scheme and break ties by text,
  so the result is deterministic.
- The zero `Version` has no scheme, and every method that can fail returns
  `ErrZeroVersion` for it.

## Schemes

| Scheme | Name | Order | Pre-release in constraints | Qualifier (vendor build) |
|---|---|---|---|---|
| `versions.Git{}` | `git` | `2.46.0.rc0 < 2.46.0.rc1 < 2.46.0 < 2.46.0.12.gabc1234 < 2.46.1`; `1.8.5 < 1.8.5.6`; rcN numeric | release candidates and dev builds | `.windows.N`, ` (Apple Git-N)` |
| `versions.SemVer{}` | `semver` | SemVer 2.0.0 section 11; build metadata ignored | `-pre` | `+build` |
| `versions.PEP440{}` | `pep440` | pypa packaging's key: epoch, release, pre, post, dev, local | pre-releases and dev releases | `+local` |

Each scheme type's doc comment gives the full rules. A vendor build compares
equal to its release under git and SemVer. PEP 440 orders a local version
after its public version, as PEP 440 specifies.

Add a scheme by implementing `Scheme` and calling `RegisterScheme` from
`init()`.

## Constraints

`ParseConstraint(s, scheme, args)` parses a constraint bound to one scheme.
`Match` rejects a version of any other scheme.

The **default grammar** applies when a constraint has no prefix. It parses
operands under the caller's scheme:

| Form | Meaning |
|---|---|
| `2.52.0` | exactly 2.52.0, including any vendor build of it |
| `>2.0.0`, `>=`, `<`, `<=` | comparison with a complete version |
| `>=2.45.0, <3.0.0` | comma means AND |
| `2.45.1 \|\| 2.46.0` | `\|\|` means OR |
| `2.52.*`, `2.*` | the remaining components are any |
| `2.50.1 (Apple Git-155)` | only that vendor build |
| `2.45.1.windows.*` | vendor builds matching the pattern |

An operand must have at least the scheme's minimum number of release
components: 3 for git and SemVer, and 1 for PEP 440, where 3.8 equals 3.8.0.
The minimum belongs to the scheme, so a constraint's validity depends only on
its scheme and text. A caller needing another minimum wraps the scheme and
overrides `ConstraintRules`. There is no `=`. A qualifier can't be combined
with `>` or `<`.

A pre-release satisfies a constraint only when an operand in the same `||`
alternative names a pre-release of the same release. So `>=2.45.0` excludes
`2.46.0.rc0`, and `>=2.46.0.rc0` includes `2.46.0.rc1`.

A **prefixed constraint**, `<prefix>:<body>`, uses a registered syntax:

| Prefix | Syntax | Scheme |
|---|---|---|
| `git:` | default grammar | git |
| `semver:` | default grammar | SemVer |
| `pep440:` | PEP 440 version specifiers (`~=1.4`, `==1.4.*`, `!=1.4.2`) | PEP 440 |
| `npm:` | node-semver ranges (`^2.52.0`, `~1.2`, `1.x`, `1.2.3 - 2.0.0`) | SemVer |

A prefixed syntax must be bound to the caller's scheme. `vers:` is reserved
for package-url's vers syntax. Add a syntax by implementing `Syntax` (or using
`NewDefaultSyntax`) and calling `RegisterSyntax`.

## Registries

`DefaultSchemeRegistry()` holds the schemes JSON decoding finds by name, and
`DefaultSyntaxRegistry()` holds the prefixed syntaxes. `RegisterScheme` and
`RegisterSyntax` add to them from `init()`. `SetDefaultSchemeRegistry` and
`SetDefaultSyntaxRegistry` replace them, which lets a test install a test
double, and each returns the registry it replaced so it can be restored:

```go
prev := versions.SetDefaultSchemeRegistry(fake)
t.Cleanup(func() { versions.SetDefaultSchemeRegistry(prev) })
```

## JSON

A `Version` marshals to an object that names its scheme, so it reads back with
no other information:

```json
{"scheme":"git","text":"2.50.1 (Apple Git-155)","major":2,"minor":50,"patch":1,
 "detail":{"numbers":[2,50,1],"vendor":" (Apple Git-155)"}}
```

When decoding, `major`, `minor`, `patch` and `detail` are optional, but any
present must agree with `text`. A `Constraint` marshals to
`{"scheme":"git","text":">=2.45.0"}`. There is no text marshalling, because
text alone can't carry the scheme.

## License

MIT
