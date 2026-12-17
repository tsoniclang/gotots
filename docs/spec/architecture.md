# Architecture

## Design Rule

GoToTS is a direct, context-aware Go-to-canonical-TypeScript compiler:

```text
selected Go packages
    -> one Go AST and one coherent go/types graph
    -> one owner-directed emission walk
    -> typed values of the pinned TS-Go external AST protocol
    -> pinned TS-Go decoder, factory, and printer
    -> canonical strict ESM Tsonic-flavored TypeScript
```

The Go AST and `go/types` graph are the only source-semantic model. Typed
TS-Go protocol values under construction are the only target model. There is
no source inventory, semantic IR, operation IR, call graph, lowering plan,
handwritten TypeScript AST, text emitter, or post-print rewrite.

Canonical output is consumed through a separate exact target boundary:

```text
immutable canonical text
    -> TSTS checking, TS-Go-contract AST, and finalized facts on exact nodes
    -> target-owned transformation of that same TS-Go-contract AST
    -> stable printer boundary and target runtime
```

The target boundary is not a second Go semantic model. TSTS selects marker
facts by canonical declaration identity. Targets consume those facts and must
not recognize marker spelling, scan source text, join source ranges, reparse,
reread files, or re-enter the checker. The first TypeScript target transforms
the checked TS-Go-contract AST directly. Bootstrap printing uses the pinned
TS-Go decoder/factory/printer through a framed adapter; a later TSTS-native
printer may replace that adapter without changing target semantics.

Handlers may inspect the current Go node, its ancestors, the selected package
graph, and existing checker evidence. They may create typed TS-Go AST nodes and
closed root requests. They must not copy source meaning into a second model or
rerun the checker.

## Authoritative Owners

| Truth | Sole owner |
|---|---|
| selected source files and package classes | selected toolchain plus `go/packages` metadata |
| `//go:embed` patterns, selected files, and exact payload bytes | selected toolchain plus loader-owned immutable evidence joined to the declaration's `go/types.Var` |
| Go syntax and validity | selected toolchain parser and type checker |
| bindings, types, constants, instances, selections, signatures | the one selected `go/types` graph |
| construct meaning in context | the semantic handler selected by the parent-owned child role |
| Go callable value/type-parameter shape | selected `go/types.Signature` and declaration |
| target representation of a Go type | one representation owner keyed by canonical Go type identity |
| zero, copy, equality, hash, conversion, and arithmetic | the corresponding value-family owner |
| source-owned struct construction and field spelling | named-struct declaration assembly plus the canonical struct-field naming owner |
| target declaration and later revisions | one declaration assembly keyed by exact Go identity |
| imports, placement, sealing, and printing | root emitter |
| callable ABI and execution | the callable owner, with one direct synchronous contract |
| selected source-program snapshot | `internal/load`, derived once from selected source, module, file-version, non-Go/embed, and build-profile evidence |
| project-selected source-callable body | certified callable-implementation contract exact-joined to the load-owned source snapshot, canonical Go declaration, and generated target callable |
| panic carrier and deferred recovery entry | `runtime/panic.ts` plus the callable's private deferred entry |
| provider boundary meaning of selected Go types | `internal/contracts/gostdlib/sourcecontract` |
| immutable provider certificate documents | `internal/contracts/gostdlib` |
| provider implementation | certified `@gotots/gostdlib` export |
| selected environment object, closed use demand, and sole implementation route | root environment owner and settled environment builders |
| final settled environment-use evidence | the root's immutable post-fixed-point obligation projection |
| provider implementation disposition and private dependency closure | provider certification over the strict checked provider project |
| provider/generated conversion | generated static facade for the selected Go callable or type |
| target AST shape and ordering | pinned TS-Go schema and generated protocol bindings |
| target-neutral marker identity and fact meaning | shared Tsonic/TSTS contract |
| exact checked source snapshot, AST node, and marker fact | finalized TSTS source program |
| executable representation, target AST transformation, and target runtime | selected target |
| bootstrap TypeScript printing | pinned TS-Go printer adapter |

One fact may have many references but one producer. A second workaround in the
same semantic class reopens its owner.

Source-owned named and anonymous structs have one ordinary public constructor
whose parameters use canonical source-field names in declaration order.
Both profiles preserve source evaluation order when placing arguments.
The direct profile can leave an ordered suffix inline; it cannot reverse
calls, receiver updates or prerequisite statements. When exact demand selects
canonical storage, source construction
uses the class's public `$fromStorage` operation with the one already-required
named storage object, including `{}` for an empty struct; it never reaches
through a constructor whose implementation may be private.

When a nonempty record has exactly its storage fields as its whole
instance surface, the storage object **is** the logical value. For example,
`type Counter struct { Count int32 }` needs no wrapper to read through a
pointer. Both typed storage projections return their input; declared fields
require no JavaScript accessors. A fresh construction or Go value copy still
creates fresh storage. Distinct named records remain incompatible through an
erased private brand; the storage shape itself is deliberately assignable.
Eligibility is decided from the complete original declaration. Check embedded
and other by-value record fields by the same rule, sharing the decision for
repeated types. A pointer field is a leaf, not permission to follow the
pointee. An identity projection inside another record needs no conversion.
Use the ordinary field path for identity storage, including reads, writes,
and addresses. For example, an embedded direct record's promoted scalar is
`pair.Left.Count`, without any storage calls. Addressing an enclosing
prefix still registers the original parent before returning the address.
Demand for an associated storage type does not itself add instance state:
the two identity cases below use the logical type. A parameter in a slice,
pointer or ordinary map does not change that field's representation:
`type Page[T any] struct { Data []T; Next *Page[T] }` needs no view. Decide
this once for the open layout, including by-value children. In contrast,
`struct { Value T }` requires a projection even when one use supplies
`int32`: the same declaration must work for storage-changing arguments.
Opaque layouts, extra instance contracts, blank slots and actual nonidentity
fields preclude a direct view. A source record's methods
are static operations and do not add instance state. External provider and
physical memory contracts remain independent. Do not infer eligibility from
printed shape, cache per-address wrappers or suppress an actual conversion.

For an ordinary address of a stored named record with this exact
identity layout, the storage location is the logical location. For example,
`&pair.Left` with `Left Counter` returns the field address, not a projection
calling two identity functions. This includes the forward address of an
embedded prefix: registration still precedes returning the original address.
For a nonidentity record keep the bidirectional view. This decision does not
change raw-memory layout or the semantics of conversion between Go types.

Zero, copy,
equality, hash, conversion, storage, and assignment members are reconstructed
only when an exact use demands that member. Positional `$make` is not a general
struct-construction route; it is permitted only as the exact callable facet of
a selected certified provider boundary.

Canonical-storage demand is selected by the declaration-requirement owner,
not by encounter order. Every source construction subscribes to the
construction surface. If a later address, generic, interface, or representation
use changes that surface, the artifact scheduler reconstructs every subscribed
construction and the emitter reads the already-applied storage selection from
the one requirement ledger. For example, in `value := Record{Value: 4};
pointer := &value`, the first emission may request an ordinary `new Record(4)`;
after addressability selects canonical storage, both the class and `value`'s
owning function are transactionally rebuilt to `Record.$fromStorage({ Value:
4 })`.
No encounter-order flag or second representation registry is retained.

Local named record bindings carry their Go type independently of the
construction surface. A zero field does not narrow a writable pointer to
`undefined` when an identity projection disappears. Both forms of aggregate
append bind the original receiver with the runtime slice type of the selected
storage element. The loop-carried result must not determine its own input type
through a write back to the same field. These are erased type annotations, not
extra copies or surviving identity calls.

## Source Selection

Every compilation records an immutable Go build profile:

- selected Go executable and toolchain fingerprint;
- `GOOS`, `GOARCH`, and `CGO_ENABLED`;
- sorted build tags and explicit build flags;
- module/workspace roots and overlays.

### Exact Tool Authority

The project configuration is the sole selector for both compiler tools.
`tools.go` selects an optional Go executable, `tools.tsgo` selects an optional
TS-Go executable, and `tools.cache` selects the project-owned `.temp/cache`
root used to seal executables, snapshot `GOROOT`, and hold subprocess scratch. The corresponding
CLI overrides are `--go`, `--tsgo`, and `--tool-cache`. An omitted Go selection
means the ordinary `go` found for the invocation; an omitted TS-Go selection
means the pinned tool resolved by that exact selected Go executable in the
configured distribution module. Selection happens once before loading.

Resolved operational evidence keeps the selected executable paths, sealed
`GOROOT`, and cache path so users can inspect what ran. Semantic project
evidence contains no machine path. Its Go identity consists of the selected
`GOVERSION`, sealed executable digest, and digest of the complete selected
`GOROOT` contract. Symlinks in that root are admitted only when they resolve
inside the root and are fingerprinted by normalized root-relative target, so
relocating the same root does not change identity. The contract includes the
actual compile/link tools, standard-library source/export inputs, and all
other root assets that selected Go commands may consume.

`ResolveGo` verifies the selected source executable immediately before and
after identity discovery, inventories the complete reported root, and copies
that exact normalized manifest into a content-addressed root under
`tools.cache`. File bytes, executable modes, empty directories, and normalized
in-root symlink targets are part of the manifest; escaping links, special
members, copy drift, and candidate drift fail before publication. An existing
digest root is reopened only after its manifest and every member exact-join.
After resolution, commands execute only the sealed executable with `GOROOT`
pointing at the sealed snapshot; the mutable source root is neither retained
nor read.

Per-command verification hashes the sealed executable and checks the sealed
root's opaque handle and small seal document. It never walks or hashes the
complete root. One complete snapshot verification runs after all compilation
subprocesses and before the staged output transaction is published. Thus root
integrity and command cost are simultaneous requirements rather than a choice
between exactness and repeated whole-toolchain I/O.

The selected Go's reported `GOVERSION`, `GOROOT`, default `GOOS`, and default
`GOARCH` create the build profile. Because GoToTS directly uses the
`go/ast` and `go/types` implementation compiled into its executable, admission
requires that executable's frontend version to equal the selected
`GOVERSION`; selecting a different command cannot replace the in-process Go
frontend. Runtime defaults never substitute for the selected tool's reported
profile. Selected commands receive only the sealed Go directory on `PATH`,
the selected `GOROOT`, and scratch variables rooted in `tools.cache`.
`GOTOOLCHAIN` is local and `GOENV` is disabled. A cgo profile fails before
loading until an exact external-tool contract is explicitly selected; ambient
C compilers and host `PATH` are never inherited.

`GOVERSION` is an exact Go toolchain version, not a build tag. The selected
tool, build profile and provider manifests use Go's `go/version` grammar.
The complete value must be printable UTF-8 without surrounding whitespace;
control characters, including the identity separator, are invalid. An
official development build such as `go1.28-devel_8b66a5f5 Fri Dec 11 16:23:03 2026 -0800`
keeps its entire suffix in equality, snapshot and provider keys. Only the
packages driver's language-level field uses the minor version. A matching
language level never authorizes a different frontend.

A standard library certificate covers exactly its resolved Go toolchain.
The schema's minimum and maximum endpoints must both equal that version,
including its development suffix. They are outputs of certification, never
additional configuration. For example, checking go1.28 source cannot issue
a certificate claiming a go1.26.4 range.

Project inspection creates a snapshot for the exact configuration and uses
the returned numeric project handle, not the logical project name. An AST
location is a node index within one source-file ID. A declaration response
also carries its kind and path; both the file ID and the indexed kind must
agree with the official source before dereference. For example, two parses
of the same path with the same declaration index are not interchangeable.
Symbol requests carry the checker's original file or snapshot owner. A
signature's compact parameter identities are joined to its full parameter
symbols in declaration order before querying their types, including rest
parameters. Neither source text nor a reconstructed path supplies identity.

`go/packages` runs through one exact self-driver using that same selection,
profile, build flags, tests setting, and overlay bytes. The public driver JSON
schema omits `Dir`, `Module`, and `ForTest`; the driver therefore writes those
facts from the same loaded graph to one request-scoped cache evidence file.
The consumer exact-joins roots, package identities, files, and import edges
before attaching the omitted fields. It never launches a non-overlay metadata
query or constructs a second package universe.

The TS-Go identity binds its sealed executable digest, selected-Go identity,
build Go version, and one of exactly two pinned forms: the pinned module
version and checksum, or a clean source build with the pinned module path,
exact VCS revision, `vcs.modified=false`, and no replacement. A development
binary without that exact VCS evidence is foreign. AST printing, provider
certification, source-implementation certification, and strict TypeScript
compilation all consume the same resolved TS-Go object; none resolves a tool
again.

The pinned compiler command is Microsoft's `tsc/cmd/tsc` in the
`github.com/microsoft/TypeScript/tsc` module. Its monorepo revision also
owns the external AST schema and reference encoder, which are outside
the Go module. The schema manifest binds the exact upstream input bytes.
Protocol 10 uses the official header, child slots and extended records.
An emitted detached source file has no server-assigned lease, binder
data or content mapper. Its text is also its original text.

Ambient shell values do not silently change selection. The loader uses
toolchain metadata, not import-path spelling, to distinguish:

- workspace and source-available dependency packages, which are translated
  unless an exact certified package implementation is selected;
- standard-library packages, whose declarations come from the selected
  `GOROOT`. A package owned as portable source is translated there, including
  its initialization and internal imports. Environment contracts supply the
  remaining standard-library behavior;
- toolchain/language pseudo-packages, which have explicit compiler ownership;
- true native, cgo, platform, or unavailable boundaries, which receive exact
  obligations or typed unsupported diagnostics.

The environment contract assigns implementation ownership once per standard
package, before discovery of individual object uses. The portable JSON token
and v2 packages, their JSON-internal support packages, flag, strconv,
internal/strconv, internal/stringslite and sort are source-owned. Select their
bodies through imports of selected source, not through private imports of a
provider implementation. Transitive contract declarations remain available
for signature identity. A source package reached both ways is selected once
as source and never as an environment contract. Flag registration
retains caller locations through later parses and shallow copies. Numeric
errors have their declared Go pointer type and mutable fields; error
sentinels use the package's own initialization. Assembly byte search is an
environment operation, not a reason to reimplement its callers.
They must be the selected toolchain's real packages, not a module with similar
spelling. They share the caller's checked graph, source seal, ordinary demand
selection, state and initialization. Their output owner is
`toolchain/<toolchain-key>/<import-path>` under the same modules and packages
roots; no fabricated module version or host filesystem path participates.
The standard provider cannot certify a second implementation of a source-owned
package. A missing provider binding never changes ownership.

A load fails on parse/type errors, inconsistent package identity, an
unavailable selected file, or build-profile drift.

The loader requests the selected toolchain's embed patterns and files, joins
each parsed `//go:embed` directive to its exact package variable identity, and
reads each selected payload once. Emission consumes that immutable evidence;
it never rescans source text, expands patterns independently at emission time,
or reads payloads from the host at runtime. Ordinary patterns exclude hidden
and underscore-prefixed files while `all:` patterns include them, including
when both forms overlap in one package.

## Owner-Directed Dispatch

The root has category dispatchers for declarations, statements, expressions,
types, and parent-owned syntax. A dispatcher selects one handler and never
recursively walks the node.

Each handler owns a closed child contract:

```text
parent node
    -> child field
    -> semantic role
    -> dispatch category
    -> order
    -> expected result shape and legal placement
```

The parent consumes inseparable syntax itself and delegates each independently
meaningful child exactly once. For example, a call owner decides which child is
the callee, which are ordinary arguments, whether the last argument is
variadic expansion, and the expected parameter type of each argument. An
identifier child never scans upward to rediscover that role.

The selected Go parser/checker rejects grammatically or semantically illegal
children. Production does not duplicate the Go grammar. Verification derives
the selected toolchain's AST fields and forms and exact-joins them to handlers
and parent-owned dispositions.

## Project Structure

The directory tree grows by semantic ownership, not by a flat file per syntax
node:

```text
cmd/gotots/                         CLI only
internal/load/                      selected toolchain/package graph
internal/contracts/gostdlib/        immutable provider certificate documents
  sourcecontract/                   selected-Go-type boundary interpretation
  certify/                          Go/provider exact joins and generation
internal/emit/
  root/                             orchestration, placement, convergence
  declaration/
    function/
    variable/
    constant/
    type/
  expression/
    call/
    selector/
    index/
    operator/
    literal/
  statement/
    assignment/
    branch/
    loop/
    range/
    defer/
    select/
  type/
    basic/
    defined/
    aggregate/
    signature/
    interface/
  value/
    zero/
    copy/
    equality/
    conversion/
  provider/
    contract/
    facade/
    obligation/
  runtime/
    panic/
    pointer/
    map/
    channel/
internal/target/tsgo/               generated protocol bindings/encoder
internal/verify/                    independent walls and product gates
schema/tsgo/                        pinned external TS-Go contract
gostdlib/                           standalone manually maintained provider
```

Nesting is introduced when a semantic owner has multiple independent
sub-owners. Root files orchestrate; they do not accumulate feature logic.
Maintained non-generated files stay focused and below 600 physical lines.

## Emission Context And Results

A handler receives immutable context:

- current lexical and artifact owner;
- parent-assigned role and expected result shape;
- exact `go/types` evidence;
- target scope capabilities;
- selected compilation/build profiles;
- a narrow child-emitter interface.

It returns typed TS-Go AST values plus closed requests:

- imports and support modules;
- placement at a preferred legal scope;
- declaration requirements;
- observable-facet dependencies;
- typed diagnostics.

It does not receive arbitrary mutable target ancestors. The root owns file,
class, function, block, and expression builders.

### Placement

Every prerequisite names:

1. its semantic execution boundary;
2. all legal scopes;
3. its preferred scope.

The root inserts at the preferred legal scope, not merely the nearest legal
scope. Static imports always go to file scope even if discovered in a function.
Evaluation-sensitive temporaries remain at the exact expression/statement
boundary. When an expression needs statements, its result carries those
prerequisites so the parent can either place them legally or choose an
expression-only construction. Dynamic imports are forbidden.

## Revisable Target Artifacts

Emission is open until every requested target artifact reaches a fixed point.
One declaration assembly owns the complete pre-seal TS-Go AST for one Go
definition. A later semantic demand may request a revised constructor, member,
modifier, copy operation, interface adapter, helper import, or callable
representation.

Combined root requests are immutable persistent DAGs. The root projects
placement and dependency leaves for the current artifact while retaining
declaration subgraphs by exact request-node identity. The liveness scheduler
reference-counts shared request nodes and separately reference-counts each
semantic declaration requirement, so a closure used by one thousand
declarations is stored and prepared once rather than flattened one thousand
times. Adding or removing the last consumer activates or retires the same exact
declaration requirements; sharing cannot change liveness.

References subscribe to closed observable facets such as:

- callable signature;
- instance surface;
- static surface;
- constructor surface;
- exported value surface.

The callable-signature facet includes one ordered canonical mapping for every
source parameter and result. Its authoritative key is the selected Go callable
object, not a package/name string. A Go `*T` maps to
`Pointer<T> | undefined`; GoToTS does not replace it with `T` because a
particular body appears read-only. Receiver and variadic mappings remain the
only source-shape transformations explicitly owned by this specification.

A certified authored implementation is checked against the same canonical
surface. It may replace an algorithm or private storage under its equivalence
envelope, but it cannot select a target representation by changing a pointer
parameter to a scalar. Such scalarization is a selected-target optimization
over finalized facts and must rewrite the complete location flow there. No
GoToTS config key, annotation, package name, function name, or caller allowlist
selects it.

Every direct call, method value/expression, function value, callback, interface
adapter, deferred entry, provider bridge, package export, and definition
subscribes to the same settled signature facet. A structural projection change
reconstructs those consumers through the ordinary reverse-dependency graph;
an implementation-body-only change does not. A plain value projection never
silently discards a source-observable write. Such a callable retains a location
unless a separately specified input/output projection owns an explicit
write-back rule.

Body-only changes do not invalidate users. When a facet changes structurally,
the root requeues only its reverse subscribers. Reconstruction transactionally
replaces the artifact's complete AST, requests, dependencies, and facet
contract. Identical facets do nothing; oscillation fails. Final printing occurs
only after convergence.

Derived aggregate artifacts, including package export assemblies, are
published only after declaration discovery, declaration requirements, reverse
dependency reconstruction, package initialization discovery, and requirement
removal have reached quiescence. An aggregate may then subscribe to the final
facets of its members and be reconstructed by a later real member-facet
change. The root must not commit incomplete intermediate membership as an
aggregate revision: a declaration that first exposes a source facade and then
settles on a private kernel must not create a false `absent -> present ->
absent` package-export cycle.

There is no text patching, shared mutable TS-Go node mutation, spelling-keyed
dependency, unconditional rescan, or duplicate old/new path.

## Source-Shape Conservation

Every target callable that projects a Go source callable directly projects the
selected `go/types.Signature`.

- Ordinary value parameters preserve order and cardinality.
- Their target representations may use only the settled closed callable
  projections above; this does not add, remove, reorder, or hide a parameter.
- A value receiver may become TypeScript `this`.
- A pointer receiver may become one explicit first parameter so nil reaches the
  Go method body.
- A variadic parameter remains one semantic slot, represented either as the Go
  slice value or one TypeScript rest parameter.
- Every result remains the direct synchronous projection of the selected Go
  result tuple; no source callable gains `Promise` or an awaitable union.
- Source type parameters preserve order and cardinality.

No source-facing declaration, function value, interface method, environment
callable, package export, or ordinary call gains a recovery authority,
operation function, provider policy, bridge set, scheduler state, storage
facet, profile selector, or digest-named parameter/variant.

Compiler-owned private support definitions may have implementation parameters
only when they do not project a Go source callable and are not exposed through
package assembly. Every generated source call still has the source argument
list.

## Canonical Semantic Boundary

Each closed semantic owner performs one total preservation decision while the
selected Go AST and checker evidence are live. Every selected-profile
distinction that owner encounters is preserved exactly once by either:

- an ordinary TS-Go AST shape whose checked TypeScript semantics retain the
  distinction completely; or
- one exact Tsonic-owned target-neutral marker occurrence whose finalized fact
  retains the distinction on the corresponding TS-Go AST subject.

The existing AST/type/runtime dispatchers are the denominators for their own
classes: unknown variants fail, constructors reject incomplete facts, and the
root seals output only after every requested artifact has been consumed. No
production pass copies those rows into a whole-program semantic inventory or
re-walks the checker graph. A helper call, class name, source comment, manifest
row, GoToTS-specific metadata payload, or implementation provenance is not a
semantic preservation disposition.

When canonical output selects a shared source-core primitive or pointer
contract, that contract owns its complete language-neutral meaning. GoToTS
owns Go language decisions while the AST/checker graph is live, but it does not
export a GoToTS-owned target metadata schema. Every remaining selected-profile
behavior is expressed as ordinary checked TypeScript. If a selected-profile
distinction is not expressible by ordinary TypeScript or the accepted neutral
vocabulary, compilation fails until shared Tsonic authority adds the neutral
contract.

The TypeScript executable target may retain an ordinary carrier and lower or
erase reached neutral markers. C# and Rust may replace a carrier only by
consuming the same exact Tsonic-owned fact. No target imports, parses, or
recognizes `GoCompilationFact`, `GoDeclarationFact`,
`GoBasicFact`, `GoAggregateFact`, `GoCallableFact`, `GoInterfaceFact`,
`GoStorageFact`, `GoOperationFact`, `GoImplementationFact`, or any successor.

Build identity, source location/digests, package and declaration provenance,
selected provider/implementation identity, and equivalence envelopes are
private certification evidence. They exact-join configuration and source
before output is sealed. They are not embedded into canonical TypeScript and
are not available to a target.

One semantic field has one owner. A neutral marker never repeats meaning
already present in ordinary checked TypeScript, and private certification never
pretends to be semantic target input. A target resolves neutral operations by
finalized Tsonic fact and declaration identity, never helper/member spelling.

### Neutral Marker Selection

The current compiler selects shared primitive markers only when the selected
carrier is exact, and selects the safe typed-pointer/raw-pointer contracts for
their exact type and operation sites. Other declarations that happen to exist
in `@tsonic/core` are not a menu to attach speculatively:

- an ordinary Go function value remains an ordinary TypeScript callable because
  it may close over storage; `FunctionPointer` would assert a stronger native
  ABI fact that GoToTS has not selected;
- a logical Go array uses `GoArray<T, N>` for checked indexing and live windows;
  it is not itself physical inline storage. The value-storage owner separately
  selects `FixedArray<T, N>` for actual array storage. Physical fields retain
  that type recursively. A value conversion copies values; a location conversion
  retains the backing address and must not use the copying conversion;
- `struct`, `field`, and `defaultValue` describe actual selected storage, not
  annotations attached to arbitrary generated classes. Exact zero-sized arrays
  beyond the number-safe extent use the shared default-value contract instead
  of an expanded field set or a rounded allocation count; and
- reference-mode, borrow, and move markers are selected only by a future owner
  that proves their complete target-neutral contract. They are not inferred
  from Go pointer spelling or added as optimization hints.

Consequently a target may compile `GoArray`, a generated class, or an ordinary
callable according to its checked TypeScript semantics, but it may not
recognize those names and silently replace them with a native fixed array,
value struct, or function pointer. Such a replacement first requires the
corresponding accepted neutral marker and an exact source-side selection.

Canonical compilation always preserves source evaluation order. It preserves
concurrency intent only for a profile with an accepted neutral concurrency
contract; the selected TSTS profile instead chooses its declared serial
envelope before publication. JavaScript integer carriers, temporary
elimination, package implementations, and other executable choices are
selected-profile decisions. A lossy executable projection may be a named
target envelope, but its output is not canonical input for another target.

## Callable Representation

Every source function, method, function literal, callable value, interface
method, package initializer, generated callable contract, and indirect call has
one direct synchronous TypeScript contract. There is no callable-effect graph,
Promise-bearing source ABI, synchronous/cooperative variant, or later pass that
attempts to remove `async` or `await`.

A statically selected function, method, or immediately invoked literal calls
its exact artifact directly. A named function type retains its source type
parameters and direct receiver-free signature. Method values and method
expressions create typed wrappers with that same signature; they never use
`.call`, `.apply`, or `.bind`. Callable parameters, results, fields, interface
members, deferred entries, and nested callable shapes recursively preserve the
same direct rule.

Provider bindings, stateful methods, private facades, and generic kernels must
be independently certified with the same synchronous signature. Provider
source whose selected callable returns `Promise`, an awaitable union, or any
other suspending carrier is rejected before output is sealed. Generated code
does not adapt it, inspect a result at runtime, or add a hidden policy.

Representation-dependent generic kernels may still be selected by exact Go
identity, type instance, and certified value representation. Their callbacks
and outer results remain direct; representation selection never creates a
callable-effect dimension or public variant. A missing exact kernel fails
closed rather than falling back to a Promise-bearing implementation.

Possibly nil indirect calls have one target owner. The emitter captures the
callee, captures every argument in Go order, then calls
`(callee ?? GoPanic.raiseRuntime("call of nil function"))`. The statically
typed nullish expression adds no helper invocation, source parameter, erased
type, host-shape inspection, or semantic dispatch. Statically non-nil callees
omit it. No conditional, target assertion, or alternate nil-call path coexists.

## Values And Representations

The representation owner chooses the smallest exact canonical preservation
shape. Defaults preserve every selected Go distinction before a target chooses
an executable representation:

- integers preserve Go width. Only a consumer-owned execution extension can
  assert a bounded 64-bit domain and thereby select a narrower carrier;
- evaluation defaults to `preserve-go`; `direct` is an explicit executable
  profile and is not admissible as canonical input to another target;
- copy, pointer, interface, map, channel, and runtime support is demanded only
  when a selected occurrence requires it.

Readability is bounded by a hard target-AST resource envelope. In particular,
an exact large static scalar array is represented by one demand-generated,
validated packed payload after 4096 explicit entries instead of two unbounded
target node lists for indexes and values. The array semantic owner consumes
the same checked element/index census used by normal literal emission and
chooses the packed form before child target nodes are constructed. Small literals remain
source-shaped; a product cannot disable or raise the hard ceiling to make an
out-of-memory compilation appear successful.

GoToTS-owned scalar aliases preserve every selected Go basic identity. In
particular, `int`, `uint`, and `uintptr` remain distinct aliases rather than
being rewritten as `int32`/`int64` or `uint32`/`uint64`. Their carrier width is
derived once from the selected package graph's `types.Sizes`; inconsistent
width evidence in one compilation fails before emission. When the selected
carrier exactly matches a public Tsonic primitive, the runtime module imports
that canonical type under a readable private name and keeps the Go-facing
alias, for example:

```ts
import type { int32 as TsonicInt32 } from "@tsonic/core/types.js";
export type int32 = TsonicInt32;
```

The `number` profile maps every integer alias to `number`, but deliberately
does not claim the target-neutral `int64`/`uint64` contract for those lossy
carriers. The `fixed64-bigint` profile maps `int64` and `uint64` to their exact
shared BigInt types while retaining `number` for native-sized and narrower
aliases. The `bigint` profile additionally maps 64-bit native `int`, `uint`,
and `uintptr` to the corresponding exact shared BigInt type. Generated output
imports no unrelated compiler and never publishes a Go-specific scalar fact.

The integer value owner normalizes results for every width carried exactly.
This includes all 8-, 16- and 32-bit types in every layout, including
`int`, `uint` and `uintptr` on a 32-bit build.
BigInt carriers request one of the two demand-generated wide normalizers;
number carriers use constant-size width/sign operations, and exact 32-bit
multiplication uses `globalThis.Math.imul` before normalization so rounded
binary64 products cannot destroy low bits. Repeated source sites do not
duplicate runtime definitions. Integer conversions call the same number
width/sign normalizer; they do not maintain a conversion-local copy.

Only a 64-bit type carried by a number has a restricted domain. A reached
identity or control decision that depends on exact fixed-width 64-bit
arithmetic requires at least `fixed64-bigint`; one that depends on 64-bit
native overflow requires `bigint`. There is no package allowlist, adaptive
representation heuristic, or hidden per-call profile.

A canonical Go string is represented as one target code unit per Go byte. It
is not a host-Unicode string. The portable UTF-8 boundary is the sole owner of
conversions between canonical Go bytes and host text or bytes. A raw-byte host
operation such as `os.File.WriteString` passes those bytes to Node unchanged;
it must not pass the byte-coded target string to a host Unicode API and thereby
UTF-8-encode it again. Host-text conversion is explicit and may decode UTF-8;
raw-byte conversion preserves NUL and invalid UTF-8.

The provider runtime contract names its implementation-only support modules
as distinct internal package subpaths. These are available to selected
implementations, never extra Go declarations or implicit substitutions.
The package must export precisely its certified modules, facets and support
entries. A directory read with an immutable string result and no observable
error details may request a raw byte string from the Node provider. It uses
the same relative-name resolution as opening the file under that root. The
binary read supplies one canonical code unit per byte, without a host-text
decode. Empty success is distinct from failure. Ordinary file reads returning
mutable byte slices or errors, and virtual filesystems, retain their Go APIs.

The zero string and empty string constants name the runtime's immutable
empty value directly. A zero-length view of existing storage is not a
zero literal: it retains its origin and byte offset.

One Go string window carries either the native byte-coded string itself or
the actual byte storage region supplied by the pointer operation. Neither
source needs a backing adapter. A text window shares its root's byte address
storage, allocated only on the first address request. Its native text, length,
byte indexing and slicing never require that storage. Region views preserve
the reached original address, offset and length even beyond the exact host
number domain. Equality need not materialize a region to compare bytes.

Defined-value representation is selected once from the complete `go/types`
declaration, never from a use site. Every non-generic source-owned defined
fixed-width integer uses a plain named TypeScript alias over its selected
scalar carrier and direct numeric storage, including types with value or
pointer methods. The alias declaration and every source-facing type reference
preserve the Go declaration identity in the TS-Go AST; TypeScript structural
assignability is deliberately not a second Go type checker. It is neither an
intersection nor an enum: intersections propagate expensive structural facts
through the target checker, while finite enums reject legal underlying values
and can make valid continuation paths unreachable. Conversions and operation
results remain direct scalar expressions. For example, `type Index uint64`
becomes `type Index = uint64` on every integer profile. Only the underlying
scalar owner selects the numeric carrier and normalization rules: neither a
load nor a conversion constructs a record to carry that integer. Methods on this representation are
module functions with one
explicit receiver parameter; every direct call, method expression, method
value, promoted selection, and interface adapter resolves that same source
identity. Generic,
profile-dependent, non-numeric, provider-owned, and otherwise non-identity
families retain their canonical wrapper or provider representation. All
consumers query these representation and method-target owners; none infer them
from target spelling or structural assignability.

The Go checker remains the sole validity owner. GoToTS does not attempt to make
the generated TypeScript checker reject source forms that the selected Go
checker already rejected.

Nil-capable values use `undefined` unless their family requires a distinct
carrier. Zero, copy, equality, hashing, conversion, and mutation are each owned
once by the value family. A class gains `$copy` only when the compilation
requests copying that class; revisable artifact reconstruction adds it before
seal.

Pointers identify typed writable locations, not merely values. Canonical source
always preserves that meaning with `Pointer<T> | undefined` from
`@tsonic/core/types.js` and the accepted `addressOf`, `allocatePointer`,
`loadPointer`, `storePointer`, and `equalPointer` operations from
`@tsonic/core/lang.js`. GoToTS emits explicit Go nil checks before loads and
stores and emits `equalPointer` for pointer comparison. Passing, returning,
storing, or copying a pointer preserves the same location identity.

Addressable locals, fields, package variables, parameters, named results,
array/slice elements, and pointer-to-pointer values remain distinguishable
through the selected operation facts. An address fact retains the complete
typed location path and its evaluation boundary: replacing a value-struct root
retargets an interior field location, while reassigning a pointer-valued root
does not. Slice-element locations retain the selected backing store even when
the slice variable is later rebound. GoToTS emits the exact marker occurrence
from its Go AST and `go/types` evidence; it does not decide whether a target
uses a class object, scalar snapshot, `{ value: T }` location, native pointer,
or another representation.

TSTS owns canonical marker recognition and retains the exact call, operands,
source types, typed location path, and mutability evidence. GoToTS does not
emit a parallel storage cell, storage-name requirement, or generic
cell/load/store capability: ordinary declarations remain ordinary TypeScript
declarations and location identity exists only in the selected marker facts.
The selected target owns flow-wide representation choice. It may eliminate a
location only when every definition/reference in that location flow is
rewritten and observable alias, mutation, nil, identity, and lifetime behavior
remain exact. A local decision at one call site is forbidden.

For example, the TypeScript target may turn a complete non-escaping read-only
`Pointer<int>` flow into a `number`, while a flow with two mutating aliases uses
one shared runtime location. Canonical source is unchanged in both cases, and a
native target consumes the same finalized Tsonic pointer facts without
reverse-engineering a Node-oriented carrier.

The canonical pointer boundary is fixed before target selection. Its complete
source contract is:

| Go meaning | canonical TypeScript | finalized exact-node fact |
|---|---|---|
| `*T` | `Pointer<T> | undefined` | `PointerFact(pointee, mutability)` |
| `&storage` | `addressOf<T>(storage)` | address operation plus storage and location identity |
| `new(T)` | `allocatePointer<T>(zero)` | allocation operation plus fresh location identity |
| `*pointer` | nil check, then `loadPointer<T>(pointer)` | load operation plus pointer/pointee types |
| `*pointer = value` | nil check, then `storePointer<T>(pointer, value)` | store operation plus pointer/value types |
| `left == right` | `equalPointer<T>(left, right)` | equality operation plus both pointer types |
| pointer key hashing | `hashPointer<T>(pointer)` | hash operation plus pointer type and identity |
| certified provider location | `bindPointer<T>(identity, read, write)` | identity/read/write operations plus location identity |
| exact pointee representation conversion | `projectPointer<S,T>(pointer, fromSource, toSource)` | source/target pointee types plus both projections |

The callable-signature facet conserves every `*T` parameter/result as this
canonical type, and every direct call, method value/expression, callback,
interface adapter, deferred entry, provider bridge, and export subscribes to
that facet. GoToTS does not scalarize a read-only body, add a cell, or change a
caller. The TypeScript target may do so only from finalized Tsonic-neutral facts and
only by replacing the complete definition/reference/alias/call component.
Hashing, binding, and projection are not optimization escape hatches: they
join the same pointer component and force canonical retention unless the target
proves their identity, read/write, and conversion observations exact. Changing
canonical marker identity, operation meaning, source signature, nil
shape, or location identity is a contract change and fails before target
planning rather than being adapted by a compatibility route.

### Enclosing record locations

For an immediate conversion from a pointer through unsafe.Pointer back to a
typed pointer, the two conversions form one operation if the destination
contains the source as a nonempty, zero-offset embedded record. A source
pointer convertible by Go to the embedded pointer uses the same reversible
typed projection before lookup; the conversion is never proof of ownership.
The selected
Go field objects and sizes must establish every inline step. A pointer field,
later offset, equal size or matching spelling is not evidence of containment.
An open type argument selects this operation only at its concrete binding.

Each selected concrete enclosing declaration owns the inverse of its field
address projection. Explicit addresses and promoted pointer receivers retain
the original typed parent location against the innermost unwrapped storage
along that same nonempty inline prefix. Both ends select this key using the
same field identities and sizes; do not enter opaque provider storage.
For `Outer{Layer{Header}}`, the addresses of both `Layer` and `Header` identify
the same `Header` storage, even when starting at the intermediate field.
Assignment preserves this storage; a copy has separate storage. The association
is weak, never copied with Go values, and only required where the inverse is
demanded. One module-private constant holds the index for that declaration.
Ordinary translation uses a WeakMap. A source-bound execution implementation
may instead provide the entire selected program's index factory. Selection
is made when emitting a real enclosing projection, never by rewriting
arbitrary WeakMap constructors. The file's name owner reserves its
binding against source, import and generated names. It is not a static class property:
location bookkeeping must not expose mutable class state or prevent direct
reuse of the stateless storage conversions. It contains no second cell,
layout or address identity. Recovery evaluates the operand once, preserves
nil without loading it, and queries only the requested enclosing declaration.
Intermediate declarations require no tables merely to reach that declaration.
Taking a prefix address observes the enclosing declaration's static surface
even when no inverse is selected. This is a dependency, not a demand for
storage or an inverse. A later inverse selection reconstructs the address
producer even if its field access needs no storage conversion.
A missing relationship fails before access; it cannot
manufacture a parent. No content test, kind tag, type assertion or byte view
can substitute for the original location. Storage members outside the path
need no physical encoding. Ordinary raw-pointer values and byte operations
still require the complete memory contract.

### Unsafe Pointer Memory

Raw addresses are a different semantic class from typed locations. Shared
Tsonic owns `RawPointer`, `toRawPointer`, `reinterpretRawPointer`,
`offsetRawPointer`, address-integer operations, layout queries, and `keepAlive`.
Equality and hashing remain shared operations. The retired object-only
`bindRawPointer` operation is not an admissible producer or consumer path.

GoToTS obtains byte size, alignment, array stride, and field offsets from its
one selected `go/types.Sizes` graph. It emits `memoryLayout<T>` and
`memoryField` on exact represented types and field declarations. Each field
supplies its exact child layout as the required fourth argument; an offset
alone does not preserve nested storage. The source
ABI supplies a registered `DataLayout` token carrying byte order and address
width; it is not inferred from the machine running the target. The
GoToTS-owned ABI provider is source configuration, not a target implementation.

A logical wrapper is not a physical layout. The value owner distinguishes
ordinary storage from physical-memory storage. Raw conversion demands the
physical projection first. For example, `Pointer<Pair>` projects
to `Pointer<Pair$Storage>` using the existing storage-of/from-storage inverse;
`memoryField` then selects the storage type's real property declarations, not
a logical getter or constructor parameter. Reinterpretation applies the same
inverse projection. There is no second descriptor registry or weakened shared
field selector. Scalar and pointer leaves, complex component records, fixed
arrays, blank fields and finite nested structs with those fields have this
closed source representation. Slice and string physical projections use their
source-width headers. Interface descriptors and runtime handles without a
physical projection remain source boundaries; publishing their
logical wrapper with only a byte size is not information preservation.

Fixed-array extent/type evidence is not an element-layout descriptor. A raw
array representation must retain the exact element child layout and element
stride as well as the array's total size, alignment and stride. An indexed
element is not a declared record field: it must not be passed to `memoryField`
as though it were one. `memoryArrayLayout` owns the array relationship and uses
the selected ABI, whole dimensions, exact child descriptor and exact extent.
Extents beyond the number-safe range use bigint literals, including zero-sized
arrays. Expanding elements into synthetic record fields is forbidden.

The physical array value is dense indexed storage, not the logical window
wrapper. A physical value conversion visits exactly that array's elements,
projects their physical values and validates the exact extent before assigning
the closed `FixedArray` type. It is not a location conversion. An inverse view
retains typed locations into that physical storage and uses the same element
projection in both directions. Ordinary whole-array shallow copies use the
native bulk-copy primitive; aggregate element copies retain their Go-owned
semantics. Ordinary arrays and array fields do not request physical conversion.
Converting an array location to raw storage selects its original backing and
offset, then uses the child descriptor and whole-array descriptor to establish
the typed view. It must not take the address of a copied array value or attach
an array descriptor to a logical wrapper. Nil locations remain nil without
loading them. A target without an executable inline-array codec rejects that
operation; ordinary fixed-array type consumption does not require that codec.
An array with zero physical size does not require a first backing element. Its
location uses the reversible logical/storage projection instead; no element
pointer is fabricated. This preserves the location contract, not a claim of
executable native backing for arbitrary logical projections.

Slice and string headers are Go-owned descriptors. Existing neutral record
fields can express the data address and signed source-width length/capacity.
That metadata alone does not implement a raw-backed view: the Go-owned inverse
projections must also preserve backing ownership, copied-header aliasing and
header replacement. No JavaScript byte-memory emulator is implied by those
canonical requirements.

Ordinary string/slice fields retain logical `GoString`/`RuntimeSlice` values,
not physical headers. An ordinary field read must not materialize a data
address or reconstruct a pointer-backed string. Only a raw-layout request
projects affected record fields through typed accessors. Fields whose ordinary
storage already matches physical storage retain that existing representation.
The inverse setter preserves aggregate locations and commits descriptor
replacement, while an earlier copied string/slice view retains its original
backing and extent. The obsolete whole-window array-storage accessor is not
a second physical conversion route.

An immediate `unsafe.StringData` or `unsafe.SliceData` operand of
`unsafe.String` or `unsafe.Slice` selects the original typed storage
region, just as an indexed slice address does. Use the checked builtin
identity. A data origin, unlike an element selection, needs no element
index and permits a zero-length window. Evaluate the receiver and length
once in source order. A standalone pointer selects the start address;
an arbitrary pointer's layout cannot establish a longer allocation.

Physical record conversions retain field addresses explicitly. The layout owner
captures each `memoryField` declaration once and reuses that exact descriptor
in both its root `memoryLayout` and `bindMemoryField`. `bindMemoryRecord`
constructs the forwarding record; an ordinary getter does not establish
location identity. Unchanged field representations bind their existing
`addressOf` directly. Changed field representations use `viewPointer` with
explicit conversions and aggregate-preserving writeback. Within a record
conversion, emit one local typed function for each nested Go record type
and direction. Each call binds the actual operand's own fields; share only
the conversion code, never its result, addresses, or descriptors. The inverse also
binds its logical storage fields: those binding-only layouts describe the same
selected Go storage footprint and pair with explicit physical/logical pointer
views. They do not replace the physical descriptors or authorize raw conversion
of a wrapper. Only the physical-layout owner supplies raw-operation layouts.
No getter-pattern recognition or object-shape identity inference is permitted.

Slice-to-array pointer conversion uses `viewPointer`, not `projectPointer`.
For `(*[0]T)(values[len(values):])`, constructing, loading and storing the
zero-length array view never accesses an element. The base retains the actual
slice position, including a valid one-past position; nil remains nil. A
nonzero-sized element load/store at one-past still fails. Pointer views retain
base ownership and established raw provenance without allocating substitute
storage. This does not change ordinary value-projection semantics.

Canonical preservation and JavaScript execution are separate acceptance
obligations. Native-relevant layout and pointer facts must survive in shared
neutral contracts without forcing a JavaScript byte-memory implementation.
The established JavaScript workload correctness and performance characteristics
remain mandatory. Native metadata is not a reason to add copies, globally
replace string carriers or migrate provider signatures. Unsupported raw
slice/string header operations remain explicit source boundaries until exact
descriptor and backing-identity preservation is implemented. Rejection is not
full language coverage, and those boundaries must remain visible in reports.

The separately built `abi/` package implements that source-configuration
boundary. Its production code registers immutable declarations and descriptors
through the shared provider API; it neither checks source nor imports a target
or target runtime. Checker execution is confined to its integration tests.
The Go compiler does not import, build, load, or invoke this package. Its
ordinary build and translation path remains independent of Tsonic installation.
Architecture walls check these two dependency surfaces separately; the ABI
package is not an unchecked repository-wide dependency exception.

Canonical output retains raw/typed conversion, byte offsets, nil, and layout
operands before targets choose representations. A target must consume the
shared finalized facts or reject the operation before publication. The
TypeScript target may implement managed writable storage; that does not
authorize physical native addresses, aggregate padding emulation, or recovery
of pointers from arbitrary integers. Provider objects without an exact
address-bearing contract remain a typed boundary, never an opaque-object cast.

Address/integer conversion selects the exact shared unsigned domain: uint32
on a 32-bit source ABI and uint64 on a 64-bit source ABI. Raw-to-integer carries
that explicit type argument; inverse conversions retain the same exact domain.
A number-backed 64-bit uintptr profile rejects this operation rather than
coercing through number, inventing addresses, or asserting an erased type.
Address integers do not retain allocation owners or prove safe dereference.

Each source handler must reject a layout or address-integer carrier it cannot
represent exactly under the selected profile. An unsupported operation is not
silently replaced by object identity or an invented address. There is no
Go-specific fact schema, second semantic graph, or target codec in canonical
source.

`runtime.Pinner.Pin` and `Unpin` retain their exact source-facing runtime
contracts, including the explicit pointer receiver and the one empty-interface
Pin argument. Direct calls, bound method values, method expressions and
deferred calls must not become `keepAlive`, disappear, or acquire a fabricated
shared pin marker. Go's runtime/provider owns the mutable pin set and its
zero-value, validation, duplicate-pin, unpin and reuse behavior. An unselected
or unimplemented provider remains an explicit environment obligation; its
ambient declarations are not executable pinning and do not establish native
address stability. The selected native runtime must implement that contract.
The current Node provider has no Pinner binding. Selecting it rejects the
exact pin-set type before output publication; source-only retention of its
method obligations is not executable support.

Maps have one representation owner and three storage modes. A key with an
identity boolean, integer, or string primitive representation and a
runtime-basic value uses the canonical `GoMap<K,V>` runtime. Closed map shapes
that need an explicit key projection or static zero, copy, hash, or equality
operations use one deduplicated support specialization for each exact semantic
shape.

A specialization uses native JavaScript `Map` storage only when its selected
key storage is an exact boolean, integer, or string primitive. A defined key is
admitted only through its canonical bijective storage mapping: either an
identity representation or an explicit projection which the specialization
owns at every key input and reverses at key iteration output. Tuple
cells preserve the difference between an absent key and a present `undefined`
value. Floating-point, complex, pointer, interface, aggregate, and
non-bijective defined keys use typed hash/equality buckets because JavaScript
`Map` identity is not Go equality for those classes. Both representations
retain the same nil, zero-on-miss, comma-ok, copy, mutation, and iteration
contracts; neither is selected by a source spelling or use site.
Each occupied hash names the first `GoMapEntry<K,V>` directly. The type-only
record stores a readonly key, a replaceable value and the next entry or
`undefined`. No separate container is allocated per hash. Search compares
the key at every visited entry and borrows a match privately; lookup copies
only the result required by Go. Store replaces the matching value or appends
one new owned entry. Delete unlinks one match, promoting its successor at
the head or dropping the hash on last removal. Key snapshots walk the same
chains in insertion order within each hash. A dynamic key that can panic
during hashing still does so on lookup and deletion from a nil map.

Hashed Go maps must validate dynamic keys even on a nil map. In
`var values map[any]int; _ = values[[]int{}]` lookup panics rather than
returning the zero value. The same applies to presence tests and deletion,
including an interface inside an aggregate key. A nil store still fails
as a nil assignment before hashing.

Native storage compares the already-selected primitive carrier. Consequently,
wide integer keys under the `number` profile retain that profile's declared
precision collision envelope, including `uint64` values immediately above
`2^53`. Exact fixed-width 64-bit map identity requires `fixed64-bigint` or
`bigint`; the map owner does not add a hidden hash, conversion, or profile
override.

## Structs, Methods, And Embedding

A Go struct is emitted as a TypeScript class when that preserves its selected
value and method behavior. Fields are initialized to Go zero values.

Construction, copy and conversion schedule each field's prerequisites
before its value. When a later field needs statements (for example copying
an array of records), capture preceding values in order before those
statements. The remaining fields stay direct constructor arguments. Retain
the normal copy semantics for each field, never a shallow array alias.

- source-owned records use class-owned static methods with the
  represented value as the first parameter. The same selection governs
  construction-independent direct calls, adapters, method values, expressions,
  generic methods and recovery. A selected private copy is made from that
  parameter, never from the caller's later storage. Static methods own
  the receiver's type parameters just as pointer methods do;
  provider methods follow the provider's certified contract;
- pointer-receiver methods are class-owned static/unbound methods whose first
  parameter is the represented receiver;
- nil pointer receivers enter the body; dereference panics only where Go would;
- ordinary concrete calls use the exact `go/types.Selection`, not target
  virtual lookup.

The selected method, its use and any required instantiation must agree
at the selector. A mismatch is an unsupported selector expression, whether
the consumer takes a method value or expression, calls it, or defers it.

Method type parameters belong to a static selection. A method declaring
its own type parameters cannot satisfy an interface method and does not
contribute a runtime reflection method token. This rule applies after Go
selection and shadowing, including promotions. Ordinary methods of a
closed generic receiver still contribute their instantiated signatures.
An open function value takes its type variables from the enclosing source
declaration. Its callable identity and readable name use the same ordered
binders, receiver parameters before method parameters. For example, in
`func (Box[A]) Apply[B any](left func(A), right func(B))` the two callback
types refer to distinct slots, even though each parameter starts its own
list. Neither the spelling nor encounter order supplies an unbound slot.
An ordinary method required by a constraint uses its checked parameter
and result lists, not the single-result convention of a scalar operator.
A generated capability calls a zero-result method as a statement and
returns one result or the complete result tuple for other signatures.
Generic indexing selects the same concrete container operation as a
direct index. An array pointer, including a defined pointer and an
instantiation of a constrained parameter, retains implicit dereference:
evaluate the pointer and subscript once, then perform nil and bounds
checks against the original array, not a copied array.

Embedding does not automatically mean `extends`. Native inheritance is used
only when one proved spine preserves promoted field/method selection, nil
behavior, value copying, construction, shadowing, and addressability. Otherwise
the embedded field remains composition and promoted access follows the exact
selection path. A type may `implements` an interface only as a target
declaration aid; Go interface satisfaction remains structural and checker-owned.
That aid must nevertheless be exact: every generated concrete interface adapter
and provider-interface bridge declares every reached Go-facing TypeScript
interface surface that is legally referenceable from the generated class
declaration. Source-owned package-scope named or instantiated interfaces remain
distinct heritage entries when they remain distinct output types. Anonymous and
predeclared interface demands use their existing canonical generated interface
contract; that contract is already a file-level declaration and therefore is an
exact legal heritage target rather than a fabricated same-method-set name.
Function-local named interface surfaces cannot be referenced from a file-level
class; they retain their ordinary structural contract and are not hoisted or
replaced by a same-method-set name. A selected target must retain calls whose
closed family therefore lacks declaration evidence. A provider-routed interface
instead uses its canonical generated Go-facing contract because the provider's
implementation-facing ABI is not the type seen by translated Go callers;
capability growth adds each reached canonical target contract. Heritage never
selects a method, changes dispatch, or claims that the target program has no
other structural implementers.

## Interfaces

Every reached concrete-to-interface conversion requests one typed adapter for
the exact concrete dynamic type. The adapter owns:

- canonical runtime type metadata;
- exact demanded method tokens;
- the represented payload;
- Go equality/comparability behavior;
- native constant-size dispatch methods.

An ordinary conversion adapter's emitted shape is selected from its exact
demanded method set. A type with no demanded Go methods uses the one canonical demand-selected
typed adapter factory; its generated declaration supplies only
the concrete payload operations and dynamic-type token. It must not repeat a
class body containing the common constructor, type guard, method-set test,
equality, hash, and formatting machinery. A type with demanded Go methods
retains a concrete class only for those named methods and the inheritance
needed to expose its declaration-referenceable contracts. Both shapes keep
the same construction and type-guard ABI, so later demand reconstruction
cannot leave stale call sites. The shared factory is generic and
statically typed; it performs no erased payload recovery, runtime method
lookup, source spelling test, or dynamic semantic dispatch. The factory is
absent unless at least one zero-method adapter requests it.

A concrete adapter that can leave `reflect.Value` remains demand-selected.
Reflection exposure and interface transitions are recorded during emission,
then their exact `go/types` satisfaction join is released only when ordinary
emission reaches quiescence. All newly matched contracts for one adapter enter
the requirement scheduler in one batch, so that adapter is reconstructed once
per quiescent wave rather than once per discovered contract. Unmatched methods
are not emitted. The relation retains only exposures and selected contracts;
it does not materialize negative type pairs or become ordinary interface
membership.

Interface calls are O(1) and do not emit implementer switches. Adapter methods
invoke the exact concrete owner, preserving value-copy and pointer semantics.
Interfaces carry no `any`, `unknown`, reflective lookup, source-name tests,
or erased payload recovery.

The adapter/bridge `implements` list is a complete projection of the
declaration-referenceable subset of the canonical interface-demand graph after
the normal interface-type naming policy selects the actual Go-facing output
surfaces. Function-local named demands still drive adapter methods and runtime
contracts but contribute no illegal class heritage. Anonymous and predeclared
demands contribute their canonical generated contracts. The list is emitted as
ordinary typed TS-Go AST, has no JavaScript runtime representation, and exists
so a selected target can consume declared heritage without rediscovering Go
satisfaction.
It is not a closed-world certificate: any target optimization that assumes the
declared implementation set is exhaustive must select and report that separate
target profile explicitly.

Interface methods and every concrete implementation use the same direct
synchronous result contract. A Promise-bearing implementation is not a valid
implementation of the generated Go interface.

### Go Reflection Metadata

Go reflection is a language/runtime observation over the selected Go type
graph; it is not JavaScript reflection. The compiler owns one canonical,
identity-keyed runtime type descriptor for every reached reflection-visible Go
type. The descriptor is derived directly from `go/types` and contains only the
facts required by the Go `reflect` contract: kind, defined identity, package,
display form, size/alignment, element/key/length relations, fields/tags, method
tokens, and typed value operations. Recursive relations are lazy references to
canonical descriptors, never copied nested descriptions.

The same concrete Go type identity owns interface dynamic identity and
reflection identity. `reflect.TypeFor[T]()` selects its canonical descriptor
statically from exact type-argument evidence and retains zero source value
parameters. `reflect.TypeOf` and `reflect.ValueOf` consume the descriptor and
typed payload already carried by the canonical interface adapter. A generic
body whose type argument is still open requests one private typed runtime-type
operation through the existing generic concretization/capability owner; it does
not attempt to recover an erased TypeScript type argument.

Reflection visibility follows typed value reachability, not compilation-wide
adapter existence. A static `TypeFor[T]` or concrete `TypeOf(value)` requests
the exact concrete descriptor. A `TypeOf` or `ValueOf` whose operand has an
interface type subscribes the existing canonical interface-contract demand;
every concrete adapter that reaches that contract, whether discovered before
or after the observation, requests its descriptor. Interface-to-interface
transitions preserve that closure. An unrelated adapter must not acquire
reflection metadata merely because the compilation contains another
reflection call. A registry-wide descriptor sweep, source-spelling scan,
points-to side model, and post-generation registration pass are forbidden.

Portable `reflect.Type` and `reflect.Value` behavior belongs to the `reflect`
provider implementation over those descriptors. Generated per-type adapters
own typed access to represented values, fields, elements, maps, pointers, and
setters. The provider never receives or recovers an erased payload. Runtime
constructor names, object-key enumeration, property spelling, source-name
tables, `any`, `unknown`, unchecked casts, and product/package-specific
descriptor overrides are forbidden.

Invariant reflection mechanics are emitted once at the portable provider
owner, never repeated inside every descriptor. Generated code supplies only
exact typed facts and irreducible callbacks: the concrete adapter, canonical
relation descriptors, one represented-storage resolver, ordered struct-field
property facts, pointer load/store operations, copy/zero operations, and
explicit unsupported dispositions. A direct struct field contributes its
target-name owner's exact property key; the provider's generic builder owns
the read and write. A structural-copy field additionally contributes its
ordinary typed copy callback. Blank, interface-valued, and representation-
transforming fields contribute explicit callbacks because a property key alone
cannot express their semantics. The key is statically checked against the
resolver's inferred storage type and is never used to classify a source name
or inspect a runtime shape. The provider owns the single adapter guard, index
bounds check, reflected-location construction, and clone guard. A pointer
registration supplies its typed pointee descriptor and exact location
callbacks; the provider owns the single nil/foreign-box decision. Moving
common mechanics into generated per-type closures is a source-size and
typecheck regression even when behavior remains correct. Erasing callback
payloads or recovering their types dynamically is equally invalid.

Pointer location registration is total over every statically representable
pointee kind. The canonical value-transfer owner decides whether extracting or
assigning the pointee copies an aggregate or preserves a reference value; the
reflection owner does not maintain a second kind whitelist. An interface
pointee reads and writes the existing canonical dynamic box directly and uses
the interface contract's exact admission predicate. Arrays, pointers,
interfaces, functions, channels, named and unnamed structs, containers, and
scalars cannot receive an empty registration for a language-valid `Elem`
operation. A selected pointer-construction callback obtains the pointee zero
from the same value owner. A silent `{}` registration, product-specific
pointee exception, or
runtime recovery of the omitted static type is forbidden.

Every addressable reflected location carries one exact callback that returns
the canonical non-nil pointer interface box for that same storage. Pointer
elements return their existing pointer box; struct fields and slice elements
use the ordinary typed address and storage-projection owners. `Value.Addr`
resolves the canonical `*T` descriptor and consumes that callback, so
`Addr().Type`, `Addr().Elem`, `Addr().Interface`, `TypeAssert`, pointer equality,
and mutation all observe one location. The runtime-type owner exact-joins the
pointer box's generated dynamic token to that descriptor, including when the
descriptor is composed lazily from `T`; addressability does not force static
reflection closure over every possible `*T`. Because `Addr().Interface()` and
`TypeAssert` can expose that box through any statically selected interface
contract, the address callback records the canonical `*T` adapter at the
reflection-interface boundary. At quiescence, the dedicated relation follows
the exact reached interface-transition graph and requests only target
contracts that the selected `go/types` graph proves `*T` implements. This is
not ordinary empty-interface adapter membership and can never request the `*T`
reflection descriptor or value-operation facet. A
source-less synthetic address value, detached cell,
reconstructed pointer, or provider-side storage inspection is forbidden.

A descriptor whose type names a local declaration belongs to that declaration's
lexical scope. Direct requests and demands through adapters must select the
same artifact, including its value and pointer operations. The descriptor
builder is shared by both placements. Identity denotes a Go declaration, not
an activation of its surrounding function. A peer declaration with the same
spelling has a different identity. An identity token is a module constant:
it contains no lexical type references. For local types its readable name is
qualified by package and declaration scope path. Local descriptor creation
reuses the descriptor already registered for that token before constructing
metadata or registering pointer edges. A token for a reflected interface
type does not permit boxing an interface as a concrete value.

Reflected struct iteration validates the receiver before returning the
sequence. Each yielded field uses the descriptor's indexed field and,
for a value receiver, the same indexed location as direct field access.
Early termination must not materialize the remaining fields.

Ordinary assertions and reflected TypeAssert share one assertion owner.
An open target selects the ordinary assertion capability at its generic
binding, including a method-local binding. The reflected operand is
evaluated once, and failure returns the selected zero and false for
comma-ok rather than asserting the type parameter at run time.

The same exposure owner records every concrete adapter installed in a
reflected value-operation registration, including values created by `Zero`,
`New`, and container constructors. Therefore provider-created values receive
each reached, proven assertion contract even when no authored value of that
concrete type first crossed an ordinary interface conversion. This adds no
second reflection graph: normal value-operation demand still owns each
descriptor, while the quiescent relation carries selected method contracts
only.

Container descriptors are total over every statically representable Go
element, key, and value type; basic scalars do not define a privileged
reflection subset. An admitted pointer descriptor constructs fresh storage
with the ordinary typed zero and allocation of `new(T)`, including the
array region identity. An opaque provider struct requires its certified zero
operation; field names never imply that such an operation exists.
Fixed arrays and slices share indexed storage access. Array elements inherit
the array's addressability and use its region for addresses; slice elements
are addressable independently of the slice value. Returning an array through
`Interface` takes a Go value copy, not an alias to that region.
Slice indexing, append, construction, and growth use the
canonical container-storage conversion, value-copy, and zero owners. Aggregate
elements receive fresh Go value copies when append reallocates, while pointer,
map, slice, function, and interface elements preserve their Go reference-value
semantics. Generated generic container constructors receive their explicit
canonical storage type; they never infer it from a nil or specialized zero.
`Value.Grow` changes capacity without writing into an already
available tail. Map lookup, storage, keys, construction, and zero values route
through the one canonical map representation, including aggregate keys and
values. A reduced scalar whitelist, raw JavaScript storage movement, or a
parallel reflection-only map/slice representation is forbidden.

The reflected-map callback protocol preserves entry presence independently
from its payload. An absent entry is not represented by the same value as a
present nil interface, and deletion is an explicit operation disposition
rather than an inferred undefined payload. Nil interface keys and values carry
the map descriptor's canonical key or element type, so lookup, mutation, and
iteration remain valid without fabricating an interface adapter. Key and
element descriptors come from the canonical runtime map type; value-operation
callbacks may not duplicate those type facts.

Every generated value-operation registration carries its concrete adapter as
a zero-argument typed resolver. Registration stores that resolver without
evaluating it; the provider resolves it once when the operation record is first
materialized. This preserves one canonical adapter while preventing the legal
`reflection-types` <-> `interface-adapters` ESM cycle from reading a lexical
class binding during its temporal dead zone. Import reordering, duplicated
adapters, and eager registration-time resolution are forbidden.

Descriptor definitions are emitted once and use-site references are O(1).
Compilation-scoped descriptors and their value registrations share an
owner. Use the same Go type association as interface adapters, in distinct
reflection modules: one associated package selects its package module,
no associated package selects a language type family, and several select
a composite type family. Lexical owners stay local. Descriptor references
import their defining module directly. Dynamic reflection requests one
initialization module whose only work is a side-effect import of each
actual compilation-scoped descriptor module once. Derive those imports
from settled ownership, not from candidate types or source text. This
keeps unrelated packages out of a single AST frame without size heuristics
or changes to printer budgets.
Metadata growth is linear in reached canonical types plus their actual
fields/methods; it may not grow by type-pair, call-site, implementer, or package
cross-product. An unsupported reflection operation fails at its closed
operation owner rather than falling back to host reflection.

Runtime type constructors compose from that same graph. For example, when a
runtime-flowing descriptor `typ` reaches `reflect.PointerTo(typ)`, the portable
reflection owner canonicalizes `*typ` by descriptor identity, derives its
method set from compact, collision-checked identities produced by the existing
interface-method identity owner, and preserves the selected provider profile's
pointer size and alignment. The compact set is a representation of canonical
method tokens, not a spelling lookup or a second relation table. The compiler
does not guess a finite pointer closure, require `*T` to appear in source, or
install a product-specific descriptor. Repeated composition (`T`, `*T`,
`**T`) remains canonical and grows only with the types actually composed at
runtime.

The descriptor record is sparse but named: mandatory identity/kind/text/size/
alignment facts are explicit, while closed contract defaults and absent
kind-specific facts are omitted. A top-level struct-field ordinal is derived
from its canonical field order unless an operation requires a different index
path. Empty tags, package paths, zero offsets, and false embeddedness are not
repeated. This is a source-size representation rule only; the provider exposes
the complete Go reflection result. Per-type self-only assignability,
convertibility, or implementation arrays are forbidden: those relations must
be derived exactly from the canonical type graph when supported, or the
operation must fail at its owner.

## Generics

Go type parameters remain TypeScript type parameters when the body is directly
expressible and exact:

```go
func Identity[T any](value T) T { return value }
```

```ts
export function Identity<T>(value: T): T {
  return value;
}
```

The source declaration never receives operation dictionaries/functions for
copy, zero, arithmetic, equality, conversion, methods, channels, or iteration.

When an operation cannot be expressed exactly over open `T`, the declaration
owner emits one internal kernel and one source-shaped facade for each exact
reached `go/types.Instance`. The kernel may receive the smallest statically
typed callable for each indivisible semantic operation used by the body. Each
facade constructs those callables from the existing concrete semantic owners
and retains only the source parameters after substitution. These callables are
internal artifact wiring: they never enter a source-facing signature, a
first-class operation bag, or runtime selection. Kernel, facade, and operation
identities derive from Go declaration identity plus exact type arguments, not
source position or target spelling.

Each closed facade binds its exact operations once in its own scope. A typed
private function next to the facade supplies each ordinary operation, including
to the deferred entry when present. Function declarations are available during
cyclic module evaluation. They belong to the same artifact, are not exported,
and do not enter the facade's observable contract. Operations for a local type
stay beside its lexical facade. Only the function is shared: its body,
including any allocation, panic or conversion, runs on each kernel request.
Open forwarding retains the enclosing operation parameters and lexical scope.
Constraint methods and deferred registries retain their own required shared
identities. The child-emission boundary constructs the exact operation once;
no standalone ordinary capability artifact or import is permitted.

Concretization and operation display names are semantic and source-derived. A
function uses its declaration name, a method also uses its receiver, concrete
suffixes encode ordered exact Go type arguments plus the selected effect, and
operation names encode the operation, any selected constraint method, and its
exact signature. Compilation paths group by defining package and declaration or
operation family. Closed runtime families share one bounded support module and
export every exact generated type under an injective semantic name. A named
type component uses the package registry's globally unique readable qualifier
plus the Go declaration name (`ast$SourceFile`), not the repeated full import
path. The full package/type identity remains the private artifact key. Import
sites use the short local family name (`GoMap`, `GoInterface`,
`GoInterfaceAdapter`, or the corresponding provider/defer family) when free;
the canonical lexical name owner uses the semantic export or the
shortest source-derived qualifier only for a real collision. Lexically
co-located artifacts also use their complete semantic generated names because
no module boundary disambiguates them. Full hashes remain private identity
keys only; no digest or opaque suffix enters an ordinary TypeScript
declaration, import, or generic support path. A normalized semantic name or
path collision never joins two owners: the full private identities are
exact-joined at reservation and the collision fails before output is sealed.
Target spelling is not part of a semantic artifact contract: the semantic
owner carries exact Go objects, types, effects, and private keys; the canonical
naming owner derives the readable name only when it knows the complete package
and lexical collision set. A local type therefore uses its preallocated
visibility-aware name (`Local`, or `Local__shadow_...` only for a visible
collision) rather than embedding its lexical identity in the declaration.
Disjoint scopes may reuse the same readable name while private keys and lexical
placement keep their artifacts distinct. No earlier stage stores a display suffix for a later naming
stage to trust. After naming, the returned target reference may carry its
rendered suffix for another target-name operation in the same call plan; that
is a naming result, not semantic identity or a second source of truth.
Restoring a full import path inside every generated identifier is a source-size
regression even though it remains semantically exact, and fails generated-size
and largest-line evidence.

An artifact's retained temporary-name checkpoint contains only its initial
per-kind counters. It never copies the entire file's generated-name or
ownership registry. Replay uses a temporary working registry to preserve
all current source, import and other-artifact reservations, then commits only
the selected owner's names or rolls back completely. Historical checkpoints
therefore do not multiply file-wide naming state by the number of artifacts.

For example, Go accepts `append(dst, src...)` when `src` has type parameter
`B ~[]byte | ~string`. TypeScript has no one static append expression over
both target representations. The function owner requests one internal
`append-spread` callable. Its `[]byte` facade binds the canonical slice-spread
operation; its `string` facade binds the canonical string-spread operation.
Neither facade adds a source argument, performs a runtime type test, or
reimplements slice behavior.

Direct generic bodies are emitted once. Internal kernels and facades grow only
with distinct reached instances that require them. Recursive requests
exact-join; an unbounded chain, unsupported open exported case, or
representation disagreement fails explicitly. No erased payload, broad
operation dictionary, hidden source parameter, runtime type switch, or
alternate semantic path exists.

Generic named types retain exactly their declared type parameters. Closed
representation operations may be private specialized artifacts; they do not
change public type arity.

Open generic bodies refer to storage representation through the closed
associated facets owned by the representation classifier:

```ts
type GoStorage<T> = T extends GoStoredValue<infer S> ? S : T;
type GoContainerStorage<T> = T extends GoContainerStoredValue<infer S> ? S : T;
```

Because `GoStorage<T>` is intentionally distinct from logical `T` in an open
generic body, taking the address of a canonical-storage slot is never a raw
`Pointer<GoStorage<T>>` result. The address owner must emit the exact
bidirectional projection to `Pointer<T>` at that location. Consumers,
including interface adapters, see only the source-level `*T` contract; they do
not infer or erase the storage representation.

Concrete generated classes declare only the demanded zero-runtime
`unique symbol` marker members. The marker target is the already-selected
logical, storage, or container-storage representation; it never
chooses representation itself. A provider certificate must prove an
equivalent marker for a non-default provider representation. Identity storage
uses the conditional fallback and needs no marker. A generic pointer is the
canonical target-neutral `Pointer<T>` and therefore has no generated associated
pointer facet.

These facets do not add source type parameters, source value parameters,
runtime dispatch, casts, or operation kernels. A private kernel is selected
only when the body requires a runtime operation; representation-only demand
remains one direct generic declaration.

## Panic, Recover, Defer, And Control

`runtime/panic.ts` owns one typed Go panic carrier. Generated Go runtime
faults and source `panic` enter through that carrier; unrelated host
exceptions are rethrown unchanged. Pointer dereferences use the lazy
failure arm `pointer ?? GoPanic.nilPointer()`. The carrier owns the message
once and creates a fresh Go runtime error on each fault. Taking an address
does not itself authorize moving a check or sharing an error.

A source callable containing `recover` has:

1. its ordinary source-facing entry with the exact Go signature, where
   `recover()` returns nil; and
2. one private deferred-entry artifact that accepts the invocation-local
   recovery authority.

Both may share a private body implementation. The private entry claims no Go
source identity and is never exported as the source callable.

A statically known, single-entry `defer f(args)` outside loops, conditional
regions, and non-structural-goto assembly captures its callee and copied
arguments immediately into one fixed typed slot. The enclosing `finally`
invokes occupied slots directly in reverse source order, so this class creates
no dynamic stack. A defer that may execute repeatedly, conditionally, or under
non-structural `goto` uses the invocation-local dynamic stack because runtime
order and multiplicity are then observable.

The ordinary contextual handler for each `defer` records that exact
`*ast.DeferStmt` identity as callable-control demand. The callable owner may
choose fixed slots only when those demands exact-join the direct defer
statements in its body list and no goto control is present. A missing,
additional, or unlocated demand selects the dynamic stack. The callable owner
does not rediscover defer sites with a recursive AST walk or a second control
model.

Both forms select `f`'s private deferred entry when one exists. Transported
function values use one exact-signature typed deferred-entry registry. A
recover-capable function/literal registers its ordinary value and private
deferred entry when the value is formed; defer lookup falls back to ordinary
invocation when no entry exists. Registries are generated only for demanded
signatures and use no `any`, `unknown`, dynamic properties, or
`.call/.apply/.bind`.

Interface and provider deferred calls use equivalent private adapter/facade
entries. Source method/function signatures remain unchanged.

Fixed slots and the invocation-local dynamic defer stack both capture values at
the statement and drain synchronously in LIFO order on return or panic. They
preserve named-result mutation and panic replacement. `recover` one call below
the deferred entry receives no authority.

Native target control is used where structurally exact. Only genuinely
non-structural `goto` selects a linear statement state machine assembled from
already-created TS-Go statements. No CFG or control IR is retained.

## Selected Serial Concurrency Envelope

Ordinary translation rejects a reached `go` statement before lowering its
call: synchronous TypeScript cannot supply the required scheduling. A
consumer that owns the single-threaded entry can explicitly attest to an
inline execution envelope. Only under that contract a `go` statement evaluates the
callee and arguments in Go order and calls the exact `goSpawn` runtime
declaration; that declaration executes the operation immediately. `goSpawn` is
the single GoToTS runtime owner of this selected serial behavior. Its spelling
is not portable semantic evidence, and no target may reinterpret it as a
goroutine marker.

GoToTS selects this envelope before canonical output is sealed. The TypeScript
target neither chooses nor reconstructs it. This output is exact only for the
declared serial profile and cannot become input to a native-concurrency target.
A future profile for C#, Rust, or another concurrent target must select an
accepted Tsonic-owned neutral concurrency contract while the Go AST and checker
evidence are live, or fail before publication. Until that contract exists,
there is no native-concurrency canonical profile.

One `GoChannel<T>` identity owns capacity, FIFO buffered values, close state,
length, capacity, copy/zero behavior, and ready select operations. A send,
receive, range step, or select completes only when its result is immediately
determined by that state. An operation that would suspend in Go instead raises
an unsupported-execution error at the channel runtime owner, never a Go
panic. A deferred `recover` cannot turn the lack of a scheduler into an
apparently successful result. This includes a
nil-channel operation, receive from an empty open channel, send to a full
buffer, any unbuffered transfer, and a select with no ready case and no
default. Send on closed, receive from closed, and close errors preserve their
separate Go rules.

`select` evaluates operands once, identifies ready alternatives from the same
channel state, chooses one ready alternative with the runtime's fair chooser,
and commits it once. It installs no waiter or cancellation registration. The
runtime retains no blocked sender/receiver queue.

The channel exposes one narrow internal `$observeClose` capability so
synchronous context and signal providers can react to close events. It returns
an unregistration closure, reports an already-closed channel immediately, and
cannot transfer values, await readiness, or represent a blocked receive. It is
not part of source channel semantics.

An event-backed provider such as a timer or OS signal may register a host
callback internally while preserving its direct public Go call contract. This
TypeScript serial execution envelope is intentional and must not be described
as Go concurrency parity. Its generated channel shapes and operations express
only the selected serial behavior; they are not a portable concurrency fact
store.

Signal notification uses the existing directional channel contract. A host
event attempts one nonblocking send per registered channel; it does not create
a queue, start a goroutine or block the event loop. Stop removes that channel;
Reset removes only the selected signals across registrations, never unrelated
host listeners. Serial execution cannot preempt a synchronous Go calculation.

The Node profile exposes Go's mutable runtime.MemProfileRate and its heap
profile period in bytes. A zero rate disables new observations. An enabled
profile reports the selected Node memory snapshot, not Go allocator samples.
Under serial execution sync.OnceFunc, OnceValue and OnceValues share a single
completion or panic. A tuple carrier is not shared mutable return storage.
WithoutCancel carries parent values but never a deadline, done, error or cause.

The serial `sync.Map` provider indexes keys by their Go interface hash and
resolves collisions by Go interface equality. A fresh box of the same value
finds the same mapping. Nil keys are valid, and a present nil value is
distinct from a miss. Even a miss in an empty map hashes the key: an
unhashable dynamic value must panic. Lookup, insertion and deletion must not
compare unrelated hashes. Range visits at most one entry per key, permits
mutation by its callback, and stops immediately on false. A nil callback
fails only if a visit actually invokes it. Its order is
unspecified. A used map cannot be copied.

The Linux Node profile distinguishes a present empty environment entry from
an absent entry. Paths at the filesystem boundary are Go string bytes. One
directory creation is exclusive and does not create parents; recursive creation
is a different operation. Temporary directories replace only the last wildcard,
use private permissions, and retry only collisions. Permission changes use the
selected platform's mode bits, not the numeric layout of Go's FileMode.

Process creation, formatting and capture share one command state. Command
resolves a bare executable at construction using the calling environment,
rejecting implicit relative paths. It preserves the requested argument zero.
String reports the selected path or, on lookup failure, the original arguments.
Start consumes this state without a second path search.
CommandContext keeps
the supplied context, its cancellation error identity and the default process
kill callback. Cancellation before launch cannot create a process or consume
stdin. A deadline while blocked requires a host-enforced timeout; polling the
same Node event loop after the child returns is not a timeout. A completed
child cannot be signaled again by its recycled numeric process ID.

An executing child owns one host event loop, not a second Go scheduler. The
serial caller must be able to write a request and read a response before
closing stdin. A host-only worker in the same ESM module owns the real child,
its streams, deadline and termination. Launch, pipe I/O and wait rendezvous
through its private port. Only the Go thread invokes Go methods, including
output writers. A read returns available bytes before EOF, not an entire
process transcript. Output uses the same start and wait operations as explicit
pipes. Launch failure has no exit state; wait publishes the state exactly once
and distinguishes nonzero exit, signal, stream failure and wait-delay expiry.
Closing, failure and completed wait release the port and process resources.

## Provider And External Boundary

`@gotots/gostdlib` is a standalone, manually maintainable strict-ESM package.
Public subpaths mirror Go import paths and named exports preserve Go names:

```text
"strings" -> @gotots/gostdlib/strings.js
"io/fs"   -> @gotots/gostdlib/io/fs.js
```

Its public declarations preserve selected Go source arity. Host backends remain
private and do not alter public module names.

The selected `GOROOT` remains declaration truth. A provider certificate
exact-joins:

```text
Go package/object identity + go/types signature
    <-> public provider module/export
    <-> implementation owner and inspected target signature
```

The immutable certificate package contains no `go/ast` or `go/types` graph.
`internal/contracts/gostdlib/sourcecontract` is the sole focused owner that
interprets selected Go signatures as provider-boundary contracts; certifiers
and emitters consume that same owner. It distinguishes unnamed direct
callbacks from named callable values, describes interface methods, and resolves
typed provider protocols. No consumer repeats those decisions or moves them
into serialized documents.

A provider-defined callable type carries one certified synchronous target
effect. A canonical target callable records the inspected export effect; an
operation-backed callable records the effect of the certified `$project`
result. The compiler exact-joins that fact at every provider boundary. An
export, projection, facade, or kernel that can return a Promise is incompatible
and fails certification. No generated adapter, result inspection, or
source-type spelling repairs it.

`internal/contracts/externals/certify` is the sole transient owner that reloads
and exact-joins source declarations for an external-provider certificate. It
may read the selected Go AST and type graph while certifying; the finalized
external contract and every downstream consumer remain graph-free.
External module bindings use the same certified provider scalar ABI as
`gostdlib`; portable source redirects remain in the selected product ABI.
The compiler emits type-directed scalar conversion only around a module
binding whose provider and product carriers differ. The external certificate
therefore records the provider integer representation, not a product integer
or execution profile.

The provider source is independently built against one generated synchronous
certification harness. Every export's direct effect is independently
certified, and a linked product owns its separate demand-closed generated
runtime package. The harness and every linked product reject `Promise`,
`Awaitable`, `async`, `await`, execution schedulers, and channel waiter support
on provider-facing or generated callable surfaces.

Generated source never calls a provider kernel with extra source arguments.
When canonical generated values require conversion, guards, runtime tokens,
copy/zero operations, or a specialized generic implementation, the compiler
emits one static facade for that selected callable/type:

```ts
export function WalkDir(
  fileSystem: FS,
  root: gostring,
  visit: WalkDirFunc,
): GoError | undefined {
  return fromProviderError(
    provider.WalkDir(toProviderFS(fileSystem), root, toProviderVisit(visit)),
  );
}
```

The facade has the source value parameters. Required bridges and operations
are statically imported at module scope or closed over by private
compiler-owned helpers. No policy object, bridge set, capability function,
profile key, or recovery authority appears at a generated call site.

Provider-created interface values cross one certified static bridge preserving
nil, dynamic identity, method tokens, equality, and canonical callable ABI.
Generated inputs cross the inverse bridge only where representation differs.
Nested callbacks, tuples, containers, fields, and results follow the same
type-directed boundary rule. Missing or ambiguous conversion fails
certification; TypeScript assignability alone is not semantic evidence.

A provider interface certified as sealed-native is already one canonical
`GoInterfaceValue`; it receives no wrapper or open-interface bridge. Its
generated method-token contract remains the runtime assertion truth. Where a
TypeScript control-flow boundary must recover the sealed provider type (for
example an interface assertion or reflective interface-field assignment), the
interface-value owner emits a typed predicate that delegates to that canonical
contract guard and narrows to the certified provider type. It does not cast,
inspect host shape, repeat the method test, or introduce a second admission
rule.

A direct provider-owned Go struct remains one object identity across the
boundary, but each exported field is independently certified against its
selected Go field identity and type. A field whose provider and product
representations differ is projected at every semantic operation: reads convert
provider to product, writes convert product to provider, and field addresses
use one bidirectional pointer projection that retains the original Go address.
Construction converts each supplied field to the provider representation;
zero and copy use the struct's certified provider operations. Equal-
representation fields stay direct and acquire no adapter. The compiler may not
create a shadow struct, duplicate field state, infer a field from spelling, or
let the provider carrier leak into generated source semantics.

A generated named type whose basis is a provider/environment struct derives
its layout from that bounded contract, not from the provider's complete Go
underlying struct. Provider-private fields therefore cannot reappear through a
local `type Local ProviderType` declaration. The same declaration over a
generated dependency retains every underlying field, including unexported
fields required by reflection. Environment ownership is an indexed package
fact; package spelling and field-name filtering are not ownership evidence.

Direct source implementations have one certified pointer ABI. A pointer to a
named Go struct is the provider object itself: its object identity is the Go
location, reads observe that object, and writes use the struct's certified
stable-assignment operation so existing aliases observe whole-value
replacement. Every other pointee uses the provider-owned
`ProviderPointer<T> { value: T }` carrier from the runtime contract. Provider
source imports that carrier, never canonical Tsonic markers. At the generated
boundary, a provider result becomes one canonical `bindPointer` marker over
the provider identity plus exact read and write closures; nil remains
`undefined`. A canonical named-struct pointer input is loaded and passed as
the provider object. A canonical non-object pointer input is a typed
unsupported boundary until shared Tsonic owns an exact inverse external-
location transport contract. A detached wrapper, cast, identity cache, or
package-specific pointer rule is forbidden.

For example, under the product `number` profile and the provider `bigint`
profile, Go `runtime.MemStats.Alloc uint64` is observed as a generated `number`
but stored in the provider object as `bigint`. Reading performs the checked
provider-to-product conversion, assigning performs the reciprocal conversion,
and `&stats.Alloc` projects those same conversions over the provider field's
pointer. Conversely, `runtime/metrics.Description.Name string` remains a
direct string field. `unicode.RangeTable{LatinOffset: 5}` converts only the
`int` constructor argument; its equal-representation slice fields remain
direct.

The same rule governs a package variable supplied by a provider. For
`saved := runtime.MemProfileRate; runtime.MemProfileRate = 0;
runtime.MemProfileRate = saved`, each assignment stores the provider's
integer representation, not the representation of the incoming expression.
A qualified name and an imported identifier select the same checked variable.
Read-modify-write reads once in the product representation and stores back
once. Its address projects the original storage, never a local copy.

When a slice element has different provider and generated representations, the
boundary emits one typed, bidirectional slice projection. Reads convert from
provider storage, writes convert back to provider storage, and nil, length,
capacity, reslicing, append, copy, and ordinary pointer identity continue to
refer to the source backing store. An eager element copy is forbidden because
it loses observable Go aliasing. Ordinary equal-representation slices remain
the existing `RuntimeSlice<T>` with no projection, branch, or per-element cost.
The companion pointer-storage projection is a demanded runtime facet; ordinary
pointer runtimes do not carry it.
The projection is a runtime demand, not a provider-symbol exception. It owns
its contiguous-region operation explicitly: nil remains nil, while a non-nil
projected region raises the typed unsupported boundary until an exact projected
region exists. It may not inherit the direct slice's null backing, materialize
a detached array, or recover through a cast. A product claiming that operation
as supported must replace the explicit boundary with an exact projected-region
model and differential proof.

The provider's scalar ABI is a separate certified fact from the product's
selected integer profile. For a selected provider build, the runtime contract
records one provider integer representation and one native integer width. The
provider imports its GoToTS-owned scalar aliases from a provider-owned module;
it never imports product-selected scalar aliases from `@gotots/runtime`.
Provider implementations therefore strict-typecheck once against a stable,
exact ABI. For the 64-bit `bigint` provider ABI, `int64`, `uint64`, `int`,
`uint`, and `uintptr` are `bigint`; narrower integer aliases are `number`.

Generated static facades compare the source Go type's product carrier with the
certified provider carrier. Equal carriers cross unchanged. A differing
carrier is converted in the facade with typed TS-Go AST (`BigInt` plus
`BigInt.asIntN`/`asUintN`, or `Number` according to the declared `number`
profile tradeoff). The source-facing callable retains exactly its Go
parameters; no profile, policy, converter, or hidden scalar argument is added.
Host APIs that require JavaScript `number` receive it only at a provider-owned,
range-checked host boundary. Provider algorithms whose Go contract requires
64-bit arithmetic operate on `bigint` and never narrow through `Number`.

An aggregate is not a scalar conversion. Crossing an array or anonymous record
whose embedded integer carriers differ requires an alias-preserving aggregate
projection. Without that projection the provider boundary rejects it before
publication; it must not pass the incompatible value unchanged, cast it, or
copy it and lose retained field/element addresses. Matching aggregate carriers
and the existing scalar-field conversions remain valid.

A provider bridge is revised by the same exact interface-contract demand graph
as a generated concrete adapter. If a provider-created value of a base Go
interface can also implement another reached Go interface, the provider
certificate owns one static capability view:

```ts
function asProviderUnwrapper(
  value: ProviderError,
): ProviderUnwrapper | undefined;
```

The view parameter is the certified provider representation of the base Go
interface. Its non-nil result is the certified provider representation of the
target Go interface. Certification exact-checks both identities, the complete
target method contract, one synchronous view call, and the implementation
owner. The view implementation may use provider-owned classes or other static
provider facts; it may not inspect member spelling or host object shape.

When an environment operation consumes or creates a concrete value through
a Go interface, its required profile may bind the canonical concrete adapter
as a value. The source is a package type declaration, not a package variable;
the named adapter interface must be certified in that profile and implemented
by the exact concrete source type. Bind the existing constructor and type
predicate at the certified parameter position. For example, os/signal.Notify
must send a boxed syscall.Signal even when no individual signal was passed.
An unrelated implementation of os.Signal is not a syscall.Signal, regardless
of its String result. Do not manufacture dynamic type tokens in a provider.
For this slot the interface must have a direct ABI throughout its method
closure. Authenticate it in the required profile, but transport its original
boxes, including in slices and channels. A profile wrapper is not the box.

For a producer of a concrete pointer through an interface, the profile
explicitly selects a pointer factory instead of a value adapter. Its referent
must be a selected package record and its pointer must implement the exact
interface. A mandatory producer may have only result roots: for example
Wait has no parameters, and its sole canonical boundary is result zero.
The compiler binds the provider object as a pointer to that same
storage and constructs the canonical adapter. For example, Wait and Output
both return a nonzero child exit as an error with dynamic type *exec.ExitError.
Neither a matching message nor provider interface assignability establishes
that dynamic type. Consumers use ordinary Go assertions without a second
provider-specific type test.

Every exported capability view has one closed certified usage. A
`provider-internal` view supports a hand-maintained provider algorithm and is
never visible to generated bridge reconstruction. A `generated-bridge` view is
eligible for reverse Go-interface demand. It may certify either the ordinary
provider ABI or a selected provider profile's canonical representation. Bridge
construction selects the view whose complete certified base interface and
synchronous method contracts equal the active generated ABI; a demanded
contract with no exact candidate fails.
The compiler indexes only `generated-bridge` views; neither export naming,
TypeScript assignability, nor a source/profile spelling may choose a view or
promote a provider-internal view into generated output.

Only a reached source assertion, type switch, or certified facade guard creates
the corresponding bridge demand. Bridge reconstruction evaluates each demanded
view once per crossing, adds the target generated method tokens only for a
non-nil view, and delegates demanded methods through the stored typed view.
Absent capability evidence means provider-created values do not implement that
target; it never triggers inference. Same-name incompatible Go method
signatures are represented by exact TypeScript overloads, and capability views
for those mutually exclusive Go contracts must not both select one value.
Capability views and method tokens remain private bridge mechanics and never
change a translated source signature.

A provider-owned named callable has the source type-parameter arity and the
canonical direct callable representation. A provider-private callable ABI is
not a source type argument, default, constraint, or alternate public alias.
Certification derives that canonical representation for every methodless named
callable; no source-identity list selects it. A named callable with methods must
instead have an explicit operations owner, because erasing its nominal carrier
would erase observable behavior.
When provider parameter or result representations differ from generated ones,
the static provider facade owns one typed adapter at the crossing; ordinary
generated declarations and values never inherit the provider ABI.

Every provider boundary identity has at most one callable certificate. Its
transported callbacks and interface methods are all synchronous. Ordinary
direct provider calls that need no semantic protocol or concrete adapter use their regular binding
and require no duplicate profile. A Promise-bearing sibling, mixed-effect
certificate, or second callable certificate for the same identity is invalid.

Certification derives one total directional boundary-obligation set from the
selected Go signatures and the inspected provider project. Each source
parameter is inspected recursively for generated values that the provider will
invoke: named interface methods and callable values, including callables nested
inside another callable. Their direct effect is joined exactly to one ordinary
binding or one private facade certificate. A source result is an outward
conversion owned by that selected binding/facade; it never creates an inward
facade obligation by itself. Missing, duplicate, extra, asynchronous, or
wrong-direction certificates fail contract generation before source emission.
Emission consumes this certified set and cannot discover profiles one call
site at a time.

An unnamed function parameter is a directly transported callable. A named
function type is instead certified once by its defined-value representation;
every generated use renders that certificate's canonical underlying callable
shape rather than importing a provider-private alias or reclassifying the type
at each parameter. If a recursively nested callable shape has no typed path
representation in the current contract schema, certification rejects the
provider surface explicitly rather than flattening it into its outer effect.

Private provider facades have one certified support suffix after their source
parameters, receiver, and canonical value parameters. Its order is fixed:
interface guards, interface contracts, then provider-to-generated bridges.
Every support parameter has one named provider-owned marker type, and contract
generation exact-joins both the total arity and each ordered marker identity.
These are statically imported facade dependencies; they never form a policy
object or appear at a translated source call site.

Sorting is selected Go source. The checked comparator and the selected
toolchain's sort algorithm control comparison order and in-place swaps.
The internal reflectlite boundary requests length and swap from actual
boxed slices. Slice adapters explicitly override the two optional operations
of the boxed base. A slice adapter projects its exact descriptor; a swap uses
the element's declared storage and copy/assignment operations. An adapter
for a non-slice cannot supply this evidence. Neither ordinary unboxed
slices nor applications that never box slices require a new value carrier.
Provider callback profiles such as `strings.ContainsFunc` use their
canonical direct invocation ABI without additional source parameters.

For example, Go `io/fs.WalkDirFunc` remains one non-generic generated callable
type whose result is `error` directly. The provider may implement its private
visitor over provider `DirEntry` and `GoError` values, but the generated facade
statically bridges that private visitor to the canonical source type. It does
not expose `WalkDirFunc<Value = PrivateABI>` or require a generated use to
supply an implementation type.

Provider fingerprints use semantic member identities. A public computed
`unique symbol` member is keyed by the checker-resolved symbol and its project
owner; TS-Go's allocation-dependent display spelling is never persisted as
contract identity.

A provider recovery facet is an optional closed certificate for one exact Go
callable. Presence selects that provider's private recovery-aware entry for a
deferred call. Absence selects the ordinary source-shaped entry; it is not an
error and cannot trigger inference, a generated bridge-wide recovery method,
or a hidden argument. Public provider interfaces and ambient declarations
never contain recovery authority.

Representation-dependent provider generics use direct exact TypeScript when
possible. Otherwise a reached exact instance selects a private generated
facade/concretization or private provider kernel. Public/provider and generated
source callables retain source arity.

A private generic kernel is parameterized over the generated caller's certified
logical, storage, container-storage, and pointer facets. Those facets remain
caller-owned; they are not silently replaced with the provider's scalar
profile. A non-callable contract shape containing a Go type parameter is
therefore transported opaquely to the kernel, while a callable shell is adapted
recursively so its concrete non-generic parameter and result leaves still cross
the provider boundary. Only concrete source leaves outside a generic-owned
shape use ordinary provider scalar projection.

Every generic provider operation that assigns container elements receives the
complete caller-owned assignment algebra: logical copy, logical-to-storage,
storage-to-logical, zero when required, and enclosing-container conversion.
This applies equally to allocation and in-place movement. For example,
`slices.Clone([]Record{{Count: 1}})` allocates a new backing store and copies
each `Record` value; mutating the clone cannot mutate the source record merely
because both target slots once contained the same JavaScript storage object.
`slices.Delete`, `Insert`, `Replace`, and `Reverse` preserve backing aliases and
perform the same value assignments at existing locations. A kernel may not
move raw storage references as an approximation for Go assignment, and there
is no scalar-only sibling path.

A canonical provider parameter or result recursively projects containers and
profile-owned interface/callable leaves. A canonical leaf already expressed in
the generated ABI remains unchanged rather than being reboxed through an
ordinary provider-interface bridge. Thus `[]fs.DirEntry` projects every entry
through the selected `DirEntry` profile bridge, while canonical `error` values
accepted by `errors.Is` preserve generated `Is` and `Unwrap` method sets.

When a private generic kernel transports callbacks, its synchronous outer
effect and every synchronous callback effect are exact-joined to the public
provider binding. The kernel has the same Go identity, type projection,
capability order, and source value shape as the public operation. Selection
belongs to the exact private concretization. The kernel cannot introduce a
second effect profile or inspect callback results at runtime. An absent or
suspending kernel fails before source output is sealed.

A provider profile required by a certified semantic protocol or concrete adapter is
selected even when the generated interface ABI is already structurally direct.
Its parameter and result roots are independently rejoined to interfaces present
in the selected Go signature, and its synchronous method/effect contract must
match exactly. Structural ABI equality never bypasses a required provider
implementation route.

A non-required provider callable profile is still selected when an exact
parameter, result, callable, or scalar ABI differs from the ordinary provider
binding. The all-direct case bypasses the profile only when every boundary root
already exact-matches. This keeps constructor results and their stateful
representation on one profile key.

Each callable profile certifies the complete finite set of parameter and result
roots that its one target can transport. Selection derives the exact subset
whose ABI differs under the current compilation profile and converts only that
subset. For example, a number-based product may cross both `io.Reader` and
`encoding/binary.ByteOrder` into one `encoding/binary.Read` provider target,
while a fixed-64 product crosses only `io.Reader` into that same target. Every
selected root and its transitive interface closure must be certified by the
target; unused certified roots remain direct values. A missing root, an
uncertified interface, an incompatible callable effect, or more than one
matching target fails before emission. This is a static exact projection, not
a superset conversion, duplicate provider implementation, or runtime branch.

Stateful provider representations obey the same exact projection. If a
retained interface differs for any reason, including the selected scalar ABI,
the provider contract supplies one fully certified synchronous representation.
Matching remains an exact join over the complete retained-interface method set,
stateful method effects, and profile key. The compiler never ignores an effect
mismatch or admits a Promise-bearing stateful method.

Compile-only mode emits exact typed throwing placeholders and canonical
obligations. Linked mode uses certified provider facades. These are explicit
profiles, never fallback paths in one compilation. Publication requires every
reachable obligation to be implemented.

### Selected Environment Use And Provider Closure

A certificate proves linkage, not behavior. A certified provider binding whose
selected implementation still raises a typed unsupported boundary satisfies no
publication requirement. Reachable-obligation acceptance therefore extends to
provider-internal behavior: a satisfied generated obligation or a linked
certified binding is never, by itself, proof that the selected provider body
is implemented.

The provider manifest may additionally certify invocation transport for one
exact public provider member. This is not a source-call override and does not
change emitted signatures. Its independently versioned section names the
provider declaration root, and each record exact-joins one Go or facet identity,
module specifier, exact `.d.ts` path from that package export's `types` target,
exported target owner, static member, checked callable type, implementation
fingerprint, parameter ingress set, result-origin set, and an optional
closed-state role. For example, `sync.Map.Store(cache, key, value)` records
`cache` as the state carrier and `value` as a write, while
`sync.Map.Load(cache, key)` records a read from that same carrier. Reflection
metadata registration records its callback parameters as certified synchronous
inputs. The manifest generator derives declaration paths, target types, and
fingerprints from the inspected provider project; handwritten declaration
paths, target types, or fingerprints are forbidden.

State transport grants no global permission. A target may consume it only
after the selected call exact-joins the certified declaration node and exact
checked references prove one project carrier is closed: every
creation, alias, read, write, observation, and escape of that carrier must join
one certified operation. A read receives origins from every certified write in
that carrier component. An unrecognized use, ambient carrier, stale manifest,
wrong declaration file, overload ambiguity, duplicate target, invalid parameter
index, or conflicting semantic owner keeps the complete component conservative.
Provider names are never inferred from source spelling, and a local same-shaped
API receives no transport.

Every environment target selection—provider reference or facet, compiler
intrinsic, generated runtime facet, or explicit boundary—synchronously
observes its canonical `go/types` object at the root environment owner with
one closed monotonic use demand and exactly one implementation route before
the target is returned. A selection route that can produce an environment
target without that observation is invalid. Closed use demands are: type
contract, value, callable behavior, state, initializer, interface capability,
callback capability, and generated runtime facet. Repeated references
deduplicate the canonical definition while monotonically joining demand.

After the compilation fixed point, the root's immutable environment-obligation
projection carries, for every settled environment declaration: canonical
declaration identity, joined demand, sole implementation route, final
requirements and facets, and the exact toolchain, schema, provider, and build
digests. The projection is deterministic proof evidence. It is not a usage
ledger, side table, or second source model, and it is never read to drive
emission.

Provider certification assigns every behavior-bearing binding and private
provider facet exactly one mechanically derived implementation disposition:

- `implemented` — exact behavior is supplied and certified;
- `profile-boundary` — one named selected profile intentionally excludes the
  behavior;
- `placeholder` — a typed throwing boundary that is never publishable when
  used.

Dispositions and private dependencies come only from the strict checked
provider project: every value-level reference in a checked implementation body
is conservatively retained as a dependency and resolved to its exact symbol;
type-only references create no behavior edge; interface, callback, and host
operations terminate at certified capability or host boundaries; an unresolved
dynamic call or ambiguous symbol fails certification. Canonical placeholder
identity derives from checked caller/symbol evidence, never a free-form
string argument.

A provider facet may separately certify the concrete result type produced by
one of its operations when the public Go contract intentionally widens that
result. The result export is a distinct facet target with its own exact export
identity, implementation owner, target fingerprint, and implementation sites.
Certification exact-joins the selected operation member's checked return type
to that export's checked type symbol; assignability, display spelling, and a
shared implementation file are insufficient. For reflection metadata,
`ReflectTypeMetadataOperations.$create` therefore returns the certified
`RuntimeType`, while ordinary Go-facing uses may still widen that value to
`reflect.Type`. Generated declarations and callbacks retain the concrete
result target until an authored Go contract performs that widening. A missing,
foreign, or stale result target fails provider certification before emission.

The used-provider closure is computed from the provider-routed settled roots
through certified implementation dependencies and capabilities under one exact
build and provider profile. Every join is by canonical identity and reports
both one-sided residual lists on mismatch. Compiler-intrinsic and
generated-runtime-facet rows join their existing artifact owners and must not
also demand a provider body; a dormant provider catalog entry for such an
identity stays outside the closure. Unused catalog entries remain outside the
closure; extra closure rows are invalid. Closure construction is linear in
nodes plus edges.

Product sealing fails on any used `placeholder` and on any used
`profile-boundary` whose exclusion the selected product profile cannot prove
statically; runtime non-execution and argument-value guessing are not proof.
The publication scope is the exact settled closure, not the entire standard
library.

## Package, Runtime, And Target Output

### Project Configuration And Source Implementations

One versioned project-local `gotots.json` is the configuration truth owner.
The command selects it with `-c` or `--config`; omission means exactly
`./gotots.json` in the invocation directory. No parent, home, global, ambient
environment, emitter-local, or package-name configuration path exists.
Relative source, implementation, output, and report paths resolve from the
configuration file's directory. Resolution order is typed defaults, project
file, then explicit CLI values. Unknown fields, versions, identities, and
conflicting owners fail.
Implementation contracts may live in the consuming project, a sibling checkout,
or any explicitly selected absolute location. Their location conveys no
semantic ownership: each contract owns source paths relative to its own
directory and is selected only by canonical package, module/version, build,
and compilation evidence. Repeated `--package-implementation` values replace the configured package set.
`--implementation-root` selects the single callable source directory.

The resolved project is split before compilation into immutable loader,
compilation, implementation, and output contracts. Emitters receive only the
typed compilation and certified implementation contracts; they never read
JSON, flags, paths, or environment variables. The semantic project digest
includes the semantic Go and TS-Go identities, build and compilation profiles,
implementation contract, and source digests. It excludes selected
executable/cache paths and output/report paths.

The output contract is canonical strict ESM source. Project assembly writes a
root `package.json` with `type: module` and the exact selected physical package
dependencies (`@gotots/runtime` and any selected certified providers).
Every generated module outside the runtime package imports runtime declarations
through the canonical `@gotots/runtime/*.js` package identity, never through a
relative path. Runtime-package modules may use relative imports within that one
package. This keeps generated source and certified provider implementations on
one nominal TypeScript identity even when the installed package is a symlink to
the emitted runtime directory.
`@tsonic/core` is omitted because TSTS supplies that authoritative virtual
module rather than resolving a physical package. Top-level await is never made
valid by rewriting generated modules as CommonJS. GoToTS prints and seals that
source, but does not fabricate `@tsonic/core` declarations, emit a target
`tsconfig`, or invoke a TypeScript checker that lacks TSTS's authoritative
virtual marker modules. TSTS checks the exact immutable canonical source, finalizes every
selected marker fact, and the selected target then strict-typechecks the
executable artifact. The configured output directory is compiler-owned and is
reconstructed through a staged replacement; a successful build cannot retain
an artifact from an earlier canonical build.
The output transaction removes scratch only after successful publication. If
compilation, contract verification, printing, or installation fails while its
staging directory still exists, that exact directory is retained outside the
published output and its path is carried by the returned typed failure. A
failure therefore preserves the immutable protocol, generated source, and
verification scratch that produced it without exposing a partial build as the
selected product.

Compilation-scoped generated support definitions retain their full semantic
artifact identities. Physical paths expose only semantic family and exact
source/type ownership. Closed generated-support families whose definitions
share one runtime contract use bounded readable semantic modules. Maps use
`support/maps.ts`; interface adapters are partitioned beneath
`support/interface-adapters/` by their one associated package when exactly one
is present, or by language/composite type family otherwise. Placement never
claims that an anonymous composite is declared by an associated package. Every
definition keeps its full injective semantic export name. Source-owned generic
concretizations may use one readable module
per exact source declaration because that declaration is already the real
semantic sub-owner. A large owner is divided only by such a real semantic
sub-owner already present in the source/type graph, never by a digest byte,
arbitrary numbered shard, or output-size accident. Lexical artifacts remain
with their lexical owner.

A provider-profile interface bridge is keyed by the exact bridge shape that
GoToTS emits: source interface identity, selected protocol position, and every
transported method's member and effect. Provider module/export ownership and
an aggregate provider-target fingerprint are certification evidence for the
provider declaration, not facets of that generated bridge. Equivalent
re-exports therefore reuse one bridge; a changed transported member or effect
creates a different bridge. The export name uses the source interface plus a
compact readable profile description. The complete bridge descriptor remains
the internal key and may not be copied into every identifier.

The physical layout is therefore bounded by selected semantic/source owners,
not digest buckets or arbitrary counters. Every definition, dependency,
revision, and observable fingerprint remains keyed internally by the full
artifact owner. Readable paths are placement only and never semantic identity.
Real path/name collisions add the shortest deterministic source-derived
qualifier. This layout uses no runtime registry, dynamic import, bundler
dependency, erased lookup, digest-sharded fallback, or hash-named support path.

Project schema 6 selects distribution, source, go, semantics, providers,
implementations, output and tools. The distribution root and tool paths are
operational, not semantic. One source pattern and root mode select the Go
program. Shared declaration inputs (implementations.certificationSources)
and whole-package contracts (implementations.packages) are exact path lists.
The optional implementations.root (--implementation-root) selects a dedicated
callable source directory, never a list of contracts. Prior project schemas,
implementations.bundles, implementations.callables, their flags, and the
single-function override command are errors.

An optional `implementations.execution` declaration selects consumer-owned
assumptions, not a general-purpose accuracy switch. The CLI equivalent
`--execution-implementation` takes the path to one complete declaration.
The resolved project carries the declaration by value into the compiler
worker. Its package selector, root mode and sourceProgramDigest must match
the selected program, including the toolchain and build profile. Recheck
before emission and implementation authoring. An explicit source change
requires the consumer to review the assumptions again; no automatic repin.
The execution choice participates in the semantic digest.

`boundedIntegers` is `none`, `native` or `all`. The consumer asserts that
every reached operation on the specified 64-bit domain (native aliases or
native plus fixed aliases) is exact with the number carrier, including
intermediates, conversions, keys, shifts and bit operations. Fitting a final
result in 53 bits alone does not establish this. The corresponding internal
ABIs are `bigint`, `fixed64-bigint` and `number`. `goroutines` is `reject` or
`inline`. The two promises are independent. Without a declaration there is
no bounded domain and no permission to inline. Empty, stale, malformed and
redundant declarations fail. Neither `semantics.integers` nor `--integer` is
a supported input. The compiler verifies identity, not the truth of the
consumer's promises about its inputs or execution environment.

An execution declaration can also supply `enclosingIndex`, with a
project-relative TypeScript `source` and its lowercase SHA-256 `sourceDigest`.
The factory module must export exactly `createEnclosingIndexes`. The compiler
calls it once per selected output in a generated support module. Only
modules owning enclosing projections import the resulting generic factory.
Each concrete projection instantiates that factory independently with
the exact key storage and enclosing pointer types. Its index must implement
`set(key, parent)` and `get(key)`, returning the registered parent or undefined.
Changing or sharing an owner must never return an unrelated location.
The source-bound contract covers all operations, including replacement
through the same key, recovery through multiple enclosing types and key
lifetime. No other table or source operation uses the factory.

The module is a strict, side-effect-free-at-import implementation checked
with the generated consumers and subject to the same executable source
policy as callables. Missing use, stale bytes, an incompatible factory,
additional exports, or a collision fail before publication. A selected
implementation never retries with the ordinary index.

The loader owns one immutable selected-source snapshot before emission starts.
Its canonical digest covers every translated source package's stable package
and module identity, selected Go syntax, checker-selected effective per-file Go
version, selected non-Go source bytes, selected embedded-file bytes, and the
explicit build profile. Inputs are ordered by stable logical identity; checkout,
module-cache, and temporary paths are not identity. Provider and toolchain
contracts retain their existing independent fingerprints. The command layer
consumes the loader digest for output identity and never rereads source or
constructs a second approximation.

In that directory each .ts module targets one exact source package.
Output mirrors its relative path below implementations/. By default a directly
exported, named function with a body has one attached JSDoc @go tag. The selector
is the full import path, # and Func, Type.Method or (*Type).Method, matching
the declared receiver (not alias or promotion). A trailing kernel with one or
more operation selectors requests the generic kernel ABI. No selected body
is lowered to infer operations or dependencies. Example:

    /** @go example.org/project/core#(*Arena).New kernel zero:T */
    export function arenaNew<T>(...) { ... }

Derive dependency edges from the authored TypeScript itself. The pinned
TypeScript binder identifies each import and local declaration by its actual
declaration site. Follow references from an implementation export through
private helpers, including recursion and function values. Import aliases and
namespaces are local names, never target identities. Resolve a generated
export by the canonical module path and actual allocated export, and a
method by that specific receiver and allocated member. Submit the exact
declaration to the ordinary demand scheduler. A reference to a different
replacement, in this module or another, demands that replacement's exact
Go binding. Cycles are ordinary declaration edges, not recursive expansion
of replacement bodies.

Check the original module digest, syntax, binding and source restrictions
before selecting declarations. From the contracted exports, keep the union
of reachable private functions, interfaces, type aliases and import bindings.
Remove unreferenced list elements in the pinned TypeScript AST, including
individual unused names in a live import. Materialize that selection with
the official printer, never source edits. Strictly check the selected
project with its real generated dependencies before publication. There is no
manual dependency list or inference from the replaced Go body.

For example, if the original A calls B and B calls C, replacing A with a
constant drops both calls and any otherwise unnecessary files. An authored
A passing an imported B to a new helper restores B and its ordinary demands.
If B itself is replaced, only its replacement determines B's body edges.
An independent caller, signature, Go package initializer or explicit root is
not an edge of the discarded body and remains in force.

For a whole Go file's callable bodies, put one @goFile on the first exported
function. Its selector is the full Go import path, #, and the exact basename
of a file in the package's selected Go inputs. An unannotated export now
declares the identically named package function in that file. Methods,
renames and kernel ABIs use the same explicit @go selector as above.

    /** @goFile example.org/project/core#logic.go */
    export function And(left: boolean, right: boolean): boolean { return left && right; }
    export function Not(value: boolean): boolean { return !value; }

File selection is a closed set, not a glob or a new emission path. Authoring
and independent source binding must agree on every named function and
method body in that selected file, including private ones. Missing, extra,
duplicate, moved or excluded declarations fail. An initializer is not a
callable: package startup, state, constants and type ownership remain with
Go. The package contract is required to replace those. Every selected callable
must still have a live binding; the selector never forces
dead declarations into the program.

Only the selected Microsoft parser supplies attached tags and export names.
Private helpers need no annotations. A module is exact by default. A different
equivalence claim must be explicit in the adjacent <stem>.envelope.json.
An optional adjacent <stem>.d.ts supplies local certification evidence.
Symlinks, orphans, malformed selectors, unresolved targets, duplicate
ownership, or unclaimed function exports fail. No implementation executes
to discover replacements.

gotots implementations update binds all selected declarations in one load,
reports changes and atomically writes implementations.lock.json under the
root. Review changes before committing. gotots implementations check is
read-only. The lock records sorted modules and claims, exact implementation
digests, build and source evidence. Build cannot renew a stale lock, admit
additional or missing files or substitute a different declaration. Selection
does not prove behavioral equivalence; staged verification and independent
comparison with Go remain necessary.

A certified source-callable implementation replaces only the executable body
of one exact source declaration. Its contract joins the load-owned selected
source-program digest, module/package/version, build and compilation profiles,
canonical Go declaration identity, stable Go signature, the SHA-256 digest of
the canonically formatted selected Go body, selected generated variant,
authored module/export, authored source digest, and equivalence envelope. Any
selected semantic-source change therefore fails the post-load join and
requires the manual equivalence proof to be renewed. The declaration body
digest remains localized diagnostic evidence; it is not complete freshness
evidence. The source-contract layer owns canonical body formatting and hashing;
emission consumes that digest and never imports a Go formatter. The declaration owner binds the source-facing
name to the statically imported authored function. A module value is a typed
constant and a method is a typed static readonly member. Both contain the
same function object as the authored export, never a forwarding function.
Go signature projection is independent of that export; neither inference
from the initializer nor a cast establishes the contract. The final staged
TypeScript project independently exact-joins the checked binding and authored export before either can
be printed. The join compares generic arity, parameter cardinality and checked
parameter/result types; local TypeScript parameter names are implementation
detail at every nested callable depth and are not ABI evidence. The semantic
join requires bidirectional checked assignability after exact generic arity and
parameter cardinality checks.

An authored callable module is a body provider, not an independent
initialization channel. Its source-file scope admits only bound imports,
interface declarations, type-alias declarations, and function declarations,
including private helper functions. Side-effect-only imports, executable
top-level statements or
declarations, unchecked `as` or angle-bracket assertions, non-null assertions,
TypeScript diagnostic-suppression directives, and explicit or inferred
semantic `any`/`unknown` fail in the one staged TS-Go project before the ABI
join. The inspection uses checked AST/type evidence, returns closed violation
kinds, and does not reparse, recheck, classify semantic meaning by spelling, or
patch text. Its closed checked denominator includes value expressions and type
nodes plus their union/intersection/template members, alias and reference type
arguments, index types, and callable parameter, result, and constructor
signatures for callable values that are stored, passed, or returned; a function
value cannot hide a dynamic result. At a direct invocation (call,
construction, or tagged template), the callee value, each authored argument,
and the selected result are checked independently. An unused broad formal
parameter on an ambient overload is not authored dynamic transport.
Diagnostic-suppression lexemes are the single lexical denial: they
are read from the exact immutable source text embedded in TS-Go's official AST
evidence, never from a filesystem reread. Their presence anywhere in an
authored contract is outside the admitted source envelope.

The project may select sorted config-relative `.d.ts` certification sources
needed by every authored implementation. A package or callable contract may
add sorted contract-owned sources private to that bundle. Preparation hashes
the shared and local declaration snapshots into each affected implementation
certificate; their absolute paths and digests cross process boundaries as
sealed evidence. Verification rechecks each digest and materializes only the
declaration environment required for the isolated strict project. Callable
verification content-deduplicates byte-identical declarations in scratch.
Certification declarations never become generated output, runtime
dependencies, or an alternate semantic owner. Missing, changed, executable,
escaping, duplicated, unselected, or unsealed sources fail before printing.
An exact certification declaration may expose `unknown` as its authoritative,
type-safe public boundary; that declaration is not executable recovery.
Explicit `any`, assertions, non-null assertions, and suppression directives
remain forbidden. Inferred dynamic-transport inspection runs over the authored
executable module and every value it actually transports, not recursively over
the selected ambient declaration graph. Thus an ambient callback's `unknown`
result or a referenced standard type's broad default cannot be mistaken for an
authored escape, while storing, passing, returning, or consuming such a value
inside the implementation still fails at the executable owner.

The callable contract admits ordinary synchronous functions and methods,
plus explicit generic kernel variants. Every receiver is the first argument. The selected Go call site
owns a value receiver's ordinary copy; pointers keep identity. A method
value captures its receiver normally and a value invocation still copies its
captured value each time. Non-exported bindings expose their exact contract
through an exported function type, never a public runtime shim. Directly
inspectable exports use their checked declaration. Both shapes use the same
staged arity and two-way type comparison. A declaration may be visited through more than one internal
representation. The callable owner uses the joined selection for all
artifact revisions, including during disjoint package contract inspection.
An ordinary generic replacement has no implicit operation requirements.
A kernel selection requires a generic Go declaration and a nonempty,
duplicate-free list of operations. Each selector resolves against that
declaration: zero:T and binary_add:T bind the named type parameter;
map_construct:m and map_construct:s.entries bind the checked generic map
parameter or field of a named receiver or parameter. The map factory accepts
the element zero. The standard generic operation owner projects capabilities
in canonical ABI order, independent of annotation order. Unknown operations,
non-generic operands, and wrong roles fail. No source implementation selects
a second variant or carries through unused operations from the original body.
Callable lock module schema 6 binds the authored source digest, not a
user-supplied edge inventory. The binding snapshot includes the selected
authored modules without loading generated files from an earlier build.
An imported reference may introduce a new source dependency; the old
body supplies no authority. Only the normal compiler owns export names
and method placement. Import binding uses that same reservation before
the first declaration is emitted. The compiler never lowers the selected
Go body, even during contract discovery.
A source-variant contract cannot suppress a kernel ABI
required by retained ordinary TypeScript consumers or accepted neutral marker
contracts.
The final exact-consumption gate rejects an absent or second selected target.
Recovery-aware deferred
entries remain unsupported until their private implementation ABI is specified
and certified; they never fall back to a dynamic adapter. A package selected
for atomic replacement cannot also own a callable-body replacement. Every
configured callable must be consumed exactly once, every authored module must
export exactly its declared implementation set, and target paths must be
disjoint from generated and package-implementation paths.

A certified source implementation owns one exact source package's final target
module set. GoToTS certification joins canonical Go module, package, version,
selected build and compilation profiles, exact export identities,
implementation source digests, and the equivalence envelope. It
strict-typechecks the authored implementation project and structurally joins
the complete ordinary and installed canonical sets without inventing marker
declarations. TSTS checks both immutable canonical sets with its authoritative
marker modules and finalized facts. The selected target then lowers and
strict-typechecks both executable sets under one final module-resolution and
strictness contract. The installed target check is the authoritative proof
that every generated consumer accepts the replacement. TypeScript display text,
parameter names, and package-private representation shape are not semantic
package contracts and must not be compared as if they were. Selection is
settled once before target files are sealed. The final file set replaces the
complete generated package module set atomically; no generated body, package
state, initializer, compatibility wrapper, or fallback for the selected
package may survive. References keep the ordinary package assembly path and
source-facing contract.

Certification has two resource-disjoint lifecycle types. Preparation validates
the configured build/compilation profile, strict-typechecks and inspects every
authored TypeScript project, and seals package/file claims before the product
Go graph is loaded. The prepared value contains no loader package, Go syntax,
or checker graph. After loading, one join validates those sealed claims against
the exact selected module/package/version, build profile, and private Go-file
membership and produces the only certificate accepted by emission. Provider
certification follows the same prerequisite-first ordering, but authored
source-implementation preparation runs first so its TS-Go process also cannot
overlap the retained provider graph. A TS-Go certification subprocess may never
overlap an unrelated retained provider or whole-product Go syntax/type graph
merely because its result will later be joined to that graph; moving independent
preparation after either heavy owner is a lifecycle violation, not a permitted
memory tradeoff.

Replacement uses two compilation sessions, not a filter over an assembled file
list and not rollback within one mutable graph. The first session settles the
ordinary canonical program solely for certification. It captures the complete
ordinary target set, immutable observable contracts for selected-package source
artifacts, and each contract artifact's exact outgoing support request graph,
accepted representation requirements, and observable dependency edges. The
deterministic name and
generated-support identity registry is transferred as the one identity owner
from the completed first session to the final session. The sessions never use
it concurrently. Artifact revisions, liveness, builders, placement, requirement
scheduler state, and emitted declarations are not transferable. The first
session's remaining state is then discarded.

A fresh final session starts with empty artifact, liveness, applied-requirement,
representation, placement, and target-builder state after taking ownership of
the one canonical name/support-identity registry. Before any final consumer is
emitted, it atomically installs the complete captured set of accepted
selected-package requirements in a separate immutable certified-selection
ledger. That ledger answers representation queries such as whether an early
`T{}` consumer must use canonical storage, but it never queues an owner,
schedules a declaration, or materializes output. Only requirements discovered
from final-session consumers enter the liveness scheduler. All requests for a
selected owner are checked for ownership as they arrive. Provisional consumer
revisions do not extend that owner's immutable selection. At quiescence, before
sealing, each selected owner's live requirements must be a subset of the
certified set; a new or foreign requirement fails instead of changing an authored contract,
while a certified capability unused by the final graph remains inert. When a
final consumer requests a selected-package source artifact, the source owner
publishes the captured
observable contract with no body, storage, initializer, class contribution, or
target declaration and reinstalls only that contract's captured outgoing
support requirements and observable dependency edges. A dependency whose
provider belongs to any selected replacement package is satisfied by that
authored package transaction and is not replayed as a generated source edge;
generated support and source dependencies outside the replacement set remain
exact. Selected-package source code is never traversed for body translation in
this session. The shared
checked program may be read only to index top-level declaration identity and
locate a captured source owner; neither operation emits a request or
representation. Therefore only requirements consumed by the final graph can
materialize shared support artifacts. All selected source-implementation
bundles form one replacement transaction. After final quiescence, every public
consumer is rebound while the complete final file set still consists only of
compiler-owned, inspectable TS-Go ASTs. Only after every bundle has been
rebound may the compiler remove all selected generated package module sets and
install all authored opaque TS-Go ASTs. Installing one authored bundle before
rebinding another is forbidden: an authored official source file is an output
artifact, not input to a later compiler transformation. The first session's
ordinary target set remains certification evidence. For example, `ErrOverflow` retains its
exact value contract without generated storage, while a private `worker`
reflection descriptor requested only by a Go body cannot enter the contract
session or the final graph. A genuine final consumer of a private type must
be satisfied by an exact body-free private contract module. Transferring either
session's artifact or liveness state, late import deletion, output-path
filtering as liveness, same-session withdrawal, and private generated runtime
shims are forbidden. The transferred registry may retain canonical interned
contract facts but cannot schedule or materialize output. The
certified-selection ledger owns only immutable replacement capabilities; the
final requirement scheduler remains the sole liveness owner. Sharing either
artifact graph, scheduler queue, builder, liveness ledger, or emitted
declaration is forbidden.

Generated-contract verification is a post-compilation transaction. The final
compiler session emits the ordinary certification set, installed set, and
expected package/export identities into the official encoded handoff and then
exits. A fresh verifier process materializes and exact-joins those two sets,
closes, and promotes the immutable plan to a printer-only type. The final
printer starts only after that promotion. A source-implementation certificate,
TS-Go client, source graph, target node, or callback cannot cross this boundary;
GC, memory-limit tuning, and retries are not substitutes for lifecycle
severance.

Registry transfer preserves semantic identity, not allocation identity. A
generated contract fact recreated by the final session exact-joins the
registry's existing fact by stable key, source owner, type arguments,
signature, placement, and lexical anchor, and the registry returns its one
canonical artifact. Equality of Go wrapper pointers is not evidence. The same
stable key with any differing semantic field fails closed.

Before ownership transfer, the registry deletes every first-session
observation set: interface transitions, adapter/bridge reachability,
provider-capability demands, reflection demands, and value-operation demands.
Those are liveness inputs, not identity facts, and the final session must
derive them only from its own consumers. Transfer and final-session claim are
each single-use operations.

For callable exports, final surface validation is signature-exact rather than
name-only. GoToTS preserves the selected Go signature in ordinary canonical
callers and first exact-joins the generated, declared, and installed export
identity sets. TSTS is the one owner that compares the generated and authored
canonical parameter/result types under the authoritative virtual marker
modules. For example, Go
`Read(*int) int` requires authored
`Read(Pointer<int> | undefined): int`; authored `Read(number): number` is a
target-specific optimization and is rejected at this canonical boundary.

Each authored bundle contains exactly one executable package assembly.
Surviving imports of its public exports are rebound to that assembly in the
typed target AST. The set may additionally contain only the finite body-free
private contract modules still named by generated support artifacts. Each
private module is bound to one selected Go source-file identity, exact-joins
the imported private names to its checked exports, and contains no runtime
statement. It is not a retained generated body or a general forwarding shim.
An absent, extra, executable, value-imported-private, or profile-mismatched
private module fails before output is sealed.

Authored implementation source is not copied as output text. Pinned TS-Go
parses it, returns its official external AST encoding, and that typed
`SourceFile` is carried to the same `printNode` path as generated nodes. The
compiler never patches or reparses printed output.

An implementation may use private native JavaScript storage and a declared
equivalence envelope. The envelope is admissible only at the package contract
owner and must name every intentionally relaxed observable. Exact public
types, source arity, deterministic behavior, equality/collision obligations,
and failure boundaries remain mandatory. If a value escapes the proved
envelope, certification fails rather than silently selecting the replacement.

Each Go package emits deterministic ESM modules plus one package assembly.
Mutable package variables live in one state module. Checker
`types.Info.InitOrder` and the package import graph determine package and
program initialization order; target import order does not.
Each state field carries the value's storage representation, not its public
value wrapper. Reads, writes, initialization, and addresses use the same
storage projection owner, so a later-demanded struct storage facet revises the
state declaration and every dependent artifact together.
Compiler-supplied `//go:embed` values initialize their owning package storage
before source initializers through the same package-state assignment path.
String payload materialization preserves every Go byte, including NUL and
invalid UTF-8, rather than interpreting payload text as Unicode source.

The package assembly exports the exact observable contract of each exported
Go declaration. That contract contains the source-facing binding and any
demand-created associated representation binding required to use it across a
package boundary. For example, `type Item struct { Value int }` exports only
`Item` until a reached pointer or container operation materializes
`Item$Storage`; the assembly then exports both from the same defining module.
An exported non-generic Go interface always publishes its canonical runtime
contract and guard with the type (`Reader`, `Reader$contract`, and
`Reader$is`), because cross-package type assertions and reflection observe
those value bindings. A selected authored package must implement that same
closed public ABI; consumers never import the retired source module for them.
Private kernels, temporaries, and undemanded representation facets are never
published. The declaration handler owns this set; the package assembly does
not infer it from spelling or scan printed statements.

Generated support is GoToTS-owned under `runtime/` and demand-created. The
same physical runtime package is linked into generated code and `gostdlib`,
so class identity, panic carriers, maps, slices, pointers, channels, and
interface tokens are unique.

The runtime package manifest maps each public `.js` subpath directly to that
same `.js` path. This one stage-neutral export lets NodeNext resolve the
corresponding `.ts` file while canonical source is being checked and the
co-located `.d.ts` declaration after JavaScript emission. A manifest must not
name declarations that do not yet exist in the canonical source tree.

Every target file is built from exact generated bindings for the pinned TS-Go
external AST protocol. The encoder validates required fields and discriminants.
Pinned TS-Go decodes, constructs real nodes, and prints. No target text exists
before printing, and no post-print mutation is allowed.

For a constructed file, SourceFileData is exactly the scalar and reference
input of Microsoft's external source-file encoder. Its original text is the
emitted input text. Declaration detection, module indicators, resolved imports,
content mapping and mapped diagnostics are owned by the checked program.
Only the checker's opaque source file can carry those records; a caller
cannot manufacture them or supply a value the encoder would silently drop.

Compilation, source-implementation contract verification, and printing are
separate process lifetimes. The parent command owns one unpublished output
transaction. A compilation worker loads and checks Go, settles the complete
target file set, provider closure, source digest, and semantic digest, and
encodes every file into the pinned official TS-Go external-AST protocol inside
that transaction. When a source implementation is selected, it also encodes
the ordinary contract set and flattens the expected package/export identities.
The worker then exits. Only after its process has terminated may the parent
start a fresh external TS-Go generated-contract verifier. That verifier
materializes and exact-joins the ordinary and installed sets, then exits. Only
the resulting verified plan may start a fresh external TS-Go printer.
Consequently the compiler, contract-verifier, and printer memory peaks cannot
overlap under their one hard process-tree budget.

The digest-sealed encoded protocol plus a constructor-validated handoff is the
only state crossing those process boundaries. Neither is a semantic IR, and
neither contains a source AST, `go/types` object, emitter session, certificate,
mutable TS-Go node, callback, or target text. The handoff records the distinct
worker process identity; an in-process handoff is invalid. The verifier and
printer each consume one bounded encoded file at a time. Temporary protocol,
verification, and worker artifacts are removed before successful publication
and never appear in the output manifest. Each payload is exact-checked before
verification and again before final printing.

Starting either TS-Go consumer before the compilation worker has exited,
starting the printer before generated-contract verification has closed, or
bypassing plan promotion is forbidden. So are retaining compilation state in
the parent, printing during semantic settlement, retaining all printed text,
using encoded bytes as a second decision model, or recovering semantics from
the wire payload. Encoding, verification, or printing failure produces no
published output and leaves the previous completed output unchanged.

## Complexity And Failure

Ordinary source growth must produce proportional target growth. In particular:

- concrete/interface calls are constant-size in implementer count;
- generic direct bodies do not grow with call count;
- concretizations grow with distinct necessary exact instances;
- provider facades grow with distinct selected boundary contracts;
- fixed-point work is bounded by changed artifact facets and reverse edges;
- runtime source is independent of runtime value count.

Unknown syntax, missing checker evidence, unsupported representation,
unbounded concretization, unresolved provider conversion, non-convergence,
schema drift, or blocked strict typing fails with a typed diagnostic at the
owning construct. There is no heuristic recovery, compatibility path, dynamic
semantic dispatch, or threshold increase in place of a fix.
