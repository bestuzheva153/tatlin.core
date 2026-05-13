package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

const (
	alena = "\u0410\u043b\u0451\u043d\u0430"
	misha = "\u041c\u0438\u0448\u0430"
	dima  = "\u0414\u0438\u043c\u0430"
)

func TestRunPrintsCounts(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "names.txt")

	input := []byte(alena + "\n" + misha + "\n" + alena + "\n" + dima + "\n")
	if err := os.WriteFile(path, input, 0o600); err != nil {
		t.Fatalf("write fixture: %v", err)
	}

	var stdout bytes.Buffer
	var stderr bytes.Buffer

	if err := run([]string{path}, &stdout, &stderr); err != nil {
		t.Fatalf("run returned error: %v; stderr: %s", err, stderr.String())
	}

	want := misha + ":1\n" + alena + ":2\n" + dima + ":1\n"
	if stdout.String() != want {
		t.Fatalf("stdout = %q, want %q", stdout.String(), want)
	}
}

func TestRunSortsByFrequency(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "names.txt")

	input := []byte(misha + "\n" + alena + "\n" + alena + "\n" + dima + "\n")
	if err := os.WriteFile(path, input, 0o600); err != nil {
		t.Fatalf("write fixture: %v", err)
	}

	var stdout bytes.Buffer
	var stderr bytes.Buffer

	if err := run([]string{"-sort", "freq", path}, &stdout, &stderr); err != nil {
		t.Fatalf("run returned error: %v; stderr: %s", err, stderr.String())
	}

	want := alena + ":2\n" + dima + ":1\n" + misha + ":1\n"
	if stdout.String() != want {
		t.Fatalf("stdout = %q, want %q", stdout.String(), want)
	}
}
