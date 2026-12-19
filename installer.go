package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"debug/buildinfo"
	"debug/pe"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

type verifiedFiles map[string][]byte

var bundleNames = []string{"LEEME.txt", "AVISOS.txt", "VERSION.txt", executableName}

func validProgram(bin []byte) bool {
	if len(bin) < 1024 || len(bin) > 96<<20 {
		return false
	}
	f, err := pe.NewFile(bytes.NewReader(bin))
	if err != nil {
		return false
	}
	defer f.Close()
	hdr, ok := f.OptionalHeader.(*pe.OptionalHeader64)
	if !ok || hdr.Subsystem != pe.IMAGE_SUBSYSTEM_WINDOWS_GUI || f.Machine != pe.IMAGE_FILE_MACHINE_AMD64 || f.Characteristics&pe.IMAGE_FILE_DLL != 0 {
		return false
	}
	info, err := buildinfo.Read(bytes.NewReader(bin))
	return err == nil && info.Path == "exileforge/rewardpricedetector"
}
func inspectPackage(info releaseInfo, b []byte) (verifiedFiles, error) {
	if int64(len(b)) != info.Size || len(b) > maxPackage || sha256.Sum256(b) != info.Digest {
		return nil, errPackage
	}
	if _, ok := parseVersion(info.Version); !ok {
		return nil, errPackage
	}
	z, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if err != nil || len(z.File) != len(bundleNames) {
		return nil, errPackage
	}
	out := verifiedFiles{}
	for _, f := range z.File {
		name := ""
		for _, want := range bundleNames {
			if f.Name == "RewardPriceDetector/"+want {
				name = want
				break
			}
		}
		limit := int64(1 << 20)
		if name == executableName {
			limit = 96 << 20
		}
		if name == "" || out[name] != nil || !f.Mode().IsRegular() || f.Flags&1 != 0 || f.UncompressedSize64 == 0 || f.UncompressedSize64 > uint64(limit) {
			return nil, errPackage
		}
		src, err := f.Open()
		if err != nil {
			return nil, errPackage
		}
		data, err := io.ReadAll(io.LimitReader(src, limit+1))
		closed := src.Close()
		if err != nil || closed != nil || int64(len(data)) > limit || uint64(len(data)) != f.UncompressedSize64 {
			return nil, errPackage
		}
		out[name] = data
	}
	if strings.TrimSpace(string(out["VERSION.txt"])) != info.Version || !validProgram(out[executableName]) {
		return nil, errPackage
	}
	return out, nil
}

func writeStage(name string, data []byte) error {
	f, err := os.OpenFile(name, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0700)
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	if err == nil {
		err = f.Sync()
	}
	return errors.Join(err, f.Close())
}

var errCannotReplace = errors.New("no se pudo actualizar la carpeta. Extrae el ZIP en una carpeta con permiso de escritura")
var errRestart = errors.New("la versión nueva no se abrió. Se restauró la anterior")

// Replacing a running Windows image requires renaming it before installing
// the new one. Stage on the same volume, retain the prior EXE, and roll
// back the complete set if a move or startup check fails.
func installFiles(exe string, files verifiedFiles, launch func(string) error) (err error) {
	if !filepath.IsAbs(exe) || !strings.EqualFold(filepath.Base(exe), executableName) {
		return errCannotReplace
	}
	dir := filepath.Dir(exe)
	tmp, err := os.MkdirTemp(dir, ".rpd-stage-")
	if err != nil {
		return errCannotReplace
	}
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.RemoveAll(tmp)
		}
	}()
	type move struct{ from, to string }
	var done []move
	moveFile := func(from, to string) error {
		if e := os.Rename(from, to); e != nil {
			return e
		}
		done = append(done, move{from, to})
		return nil
	}
	defer func() {
		if err == nil {
			return
		}
		for i := len(done) - 1; i >= 0; i-- {
			m := done[i]
			if os.Rename(m.to, m.from) != nil {
				cleanup = false
			}
		}
		if !cleanup {
			err = fmt.Errorf("recuperación incompleta. Conserva la carpeta %s y la copia .anterior", tmp)
		}
	}()
	// Do not claim unrelated text files next to an EXE copied on its own.
	names := bundleNames
	if !managedDocs(dir) {
		names = []string{executableName}
	}
	for _, name := range names {
		if len(files[name]) == 0 {
			return errPackage
		}
		if err := writeStage(filepath.Join(tmp, name), files[name]); err != nil {
			return errCannotReplace
		}
	}
	previous := exe + ".anterior"
	if fi, e := os.Lstat(previous); e == nil {
		if !fi.Mode().IsRegular() || fi.Size() > 96<<20 {
			return errCannotReplace
		}
		b, e := os.ReadFile(previous)
		if e != nil || !validProgram(b) || moveFile(previous, filepath.Join(tmp, "older")) != nil {
			return errCannotReplace
		}
	} else if !os.IsNotExist(e) {
		return errCannotReplace
	}
	for _, name := range names {
		target, backup := filepath.Join(dir, name), filepath.Join(tmp, "old-"+name)
		if name == executableName {
			target, backup = exe, previous
		}
		stat, e := os.Lstat(target)
		if e != nil || !stat.Mode().IsRegular() || moveFile(target, backup) != nil {
			return errCannotReplace
		}
		if moveFile(filepath.Join(tmp, name), target) != nil {
			return errCannotReplace
		}
	}
	actual, e := os.ReadFile(exe)
	if e != nil || !bytes.Equal(actual, files[executableName]) {
		return errPackage
	}
	if launch(exe) != nil {
		return errRestart
	}
	return nil
}
func managedDocs(dir string) bool {
	for _, name := range []string{"VERSION.txt", "AVISOS.txt", "LEEME.txt"} {
		file := filepath.Join(dir, name)
		st, err := os.Lstat(file)
		if err != nil || !st.Mode().IsRegular() || st.Size() > 1<<20 {
			return false
		}
		b, err := os.ReadFile(file)
		if err != nil {
			return false
		}
		if name == "VERSION.txt" {
			if strings.TrimSpace(string(b)) != version {
				return false
			}
		} else if !strings.HasPrefix(strings.TrimPrefix(string(b), "\uFEFF"), "REWARD PRICE DETECTOR") {
			return false
		}
	}
	return true
}
