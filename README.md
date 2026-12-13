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
