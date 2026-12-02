# The bars

Conduit is measured by five automated checks. All their data is generated
from fixed seeds; nothing is downloaded or hand-collected. Each runner
prints pass/total and exits 0, because these measure progress. Unit tests
(`make test`) are separate and must always pass.

| bar | runner | what passes |
|---|---|---|
| accept/reject suite | `make suite` | 5,000 programs, each accepted or rejected with the exact code and `line:col` |
| cross-check | `make diff` | 3,000 random expressions: engine and reference interpreter agree exactly |
| replay | `make replay`, `make replay-full` | 10M recorded messages replay byte-identical at 1, 2 and 4 threads |
| constant memory | `make bench-full` (B02, B03) | 10 GiB of XML transformed under 64 MiB, with ≤ 4 MiB growth from 1 GiB |
| budgets | `make bench`, `make bench-full` | 13 numeric budgets in `bench/budgets.json` |

The rule for moving on: a task that touches a phase is done only when no
bar that passed before it now fails.

---

## 1. Data

| input | generator | size at full scale | pinned by |
|---|---|---|---|
| suite programs | `internal/suite` | 5,000 files | digest in `internal/suite/suite_test.go` |
| cross-check corpus | `internal/xcheck` | 3,000 items | determinism test |
| orders XML | `cdgen xml` | 10 GiB (≈22M records) | 1 MiB digest in `internal/gen/gen_test.go` |
| recorded messages | `cdgen messages` | 10,000,000 lines (≈3 GB) | 10k-line digest in `internal/gen/gen_test.go` |
| large programs | `cdgen program` | 100,000 lines / 64 MiB | lexes cleanly (test) |

Generators use their own splitmix64 source (`internal/rng`), so output is
identical across Go versions and platforms. Record `k` of every generator
depends only on the seed and `k`.

---

## 2. Accept/reject suite

5,000 programs: 36 hand-written (`tests/suite/hand/*.cdt`) and 4,964
generated. The first line of each file is its expectation:

```
# expect: accept
# expect: reject E0303 16:16
```

The compiler must report exactly that: no error for accept, or the first
diagnostic (docs/SPEC.md §9.1) with that code at that line and column.
Any other answer fails the case. There is no partial credit for the right
code at the wrong column.

### 2.1 How generated cases are made

Each generated case starts from a random valid program: an input schema in
json, xml or csv with 3 to 8 fields (scalars, an optional note, a list of
strings, a list of nested item records), an output schema in json or csv,
a map with 1 to 4 typed `let` bindings built by a typed expression
generator, an `emit` (sometimes inside `if ... else skip`), and a flow with
an optional `parallel` step. Layout varies: CRLF line ends, a BOM, tab or
space indentation, comments, Unicode in strings.

68% of cases then get exactly one injected error from one of 52 kinds,
about 64 cases per kind. The generator writes the source through a builder
that tracks line and column the way the lexer counts them, and marks the
anchor position as it writes the faulty token. The kinds:

* **lex (7)**: stray characters, non-ASCII identifier characters,
  unterminated strings, bad escapes (`\q`, `\u{D800}`, `\u{110000}`, ...),
  malformed numbers, unterminated block comments, invalid UTF-8 in comments
  and strings.
* **parse (9)**: missing names, missing expressions, missing `:` and `->`,
  unclosed `{` at end of file, unknown formats, chained comparisons, stray
  top-level tokens.
* **resolve (10)**: duplicate declarations and fields, unknown types (in
  fields and `let` annotations), unknown and misplaced annotations, invalid
  paths, non-scalar csv fields, wrong annotation arguments, missing
  location annotations.
* **type (18)**: undefined names, rebinding, type mismatches in `let` and
  in builtin arguments, unknown fields (also inside lambdas), argument
  counts, bad operands, optional misuse, missing and extra output fields,
  non-bool conditions, emitting a non-record, iterating a non-list, lambda
  arity, unknown functions, incomparable types.
* **flow (8)**: unknown maps, mismatched applies, missing read and write,
  wrong read and write formats, `parallel` out of range, xml without
  `each`.

Tests in `internal/suite` check that only `lex-*` cases fail to lex, that
every let value and emitted field of every accepted case parses with the
expression parser, that every diagnostic code appears, and that the whole
suite matches the pinned digest.

### 2.2 Hand-written cases

They cover what the generator does not: CRLF with a BOM, columns after
tabs and astral characters, chained applies, `for` and `fail`, else-if
chains, nested list types, optional comparisons, the `if ... else null`
rule, lambdas that shadow parameters, a call split across lines, keywords
used as field names, and end-of-file inside an open `(`. Their positions
were computed by a script from a marker in the source, then checked by
reading the file.

### 2.3 Running

```
make suite                       # summary by phase and blocking task
go run ./cmd/cdsuite -v          # also per kind and every unblocked failure
go run ./cmd/cdsuite -kind ty-optional -v
go run ./cmd/cdgen suite -o out/suite   # write all 5,000 files
```

---

## 3. Cross-check against the reference interpreter

`internal/refinterp` is a tree-walking evaluator written to be obviously
correct: `math/big` decimals, no caching, no clever paths. It is the
oracle for the engine.

### 3.1 Corpus

3,000 items (`internal/xcheck`), each an input record `r` (a random schema
and random values, including nulls, empty lists, escapes and non-ASCII
text) and an expression over it of depth 3 to 5 using every operator and
builtin. Division by a value is not generated; integer overflow can occur
and is part of the corpus.

### 3.2 Canonical results

Both evaluators print results in the same canonical form: ints in
decimal, decimals with their scale, strings quoted with only `\" \\ \n \r
\t` and `\u{..}` escapes, lists `[a, b]`, records `{k: v}` in written
order. A runtime error is `error R00x`. An item passes only if the two
strings are equal.

### 3.3 Hand-worked fixtures

`tests/reference/expressions.json` holds 52 expressions whose results were
worked out by hand from docs/SPEC.md §5-6 (decimal scales, half-even ties,
integer overflow, division by zero, short-circuiting, byte-order string
comparison). The reference interpreter must match all of them
(`go test ./internal/refinterp`).

### 3.4 Extending

The corpus covers expressions. Tasks CD-1301..CD-1306 extend the reference
interpreter to statements, maps and flows; CD-1307 then adds a second
corpus of whole programs over generated inputs, compared message by
message.

---

## 4. Constant memory (B02, B03)

`bench/flows/xml_to_json.cdt` runs over 1 GiB and 10 GiB of generated XML
in a child process. Peak RSS comes from `getrusage` (`RunChild` in
`internal/bench`). The bar: peak RSS at 10 GiB ≤ 64 MiB, and the
difference between the 10 GiB and 1 GiB runs ≤ 4 MiB. The output is
checked against the generator's summary (record count, item and quantity
totals) so a run that drops records cannot pass.

---

## 5. Replay

`bench/flows/replay.cdt` turns 10,000,000 recorded JSON messages into CSV.
`cdreplay` runs it three times (1, 2 and 4 workers) and compares
SHA-256 fingerprints of the outputs; each fingerprint also has one hash per
16 MiB chunk so a difference can be located. R01 uses 200,000 messages for
development; R02, the bar, uses all 10 million. The recorded input is
regenerated from its seed and checked against its summary before every
run.

---

## 6. Budgets

`bench/budgets.json` lists 13 budgets with a number, a unit, a scale and
the machine (4 cores, 16 GB). `cdbench` reports each as MET, MISSED, NOT
ELIGIBLE (measured below the stated scale) or BLOCKED (with the task that
blocks it). Only MET at full scale counts. Budgets are never loosened to
make a change pass; if one turns out to be wrong, the change to it gets
its own commit with the measurement that justifies it.
