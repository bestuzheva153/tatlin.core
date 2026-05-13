package counter

import (
	"bytes"
	"strings"
	"testing"
)

const (
	alena = "\u0410\u043b\u0451\u043d\u0430"
	misha = "\u041c\u0438\u0448\u0430"
	dima  = "\u0414\u0438\u043c\u0430"
)

func TestCountNames(t *testing.T) {
	input := strings.NewReader(alena + "\n" + misha + "\n" + alena + "\n" + dima + "\n")

	counts, err := CountNames(input)
	if err != nil {
		t.Fatalf("CountNames returned error: %v", err)
	}

	want := []NameCount{
		{Name: alena, Total: 2},
		{Name: misha, Total: 1},
		{Name: dima, Total: 1},
	}

	if len(counts) != len(want) {
		t.Fatalf("got %d counts, want %d", len(counts), len(want))
	}

	for i := range want {
		if counts[i] != want[i] {
			t.Fatalf("counts[%d] = %#v, want %#v", i, counts[i], want[i])
		}
	}
}

func TestCountNamesSkipsEmptyLines(t *testing.T) {
	input := strings.NewReader(misha + "\n\n" + misha + "\n")

	counts, err := CountNames(input)
	if err != nil {
		t.Fatalf("CountNames returned error: %v", err)
	}

	if len(counts) != 1 {
		t.Fatalf("got %d counts, want 1", len(counts))
	}

	if counts[0] != (NameCount{Name: misha, Total: 2}) {
		t.Fatalf("counts[0] = %#v", counts[0])
	}
}

func TestCountNamesTrimsSpaces(t *testing.T) {
	input := strings.NewReader(misha + "\n " + misha + " \n\t" + misha + "\t\n")

	counts, err := CountNames(input)
	if err != nil {
		t.Fatalf("CountNames returned error: %v", err)
	}

	if len(counts) != 1 {
		t.Fatalf("got %d counts, want 1", len(counts))
	}

	if counts[0] != (NameCount{Name: misha, Total: 3}) {
		t.Fatalf("counts[0] = %#v", counts[0])
	}
}

func TestSortCountsByFrequency(t *testing.T) {
	counts := []NameCount{
		{Name: misha, Total: 1},
		{Name: alena, Total: 2},
		{Name: dima, Total: 1},
	}

	if err := SortNames(counts, SortFrequency); err != nil {
		t.Fatalf("SortCounts returned error: %v", err)
	}

	want := []NameCount{
		{Name: alena, Total: 2},
		{Name: dima, Total: 1},
		{Name: misha, Total: 1},
	}

	for i := range want {
		if counts[i] != want[i] {
			t.Fatalf("counts[%d] = %#v, want %#v", i, counts[i], want[i])
		}
	}
}

func TestWriteCounts(t *testing.T) {
	var out bytes.Buffer
	counts := []NameCount{
		{Name: alena, Total: 2},
		{Name: misha, Total: 1},
	}

	if err := WriteNames(&out, counts); err != nil {
		t.Fatalf("WriteCounts returned error: %v", err)
	}

	want := alena + ":2\n" + misha + ":1\n"
	if out.String() != want {
		t.Fatalf("output = %q, want %q", out.String(), want)
	}
}

func TestCountNamesLongLine(t *testing.T) {
	longName := strings.Repeat(alena, 12*1024)
	input := strings.NewReader(longName + "\n" + longName + "\n")

	counts, err := CountNames(input)
	if err != nil {
		t.Fatalf("CountNames returned error: %v", err)
	}

	if len(counts) != 1 {
		t.Fatalf("got %d counts, want 1", len(counts))
	}

	if counts[0].Total != 2 {
		t.Fatalf("count = %d, want 2", counts[0].Total)
	}
}
