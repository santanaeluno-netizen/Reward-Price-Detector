//go:build windows && amd64

package main

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// A disposable copy of the test process replaces its own running image,
// using only the ZIP just built in this CI job. No network binaries run.
func TestWindowsInPlace(t *testing.T) {
	if os.Getenv("RPD_UPGRADE_TEST") != "1" {
		t.Skip("Windows packaging test")
	}
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	old := mustReadFile(t, self)
	if filepath.Base(self) != executableName {
		dir := filepath.Join(t.TempDir(), "Versión de prueba")
		if err = os.Mkdir(dir, 0700); err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(dir, executableName)
		mustWriteFile(t, path, old)
		mustWriteFile(t, filepath.Join(dir, "test.zip"), mustReadFile(t, filepath.Join("dist", windowsAsset)))
		cmd := exec.Command(path, "-test.run=^TestWindowsInPlace$", "-test.v")
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "LOCALAPPDATA="+filepath.Join(dir, "profile"))
		out, err := cmd.CombinedOutput()
		t.Log(string(out))
		if err != nil {
			t.Fatal(err)
		}
		return
	}
	dir := filepath.Dir(self)
	if filepath.Base(dir) != "Versión de prueba" || os.Getenv("LOCALAPPDATA") != filepath.Join(dir, "profile") {
		t.Fatal("expected isolated test directory")
	}
	raw := mustReadFile(t, filepath.Join(dir, "test.zip"))
	info := releaseInfo{version, int64(len(raw)), sha256.Sum256(raw)}
	files, err := inspectPackage(info, raw)
	if err != nil {
		t.Fatal(err)
	}
	for name, b := range files {
		if name != executableName {
			mustWriteFile(t, filepath.Join(dir, name), b)
		}
	}
	if !managedDocs(dir) {
		t.Fatal("package documents")
	}
	marker := filepath.Join(dir, "ajustes.json")
	mustWriteFile(t, marker, []byte("{}"))
	err = installFiles(self, files, func(string) error { return errors.New("test restart failure") })
	if !errors.Is(err, errRestart) || !bytes.Equal(old, mustReadFile(t, self)) {
		t.Fatal("rollback", err)
	}
	t.Log("Rollback of running EXE OK")
	var child *os.Process
	err = installFiles(self, files, func(path string) error {
		var e error
		child, e = startUpdated(path, version)
		return e
	})
	if err != nil {
		t.Fatal("installing built Windows package", err)
	}
	defer func() { _ = child.Kill(); _, _ = child.Wait() }()
	if !bytes.Equal(old, mustReadFile(t, self+".anterior")) || !bytes.Equal(files[executableName], mustReadFile(t, self)) || string(mustReadFile(t, marker)) != "{}" {
		t.Fatal("unexpected files")
	}
	t.Log("Running image replaced, new GUI ready, previous EXE retained")
}
