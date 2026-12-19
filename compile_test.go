package main

import (
	"os"
	"testing"
)

func TestBuildFingerprints(t *testing.T) {
	if path := os.Getenv("RITUAL_CATALOG"); path != "" {
		if err := compileCatalog(path, "firmas.gz"); err != nil {
			t.Fatal(err)
		}
	} else if _, e := os.Stat("firmas.gz"); e != nil {
		t.Fatal(e)
	}
}
