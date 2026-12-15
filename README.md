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
private. For example, a method that retains a call to another Go method uses:

```ts
/**
 * @go example.org/app/flags#(*Box).Flip
 * @goUses example.org/app/flags#(*Box).read
 */
```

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

Append ` kernel` to the target for a generic kernel ABI. Supply marker
declarations through the selected certification sources (the first example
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
project and leaves no translated body for a selected replacement. No signature
check can prove the algorithms equivalent: compare behavior against Go,
especially before accepting upstream changes. There is no runtime registry.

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
