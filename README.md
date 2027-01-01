# yaml

YAML for [BinX](https://binx-lang.org): read a file into your own types or into a tree, write it back, and change one value of a file while its comments and layout stay.

```binx
import fs
import yaml

type Database {
  host: String
  port: Int = 5432
}

type Config {
  name: String
  city: String = "Montreal"
  cafes: List[String] = []
  database: Database
}

fn main() -> ! {
  let text = fs.read("app.yaml")

  let config: Config = yaml.decode(text)
  print(config.database.host)

  fs.write("app.yaml", yaml.open(text).set("database.port", 5433).push("cafes", "Laval").text())
}
```

- **YAML 1.2, all of it.** All 402 cases of the official [YAML test suite](https://github.com/yaml/yaml-test-suite) pass: 308 texts are read as it says, and 94 wrong ones are refused.
- **`no` stays a text.** So do `on`, `1.0` in quotes and `2026-12-27`. What the package writes always reads back as the same value, here and in older readers.
- **Changes touch one thing.** `set`, `push`, `remove` and the others leave every other byte of the file as it was.
- **Messages that help.** The line, the column, and what to write instead.
- **Safe with hostile files.** Limits on size, depth and what aliases stand for. A key written twice is refused.

## Installing

```sh
binx add github.com/binx-packages/yaml
```

It brings one other package, `jsonvalue`, which holds trees of values.

## Contents

- [Reading into your own type](#reading-into-your-own-type)
- [Reading into a tree](#reading-into-a-tree)
- [Looking at parts of a file](#looking-at-parts-of-a-file)
- [Changing a file](#changing-a-file)
- [Writing](#writing)
- [When something is wrong](#when-something-is-wrong)
- [Settings for reading](#settings-for-reading)
- [Settings for writing](#settings-for-writing)
- [What each text means](#what-each-text-means)
- [Hostile files](#hostile-files)
- [Compared with Go and Rust](#compared-with-go-and-rust)
- [Speed](#speed)
- [Limits](#limits)
- [Tests](#tests)
- [License](#license)

## Reading into your own type

The type of the variable says what you want. A field with a default, or a `T?`, may be missing from the file.

```binx
let config: Config = yaml.decode(text)
```

| Function | Gives |
|---|---|
| `yaml.decode(text)` | Your type, from a file with one document |
| `yaml.decode_all(text)` | A `List` of your type, from a file with several documents, between `---` lines |
| `yaml.decode_with(text, options)`, `yaml.decode_all_with(text, options)` | The same, with [settings](#settings-for-reading) |

Several documents, as Kubernetes files have:

```binx
type Order {
  id: Int
  item: String = "latte"
}

let orders: List[Order] = yaml.decode_all("id: 1\n---\nid: 2\nitem: espresso\n")
```

Some keys can't be the name of a field, like `max-size`. Give them another name:

```binx
let up: Upload = yaml.decode_with("max-size: 5\n", yaml.Options(rename: {"max-size": "max_size"}))
```

A field can be a `String`, `Int`, `Float`, `Decimal`, `Bool`, `time.Time`, a `List`, a `Map` with text or `Int` keys, another type of yours, or any of them with `?`. An empty file gives a type whose fields all have a default.

**How it works.** YAML becomes JSON text, and BinX's own `json.decode` fills your type. The compiler writes that decoder for each type, and a package can't see the fields of your types. So this is the shortest way, and a fast one ([numbers](#speed)).

## Reading into a tree

For a file whose shape you don't know. The result is a [`jsonvalue.Value`](https://github.com/binx-packages/jsonvalue): add that package too if you name its types.

```binx
let v = yaml.parse("city: Montreal\ntaxes: \{gst: 5, qst: 9.975}\n")
(v.path("taxes.qst") ?? jsonvalue.Null).as_float() ?? 0.0    // 9.975
```

(In a BinX text between `"`, a `{` is written `\{`.)

| Function | Gives |
|---|---|
| `yaml.parse(text)` | A `jsonvalue.Value`; `Null` for an empty file |
| `yaml.parse_all(text)` | One value for each document |
| `yaml.parse_with(text, options)`, `yaml.parse_all_with(text, options)` | The same, with [settings](#settings-for-reading) |
| `yaml.to_json(text)` | JSON text: `a: [1, no]` gives `{"a":[1,"no"]}` |
| `yaml.valid(text)` | Whether it's YAML |
| `yaml.text_of(bytes)` | The text of a file in UTF-8, UTF-16 or UTF-32, to give to any function here |

The body of a web request may hold bytes that aren't UTF-8: reading it fails with `Invalid`.

Numbers keep the text they were written with, so a 30-digit number loses nothing. Keys keep their order.

## Looking at parts of a file

`yaml.open` keeps the file as it is written. A path says which part you want.

```binx
let doc = yaml.open(text)

doc.at("database.port").int() ?? 0        // 5432
doc.at("cafes[-1]").text() ?? ""          // Old Montreal, the last one
doc.at("database.timeout").int() ?? 30    // 30, it isn't in the file
doc.at("database.port").comment()         // PostgreSQL
doc.at("database.port").line()            // 10

let db: Database = doc.at("database").decode()
```

Paths are written `database.port`, `cafes[0]`, `cafes[-1]`, or `["a key.with dots"].x`. An empty path is the whole document. A path that leads nowhere gives a node with no value, so `?? 30` is enough. Keys that a `<<` brings are found too.

| On a node | Gives |
|---|---|
| `exists()`, `kind()` | Whether it's there; `"mapping"`, `"list"`, `"text"`, `"number"`, `"bool"`, `"null"` or `"missing"` |
| `text()` | The text of a single value, whatever its kind: `1.10` is `"1.10"` |
| `int()`, `float()`, `decimal()`, `bool()` | The value, or `none` when it's of another kind. `float()` also reads `.inf` and `.nan` |
| `bytes()` | What a `!!binary` value holds |
| `is_null()` | Whether it's empty, `~` or `null` |
| `decode()`, `value()` | The part as your own type, or as a `jsonvalue.Value` |
| `at(path)`, `len()` | A part of the part; how many items or keys |
| `items()`, `pairs()` | A list's nodes; a mapping's `key` and `value` nodes, whatever the keys are |
| `line()`, `column()`, `source()` | Where it is, and its YAML as it's written |
| `style()` | `"plain"`, `"single"`, `"double"`, `"literal"`, `"folded"`, `"block"`, `"flow"` or `"alias"` |
| `tag()`, `anchor()`, `alias()` | `!Ref`, the name after `&`, the name after `*` |
| `comment()`, `comment_above()` | The comment at the end of its line; the one on the lines above it |

On the document itself: `at(path)`, `has(path)`, `root()`, `value()`, `decode()`, `text()`, `count()` (how many documents) and `document(i)` (the same file, with paths about document `i`, from 0).

## Changing a file

Each change gives a changed copy, so they chain. `text()` gives the file back. With this file:

```yaml
# Prices, before taxes.
prices:
  latte: 5.25      # the large one
  # Not on Sundays.
  croissant: 3.50
open: [mon, tue]
```

| Change | What becomes different |
|---|---|
| `doc.set("prices.latte", 5.75)` | `latte: 5.75      # the large one` |
| `doc.set("contact.email", "hello@example.com")` | Adds `contact:` and, below it, `email: hello@example.com` |
| `doc.push("open", "wed")` | `open: [mon, tue, wed]` |
| `doc.insert("open", 0, "sun")` | `open: [sun, mon, tue]` |
| `doc.remove("prices.croissant")` | The line goes, and its comment `# Not on Sundays.` with it |
| `doc.rename("prices.latte", "café au lait")` | `café au lait: 5.25      # the large one` |
| `doc.merge("prices", {"latte": 6, "tea": 3})` | Sets `latte`, adds `tea`, keeps `croissant` |
| `doc.set_comment("open", "closed on holidays")` | `open: [mon, tue] # closed on holidays` |
| `doc.set_comment_above("open", "The days.")` | `# The days.` on its own line above |

- The value can be anything `json.encode` takes: numbers, texts, lists, Maps and your own types. `set_value` and `merge_value` take a `jsonvalue.Value`.
- `set` makes the mappings that are missing on the way. `push` makes the list.
- New parts follow the file: its indentation, brackets where there are brackets, and the quotes the old value had.
- An anchor stays when its value changes. A tag stays when it's still true.
- `set_yaml` puts YAML as you write it. It's how to use an alias, an anchor or a tag: `doc.set_yaml("web", "*b")`.
- `with_style(yaml.WriteOptions(...))` says how the parts added after it are written.
- A path through an alias is refused. A change behind `*base` would change every place that uses `&base`, so the message says where to go.
- A file with Windows line breaks keeps them.

## Writing

```binx
yaml.encode(config)
```

```yaml
name: Le Petit Train
city: Montreal
cafes: []
database:
  host: db
  port: 5432
```

Quotes come only when a text needs them, and a text of several lines becomes a `|` block:

```binx
yaml.encode({"answer": "no", "version": "1.0", "day": "2026-12-27", "note": "two\nlines\n"})
```

```yaml
answer: "no"
version: "1.0"
day: "2026-12-27"
note: |
  two
  lines
```

| Function | Gives |
|---|---|
| `yaml.encode(value)`, `yaml.encode_with(value, options)` | YAML text from any value `json.encode` takes |
| `yaml.encode_all(list, options)` | One document for each item, each after a `---` line |
| `yaml.write(v)`, `yaml.write_with(v, options)` | YAML text from a `jsonvalue.Value` |
| `yaml.from_json(text)` | YAML text from JSON text |

A field marked `#[Sensitive]` is written `"[hidden]"`, as `json.encode` does. When the file needs the real value: `yaml.from_json(json.encode_with_secrets(config))`.

To write a file with comments, open what you wrote: `yaml.open(yaml.encode(config)).set_comment_above("database", "PostgreSQL")`.

## When something is wrong

Every failure is `Invalid`, and its message says where and what to do:

| In the file | The message |
|---|---|
| `port: abc` | ``line 4, column 9: `database.port` must be a number, and it is `abc` `` |
| `name: 1.0` | ``line 1, column 7: `name` must be a text, and `1.0` isn't one: put it in quotes, `"1.0"` `` |
| `name:Laval` | ``line 1, column 5: a space is missing after this `:`: a key is written `key: value` `` |
| `name` twice | ``line 2, column 1: the key `name` is already in this mapping, on line 1: remove one of them`` |

`e.fields["line"]`, `e.fields["column"]` and `e.fields["path"]` have the same as separate texts, when they're known. `yaml.explain(text, e)` adds the line, to show to a person:

```
line 4, column 9: `database.port` must be a number, and it is `abc`
  |
4 |   port: abc
  |         ^
```

When a required key is missing, or several values are wrong at once, the message can only say which mapping or document doesn't fit, not which key. `json.decode` says no more than that ([Limits](#limits)).

## Settings for reading

`yaml.Options(...)`, for the functions that end in `_with` and for `yaml.open_with`:

| Setting | Default | What it does |
|---|---|---|
| `known_keys` | `false` | `decode` refuses a key that the type doesn't have, and says which one you may have meant |
| `rename` | `{}` | Other names for keys, by the name in the file: `{"max-size": "max_size"}` |
| `yaml_1_1` | `false` | Reads YAML 1.1's words and numbers too ([below](#what-each-text-means)) |
| `merge` | `true` | `<<: *base` brings the keys of `base`. When false, `<<` is a key like the others |
| `duplicates` | `yaml.RefuseTwice` | A key written twice: a failure, `yaml.KeepFirst` or `yaml.KeepLast` |
| `non_finite` | `yaml.Refuse` | `.inf` and `.nan`, which JSON doesn't have: a failure, `yaml.AsNull` or `yaml.AsText` |
| `max_size` | 64 MB | The longest text, in bytes. 0: no limit |
| `max_depth` | 512 | How many lists and mappings can be inside each other. A type can go 200 deep, `json.decode`'s own limit |
| `max_aliases` | 10 MB | What aliases may add to a document, in bytes. 0: no limit |
| `max_search` | 20 MB | When a type isn't filled, how much to try to find the value at fault. 0: don't look |

## Settings for writing

`yaml.WriteOptions(...)`:

| Setting | Default | What it does |
|---|---|---|
| `indent` | 2 | Spaces for each level, 1 to 9 |
| `indent_lists` | `true` | `- ` under its key is indented, or at the key's column |
| `flow` | `false` | Everything in brackets, on one line |
| `short_lists` | 0 | A list of plain values goes in brackets when it fits in this many characters: `ports: [80, 443]` with 40 |
| `sort_keys` | `false` | Keys in alphabetical order, instead of their own |
| `skip_empty` | `false` | Leaves out keys whose value is null, `""`, `[]` or `{}` |
| `rename` | `{}` | Other names for keys: `{"max_size": "max-size"}` |
| `quote` | `yaml.Double` | The quotes to use when a text needs some, or `yaml.Single` |
| `quote_all` | `false` | Quotes around every text |
| `blocks` | `true` | Texts of several lines as `\|` blocks, or in quotes with `\n` |
| `null_text` | `"null"` | How null is written: `"null"`, `"~"` or `""` |
| `old_readers` | `true` | Quotes for what older readers take for something else: `no`, `1:30`, `2026-12-27` |
| `start` | `false` | `---` before the document |

## What each text means

YAML 1.2's core schema:

| Text | Value |
|---|---|
| `null`, `Null`, `NULL`, `~`, nothing | null |
| `true`, `True`, `TRUE`, `false`, `False`, `FALSE` | true or false |
| `12`, `-7`, `0o17`, `0x1F`, `1.5`, `1e3`, `.5` | a number |
| `.inf`, `-.inf`, `.nan` | a number that JSON doesn't have (`non_finite`) |
| everything else, and everything in quotes | a text |

**YAML 1.1 files.** Many files were written for older readers. These parts of 1.1 are always read, because no 1.2 text has another meaning there: `<<` merges, `%YAML 1.1` at the top, and the tags `!!binary`, `!!set`, `!!omap` and `!!timestamp` (their values stay as they're written). The others change what a text means, so you ask for them with `yaml_1_1: true`:

| Text | By default | With `yaml_1_1` |
|---|---|---|
| `yes`, `no`, `on`, `off` | a text | true or false |
| `0644` | 644 | 420 |
| `0b101`, `1_000` | a text | 5, 1000 |
| `1:30` | a text | 90 |

`y`, `n` and dates are texts in both. A `time.Time` field reads `2026-12-27` and `2026-12-27T09:30:00-05:00`.

Tags such as `!Ref` or `!vault` make their value a text, list or mapping, and `doc.at(path).tag()` gives the tag. A tag that isn't true, like `!!int abc`, is refused.

## Hostile files

A file from a visitor can't take the memory or the processor:

- **Billion laughs.** Nine short lines of aliases can stand for billions of values. The package counts what they stand for before it copies anything, and stops at `max_aliases`.
- **Depth and size.** `max_depth` and `max_size`. Every level uses some of the stack: raise `max_depth` with care.
- **Time.** The time to read grows with the size of the text. 31 kinds of awkward texts, most of 200 KB to 1 MB (long quotes, deep brackets, thousands of anchors or merges) each took less than 0.2 seconds for three readings.
- **Duplicate keys** are refused, so two programs can't read the same file in two ways.

## Compared with Go and Rust

With [gopkg.in/yaml.v3](https://pkg.go.dev/gopkg.in/yaml.v3) 3.0.1, [goccy/go-yaml](https://github.com/goccy/go-yaml) 1.19.2 and [serde_yaml](https://docs.rs/serde_yaml) 0.9.34. serde_yaml and yaml.v3 are no longer maintained.

| | yaml (BinX) | yaml.v3 | goccy | serde_yaml |
|---|---|---|---|---|
| Test suite: read or refused as it says | 402 of 402 | 315 | 363 | not measured |
| Into your own types | yes | yes | yes | yes |
| Into a tree | yes | yes | yes | yes |
| Several documents | yes | yes | yes | yes |
| Unknown keys refused | `known_keys` | `KnownFields` | `Strict` | by the type |
| Other names for keys | a setting | per field | per field | per field |
| `<<` merges | yes | yes | yes | with `apply_merge` |
| Every fault of a file at once | no | yes | no | no |
| Paths | `at("a.b[0]")` | no | `$.a.b[0]`, `*`, `..` | no |
| Change a value, keep the comments | yes | through `Node` | through its tree; the one beside the value goes | no |
| Keep the layout too (blank lines, columns, quotes) | byte for byte | written again | written again | no |
| Comments, lines and styles of a value | yes | yes | yes | no |
| Enums as tags | no | no | no | yes |
| Your own code for a type | no | yes | yes | yes |
| Reads from a stream | no | yes | yes | yes |

## Speed

The same work on the same file: 350 KB of made-up cafés, with comments, merges and `|` texts. Each measure reads the file from disk too. The best of 3 runs of about a second, taking turns, on an Apple M1 that other programs were also using (BinX 0.1.0, Go 1.25.4, Rust 1.100.1). In milliseconds, less is better:

| | yaml (BinX) | serde_yaml | yaml.v3 | goccy |
|---|---|---|---|---|
| Read into types | **9.0** | 11.1 | 19.4 | 46.4 |
| Read into a tree | **7.4** | 10.9 | 21.2 | 38.7 |
| Read into types, then write them | 16.6 | **15.6** | 34.9 | 83.0 |
| Change one value, keep the comments | **10.0** | can't | 30.6 | 41.4 |

serde_yaml wins when writing counts: it writes your types straight to YAML, and this package goes through JSON. It reads into types through its `Value` here, because that's how it does `<<` merges.

`bench/run.sh` runs them all again.

## Limits

What this package doesn't do, and why:

- **Which required key is missing.** `json.decode` gives `none` without a reason, and a package can't see a type's fields. The package finds a wrong value by trying others in its place, which can't find a key that isn't there.
- **Enums and `Bytes` in your types.** BinX's `json` doesn't read them yet. Take a `String`, then `match` on it, or use `doc.at(path).bytes()`.
- **Your own code for one type** (Go's `UnmarshalYAML`). Take a `String` and make your value from it, or read the node with `yaml.open`.
- **Reading from a stream.** The whole text is in memory. `max_size` keeps it reasonable.
- **Paths with `*` or `..`.** Use `items()` in a loop.
- **Anchors and aliases when writing a value.** `encode` writes everything out. Put them in with `set_yaml`.
- **Lists or mappings as keys.** JSON and BinX's types don't have them. `yaml.open(text)` and `pairs()` read them.
- **Comments after the last key** stay in the file, but no function gives them.
- **`0x` and `0o` numbers of more than 256 digits** are read as texts.
- **Two small kindnesses.** A closing `]` or `}` can be at the column of its key, as everyone writes it. A `|` text at the very end of a file ends with a line break even when the file doesn't, as the test suite asks. yaml.v3 gives none.
- **`U+2028`, `U+2029` and `U+0085`** are characters like the others, as in YAML 1.2. yaml.v3 breaks lines there, as in 1.1. The package writes them as escapes, so both read the same.

## Tests

```sh
./test.sh
```

It runs every line of the package (100% is required), with:

- the 402 cases of the YAML test suite: the parsing events of 308, the refusal of 94, and the values of the 274 that come with JSON;
- 90 mistakes with their exact messages, and each kind of change compared byte for byte;
- the suite's texts damaged at random, then read, written, changed and read again.

`interop/` compares with yaml.v3 and goccy on random values. In the last run of 10,000 values, BinX read the 34,559 texts they wrote with no difference, and they read the 40,000 texts it wrote, except that goccy misread 2.

## License

[Apache License 2.0](LICENSE). The test suite's files are under the MIT License ([NOTICE](NOTICE)).
