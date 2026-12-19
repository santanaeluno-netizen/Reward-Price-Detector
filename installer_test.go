package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func mustWriteFile(t *testing.T, name string, data []byte) {
	t.Helper()
	if err := os.WriteFile(name, data, 0700); err != nil {
		t.Fatal(err)
	}
}

func mustReadFile(t *testing.T, name string) []byte {
	t.Helper()
	b, e := os.ReadFile(name)
	if e != nil {
		t.Fatal(e)
	}
	return b
}

func testBundle() verifiedFiles {
	return verifiedFiles{
		"VERSION.txt":  []byte(version + "\r\n"),
		"LEEME.txt":    []byte("\uFEFFREWARD PRICE DETECTOR - LEEME"),
		"AVISOS.txt":   []byte("REWARD PRICE DETECTOR - AVISOS"),
		executableName: []byte("test program"),
	}
}
func TestRejectInvalidBundles(t *testing.T) {
	for _, mode := range []string{"traversal", "extra", "duplicate", "missing", "empty", "symlink", "oversize", "wrongVersion", "wrongHash", "wrongFormat"} {
		t.Run(mode, func(t *testing.T) {
			var raw bytes.Buffer
			z := zip.NewWriter(&raw)
			files := testBundle()
			names := append([]string{}, bundleNames...)
			switch mode {
			case "extra":
				names = append(names, "other.dll")
				files["other.dll"] = []byte("x")
			case "duplicate":
				names[0] = "AVISOS.txt"
			case "missing":
				names = names[1:]
			case "empty":
				files["LEEME.txt"] = nil
			case "oversize":
				files["LEEME.txt"] = make([]byte, 1<<20+1)
			case "wrongVersion":
				files["VERSION.txt"] = []byte("0.0.1")
			case "wrongFormat":
				files[executableName] = bytes.Repeat([]byte("MZ"), 1024)
			}
			for i, name := range names {
				head := &zip.FileHeader{Name: "RewardPriceDetector/" + name, Method: zip.Deflate}
				if i == 0 && mode == "symlink" {
					head.SetMode(os.ModeSymlink | 0777)
				}
				if i == 0 && mode == "traversal" {
					head.Name = "RewardPriceDetector/../" + name
				}
				f, err := z.CreateHeader(head)
				if err != nil {
					t.Fatal(err)
				}
				if _, err = f.Write(files[name]); err != nil {
					t.Fatal(err)
				}
			}
			if err := z.Close(); err != nil {
				t.Fatal(err)
			}
			data := raw.Bytes()
			r := releaseInfo{version, int64(len(data)), sha256.Sum256(data)}
			if mode == "wrongHash" {
				r.Digest[0] ^= 1
			}
			if got, err := inspectPackage(r, data); got != nil || !errors.Is(err, errPackage) {
				t.Fatal("accepted invalid archive", err)
			}
		})
	}
}

func TestUpdateTransaction(t *testing.T) {
	for _, mode := range []string{"install", "startFailure", "standalone", "unrelatedBackup", "missingProgram", "incomplete", "wrongFilename"} {
		t.Run(mode, func(t *testing.T) {
			dir := t.TempDir()
			exe := filepath.Join(dir, executableName)
			before, after := testBundle(), testBundle()
			for name := range after {
				after[name] = append(after[name], []byte(" new")...)
			}
			if mode == "standalone" {
				before["LEEME.txt"] = []byte("personal notes")
			}
			if mode == "unrelatedBackup" {
				before[executableName+".anterior"] = []byte("unrelated")
			}
			if mode == "missingProgram" {
				delete(before, executableName)
			}
			if mode == "incomplete" {
				delete(after, executableName)
			}
			if mode == "wrongFilename" {
				exe = filepath.Join(dir, "else.exe")
			}
			for name, b := range before {
				mustWriteFile(t, filepath.Join(dir, name), b)
			}
			launched := false
			err := installFiles(exe, after, func(path string) error {
				launched = true
				if path != exe || !bytes.Equal(mustReadFile(t, exe), after[executableName]) {
					t.Fatal("wrong launch")
				}
				if mode == "startFailure" {
					return errors.New("test startup failure")
				}
				return nil
			})
			want := before
			switch mode {
			case "install", "standalone":
				if err != nil || !launched {
					t.Fatal(err)
				}
				want = after
				if mode == "standalone" {
					for name, b := range before {
						if name != executableName {
							want[name] = b
						}
					}
				}
				want[executableName+".anterior"] = before[executableName]
			case "startFailure":
				if !errors.Is(err, errRestart) || !launched {
					t.Fatal(err)
				}
			default:
				if err == nil || launched {
					t.Fatal(mode, err)
				}
			}
			list, e := os.ReadDir(dir)
			if e != nil || len(list) != len(want) {
				t.Fatal("residue", list, e)
			}
			for name, b := range want {
				if !bytes.Equal(b, mustReadFile(t, filepath.Join(dir, name))) {
					t.Fatal("modified", name)
				}
			}
		})
	}
}
