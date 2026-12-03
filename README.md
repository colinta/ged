# ged

A streaming text editor for pipelines. Like `sed`, but with modern regex, intuitive syntax, and composable rules.

## Installation

### Homebrew (recommended — includes man page)

```bash
brew tap colinta/ged
brew install ged
```

### Go install (binary only, no man page)

```bash
go install github.com/colinta/ged/cmd/ged@latest
```

### Manual install

Download the binary for your platform from the
[latest release](https://github.com/colinta/ged/releases/latest), then:

```bash
tar xzf ged-darwin-arm64.tar.gz    # or your platform
cp ged-darwin-arm64 /usr/local/bin/ged
cp ged.1 /usr/local/share/man/man1/ged.1
```

## Usage

```man
ged — a streaming text editor for pipelines

Usage: ged [flags] <rule> [rule...]

Rules:
  s/pattern/replacement/[flags]  Substitute (replace) matches
  s:linerange:replacement        Substitute by line number
  p/pattern/[flags][/options]    Print (keep) matching lines
  p:linerange                    Print by line number
  d/pattern/[flags][/options]    Delete matching lines
  d:linerange                    Delete by line number
  t/pattern/[flags]              Take (extract) matching text
  r/pattern/[flags]              Remove matching text from lines
  tp/pattern/[flags]             Take+Print: keep matching lines, extract match
  rp/pattern/[flags]             Remove+Print: keep matching lines, remove match
  N                              Extract Nth whitespace column (1-9)
  N/pattern/[flags]              Extract capture group N (1-9)

Text rules:
  trim, triml, trimr             Trim whitespace
  upper, lower                   Change case
  quote, quote/char/             Wrap lines in quotes (default: ")
  unquote, unquote/chars/        Strip matching quotes from line ends
  prepend/text/                  Add text before each line
  append/text/                   Add text after each line
  surround/before/after/         Wrap each line
  cols/pattern/spec[/joiner]     Select/reorder columns
  split/pattern/                 Split lines on pattern
  insert/pattern/text/           Insert text after matching lines

Document rules:
  sort                           Sort lines alphabetically
  sort/pattern/[flags]           Sort by matched portion
  sortn                          Sort lines numerically
  sortn/pattern/[group]/[flags]  Sort numerically by matched portion
  reverse                        Reverse line order
  join[/separator/]              Join lines into one (default: space)
  lines                          Prepend line numbers
  count                          Output line count
  uniq                           Remove consecutive duplicates
  uniq/pattern/[group]/[flags]   Remove duplicates by matched key (global)
  begin/text/                    Prepend text to document
  end/text/                      Append text to document
  border/text/                   Add same text to both ends
  border/begin/end/              Add different text to each end
  sublines/pattern/text/         Replace matched lines with text lines
  cat                            Pass through (resets line numbers)
  exec[/command/]                Pipe document through command (default: sh)
  xargs/command/                 Run command per line
  pp/json[/indent]               Pretty-print JSON (default: 2 spaces)
  json[/indent]                  Alias for pp/json; indent: N spaces or tabs
                                 0: compact; tab aliases: t, ta, tab, tabs
  pp/yaml[/N][/safe], yaml/...   Signed YAML extension (default: 2 spaces)
                                 safe: JSON-like types; no aliases/custom types
  pp/toml, toml                  Signed TOML extension (no options)

Conditionals:
  if/pattern/ { rules }          Apply rules to matching lines
  !if/pattern/ { rules }         Apply rules to non-matching lines
  between/start/end/ { rules }   Apply rules between patterns
  ifany/pattern/ { rules }       Apply to all if any line matches
  ifnone/pattern/ { rules }      Apply to all if no line matches
  ... else { rules }             Else clause for any conditional

Control flow:
  on/pattern/                    Start printing at match
  off/pattern/                   Stop printing at match
  after/pattern/                 Start printing after match
  toggle/pattern/                Toggle printing at each match

Debugging:
  tap                            Echo all lines to stderr
  tap/header/                    Echo to stderr with a labeled header

Flags (in trailing delimiter position):
  g   Global (all matches, not just first)
  i   Case-insensitive matching

Options (for p/ and d/ rules):
  context=N                      Include N lines before and after
  before=N                       Include N lines before match
  after=N                        Include N lines after match

Delimiters:
  Any punctuation character works: s/foo/bar/ s|foo|bar| s#foo#bar#
  Quote delimiters (backtick, ', ") enable literal matching:
    s`foo.bar`baz`    matches "foo.bar" literally

Extensions (explicit installation; no PATH discovery):
  ged extension install yaml v0.1.0
  ged extension install toml v0.1.0
  Only official Ed25519-signed releases are accepted.

CLI flags:
  --input=FILE       Read from file (repeatable)
  --write            Write back to input file(s)
  --write-to=FILE    Write output to specific file
  --diff             Show diff instead of output
  --color            Force colored output
  --no-color         Force plain output
  --insensitive, -i  Case-insensitive matching for all rules
  --explain          Describe what rules do
  --help, -h         Show this help
  --version, -v      Show version

Examples:
  echo "hello world" | ged 's/world/earth/'
  ged --input=log.txt 'p/ERROR/context=2'
  ged 's/old/new/g' sort uniq --input=data.txt --write
  ged 'if/TODO/' '{' upper '}' --input=notes.txt --diff
```

## License

MIT
