package safeextract

import (
	"archive/tar"
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

type entry struct {
	name string
	body string
	typ  byte
	link string
}

func makeTar(t *testing.T, entries []entry) []byte {
	t.Helper()
	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)
	for _, e := range entries {
		typ := e.typ
		if typ == 0 {
			typ = tar.TypeReg
		}
		hdr := &tar.Header{Name: e.name, Mode: 0o644, Size: int64(len(e.body)), Typeflag: typ, Linkname: e.link}
		if typ == tar.TypeDir {
			hdr.Mode = 0o755
			hdr.Size = 0
		}
		if err := tw.WriteHeader(hdr); err != nil {
			t.Fatal(err)
		}
		if len(e.body) > 0 {
			if _, err := tw.Write([]byte(e.body)); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestExtractNestedFiles(t *testing.T) {
	dir := t.TempDir()
	data := makeTar(t, []entry{
		{name: "bundle/one.txt", body: "one"},
		{name: "bundle/sub/two.txt", body: "two"},
		{name: "bundle/empty/", typ: tar.TypeDir},
	})
	report, err := ExtractReader(bytes.NewReader(data), dir, Limits{})
	if err != nil {
		t.Fatal(err)
	}
	if report.Files != 2 || report.Dirs != 1 || report.Bytes != 6 {
		t.Fatalf("unexpected report: %+v", report)
	}
	body, err := os.ReadFile(filepath.Join(dir, "bundle", "sub", "two.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != "two" {
		t.Fatalf("unexpected body: %q", body)
	}
}

func TestRejectsUnsafePaths(t *testing.T) {
	for _, name := range []string{"../escape.txt", "/tmp/escape.txt", "a/../../b.txt"} {
		_, err := ExtractReader(bytes.NewReader(makeTar(t, []entry{{name: name, body: "x"}})), t.TempDir(), Limits{})
		if !errors.Is(err, ErrUnsafePath) {
			t.Fatalf("name %q: got %v", name, err)
		}
	}
}

func TestRejectsLinks(t *testing.T) {
	data := makeTar(t, []entry{{name: "link", typ: tar.TypeSymlink, link: "../target"}})
	_, err := ExtractReader(bytes.NewReader(data), t.TempDir(), Limits{})
	if !errors.Is(err, ErrUnsupportedEntry) {
		t.Fatalf("got %v", err)
	}
}

func TestFileLimit(t *testing.T) {
	data := makeTar(t, []entry{{name: "a.txt", body: "a"}, {name: "b.txt", body: "b"}})
	_, err := ExtractReader(bytes.NewReader(data), t.TempDir(), Limits{MaxFiles: 1})
	if !errors.Is(err, ErrLimitExceeded) {
		t.Fatalf("got %v", err)
	}
}
