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

## Replace one Go function in TypeScript

Keep the Go declaration and callers. For `func Flip(value bool) bool`, write
`implementations/flip.ts` in the project containing `gotots.json`:

```ts
export function Flip(value: boolean): boolean {
  return !value;
}
```

Run `gotots override Flip implementations/flip.ts`. This writes
`implementations/flip.json` with the selected Go identity, signature, body
digest, source snapshot and profiles. It never overwrites a file. Review the
equivalence claim, add the JSON path to `implementations.callables`, and
run `gotots build`. Keep the project's shared marker declarations in
`implementations.certificationSources` (this example needs the declaration
of `bool` from `@tsonic/core/types.js`). For a one-off build in a new project:

```sh
gotots build --callable-implementation implementations/flip.json \
  --implementation-certification-source core.d.ts
```

For a pointer receiver use `Box.Flip`; the receiver is the first parameter.
Use `Box.Flip=fastFlip` to rename the TypeScript export, `--from example.org/lib`
for an imported Go package, and one `--uses Box.read` per retained source
dependency. Use `--kernel` only for a generic kernel with its complete ABI.
The generated declaration shows the required types. Keep helper functions
private. The normal build checks the authored module and exact signature;
it does not prove the algorithm equivalent. Check observable results against
Go. If selected Go source changes, review it before regenerating the contract.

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
