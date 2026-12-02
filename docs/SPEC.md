# Conduit language and engine specification

Conduit is a small, statically typed language for moving records between
JSON, XML and CSV. A program declares **schemas** (the shape of a record and
where each field lives in the file), **maps** (code that turns one record
into zero or more output records) and **flows** (read, apply maps, write).
Programs are checked before they run. A checked flow compiles to bytecode
that streams through files of any size in constant memory.

This document is the contract for the compiler, the reference interpreter,
the engine and the suites in `docs/TESTING.md`. When the suite and this
document disagree, this document wins and the suite is fixed.

Section numbers are referenced from code and tasks.

---

## 1. A first program

```
schema Order xml root "order" {
  field id: int @attr("id")
  field customer: string @path("customer/name")
  field items: list<Item> @path("items/item")
}

schema Item xml {
  field sku: string @path("sku")
  field qty: int @path("qty")
  field price: decimal @path("price")
}

schema Invoice json {
  field id: int
  field customer: string
  field total: decimal
}

map invoice(o: Order) -> Invoice {
  let total = sum(o.items, i => i.price * i.qty)
  emit { id: o.id, customer: upper(o.customer), total: round(total, 2) }
}

flow invoices {
  read xml "orders.xml" each "order" as Order
  apply invoice
  write json lines "invoices.ndjson"
}
```

---

## 2. Lexical structure

### 2.1 Source text and positions

Source is UTF-8. A byte-order mark (EF BB BF) at offset 0 is skipped and
is not counted. A BOM anywhere else is an unexpected character (E0001).

Positions are `line:col`, both 1-based.

* A line ends at LF, CR or CRLF; CRLF is one line break.
* A column counts Unicode code points from the start of the line. A tab is
  one column. An invalid UTF-8 byte is one column.

Every diagnostic position in this document uses these rules. Editors that
count UTF-16 units (the browser) must convert.

### 2.2 Comments and white space

Space, tab, CR and LF separate tokens. Comments:

* `# ...` and `// ...` run to the end of the line.
* `/* ... */` does not nest. A block comment that reaches end of file is
  E0005, reported at its `/`.

Comments may contain any valid UTF-8. An invalid byte anywhere in the
file, including inside comments and strings, is E0006 at that byte.

### 2.3 Identifiers and keywords

`identifier = [A-Za-z_][A-Za-z0-9_]*`. Identifiers are ASCII only; any
other character outside strings and comments is E0001 at that character.

Reserved words (never identifiers, including as field names):

```
schema map flow field root let emit if then else for in read write apply
each as lines parallel order skip fail and or not true false null
```

Type names (`int`, `decimal`, ...), format names (`json`, `xml`, `csv`)
and builtin function names are ordinary identifiers.

### 2.4 Numbers

```
int     = "0" | [1-9][0-9]*
decimal = int "." [0-9]+
```

A number is malformed (E0004, at its first digit) when:

* it has a leading zero followed by another digit (`007`, `00.5`);
* a `.` is not followed by a digit (`12.`, `3.x`);
* it is directly followed by a letter, digit, `_` or `.` (`12ab`, `1.2.3`);
* an integer does not fit in a signed 64-bit integer;
* a decimal has more than 18 digits after the point or more than 38 digits
  in total.

There are no negative literals; `-5` is unary minus applied to `5`.

### 2.5 Strings

Strings are double-quoted and must close on the same line. Reaching a line
break or end of file first is E0002 at the opening quote.

Escapes: `\"` `\\` `\n` `\t` `\r` and `\u{X}` with 1 to 6 hex digits naming
a Unicode scalar value (not a surrogate, at most 10FFFF). Anything else
after a backslash is E0003 at the backslash. A raw tab is allowed inside a
string; other control characters (U+0000 to U+001F) are E0001.

### 2.6 Punctuation

```
( ) { } [ ] , : ; . @ ? ?? -> => + - * / % ++ == != < <= > >= =
```

Any other character (`$ ! & | ^ ~ ' \` and the backtick) is E0001.

---

## 3. Syntax

### 3.1 Files

```
file   = { decl } .
decl   = schema | map | flow .
```

A file may be empty. At top level, a token that cannot start a declaration
is E0101 at that token.

### 3.2 Schemas

```
schema     = "schema" IDENT format [ "root" STRING ] "{" { field } "}" .
format     = IDENT .                        (json, xml or csv; else E0106)
field      = "field" IDENT ":" type { annotation } [ ";" ] .
type       = IDENT [ "<" type { "," type } ">" ] [ "?" ] .
annotation = "@" IDENT "(" [ literal { "," literal } [ "," ] ] ")" .
literal    = INT | DECIMAL | STRING | "true" | "false" .
```

Inside a schema body any token other than `field` or `}` is E0104.

### 3.3 Maps

```
map     = "map" IDENT "(" param { "," param } ")" "->" type block .
param   = IDENT ":" type .
block   = "{" { stmt } "}" .
stmt    = "let" IDENT [ ":" type ] "=" expr
        | "emit" expr
        | "if" expr block [ "else" ( block | if-stmt ) ]
        | "for" IDENT "in" expr block
        | "skip"
        | "fail" STRING .
```

Statements are not separated by punctuation; each starts with a keyword.
Inside a block, any token that cannot start a statement and is not `}` is
E0104 at that token. Maps take exactly one parameter today; more than one
is reserved for joins (CD-1206) and is E0303 at the second parameter.

### 3.4 Flows

```
flow  = "flow" IDENT "{" { step } "}" .
step  = "read" format [ "lines" ] STRING [ "each" STRING ] "as" IDENT
      | "apply" IDENT
      | "write" format [ "lines" ] STRING
      | "parallel" INT
      | "order" ( "input" | "none" ) .
```

### 3.5 Expressions

Precedence, lowest first. All binary operators are left-associative except
`??`, which is right-associative, and comparisons, which do not chain.

| level | operators |
|---|---|
| 1 | `??` |
| 2 | `or` |
| 3 | `and` |
| 4 | `not` (prefix) |
| 5 | `==` `!=` `<` `<=` `>` `>=` |
| 6 | `+` `-` `++` |
| 7 | `*` `/` `%` |
| 8 | unary `-` |
| 9 | postfix `.field`, call `(...)`, index `[...]` |

`a < b < c` is E0108 at the second operator.

Primary expressions: literals, `null`, names, `( expr )`, list literals
`[a, b]`, comprehensions `[e for x in xs]` and `[e for x in xs if c]`,
record literals `{ k: v, ... }`, if-expressions `if c then a else b`
(the `else` is required), and lambdas `x => e` or `(x, y) => e`. Trailing
commas are allowed in lists, records, calls and annotations.

**Same-line rule.** A call `(` or index `[` must start on the same line as
the token before it. Otherwise it is not a postfix operator: in a block,
`let v = f` followed by `(x)` on the next line is E0104 at the `(`.

### 3.6 End of file

When end of file is reached while a `(`, `[` or `{` is open, the error is
E0105 at the innermost open delimiter, whatever the parser was expecting.

---

## 4. Declarations and schemas (resolve phase)

The resolve phase runs after a successful parse. It checks every
declaration, every schema field and annotation, and every type expression
anywhere in the file (schema fields, map signatures and `let` annotations).
A field whose type is unknown is not checked further, so one mistake gives
one error.

### 4.1 Names

Schemas, maps and flows share one namespace. A second declaration with a
name already used is E0201 at the second name. Declarations may refer to
each other in any order.

### 4.2 Types

| type | values |
|---|---|
| `int` | signed 64-bit integers |
| `decimal` | exact decimals, scale 0..18 (§5.2) |
| `string` | UTF-8 text |
| `bool` | `true`, `false` |
| `date`, `timestamp` | reserved for CD-1207; using them is E0203 today |
| `list<T>` | ordered lists; exactly one type argument |
| `T?` | `T` or `null` |
| a schema name | a record of that schema |

Any other name, or `list` with other than one argument, is E0203 at the
type name. Type names are case-sensitive (`Int` is unknown).

### 4.3 Fields

Field names must be unique within a schema; a repeat is E0202 at the second
name. Field types may be any type above. In a `csv` schema every field must
be a scalar (`int`, `decimal`, `string`, `bool`, or an optional of one);
anything else is E0207 at the type.

### 4.4 Annotations

| annotation | formats | field types | arguments |
|---|---|---|---|
| `@path(p)` | xml | any | one string, a path (§4.5) |
| `@attr(name)` | xml | scalar only | one string |
| `@key(name)` | json | any | one string |
| `@col(name)` | csv | scalar | one string (header name) |
| `@index(i)` | csv | scalar | one int, 0-based column |

Annotations of a field are checked left to right. For each one:

1. an unknown name is E0204 at its `@`;
2. a name not allowed for the schema's format, or `@attr` on a non-scalar,
   is E0205 at its `@`;
3. wrong arguments (count or literal kind) are E0208 at its `@`.

After that:

* a second location annotation on the same field is E0208 at the second
  one's `@`;
* in xml and csv schemas every field needs a location annotation (`@path`
  or `@attr`; `@col` or `@index`); a field without one is E0209 at the
  field name. An annotation counts as present by its name even if its
  arguments were wrong.

JSON fields without `@key` use the field name.

### 4.5 XML paths

`path = segment { "/" segment }`, `segment = [A-Za-z_][A-Za-z0-9_.-]*`.
Paths are relative to the record element. Empty paths, leading or trailing
`/`, empty segments and invalid characters are E0206 at the string literal.
Segments match element local names; namespace prefixes are ignored.

### 4.6 Roots

`root "name"` on an xml schema names the record element. When reading it is
checked against the element named by `each`; when writing it names the
element written for each record.

---

## 5. Types and checking (type phase)

The type phase checks maps, then flows. It reports the earliest error by
position (§9.1). An expression whose type is already wrong does not produce
further errors in the expressions that contain it.

### 5.1 Assignability

A value of type `S` can be used where `T` is expected when `S` = `T`, or
`S` is `int` and `T` is `decimal` (widening), or `T` is `U?` and `S` is
assignable to `U` or `S` is the type of `null`. Nothing else converts
implicitly.

### 5.2 Decimal arithmetic

A decimal is `coefficient × 10^-scale`. Scale is part of the value and is
printed: `2.50` stays `2.50`.

* `a + b`, `a - b`: scale `max(sa, sb)`, exact.
* `a * b`: scale `sa + sb`; above 18 it is rounded half-even to 18.
* `a / b`: scale `min(max(sa, sb) + 6, 18)`, rounded half-even.
* An int operand is treated as a decimal of scale 0.
* `round(d, p)`: half-even to `p` places, `p` in 0..18; if `p` is larger
  than the scale the scale is raised.
* Negative zero prints without a sign.

### 5.3 Operators

| operator | operands | result |
|---|---|---|
| `+ - *` | int, int | int (overflow is runtime error R001) |
| `+ - *` | numeric, at least one decimal | decimal |
| `/` | int, int | int, truncated toward zero (R002 on zero) |
| `/` | numeric, at least one decimal | decimal (R002 on zero) |
| `%` | int, int | int, sign of the dividend (R002 on zero) |
| `++` | string, string | string |
| `== !=` | both numeric, both string or both bool; either side may be optional, and `null` equals only `null` | bool |
| `< <= > >=` | both numeric or both string (byte order of UTF-8) | bool |
| `and or` | bool, bool | bool, short-circuit |
| `not`, unary `-` | bool; numeric | bool; same type |
| `??` | `T?`, `T` | `T` |

Errors, all anchored at the **operator**:

* operands an arithmetic, concatenation, logical or unary operator does not
  accept: E0306;
* a comparison of incompatible types (including ordering bools): E0315.

Exception: when an operand of any operator other than `==`, `!=` and
`??` is `T?` and `T` would have been accepted, the error is E0307 at the
start of that operand.

### 5.4 Other expressions

* A name that is not bound is E0301 at the name. Calls are different: a
  callee that is not a builtin function is E0314 at the callee.
* `x.f` where `x` is a record without field `f`: E0304 at `f`. Field access
  on `T?` is E0307 at the start of `x`.
* `xs[i]`: `xs` a list, `i` an int; result is the element type (R004 when
  out of range).
* `if c then a else b`: `c` must be bool, else E0310 at the start of `c`.
  The branches must have a common type: equal types, int and decimal
  (decimal), or `T` and `null` (`T?`).
* `[e for x in xs if c]`: `xs` must be a list, else E0312 at the start of
  `xs`; `c` must be bool (E0310).
* Record literals get their type from where they are used (`emit`).
* Lambdas appear only as builtin arguments. A lambda whose parameter count
  differs from what the builtin expects is E0313 at the lambda start.

Builtin arguments: a wrong count is E0305 at the callee. An argument of the
wrong type is E0303 at the start of the argument, except `T?` where `T` was
expected, which is E0307.

### 5.5 Bindings

Map parameters, `let` names, `for` variables, comprehension variables and
lambda parameters may not rebind a name already visible in the same map,
including the parameter. A rebinding is E0302 at the new name. Builtin
function names can be used as variable names, but then cannot be called in
that scope.

`let x: T = e` requires `e` assignable to `T`; otherwise E0303 at the start
of `e`. Unused bindings are not errors.

### 5.6 Emit

A map `-> Out` produces records of schema `Out`.

* `emit` takes a record literal; anything else is E0311 at the start of the
  expression.
* Each key must be a field of `Out`; an unknown key, or a key repeated in
  the same literal, is E0309 at the key.
* Each value must be assignable to the field type; otherwise E0303 at the
  start of the value.
* Every non-optional field of `Out` must be present; otherwise E0308 at the
  literal's `{`. Optional fields may be omitted (they are written as absent
  or null per §8.4).
* If more than one of these applies, the earliest position wins.

`if` and `for` conditions must be bool (E0310); `for` iterates a list
(E0312). `skip` ends the current input with no further output. `fail "why"`
ends it and sends it to the flow's error output with the reason.

### 5.7 Flows

Steps are checked in order.

* The first step must be `read`; otherwise E0403 at the flow name. Exactly
  one `write` must be present and last; a flow without one is E0404 at the
  flow name.
* `read F ... as S`: `F` must equal `S`'s format, else E0408 at `F`. When
  `F` is `xml`, `each` is required, else E0407 at `read`. `lines` is only
  allowed with json.
* `apply m`: `m` must be a map, else E0401 at the name. Its parameter type
  must equal the current record type (the read schema, or the previous
  map's result), else E0402 at the name.
* `write F`: `F` must equal the current record type's format, else E0405
  at `F`.
* `parallel N`: 1 ≤ N ≤ 64, else E0406 at the number. `order input` (the
  default) keeps output in input order; `order none` lets workers write as
  they finish.

---

## 6. Builtins and runtime

### 6.1 Evaluation

Evaluation is strict and left to right, except `and`, `or`, `??` and
`if`. A runtime error ends the current input; the input goes to the error
output with the code and the source position of the operation.

### 6.2 Builtin functions

| function | type | notes |
|---|---|---|
| `upper(s)`, `lower(s)` | string → string | Unicode simple case mapping |
| `trim(s)` | string → string | strips space, tab, CR, LF at both ends |
| `len(s)` | string → int | code points |
| `contains(s, t)` | string, string → bool | |
| `str(x)` | int/decimal/bool/string → string | canonical form (§8.4) |
| `dec(i)` | int → decimal | scale 0 |
| `round(d, p)` | decimal, int → decimal | §5.2; R006 if `p` outside 0..18 |
| `count(xs)` | list<T> → int | |
| `sum(xs, f)` | list<T>, (T → N) → N | N is int or decimal; empty list gives 0 |

Planned (CD-1303): `min`, `max`, `abs`, `substr`, `replace`, `split`,
`join`, `starts_with`, `ends_with`, `pad_left`, `int`, `first`, `last`,
`sort_by`, `distinct`, `group_by`, `concat`, `flatten`, `date`,
`timestamp`, `format_date`.

### 6.3 Runtime error codes

| code | meaning |
|---|---|
| R001 | integer overflow |
| R002 | division or remainder by zero |
| R003 | field access on null |
| R004 | index out of range |
| R005 | type confusion (unreachable in checked programs) |
| R006 | builtin argument out of range |

---

## 7. Bytecode engine

The compiler lowers a checked flow to a program of register-based
bytecode: one function per map and per lambda, a constant pool, and line
tables mapping every instruction that can fail to a source position.
Requirements:

* **No per-message allocation** in steady state for records whose fields
  are scalars and short strings. Strings point into the reader's buffer
  until they must outlive it.
* **Exact decimals** without `math/big` on the fast path: an int64
  coefficient with overflow fallback to a wide path.
* **Deterministic.** Output may not depend on map iteration order,
  goroutine scheduling, thread count or platform.
* The instruction set, encoding and verifier are tasks CD-601..CD-618 and
  CD-701..CD-716; the encoding must be documented here when it lands.

---

## 8. Streaming input and output

All readers and writers are written for this project; nothing on the hot
path uses `encoding/xml`, `encoding/json` or `encoding/csv`, which allocate
per token and cannot meet the budgets in `bench/budgets.json`.

### 8.1 XML reader

* Streams any size in constant memory: only the current record subtree is
  materialised.
* Handles the XML declaration, comments, processing instructions, CDATA,
  the five predefined entities, decimal and hex character references,
  namespaces (paths match local names), attributes in either quote style,
  self-closing elements, and mixed white space.
* Rejects DOCTYPE declarations with internal subsets (no entity expansion).
* Malformed input is a read error with byte offset, line and column; the
  flow stops (it does not guess).

### 8.2 JSON reader

* `json lines`: one value per line. Otherwise a top-level array, streamed
  element by element.
* Numbers convert to the field type exactly: an int field rejects
  fractions; a decimal field keeps the written scale; exponents are applied
  exactly (`1.5e2` is `150`, scale 0; `1.50e0` is `1.50`).
* Absent keys and `null` both read as `null` for optional fields and are
  read errors for required fields. Unknown keys are ignored.

### 8.3 CSV reader

RFC 4180 with: a header row is required when any field uses `@col`; CRLF
or LF row ends; quoted fields may contain separators, quotes (doubled) and
line breaks; a UTF-8 BOM at the start is skipped. Empty unquoted cells read
as `null` for optional fields.

### 8.4 Canonical output

Output must be byte-identical across runs, thread counts and platforms.

* **JSON**: keys in schema order; no spaces; strings escape only `"` `\`
  and U+0000..U+001F (as `\n`, `\r`, `\t` or `\u00XX`); decimals printed
  with their scale and no exponent; ints in decimal; omitted optionals are
  left out (not written as null). One record per line for `lines`.
* **CSV**: header row with `@col` names in schema order; LF row ends; a
  cell is quoted only if it contains `,` `"` CR or LF; `null` is an empty
  cell; bools are `true` and `false`.
* **XML**: declaration, one element per record named by `root`, children in
  schema order, `&lt; &gt; &amp; &quot;` escaped, no indentation.

### 8.5 Flow runtime

The reader splits input into records, a pool of `parallel` workers runs
the map, and an ordered merge feeds the writer. With `order input` the
output order equals input order regardless of thread count. Memory is
bounded by `parallel × (largest record + window)`, not by input size.

---

## 9. Diagnostics

### 9.1 Which error is reported

The compiler runs four phases in order: **lex**, **parse**, **resolve**,
**type**. The reported diagnostic is the one with the earliest position
among the errors of the first phase that finds any. Every program in the
suite contains at most one error, so in practice this means: report that
error, at that position, with that code.

### 9.2 Codes

| code | phase | anchored at |
|---|---|---|
| E0001 unexpected character | lex | the character |
| E0002 unterminated string | lex | the opening quote |
| E0003 invalid escape | lex | the backslash |
| E0004 malformed number | lex | the first digit |
| E0005 unterminated block comment | lex | the `/` of `/*` |
| E0006 invalid UTF-8 | lex | the bad byte |
| E0101 unexpected token | parse | the token (top level; trailing tokens) |
| E0102 expected identifier | parse | the token found instead |
| E0103 expected expression | parse | the token found instead |
| E0104 expected token | parse | the token found instead |
| E0105 unclosed delimiter | parse | the innermost open delimiter (§3.6) |
| E0106 unknown format | parse | the format name |
| E0108 chained comparison | parse | the second comparison operator |
| E0201 duplicate declaration | resolve | the second name |
| E0202 duplicate field | resolve | the second field name |
| E0203 unknown type | resolve | the type name |
| E0204 unknown annotation | resolve | the `@` |
| E0205 annotation not allowed here | resolve | the `@` |
| E0206 invalid path | resolve | the string literal |
| E0207 csv field must be scalar | resolve | the type |
| E0208 wrong annotation arguments | resolve | the `@` |
| E0209 missing location annotation | resolve | the field name |
| E0301 undefined name | type | the name |
| E0302 name already bound | type | the new name |
| E0303 type mismatch | type | the start of the offending expression |
| E0304 unknown field | type | the field name after `.` |
| E0305 wrong number of arguments | type | the callee |
| E0306 bad operands | type | the operator |
| E0307 optional used as value | type | the start of the optional expression |
| E0308 missing output field | type | the record literal's `{` |
| E0309 extra or repeated output field | type | the key |
| E0310 condition not bool | type | the start of the condition |
| E0311 emit needs a record | type | the start of the expression |
| E0312 not a list | type | the start of the iterated expression |
| E0313 lambda arity | type | the start of the lambda |
| E0314 unknown function | type | the callee |
| E0315 incomparable types | type | the operator |
| E0401 unknown map | type | the map name in `apply` |
| E0402 map input mismatch | type | the map name in `apply` |
| E0403 flow does not start with read | type | the flow name |
| E0404 flow has no write | type | the flow name |
| E0405 write format mismatch | type | the format in `write` |
| E0406 parallel out of range | type | the number |
| E0407 xml read without each | type | `read` |
| E0408 read format mismatch | type | the format in `read` |

The "start" of an expression is the position of its first token. For a
binary expression that is the start of its left operand; for `r.note` it is
`r`; for a parenthesised expression it is the `(`.

---

## 10. HTTP API

`conduit serve` listens on 127.0.0.1:7340 by default.

| method | path | body | answer |
|---|---|---|---|
| POST | `/api/check` | `{"source": "..."}` | `{"ok", "diagnostics": [{code, phase, line, col, message}], "blocked"?, "elapsedMs"}` |
| GET | `/api/codes` | | every diagnostic code with phase and title |
| GET | `/api/runs` | | run list (CD-1402; 501 today) |
| GET | `/api/runs/{id}/events` | | server-sent progress events (CD-1402) |
| POST | `/api/runs` | `{"flow": "...", "input": "..."}` | start a run (CD-1402) |

`blocked` is present when checking stopped at a phase that is not built
yet; it names the task.
