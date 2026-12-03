# scan.awk: line-based checks for SK011-R04, R05 and R08.
# Input: Go source files as arguments. Output: "file:line: rule severity message".
function dirof(path,    d) {
  d = path
  if (sub(/\/[^\/]*$/, "", d) == 0) d = "."
  return d
}
function flush_helper() {
  if (in_helper && !saw_helper) {
    print helper_file ":" helper_line ": SK011-R04 warn helper " helper_name " does not call t.Helper()"
  }
  in_helper = 0
}
FNR == 1 {
  flush_helper()
  in_fuzz = 0
  is_test = (FILENAME ~ /_test\.go$/)
  dir = dirof(FILENAME)
}
{
  line = $0
  sub(/\/\/.*$/, "", line)
}
# end of a top-level function body
/^}/ {
  flush_helper()
  in_fuzz = 0
}
in_helper && line ~ /\.Helper\(\)/ { saw_helper = 1 }
in_fuzz {
  n = split(line, words, /[^A-Za-z0-9_]+/)
  for (i = 1; i <= n; i++) if (words[i] != "") covered[dir SUBSEP words[i]] = 1
}
is_test && line ~ /time\.Sleep\(/ {
  print FILENAME ":" FNR ": SK011-R05 warn time.Sleep in a test makes it slow and flaky"
}
is_test && line ~ /^func [A-Za-z_][A-Za-z0-9_]*\(/ {
  name = line
  sub(/^func /, "", name)
  sub(/\(.*$/, "", name)
  if (name ~ /^Fuzz/) {
    in_fuzz = 1
    covered[dir SUBSEP substr(name, 5)] = 1
  } else if (name !~ /^(Test|Benchmark|Example)/ && line ~ /(\*testing\.(T|B|F)|testing\.TB)[,) ]/) {
    in_helper = 1
    saw_helper = 0
    helper_name = name
    helper_file = FILENAME
    helper_line = FNR
    if (line ~ /\.Helper\(\)/) saw_helper = 1
  }
}
!is_test && line ~ /^func (Parse|Decode|Unmarshal|Lex|Tokenize|Scan)[A-Za-z0-9_]*\(/ {
  name = line
  sub(/^func /, "", name)
  sub(/\(.*$/, "", name)
  params = line
  sub(/^func [A-Za-z0-9_]*\(/, "", params)
  sub(/\).*$/, "", params)
  if (params ~ /\[\]byte/ || params ~ /(^| )string([, ]|$)/) {
    np++
    p_name[np] = name
    p_file[np] = FILENAME
    p_line[np] = FNR
    p_dir[np] = dir
  }
}
END {
  flush_helper()
  for (i = 1; i <= np; i++) {
    if (!((p_dir[i] SUBSEP p_name[i]) in covered)) {
      print p_file[i] ":" p_line[i] ": SK011-R08 warn parser " p_name[i] " takes text input but has no Fuzz target"
    }
  }
}
