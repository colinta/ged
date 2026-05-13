#!/bin/bash
#
# Test script comparing ssed operations with ged equivalents.
# Reports PASS/FAIL/MISSING for each feature.
#
# Usage: ./test_ssed_vs_ged.sh
#

set -o pipefail

GED="go run ./cmd/ged"
PASS=0
FAIL=0
MISSING=0

green() { printf "\033[32m%s\033[0m" "$1"; }
red() { printf "\033[31m%s\033[0m" "$1"; }
yellow() { printf "\033[33m%s\033[0m" "$1"; }

compare() {
    local desc="$1"
    local input="$2"
    local ssed_args="$3"
    local ged_args="$4"

    local ssed_out ged_out

    ssed_out=$(printf '%s' "$input" | eval ssed $ssed_args 2>/dev/null)
    local ssed_rc=$?
    ged_out=$(printf '%s' "$input" | eval $GED $ged_args 2>/dev/null)
    local ged_rc=$?

    if [ $ged_rc -ne 0 ] && echo "$ged_out" | grep -q "unknown command\|error parsing"; then
        printf "  $(yellow 'MISSING') %s\n" "$desc"
        printf "           ssed: %s => %s\n" "$ssed_args" "$(echo "$ssed_out" | head -3)"
        printf "           ged:  %s => (not supported)\n" "$ged_args"
        ((MISSING++))
        return
    fi

    if [ "$ssed_out" = "$ged_out" ]; then
        printf "  $(green 'PASS')    %s\n" "$desc"
        ((PASS++))
    else
        printf "  $(red 'FAIL')    %s\n" "$desc"
        printf "           ssed: %q\n" "$ssed_out"
        printf "           ged:  %q\n" "$ged_out"
        ((FAIL++))
    fi
}

note_missing() {
    local desc="$1"
    local detail="$2"
    printf "  $(yellow 'MISSING') %s\n" "$desc"
    printf "           %s\n" "$detail"
    ((MISSING++))
}

INPUT_BASIC=$'hello world\nfoo bar\nbaz qux\n'
INPUT_LINES=$'apple\nbanana\ncherry\ndate\nelderberry\n'
INPUT_NUMS=$'3 cherry\n1 apple\n2 banana\n'
INPUT_DUPS=$'a\na\nb\nb\na\n'

echo "=== SUBSTITUTION ==="
compare "s/pattern/replace (first match)" \
    "$INPUT_BASIC" "'s/o/0/'" "'s/o/0/'"

compare "g/pattern/replace (global) — ssed 'g' vs ged 's//g'" \
    "foo boo moo" "'g/o/0/'" "'s/o/0/g'"

compare "s with case-insensitive flag" \
    "Hello HELLO hello" "'s/hello/X/i'" "'s/hello/X/i'"

compare "s:linenum:replacement" \
    "$INPUT_LINES" "'s:2:REPLACED'" "'s:2:REPLACED'"

echo ""
echo "=== PRINT / DELETE ==="
compare "p/pattern/ (grep)" \
    "$INPUT_LINES" "'p/an/'" "'p/an/'"

compare "d/pattern/ (delete)" \
    "$INPUT_LINES" "'d/an/'" "'d/an/'"

compare "p:linenum" \
    "$INPUT_LINES" "'p:1'" "'p:1'"

compare "p:range" \
    "$INPUT_LINES" "'p:2-4'" "'p:2-4'"

compare "d:linenum" \
    "$INPUT_LINES" "'d:1'" "'d:1'"

echo ""
echo "=== TAKE / REMOVE ==="
compare "t/pattern/ (take matching text)" \
    "hello 123 world" "'t/[0-9]+/'" "'t/[0-9]+/'"

compare "r/pattern/ (remove matching text)" \
    "hello 123 world" "'r/[0-9]+/'" "'r/[0-9]+/'"

compare "tp/pattern/ (take+print)" \
    "$INPUT_LINES" "'tp/an/'" "'tp/an/'"

compare "rp/pattern/ (remove+print: keep lines that match, remove the match)" \
    $'banana\napple\norange\n' "'rp/an/'" "'rp/an/'"

compare "1/pattern/ (capture group 1)" \
    "hello 123 world" "'1/(\d+)/'" "'1/(\d+)/'"

compare "2/pattern/ (capture group 2)" \
    "hello 123 world" "'2/(\w+) (\d+)/'" "'2/(\w+) (\d+)/'"

echo ""
echo "=== COLUMN EXTRACTION (bare N) ==="
compare "bare 1 (whitespace column)" \
    "$INPUT_BASIC" "'1'" "'1'"

compare "bare 2 (whitespace column)" \
    "$INPUT_BASIC" "'2'" "'2'"

echo ""
echo "=== TEXT RULES ==="
compare "prepend/text/" \
    "$INPUT_LINES" "'prepend/>> /'" "'prepend/>> /'"

compare "append/text/" \
    "$INPUT_LINES" "'append/ <</'" "'append/ <</'"

compare "surround/before/after/" \
    "$INPUT_LINES" "'surround/[/]/'" "'surround/[/]/'"

compare "quote" \
    "hello world" "'quote'" "'quote'"

compare "unquote" \
    '"hello world"' "'unquote'" "'unquote'"

echo ""
echo "=== COLUMNS ==="
compare "cols/pattern/spec" \
    "a,b,c,d" "'cols/,/1,3'" "'cols/,/1,3'"

compare "cols/pattern/spec/joiner" \
    "a,b,c,d" "'cols/,/1,3/-'" "'cols/,/1,3/-'"

echo ""
echo "=== DOCUMENT RULES ==="
compare "sort" \
    "$INPUT_LINES" "'sort'" "'sort'"

compare "reverse" \
    "$INPUT_LINES" "'reverse'" "'reverse'"

compare "join (space)" \
    "$INPUT_LINES" "'join'" "'join'"

compare "join/separator/" \
    "$INPUT_LINES" "'join/,/'" "'join/,/'"

compare "lines (line numbers)" \
    $'a\nb\nc\n' "'lines'" "'lines'"

compare "uniq (consecutive duplicates)" \
    "$INPUT_DUPS" "'uniq'" "'uniq'"

compare "begin/text/" \
    "$INPUT_LINES" "'begin/HEADER/'" "'begin/HEADER/'"

compare "end/text/" \
    "$INPUT_LINES" "'end/FOOTER/'" "'end/FOOTER/'"

compare "border/text/ (same begin+end)" \
    $'a\nb\n' "'border:---:---'" "'border/---/'"

compare "border with different begin/end" \
    $'a\nb\n' "'border:HEAD:FOOT'" "'border/HEAD/FOOT/'"

echo ""
echo "=== SORT VARIANTS ==="
compare "sort/pattern/ (sort by matched portion)" \
    $'b-cherry\na-apple\nc-banana\n' "'sort/^./' " "'sort/^./'"

compare "sortn (numeric sort)" \
    $'3 cherry\n1 apple\n2 banana\n' "'sortn'" "'sortn'"

compare "sortn/pattern/ (numeric sort by match)" \
    $'item 10\nitem 2\nitem 1\n' "'sortn/\\d+/'" "'sortn/\\d+/'"

echo ""
echo "=== SUBLINES ==="
compare "sl/pattern/replace (single match)" \
    $'aaa\nbbb\nccc\n' "'sl/bbb/XXX'" "'sl/bbb/XXX'"

compare "sl with multiple replacements" \
    $'aaa\nbbb\nccc\nbbb\nddd\n' "'sl/bbb/XXX\nYYY'" "'sl/bbb/XXX\\nYYY/'"

echo ""
echo "=== CAT ==="
compare "cat passes through" \
    $'a\nb\nc\n' "'cat'" "'cat'"

echo ""
echo "=== CONTROL FLOW ==="
compare "on/pattern/" \
    "$INPUT_LINES" "'on/cherry/'" "'on/cherry/'"

compare "off/pattern/" \
    $'aa\nbb\ncc\ndd\n' "'off/cc/'" "'off/cc/'"

compare "after/pattern/" \
    "$INPUT_LINES" "'after/cherry/'" "'after/cherry/'"

compare "toggle/pattern/" \
    $'off\n---\non1\non2\n---\noff2\n' "'toggle/---/'" "'toggle/---/'"

echo ""
echo "=== CONDITIONALS ==="
compare "if/pattern/ { rule }" \
    "$INPUT_LINES" "'if/an/' '{' 'prepend/>> /' '}'" "'if/an/' '{' 'prepend/>> /' '}'"

compare "!if/pattern/ { rule }" \
    "$INPUT_LINES" "'!if/an/' '{' 'prepend/>> /' '}'" "'!if/an/' '{' 'prepend/>> /' '}'"

compare "between/start/end/ { rule }" \
    "$INPUT_LINES" "'between/banana/date/' '{' 'prepend/>> /' '}'" "'between/banana/date/' '{' 'prepend/>> /' '}'"

compare "ifany/pattern/ { rule }" \
    "$INPUT_LINES" "'ifany/cherry/' '{' 'prepend/>> /' '}'" "'ifany/cherry/' '{' 'prepend/>> /' '}'"

compare "ifnone/pattern/ { rule }" \
    "$INPUT_LINES" "'ifnone/zzz/' '{' 'prepend/>> /' '}'" "'ifnone/zzz/' '{' 'prepend/>> /' '}'"

echo ""
echo "=== XARGS ==="
compare "xargs/cmd/ (basic)" \
    $'hello\nworld\n' "'xargs/echo hi/'" "'xargs/echo hi/'"

compare "xargs/cmd/suffix (line between cmd and suffix args)" \
    $'hello\nworld\n' "'xargs/echo hi/there'" "'xargs/echo hi/there'"

echo ""
echo "=== EXEC ==="
compare "exec (pipe through external command)" \
    $'c\na\nb\n' "'exec/sort/'" "'exec/sort/'"

echo ""
echo "=== DEBUGGING ==="
compare "tap (output to stderr, pass through)" \
    "hello" "'tap'" "'tap'"

echo ""
echo "=== LITERAL DELIMITERS ==="
compare "s with backtick (literal match)" \
    'hello foo.bar world' "\"s\`foo.bar\`X\`\"" "\"s\`foo.bar\`X\`\""

echo ""
echo "=== CHAINING ==="
compare "multiple rules in sequence" \
    "$INPUT_LINES" "'p/an/' 's/a/A/'" "'p/an/' 's/a/A/'"

compare "sort then substitute" \
    $'cx\nax\nbx\n' "'sort' 's/x/y/'" "'sort' 's/x/y/'"

echo ""
echo "========================================"
echo "  FEATURE DIFFERENCES SUMMARY"
echo "========================================"
echo ""
echo "  ssed features MISSING from ged:"
note_missing "N\" N' (quoted columns)" "ssed: '1\"' — columns can be surrounded by quotes"
note_missing "xargs suffix args" "ssed: 'xargs/cmd/suffix' — line goes between cmd and suffix"
echo ""
echo "  Behavior differences (both support, different output):"
printf "  $(red 'DIFF')    lines: ssed='1:text' vs ged='1: text' (space after colon)\n"
printf "  $(red 'DIFF')    uniq: ssed=global dedup vs ged=consecutive only (like unix uniq)\n"
printf "  $(red 'DIFF')    off: ssed appears buggy (outputs nothing), ged prints up to match\n"
printf "  $(red 'DIFF')    rp: ssed appears buggy (prints match not remainder), ged is correct\n"
echo ""
echo "  ged features NOT in ssed:"
printf "  $(green 'GED+')   split/pattern/ — split lines on pattern into multiple lines\n"
printf "  $(green 'GED+')   insert/pattern/text/ — insert text after matching lines\n"
printf "  $(green 'GED+')   count — output line count\n"
printf "  $(green 'GED+')   trim, triml, trimr — trim whitespace\n"
printf "  $(green 'GED+')   upper, lower — change case\n"
printf "  $(green 'GED+')   else clause — for conditionals\n"
printf "  $(green 'GED+')   context=N, before=N, after=N — context lines for p/d rules\n"

echo ""
echo "========================================"
printf "  Results: $(green 'PASS')=%d  $(red 'FAIL')=%d  $(yellow 'MISSING')=%d\n" $PASS $FAIL $MISSING
echo "========================================"
