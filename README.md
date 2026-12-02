# Conduit

Conduit is a compiler for a small, statically typed language that moves
records between JSON, XML and CSV. You describe the shape of your input
and output, write a map from one to the other, and wire them into a flow.
The compiler checks the whole thing before it runs, then turns it into
bytecode that streams through files of any size in constant memory.

```
schema Order xml root "order" {
  field id: int @attr("id")
  field items: list<Item> @path("items/item")
}
schema Item xml {
  field sku: string @path("sku")
  field qty: int @path("qty")
  field price: decimal @path("price")
}
schema Invoice json {
  field id: int
  field total: decimal
}
map invoice(o: Order) -> Invoice {
  emit { id: o.id, total: round(sum(o.items, i => i.price * i.qty), 2) }
}
flow invoices {
  read xml "orders.xml" each "order" as Order
  parallel 4
  apply invoice
  write json lines "invoices.ndjson"
}
```

We started it because integration work kept going the same way: a mapping
written in a general-purpose language, a parser that loads the whole file,
decimals that quietly turn into floats, and output that changes from one
run to the next. Conduit tries to make those mistakes impossible rather
than unlikely.

**This is an early-stage project.** The lexer, the schema parser, the
expression parser, exact decimals, the reference interpreter for
expressions and every test harness are in place. The rest of the
compiler, the bytecode machine, the streaming readers and writers, and the
flow runtime are not. The plan is in [docs/TASKS.md](docs/TASKS.md).

## What it has to do

The project is measured by bars that are checked automatically. All their
data is generated from fixed seeds. See [docs/TESTING.md](docs/TESTING.md).

* **5,000 programs** in an accept/reject suite. Each must be accepted, or
  rejected with the exact error code and `line:col`. The right code at the
  wrong column is a failure.
* **3,000 random expressions** where the bytecode engine must agree exactly
  with a slow reference interpreter, runtime errors included.
* **10 GB of XML** transformed with peak memory under 64 MiB, growing by at
  most 4 MiB compared with a 1 GB run.
* **200,000 messages per second** on 4 cores for the recorded flow.
* **10 million recorded messages** replayed three times at 1, 2 and 4
  threads, with byte-identical output.
* **13 numeric budgets** in [bench/budgets.json](bench/budgets.json). A
  budget only counts when measured at full scale on the target machine.

## Where things stand

| Area | Done | Pending |
|---|---|---|
| Lexer | Complete per SPEC §2: positions in code points, CRLF, BOM, every lexical error with exact anchor | Throughput (52 MB/s against 250 MB/s, B08), pull lexer, recovery mode for the editor |
| Parser | Schemas and all expressions, same-line rule, end-of-file rule | Map and flow declarations (CD-201, CD-202), recovery, formatter |
| Resolve phase | Codes and anchors specified | All of it (CD-301..CD-308) |
| Type checker | Rules specified in SPEC §5 | All of it (CD-401..CD-415) |
| Decimals | Exact decimal type with scale rules and half-even rounding | Fast int64 path in the engine (CD-703) |
| Reference interpreter | Every expression form and 10 builtins, 52 hand-worked fixtures pass | Statements, maps, flows, readers and writers (CD-1301..CD-1308) |
| Compiler and bytecode | Interfaces only | Instruction set, compiler, verifier (CD-601..CD-618) |
| Bytecode machine | Interfaces only | Interpreter, decimals, strings, arenas (CD-701..CD-716) |
| Streaming readers | Interfaces only | XML, JSON and CSV from scratch (CD-801..CD-848) |
| Writers | Canonical format specified (SPEC §8.4) | All three writers (CD-901..CD-910) |
| Flow runtime | Interfaces only | Workers, ordered merge, bounded memory (CD-1001..CD-1012) |
| Generators | Suite (5,000 cases, pinned), cross-check corpus, 10 GB XML, 10M messages, large programs, all deterministic | — |
| Runners | Suite, cross-check, replay with chunk fingerprints, budgets with eligibility rules | Engine benchmark driver (CD-1101) |
| HTTP API and UI | `/api/check` with live diagnostics; editor with gutter and jump-to-error | Run monitor (CD-1402), colouring, completion, B13 |

Current numbers:

| Bar | Result |
|---|---|
| Accept/reject suite | 711 / 5,000 (lex 454/454, parse 257/579, resolve 0/645, type 0/1,668, accept 0/1,654) |
| Cross-check | 0 / 3,000 (the reference evaluates all 3,000; the engine is not built) |
| Replay | 0 / 2 scenarios |
| Budgets met | 0 / 13 |

## Stack

* **Go 1.21, standard library only**, built with `CGO_ENABLED=0`. Lexer,
  parser, checker, compiler, bytecode machine, readers, writers and runtime
  are all written here. The streaming readers deliberately do not use
  `encoding/xml`, `encoding/json` or `encoding/csv`.
* **TypeScript** for the browser UI, compiled with `tsc`. No framework and
  no other dependencies.
* **Playwright** for the editor round-trip budget (B13).

## Getting started

```
make test        # unit tests
make bars        # suite, cross-check, replay (dev scale) and budgets
make web         # compile the UI (needs typescript from npm)
make serve       # http://127.0.0.1:7340
```

Check a file:

```
go run ./cmd/conduit check tests/suite/hand/01-minimal.cdt
```

Generate the full-scale inputs (about 13 GB of disk):

```
make gen-xml-10g gen-messages
make bench-full replay-full
```

## Layout

```
cmd/conduit     compiler CLI and HTTP server
cmd/cdsuite     accept/reject suite runner
cmd/cddiff      engine vs reference cross-check
cmd/cdreplay    replay scenarios
cmd/cdbench     budgets
cmd/cdgen       generators
internal/       lexer, parser, check, compile, vm, stream/*, emit, flow,
                refinterp, decimal, suite, xcheck, replay, bench, gen, api
tests/suite/hand  hand-written suite cases
tests/reference   hand-worked expression results
bench/          budgets and bench flows
docs/           SPEC.md, TESTING.md, TASKS.md
web/            UI
```

## Contributing

Pick a task from [docs/TASKS.md](docs/TASKS.md). A task is done when its
"done when" holds, `make test` passes, and no bar that passed before now
fails. If you think the spec is wrong, change the spec in its own commit
and explain why.

## License

MIT. See [LICENSE](LICENSE).
