package xarchive

import (
	"archive/zip"
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestSealOpensOnlyWithItsPassword(t *testing.T) {
	sealed, err := Seal([]byte("the key"), "pw")
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(sealed, []byte("the key")) {
		t.Fatal("the plaintext shows in the sealed blob")
	}
	if got, err := Unseal(sealed, "pw"); err != nil || string(got) != "the key" {
		t.Fatalf("%q %v", got, err)
	}
	if _, err := Unseal(sealed, "other"); !errors.Is(err, ErrWrongPassword) {
		t.Errorf("another password: %v", err)
	}
	sealed[len(sealed)-1] ^= 1
	if _, err := Unseal(sealed, "pw"); err == nil {
		t.Error("a changed byte unsealed")
	}
	if _, err := Seal([]byte("x"), ""); err == nil {
		t.Error("sealed with no password")
	}
}

func TestTargetStaysInside(t *testing.T) {
	for _, bad := range []string{"r/../x", "r/../../etc/passwd", "r/", "r//x", "r/a\\..\\b", "r/./x"} {
		if _, err := Target("/dst", "r/", bad); err == nil {
			t.Errorf("%q accepted", bad)
		}
	}
	if p, err := Target("/dst", "r/", "r/a/b"); err != nil || p != filepath.Join("/dst", "a", "b") {
		t.Errorf("%q %v", p, err)
	}
}

func TestATreeGoesThroughAZipAndBack(t *testing.T) {
	src := t.TempDir()
	os.MkdirAll(filepath.Join(src, "a", "bin"), 0o755)
	os.WriteFile(filepath.Join(src, "a", "bin", "exe"), []byte("ELF"), 0o755)
	os.WriteFile(filepath.Join(src, "a", "runner.json"), []byte("{}"), 0o644)
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	if n, err := WriteTree(zw, "runners/", src); err != nil || n != 2 {
		t.Fatal(n, err)
	}
	if n, err := WriteTree(zw, "none/", filepath.Join(src, "missing")); err != nil || n != 0 {
		t.Fatalf("a missing tree: %d %v", n, err)
	}
	zw.Close()
	zr, _ := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	dst := t.TempDir()
	if n, err := ExtractTree(zr, "runners/", dst); err != nil || n != 2 {
		t.Fatal(n, err)
	}
	fi, err := os.Stat(filepath.Join(dst, "a", "bin", "exe"))
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" && fi.Mode().Perm()&0o100 == 0 {
		t.Errorf("the executable bit was lost: %v", fi.Mode())
	}
}

func TestALinkOutOfTheTreeIsRefused(t *testing.T) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	h := &zip.FileHeader{Name: "runners/x"}
	h.SetMode(os.ModeSymlink | 0o777)
	w, _ := zw.CreateHeader(h)
	w.Write([]byte("../../etc/passwd"))
	zw.Close()
	zr, _ := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	if _, err := ExtractTree(zr, "runners/", t.TempDir()); err == nil {
		t.Error("a link out of the tree was restored")
	}
}

func TestMetaRefusesAnotherKindOrANewerFormat(t *testing.T) {
	if err := (Meta{Format: Format, Kind: KindModel}).Check(KindSystem); err == nil {
		t.Error("a model archive passed as a system archive")
	}
	if err := (Meta{Format: Format + 1, Kind: KindModel}).Check(KindModel); err == nil {
		t.Error("a newer format passed")
	}
	if err := (Meta{}).Check(KindModel); err == nil {
		t.Error("no metadata passed")
	}
}
