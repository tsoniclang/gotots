# GoToTS

GoToTS is a general Go-to-TypeScript compiler.

The project uses one direct architecture:

```text
Go AST + go/types
        |
        v
context-aware construct handlers
        |
        v
exact TS-Go AST
        |
        v
strict ESM TypeScript
```

There is no custom semantic IR, planning IR, lowering IR, or text emitter.
The governing contract is [`docs/spec/`](docs/spec/README.md).

## Compiler and project boundaries

GoToTS translates the selected Go program. The pinned TS-Go tools supply
the output syntax, printer and TypeScript checks; compiling those tools as
input grants their Go packages no privileges. The optional Go ABI plugin
describes source layouts to consumers, not rules for a particular input.

General optimizations must preserve the selected language contract for
every input. A profile is not permission to reorder effects. For example,
`Pair{Right: next(), Left: next()}` must call `next` for `Right` first,
even when the constructor takes `Left` first. Project-specific algorithms
and assumptions belong in explicitly selected project implementations,
not in checks for a package name, identifier or observed usage pattern.
An optimized implementation must preserve observable behavior across
callers, including aliases shared with any individually replaced routines.

## Replace Go functions in TypeScript

Set `implementations.root` to a dedicated directory, for example
`"implementations": {"root": "implementations", "certificationSources": ["core.d.ts"]}`.
For `func Flip(value bool) bool` in package `example.org/app/flags`, add
`implementations/flags.ts`:

```ts
/** @go example.org/app/flags#Flip */
export function fastFlip(value: boolean): boolean {
  return !value;
}
```

Write as many replacements as needed. Each module selects one Go package.
Use the exact import path, not a package alias, and the declared receiver:
`example.org/app/flags#Box.Flip` for a value receiver or
`example.org/app/flags#(*Box).Flip` for a pointer receiver. The receiver
is the first parameter. The TypeScript export name can differ. Keep helpers
private. Write normal TypeScript imports for the generated values you use.
GoToTS follows the replacement, including calls and references through private
helpers. For example, the import of `invert` here retains just that binding
and its dependencies, even if the old Go function never mentioned it:

```ts
import { invert as change } from "../modules/example.org/app/flags/b.js";

function normalize(value: boolean): boolean { return change(value); }

/** @go example.org/app/flags#Flip */
export function fastFlip(value: boolean): boolean { return normalize(value); }
```

You can also call a different replacement by its TypeScript name in the
same module or import it from another implementation module. Unused private
helpers and their otherwise unused imports are left out. An explicit
replacement still has to match a live Go binding.

To replace **all function and method bodies in a Go file**, put one
`@goFile` on the first export instead. For a file containing two functions:

```ts
/** @goFile example.org/app/flags#logic.go */
export function Flip(value: boolean): boolean { return !value; }
export function Keep(value: boolean): boolean { return value; }
```

The selector uses the exact selected package and filename, not a filesystem
glob. Same-name exports identify package functions; use an explicit `@go`
for methods, renamed functions and kernels. Include private Go functions
too. A new or moved body fails the check instead of silently mixing in Go
code. Use individual selectors if not all bodies are emitted in this build.
Types, constants, globals and initialization stay in the generated package;
to change their ownership, use a certified package implementation.
An instance method receives a copy of its Go value receiver; pointer methods
receive the original pointer. Recovery-aware deferred entries are not
replaceable and fail explicitly.

Generic replacements without compiler-supplied operations need no extra tag.
For a kernel, name only the operations the implementation uses:
`@go example.org/app/flags#(*Pool).New kernel zero:T` supplies a
`() => T` factory after the receiver. `binary_add:T` supplies Go addition
for the type parameter; `map_construct:s.entries` builds the exact generic
map of receiver field `s.entries` given its zero element. A map parameter
can also be named directly. Use the actual Go parameter names. Capabilities
follow the ordinary kernel ABI order before source arguments.

Supply marker declarations through the selected certification sources (the first example
requires `bool` from `@tsonic/core/types.js`). Each module may have an
adjacent `<stem>.d.ts` and, only for a reviewed non-exact claim, an
explicit `<stem>.envelope.json`. No package contract lives in this directory.

```sh
gotots implementations update
gotots implementations check
gotots build
```

Review the generated `implementations.lock.json` in the root and commit it
with your sources. Check reports changes without writing. Neither check nor
build updates the lock. Build still verifies the full ABI in the actual staged
project. Selected Go bodies are checked as Go but never translated. Their
source-facing bindings reference the authored functions directly, without a
forwarder. No signature check can prove the algorithms equivalent: compare behavior against Go,
especially before accepting upstream changes. There is no runtime registry.

A replacement does not keep the original body's calls alive. For example,
if `Flip` in `a.go` was the only caller of `invert` in `b.go`, replacing
`Flip` with `!value` removes that call and anything used only by `invert`.
If nothing else requires `b.go`, there is no `b.ts` or import of it.
Independent roots, other callers, signature
types and Go package initialization still apply.

Implementation advances capability by capability from focused failing
construct tests. Each accepted case builds typed TS-Go AST, passes strict
TypeScript checks, and proves behavior before neighboring cases are admitted.

Use the same Go toolchain to build and run GoToTS and its TypeScript tool.
The provider contracts select the Linux/amd64 Go 1.28 development build at
`golang/go` revision `8b66a5f5102d116d51deb9fcf0619e908ec192ac`.
The compiler tool is pinned by `go.mod`. For the independent protocol tests
set `GOTOTS_TYPESCRIPT_ROOT` to a clean checkout of the Microsoft TypeScript
revision in `schema/tsgo/manifest.json`, containing `tools/scripts/tsc` and
`packages/typescript`. These inputs live outside the nested Go module and
are only needed for verification. Run `go generate ./internal/target/tsgo`
to reproduce bindings from the vendored schema. Build and check the providers
before the compiler tests. The reflection differential suite can take longer
than Go's default per-package timeout.

```sh
npm --prefix gostdlib ci
npm --prefix gostdlib run check
npm --prefix externals run check
go build ./...
go vet ./...
go test -count=1 -timeout=120m ./...
```
