// Package objectstoretest is a program that stands for the aws program of an object store, for
// tests.
package objectstoretest

import (
	"os"
	"path/filepath"
	"testing"
)

// FakeAWS writes a program that stands for aws: `s3api list-objects-v2` prints the keys that the
// file `bucket` holds (one a line, as a JSON list); `s3 cp` copies the file to `objects/<key>` and
// adds the key to `bucket`; `s3 rm` removes the key from both; each `s3` call logs its arguments
// to `calls`. A file `fail` beside the program makes every call fail like a store that refuses.
func FakeAWS(t testing.TB) (program, objects, calls string) {
	t.Helper()
	dir := t.TempDir()
	program = filepath.Join(dir, "aws")
	bucket := filepath.Join(dir, "bucket")
	objects, calls = filepath.Join(dir, "objects"), filepath.Join(dir, "calls")
	script := `#!/bin/sh
if [ -e "` + dir + `/fail" ]; then echo "AccessDenied" >&2; exit 254; fi
if [ "$1" = "s3api" ]; then
  if [ -s "` + bucket + `" ]; then
    printf '['; sed 's/.*/"&"/' "` + bucket + `" | paste -sd, -; printf ']\n'
  else echo null; fi
elif [ "$1" = "s3" ] && [ "$2" = "cp" ]; then
  echo "$@" >> "` + calls + `"
  key="${4#s3://*/}"
  mkdir -p "$(dirname "` + objects + `/$key")"
  cp "$3" "` + objects + `/$key"
  echo "$key" >> "` + bucket + `"
elif [ "$1" = "s3" ] && [ "$2" = "rm" ]; then
  echo "$@" >> "` + calls + `"
  key="${3#s3://*/}"
  rm -f "` + objects + `/$key"
  grep -vxF "$key" "` + bucket + `" > "` + bucket + `.next"
  mv "` + bucket + `.next" "` + bucket + `"
fi
`
	if err := os.WriteFile(program, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return program, objects, calls
}
