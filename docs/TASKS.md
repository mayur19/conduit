# Tasks

Every remaining piece of work, grouped into milestones. Sizes are relative:
**S** is a small, contained change; **M** is a feature with its tests; **L**
is a subsystem or a hard algorithm; **XL** is a subsystem that has to meet a
budget or a bar at full scale. Task IDs are referenced from the code
(`notimpl.New("CD-…")`) and from the runners' "blocked by" lines.

"Done when" always includes: unit tests for the new code, `make test` green,
and no bar that passed before now fails (docs/TESTING.md).

---

## M1 · Lexer and source handling

### CD-101 · M · Lexer throughput to budget B08
The lexer runs at about 52 MB/s; B08 asks for 250 MB/s on a 64 MiB program.
Remove per-token map lookups (perfect hash or switch for keywords and
punctuation), stop copying `Raw` strings for identifiers (offsets into the
source), and avoid `utf8.DecodeRune` on ASCII runs. Done when: B08 is MET
with `cdbench -full` and all lexer tests still pass.

### CD-102 · M · Token stream without materialising every token
`Tokenize` returns a slice of every token, which costs memory proportional
to the file. Add a pull lexer (`Next()`) with one-token lookahead and a
small ring for the parser's lambda lookahead. Done when: the parser uses it,
the 100,000-line program lexes in constant memory, and B06 does not regress.

### CD-103 · S · Source map type
A `source.File` that keeps line-start offsets and converts between byte
offsets, `line:col` (code points) and UTF-16 columns for the browser.
Done when: round-trip tests over the hand cases with tabs, CRLF and astral
characters pass.

### CD-104 · M · Diagnostic rendering with source excerpts
`conduit check` prints the line, a caret under the column (accounting for
tabs and wide characters) and the code's title. Done when: golden-file
tests for ten diagnostics, including one on a line with a tab and an emoji.

### CD-105 · S · Fuzz the lexer
Add a Go fuzz target that checks: no panics, positions never go backwards,
and the error, if any, is the first one (re-lexing the prefix before the
error succeeds). Done when: 10 minutes of fuzzing find nothing and the seed
corpus is committed.

### CD-106 · M · Lexer recovery mode for the editor
The batch compiler stops at the first error; the editor wants every token.
Add a mode that records the error, emits an `Invalid` token and continues.
Done when: `/api/check` can colour a file with three lexical errors and the
batch mode result is unchanged.

### CD-107 · S · Reject overlong and surrogate encodings explicitly
`utf8.DecodeRune` already rejects them; add tests for overlong forms,
encoded surrogates and code points above 10FFFF in strings, comments and
identifiers, each giving E0006 at the right column.

### CD-108 · M · Incremental re-lexing
For the editor: re-lex only the changed region and the following tokens
until the token stream re-synchronises. Done when: a 3,000-line file
re-lexes in under 1 ms after a one-character edit and matches a full lex.

---

## M2 · Parser

### CD-201 · L · Parse map declarations
Parse `map NAME(params) -> TYPE { stmts }` with every statement in SPEC
§3.3 (`let`, `emit`, `if`/`else if`/`else`, `for`, `skip`, `fail`) into the
AST in `internal/ast`. Apply the same-line rule and report E0104 for tokens
that cannot start a statement. Done when: every suite case whose expected
phase is parse passes (today 257/579), and the parser reaches the flow in
every accepted case.

### CD-202 · M · Parse flow declarations
Parse `flow NAME { steps }` with all steps of SPEC §3.4, including
`lines`, `each`, `parallel` and `order`. Done when: all `parse-unclosed`
cases pass (end of file inside a flow) and the bench flows parse.

### CD-203 · M · Error positions at end of file
Audit every parse error path for E0105: whatever the parser expected, end
of file with an open delimiter reports the innermost one. Add tests for
end of file inside annotations, type arguments, record literals, lambdas
and comprehensions.

### CD-204 · L · Parser error recovery for the editor
Keep the batch rule (stop at the first error) but add a recovering mode
that synchronises at `schema`, `map`, `flow`, `field`, `let`, `emit` and
`}` and keeps going, producing a partial tree with error nodes. Done when:
the editor shows up to 20 syntax errors at once and completion still works
after an error.

### CD-205 · M · Pretty printer and formatter
`conduit fmt`: print an AST back as canonical source (two-space indent,
one field per line, trailing commas in multi-line literals). Comments must
survive, so the lexer has to attach them. Done when: formatting every
accepted suite case is idempotent and the formatted program checks to the
same result.

### CD-206 · M · Parser fuzzing against the formatter
Fuzz: parse, format, parse again; the two trees must be equal (ignoring
positions). Done when: one hour of fuzzing is clean.

### CD-207 · S · Reject trailing tokens after a declaration body
Add tests for junk after the final `}` on the same line and on the next
line (E0101), and inside a flow after `write` (E0104).

### CD-208 · M · Parse multiple map parameters for joins
The grammar allows more than one parameter, but SPEC §3.3 rejects it with
E0303 until joins exist (CD-1206). Parse them and report the error in the
type phase, anchored at the second parameter.

### CD-209 · M · Positions on every node
Every AST node gets start and end positions so the checker can anchor at
"the start of an expression" (SPEC §9.2) and the editor can underline
ranges. Done when: a test walks every node of every accepted suite case
and checks start ≤ end and nesting.

### CD-210 · S · Parser benchmark
A benchmark on the 100,000-line program and on the suite, reported by
`cdbench` as part of B06's breakdown.

---

## M3 · Resolve phase

### CD-301 · L · Declarations and schema resolution
Implement `check.Resolve`: one namespace for schemas, maps and flows
(E0201), field uniqueness (E0202), type expressions everywhere including
`let` annotations (E0203), and the error-suppression rule (one mistake,
one error). Done when: `res-dup-decl`, `res-dup-field`,
`res-unknown-type` and `res-unknown-let-type` pass and accepted cases get
past resolve.

### CD-302 · M · Annotation checking
SPEC §4.4: unknown annotations (E0204), wrong format or field kind
(E0205), wrong arguments (E0208), duplicate locations (E0208), missing
locations (E0209), left to right. Done when: `res-unknown-annot`,
`res-annot-format`, `res-annot-args`, `res-missing-annot` and hand cases
24 to 26 pass.

### CD-303 · M · XML path validation and normalisation
Parse `@path` strings (SPEC §4.5), report E0206 at the literal, and store
a normalised segment list on the field for the reader plan. Done when:
`res-path` passes and paths with dots and dashes are accepted.

### CD-304 · S · CSV scalar rule
E0207 for non-scalar csv fields, input and output schemas alike. Done
when: `res-csv-list` passes.

### CD-305 · M · Resolved schema model
Build `check.Schema`/`check.Field` with resolved types, normalised
locations, record layout (field index, nullability) and a stable schema
fingerprint for the bytecode. Done when: the compiler can read everything
it needs from `check.Info` without looking at the AST.

### CD-306 · M · Recursive and mutually recursive schemas
`schema Node json { field children: list<Node> }` must resolve, be
readable from JSON and be rejected for CSV. Define and test the depth
limit for reading (SPEC addition).

### CD-307 · S · Root checks
`root` on non-xml schemas is E0205; a read whose `each` differs from the
schema's root is E0408 at the `each` string (SPEC addition with tests).

### CD-308 · M · Resolve-phase suite expansion
Add 10 hand cases for interactions: unknown type inside `list<...>` and
`T?`, annotation errors after an unknown type, duplicate field names that
differ only in case (allowed), and schema names shadowing type names
(`schema int ...`, which must be E0201 against the builtin).

---

## M4 · Type checker

### CD-401 · XL · Type checking of maps and flows
Implement `check.TypeCheck` for everything in SPEC §5: expression typing,
assignability with widening and optionals, bindings, emit rules, flows,
and the earliest-position rule with error suppression. Done when: every
type-phase and flow kind in the suite passes (today 0/1,668) with no
regressions elsewhere, and accepted cases are accepted.

### CD-402 · M · Expression types table
Record the type of every expression in `check.Info.Types` and the resolved
binding of every name, for the compiler and the editor's hover. Done when:
a test checks the recorded type of every `let` in the accepted suite cases
against the generator's intended type.

### CD-403 · L · Operator typing with exact anchors
SPEC §5.3: the operator table, E0306 and E0315 at the operator, and the
E0307 exception at the operand. Done when: `ty-operands`, `ty-compare` and
`ty-optional` pass, plus 15 new hand cases for mixed int/decimal, optional
equality and `??` chains.

### CD-404 · M · Builtin signatures
A table of builtin signatures (including the lambda parameter types of
`sum`) with E0305, E0303, E0307 and E0313. Done when: `ty-argc`,
`ty-arg-mismatch`, `ty-lambda-arity` and `ty-unknown-fn` pass.

### CD-405 · M · Binding and scope rules
SPEC §5.5: rebinding anywhere in a map is E0302, including lambda and
comprehension variables shadowing outer names. Done when: `ty-dup-let`,
`ty-let-param` and hand case 32 pass.

### CD-406 · L · Emit checking
SPEC §5.6: record literals against the output schema, missing required
fields at `{`, unknown or repeated keys, per-field assignability, and the
earliest-position rule across all of them. Done when: `ty-missing-out`,
`ty-extra-out`, `ty-emit-scalar` and hand cases 27 and 34 pass.

### CD-407 · M · If-expression unification
Common type of branches: equal, int/decimal to decimal, `T` and `null` to
`T?`. Done when: hand case 30 passes and a new reject case (string vs int
branches, E0303 at the else branch) is added.

### CD-408 · M · Statements and control flow
`if`/`else if`/`else`, `for`, `skip`, `fail`; E0310 and E0312. Warn (not
error) on statements after `skip` or `fail` in the same block. Done when:
`ty-cond`, `ty-not-list` and hand cases 8 to 10 pass.

### CD-409 · L · Flow checking
SPEC §5.7: read first, write last, format matching, map chaining with
E0402, `each` for xml, `parallel` range. Done when: all eight `fl-*`
kinds and hand cases 5 and 29 pass.

### CD-410 · M · Check budget B06
Type-check the 100,000-line program in under 1 s on one thread. Profile
and remove quadratic scope lookups and per-node allocations. Done when: B06
is MET at full scale.

### CD-411 · M · Parallel checking for B05
Check the 5,000 suite programs in under 6 s on 4 threads (the frontend must
be safe to run concurrently, with no shared mutable state). Done when: B05
is MET.

### CD-412 · L · Definite emission analysis
A map whose every path ends without `emit`, `skip` or `fail` is legal but
suspicious; add a warning channel to diagnostics and report it. Warnings
never affect the suite. Done when: warnings show in the editor and in
`conduit check -W`.

### CD-413 · M · Constant folding with overflow detection
Fold constant subexpressions during checking; a constant integer overflow
or division by zero is a compile-time error (new codes E0316, E0317 with
SPEC and hand cases). Done when: the folded values match the reference
interpreter on the cross-check corpus's constant subexpressions.

### CD-414 · M · Type-phase hand cases for hard anchors
Add 20 hand cases where the "start of the expression" is subtle:
parenthesised operands, `not` chains, method-like selectors on calls
(`upper(x).y`), index expressions, multi-line record values, lambdas inside
comprehensions.

### CD-415 · S · Diagnostic messages
Every type error message names both types (`expected decimal, found
string`) and, for unknown fields, suggests the closest field name by edit
distance. Done when: golden tests for ten messages.

---

## M5 · Suite growth and diagnostics quality

### CD-501 · M · Second error-injection layer
A generator mode that injects two independent errors in different phases
and checks the earliest-phase rule (the later phase's error must not be
reported). 500 new cases, kept outside the pinned 5,000 as a separate
runner.

### CD-502 · M · Mutation testing of the checker
Mutate the checker (flip assignability rules, drop suppression) and check
that the suite catches every mutant. Done when: a report lists surviving
mutants and new cases are added until none survive.

### CD-503 · L · Grammar-based generator for accepted programs
The current generator builds programs from a fixed shape. Write a second
generator driven by the grammar and type rules (random statement nesting,
`for` inside `if`, chained maps, nested records) and a 2,000-program
"accept only" corpus. Done when: the checker accepts all of them and the
reference interpreter runs them on generated input without type confusion
(R005).

### CD-504 · M · Minimiser for failing cases
When a suite case fails, shrink it (delete lines, simplify expressions)
while it still fails, and print the smallest version. Done when: `cdsuite
-shrink gNNNN` works on any failing case.

### CD-505 · S · Suite report as JSON
`cdsuite -json` writes per-case results so CI can diff two runs and list
newly failing cases.

### CD-506 · M · Position audit tool
For every reject case, print the source line with a caret at the expected
position and at the reported one. Used to review new kinds by eye before
pinning.

### CD-507 · M · CRLF, BOM and tab property tests
For every accepted suite case, rewriting line ends to CRLF, adding a BOM or
converting indentation to tabs must not change acceptance; for every reject
case the expected position must move exactly as the rules say.

### CD-508 · S · Keep the pinned digest honest
A test that fails if any file under `tests/suite/hand` is changed without
updating the digest, and a short note in TESTING.md on when re-pinning is
allowed.

---

## M6 · Compiler

### CD-601 · XL · Bytecode compiler
Lower checked maps and flows to the register bytecode of SPEC §7: one
function per map and lambda, constant pool, line tables. Done when: every
accepted suite case compiles, B12 (compile the suite) is MET, and the
compiled programs pass the verifier (CD-604).

### CD-602 · L · Instruction set design and documentation
Define opcodes for loads, field access by index, arithmetic with overflow
traps, decimal fast and wide paths, string building, comparisons, jumps,
list iteration, emit and builtins. Document the encoding in SPEC §7 with a
worked example. Done when: the doc lands with a disassembler.

### CD-603 · M · Register allocation
Linear-scan allocation over the map's SSA-ish IR; no more than 255
registers per function, spilling otherwise. Done when: the largest suite
program and the bench flows compile without spills.

### CD-604 · M · Bytecode verifier
Before running, check every jump target, register index, constant index
and type tag, so a corrupt program can never crash the machine. Done when:
fuzzing random byte flips of compiled programs never panics the VM.

### CD-605 · L · Expression compilation for the cross-check
`compile.CompileExpr` compiles one expression over a record parameter, so
the cross-check can run item by item. Done when: the cross-check runner
reaches the VM for all 3,000 items.

### CD-606 · L · Short-circuit and control-flow lowering
`and`, `or`, `??`, if-expressions and statements, `for`, `skip` and `fail`
lowered to jumps with correct evaluation order (SPEC §6.1). Done when: the
cross-check items that depend on short-circuiting (division by zero behind
`false and`) pass.

### CD-607 · M · Decimal fast path selection
Pick int64-coefficient instructions when the checker can bound the scale
and magnitude, the wide path otherwise, with an overflow trap that falls
back at run time. Done when: a property test over random decimals shows
fast and wide paths agree.

### CD-608 · M · Lambda lowering for builtins
Inline `sum(xs, f)` with a lambda literal into a loop instead of a call.
Done when: the bench flows contain no lambda calls after compilation.

### CD-609 · M · Comprehension lowering
Lower `[e for x in xs if c]` to a loop that appends into a pre-sized list
when the source length is known.

### CD-610 · L · Record layout and field access by index
Compile field access to fixed slot indices from the resolved schema, with
presence bits for optional fields. Done when: no field lookup by name
remains in compiled code.

### CD-611 · M · Constant pool and interning
Deduplicate strings and decimals; intern output keys. Done when: the
compiled bench flows have no duplicate constants.

### CD-612 · M · Line tables and runtime error positions
Every instruction that can fail maps to its source position; runtime
errors report `line:col` and the R-code. Done when: the cross-check items
that end in runtime errors report the same R-code as the reference.

### CD-613 · M · Peephole optimiser
Remove redundant moves, fold constant jumps, fuse compare-and-branch. Done
when: instruction counts on the bench flows drop by at least 15% with
outputs unchanged.

### CD-614 · L · Reader and writer plans
Compile the schema side too: a field-extraction plan for the reader (which
paths, attributes, keys or columns to capture, in what order) and an
encoding plan for the writer. Done when: readers and writers are driven by
plans, not by walking schemas per record.

### CD-615 · M · Serialised programs
Write and read compiled programs to a versioned binary file so `conduit
run` can skip compilation. Done when: round-trip tests and a version
mismatch error.

### CD-616 · M · Disassembler
`conduit disasm FLOW.cdt` prints functions, constants and line tables.

### CD-617 · S · Compiler determinism
Compiling the same program twice gives identical bytes. Done when: a test
over the accepted suite.


### CD-618 · M · Golden bytecode corpus
Disassembly of 50 representative programs checked in as golden files, so
compiler changes show up as reviewable diffs. Done when: `go test` fails on
any unexplained change.
---

## M7 · Bytecode machine

### CD-701 · XL · Bytecode interpreter
A register machine running the instruction set of CD-602 over records
from the reader plans. Dispatch loop with no allocation per instruction and
no interface calls on the hot path. Done when: the cross-check passes
3,000/3,000 and the machine runs the bench flows end to end.

### CD-702 · M · Expression evaluation entry point
`Machine.EvalCanonical` evaluates a compiled expression against a record
literal and returns the canonical result, for the cross-check. Done when:
`make diff` reports its first passes.

### CD-703 · L · Exact decimal arithmetic on the fast path
int64 coefficient and scale with overflow detection on every operation,
falling back to a 128-bit or big path. Must match `internal/decimal`
exactly, including half-even rounding in division and multiplication.
Done when: a differential test over 10 million random operations agrees.

### CD-704 · M · Integer overflow traps
`+ - *` on ints trap with R001; `/` and `%` handle MinInt64 / -1 per SPEC.
Done when: the overflow items in the cross-check pass.

### CD-705 · L · String handling without copies
Strings as (buffer, offset, length) into the reader's buffer, copied only
when they must outlive it. Case mapping and trimming without allocation
when the result is a substring. Done when: allocations per message on the
replay flow are zero in steady state (benchmark with `-benchmem`).

### CD-706 · M · Unicode case mapping
`upper` and `lower` with Unicode simple case mapping, identical to the
reference on every code point. Done when: a test over all code points.

### CD-707 · M · List iteration and building
Iterate lists from the reader without materialising them when the program
only folds them (`sum`, `count`); materialise otherwise. Done when: the XML
bench flow does not allocate a list for `count(r.items)`.

### CD-708 · M · Emit and output records
Build output records in a reusable buffer handed to the writer; one buffer
per worker. Done when: zero allocations per emitted record.

### CD-709 · M · Runtime error routing
On a runtime error: stop the input, record the code, position and input
number, and pass it to the error output. Done when: a flow over a file with
injected bad values writes exactly the expected error records.

### CD-710 · L · Dispatch performance
Measure and tune the dispatch loop (instruction encoding, operand
decoding, superinstructions for common pairs). Done when: B01 has the
throughput headroom it needs at 4 threads (see CD-1004).

### CD-711 · M · Machine fuzzing
Run random verified programs on random inputs; the machine must never
panic and must agree with the reference interpreter. Done when: one hour
of fuzzing is clean.

### CD-712 · S · Execution limits
Per-message instruction and memory limits so a pathological input (a list
of a million items) fails the message instead of the process. SPEC
addition with tests.


### CD-713 · L · Per-worker arenas
Allocate per-message temporaries (decimal wide values, built strings,
lists) from an arena reset after each message. Done when: GC time on the
replay flow is under 2% of run time.

### CD-714 · M · Builtins in the machine
Every builtin of SPEC §6.2 as a machine operation, each checked against the
reference on 100,000 random inputs.

### CD-715 · M · Machine micro-benchmarks
Benchmarks per instruction family (arithmetic, decimal, string, list,
emit) tracked in bench history to catch dispatch regressions.

### CD-716 · L · Map inlining across applies
When a flow applies several maps in a row, compile them into one function
so the intermediate record never exists. Outputs must be identical to the
uninlined program.
---

## M8 · Streaming readers

### CD-801 · XL · Streaming XML reader
A from-scratch tokenizer and record extractor (SPEC §8.1) that splits the
document at `each` elements, captures only the fields in the reader plan,
and never holds more than one record. Done when: it reads the 10 GiB
generated file with the generator's record, item and quantity totals, and
B09 is MET.

### CD-802 · L · XML well-formedness checking
Detect mismatched tags, bad attribute syntax, unterminated comments, CDATA
and PIs, invalid characters and bad references, reporting byte offset,
line and column. Done when: a corpus of 200 malformed documents (generated
by mutating valid ones) is rejected at the right offsets.

### CD-803 · M · Entities and character references
The five predefined entities and decimal and hex references, including
invalid code points (error) and references in attributes. Rejects DOCTYPE
internal subsets. Done when: tests for each case.

### CD-804 · M · Namespaces
Track prefix bindings per element; paths match local names; attributes
with prefixes. Done when: the generated `x:audit` elements are skipped
correctly and a namespaced variant of the bench file reads the same.

### CD-805 · M · CDATA, comments and PIs inside records
Concatenate text and CDATA for a field, skip comments and PIs, and handle
them split across buffer boundaries. Done when: a test that reads the
bench file with every buffer size from 1 to 64 bytes matches the default.

### CD-806 · L · Buffer management
A ring of large buffers with records that may span buffers; strings point
into buffers until the record is released. Done when: peak memory on the
10 GiB file is independent of file size (B02, B03 groundwork).

### CD-807 · M · SIMD-style scanning in pure Go
Find `<`, `&` and `"` with word-at-a-time scanning (SWAR) on the fast
path. Done when: B09 improves by at least 30% over the byte loop.

### CD-808 · M · Value conversion
Convert captured text to int, decimal and bool with exact rules (white
space trimmed, no exponent for XML, `true`/`false`/`1`/`0` for bool) and
precise errors. Done when: conversion tests and fuzzing.


### CD-809 · M · Encoding declarations
Accept UTF-8 (with or without declaration); reject other declared
encodings and UTF-16 byte-order marks with a clear error.

### CD-810 · M · Attribute value normalisation
Normalise white space in attribute values as XML 1.0 requires and handle
references inside them, with tests from a hand-made table.

### CD-811 · L · Differential testing of the XML reader
Compare records from the reader with records built by a slow
`encoding/xml` reference (test only) on 10,000 generated documents with
random structure, plus mutated malformed ones.

### CD-812 · M · XML reader at the 10 GiB scale
Read the full 10 GiB file in CI-sized slices (record ranges regenerated
independently) and check every slice's totals, so the full-scale reader is
exercised without the full file.
### CD-821 · XL · Streaming JSON reader
A from-scratch reader (SPEC §8.2) for json lines and top-level arrays,
capturing only plan fields, with exact number conversion. Done when: it
reads the 10 million recorded messages with the generator's totals and B10
is MET.

### CD-822 · L · Exact JSON number conversion
Decimals keep their written scale; exponents apply exactly (`1.50e1` is
`15.0`); ints reject fractions and out-of-range values. Done when: a
differential test against `internal/decimal` on 1 million random numbers.

### CD-823 · M · JSON strings
Escapes including surrogate pairs (`😀`), lone surrogates as
errors, invalid UTF-8 as errors, and zero-copy for strings without
escapes. Done when: tests for each case.

### CD-824 · M · Skipping unknown values fast
Unknown keys and their values (possibly deep objects) are skipped without
building anything. Done when: a message with a 1 MB unknown subtree reads
in constant memory.

### CD-825 · M · JSON errors with positions
Malformed input reports message number, byte offset, line and column.
Done when: 100 mutated messages are rejected at the right offsets.


### CD-826 · M · Top-level array streaming
`read json "file.json" as S` over a top-level array, element by element,
including arrays split across buffers.

### CD-827 · L · Differential testing of the JSON reader
Compare with a slow `encoding/json` + exact-decimal reference (test only)
on generated and mutated messages.

### CD-828 · S · Duplicate keys
Define (SPEC) and implement the rule for duplicate keys in one object: a
read error naming the key.

### CD-829 · M · Nesting and size limits
Depth and message-size limits that fail one message, not the process.

### CD-830 · M · Word-at-a-time scanning for JSON
SWAR scanning for quotes, backslashes and structural characters. Done
when: B10 improves by at least 30%.
### CD-841 · L · Streaming CSV reader
RFC 4180 with the extensions in SPEC §8.3, header mapping for `@col`,
`@index` access, quoted fields with line breaks across buffer boundaries.
Done when: it reads the replay output back with the right row count and
B11 is MET.

### CD-842 · M · CSV dialect edge cases
Empty lines, a missing final newline, a BOM, quotes in unquoted fields
(error), ragged rows (error with row number). Done when: tests for each.

### CD-843 · M · Header validation
Missing `@col` headers are a read error naming the column; duplicate
header names are an error when referenced.


### CD-844 · M · CSV round-trip fuzzing
Random records written by the CSV writer and read back must be equal,
including cells with quotes, commas and line breaks.

### CD-845 · M · Word-at-a-time scanning for CSV
SWAR scanning for separators, quotes and line ends. Done when: B11
improves by at least 30%.

### CD-846 · M · Column projection
Skip cells that no field uses without unescaping them.

### CD-847 · S · Line breaks inside quoted cells across buffers
Tests with CRLF and LF inside quoted cells at every buffer split point.

### CD-848 · L · Differential testing of the CSV reader
Compare with a slow `encoding/csv` reference (test only) on generated and
mutated files.
---

## M9 · Writers and canonical output

### CD-901 · L · Canonical JSON writer
SPEC §8.4 exactly: key order, escaping, decimals with scale, omitted
optionals. Done when: golden tests and a property test that the JSON
reader reads back what the writer wrote.

### CD-902 · M · Canonical CSV writer
Header, quoting only when needed, LF row ends, null as empty. Done when:
golden tests and round trip through the CSV reader.

### CD-903 · M · Canonical XML writer
Declaration, root element per record, schema order, escaping. Done when:
golden tests and round trip through the XML reader.

### CD-904 · M · Buffered output with fsync on completion
Large write buffers, one flush at the end, and an atomic rename so a
crashed run never leaves a half-written file under the final name.

### CD-905 · M · Error output
Failed inputs go to `<output>.errors.ndjson` with input number, code,
position, message and (truncated) input text. Done when: tests with
injected runtime errors.

### CD-906 · S · Writer determinism tests
Write the same records with 1, 2 and 4 workers and compare bytes. Feeds
the replay bar.


### CD-907 · M · Writer throughput
JSON and CSV writers at least 1 GB/s on one thread with the output plans,
measured as part of B01's breakdown.

### CD-908 · M · Escaping fuzz
Random strings (all code points, control characters, invalid sequences
coming from inputs) through every writer; output must be valid and read
back equal.

### CD-909 · S · Number formatting audit
Ints, decimals with every scale 0..18, negative zero and the largest
values print exactly as SPEC §8.4 says.

### CD-910 · M · Writer benchmarks in bench history
Track writer throughput per format so regressions are visible.
---

## M10 · Flow runtime

### CD-1001 · XL · Flow runtime
Reader, worker pool, ordered merge and writer (SPEC §8.5), with bounded
queues so memory never depends on input size. Done when: both bench flows
run end to end, R01 passes, and outputs match the generator's totals.

### CD-1002 · L · Ordered merge
With `order input`, emit outputs in input order whatever the thread count,
using sequence numbers and a bounded reorder window; with `order none`,
write as results arrive. Done when: R01 passes and a stress test with
random per-message delays keeps order.

### CD-1003 · M · Backpressure and bounded memory
Every queue is bounded; a slow writer slows readers. Done when: peak RSS
on the replay flow stays under 128 MiB (B07) and does not grow with input.

### CD-1004 · XL · Throughput budget B01
Replay 10 million messages at 200,000 messages per second end to end on
4 threads. Profile reader, machine and writer; remove allocations and
contention. Done when: B01 is MET at full scale.

### CD-1005 · XL · Constant-memory budgets B02 and B03
Transform 10 GiB of XML with peak RSS at most 64 MiB and at most 4 MiB
growth from the 1 GiB run. Done when: both are MET at full scale.

### CD-1006 · L · Wall-time budget B04
Transform 10 GiB of XML in at most 80 s on 4 threads. Parallel parsing
needs record boundary detection ahead of the parser. Done when: B04 is
MET.

### CD-1007 · M · Cancellation and clean shutdown
Ctrl-C or context cancellation stops readers, drains workers and leaves no
partial output under the final name.

### CD-1008 · M · Progress reporting
Counters (messages read, emitted, failed, bytes, rate, RSS) sampled every
second and exposed to the CLI and the run monitor.

### CD-1009 · M · Multi-step flows
Several `apply` steps run in the same worker without materialising
intermediate records between maps where possible.

### CD-1010 · L · Parallel XML splitting
Split a large XML file into byte ranges, find the next record start in
each range safely (comments, CDATA and attributes can contain `<rec`), and
parse ranges in parallel. Done when: output is identical to the sequential
reader on the 10 GiB file.

### CD-1011 · M · Runtime determinism audit
List every source of nondeterminism (map iteration, scheduling, time,
floating point) and prove each one is absent with a test or a lint.


### CD-1012 · M · Standard input and output
`read json lines "-"` and `write csv "-"` for pipes, with the same
determinism and memory guarantees.
---

## M11 · Bench and replay drivers

### CD-1101 · L · Engine benchmark driver
Run the bench flows in a child process with `RunChild`, generate missing
inputs, verify output totals, and fill in B01, B02, B03, B04 and B07. Done
when: `cdbench -full` reports measured values for all five.

### CD-1102 · M · Replay R01 and R02 end to end
Once the runtime exists, run R01 in `make replay` and R02 in `make
replay-full`, writing fingerprints next to the outputs. Done when: R02
passes on the target machine.

### CD-1103 · M · Cross-platform replay
Run R01 on Linux and macOS and compare fingerprints across them. Done
when: identical; any difference is a bug in a writer or the machine.

### CD-1104 · M · Benchmark history
Write every `cdbench` run to `bench/history/*.json` (machine, commit,
results) and add a command that prints the trend for one budget.

### CD-1105 · S · Bench reproducibility
Run each measurement three times and report the median; flag noisy
results (spread over 10%).

### CD-1106 · M · Memory profile capture
`cdbench -profile` writes CPU and heap profiles for each engine budget so
regressions can be investigated.


### CD-1107 · M · Small-scale memory check in CI
Run the XML flow on 64 MiB and 640 MiB and require the same peak RSS
within 2 MiB, so constant-memory regressions show up before the full
10 GiB run.
---

## M12 · Language extensions

### CD-1201 · L · Lookups and static tables
`table Rates csv "rates.csv" key currency` loaded once and read with
`Rates[m.currency]` (returns `T?`). Typing, loading, memory limits.

### CD-1202 · L · Group-by and windowed aggregation
`group by key within N messages` with `count`, `sum`, `min`, `max` over
the group, emitting when the window closes, still in bounded memory.

### CD-1203 · M · Enums
`enum Status { open, closed }`, `match` with exhaustiveness checking (new
code), JSON and CSV encoding as strings.

### CD-1204 · M · Nested output records
Output schemas with nested record fields and lists of records, emitted as
nested JSON and XML; rejected for CSV.

### CD-1205 · M · String formatting builtin
`format("{} of {}", a, b)` with compile-time checking of placeholder
counts.

### CD-1206 · L · Joins between two inputs
Maps with two parameters fed by two reads joined on a key with a bounded
window; SPEC, typing and runtime.

### CD-1207 · L · Dates and timestamps
`date` and `timestamp` types, parsing from strings with explicit formats,
arithmetic with durations, canonical output (RFC 3339). No local time
zones: UTC and fixed offsets only.

### CD-1208 · M · Remaining builtins
The planned list in SPEC §6.2, each with typing rules, reference
implementation and cross-check items.

### CD-1209 · M · Modules and imports
`import "schemas/orders.cdt"` for sharing schemas between files, with
cycle detection and per-file diagnostics.

---

## M13 · Reference interpreter and cross-check

### CD-1301 · L · Reference evaluation of statements and maps
Extend `internal/refinterp` to run whole maps: `let`, `emit`, `if`,
`for`, `skip`, `fail`, producing the list of output records or the error.
Done when: hand-worked fixtures for 20 maps pass.

### CD-1302 · M · Reference readers
Slow, simple readers for XML, JSON and CSV built on the standard library
(allowed here, never on the engine path), producing reference records.

### CD-1303 · M · Remaining builtins in the reference
Every planned builtin, written for clarity, with hand-worked fixtures.

### CD-1304 · M · Reference writers
Canonical JSON, CSV and XML writers in the simplest possible form, used to
compare engine output bytes.

### CD-1305 · L · Reference run of a flow
Run a whole flow on the first 10,000 messages of the replay input with the
reference pieces; the engine's output prefix must match byte for byte.
Added to R01.

### CD-1306 · M · Runtime error parity
For every runtime error the reference reports, the engine reports the same
code at the same position. Done when: a corpus of 500 items that end in
runtime errors agrees.

### CD-1307 · L · Whole-program cross-check corpus
2,000 generated programs (from CD-503) over generated inputs of 100
records each, compared message by message between engine and reference.
New runner `cddiff -programs`.

### CD-1308 · M · Reference interpreter review fixtures
Grow `tests/reference/expressions.json` to 150 hand-worked cases, focusing
on decimal scale propagation through nested operations.

---

## M14 · Server and UI

### CD-1401 · M · Check endpoint with partial results
`/api/check` returns every phase's results so far, all diagnostics in
recovery mode (CD-106, CD-204), and token classes for colouring.

### CD-1402 · L · Run monitor API
Start runs, list them, stream progress with server-sent events, stop them.
Runs execute in-process with limits. Done when: the Runs view shows a live
replay run.

### CD-1403 · M · Syntax colouring and inline errors
Colour tokens in the editor and underline diagnostic ranges, without a
third-party editor component.

### CD-1404 · L · Schema-aware completion
Complete field names after `r.`, builtin names with signatures, schema and
map names in flows, and annotation names valid for the schema's format.

### CD-1405 · M · Editor round-trip benchmark (B13)
A Playwright script that types 200 edits into a 3,000-line program and
measures the p95 time from keystroke to diagnostics shown. Done when: B13
is MET.

### CD-1406 · M · Hover types
Hover a name or expression to see its type and, for fields, the schema
location annotation.

### CD-1407 · M · Sample data preview
Pick a sample input file, run the first 20 records through the map with
the engine and show input and output side by side.

### CD-1408 · M · Run history and errors view
List finished runs with throughput and peak memory, and browse a run's
error output with jumps to the source position.

### CD-1409 · S · Keyboard navigation and accessibility
All views usable from the keyboard, diagnostics announced to screen
readers, sufficient contrast.

### CD-1410 · M · UI end-to-end tests
Playwright tests for editing, diagnostics, jumping to positions with
astral characters, and the run monitor.

---

## M15 · Tooling and release

### CD-1501 · M · `conduit test` for user programs
Run a map against example input/output pairs stored next to the program.

### CD-1502 · S · Exit codes and machine-readable output
`conduit check -json` and documented exit codes for check and run.

### CD-1503 · M · Language reference generated from SPEC
Render docs/SPEC.md tables (codes, builtins, annotations) from the source
of truth in code, and fail the build if they drift.

### CD-1504 · M · Examples directory
Ten realistic, fully generated example flows (invoices, sensor readings,
order picking, ledger postings) with sample inputs and expected outputs,
checked in CI.

### CD-1505 · S · Release build
Reproducible `-trimpath` builds for linux/amd64 and darwin/arm64 with
version stamping.

### CD-1506 · M · CI pipeline
Unit tests, all bars at development scale, and the web build on every
change; full-scale bars on a schedule on the target machine.
