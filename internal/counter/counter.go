package counter

import (
	"bufio"
	"fmt"
	"io"
	"sort"
	"strings"
)

const MaxNameBytes = 1024 * 1024

type NameCount struct {
	Name  string
	Total int
}

type SortType string

const (
	SortNone      SortType = "none"
	SortFrequency SortType = "freq"
	SortName      SortType = "name"
)

func CountNames(r io.Reader) ([]NameCount, error) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 64*1024), MaxNameBytes)

	index := make(map[string]int)
	result := make([]NameCount, 0)

	for scanner.Scan() {
		name := strings.TrimSpace(scanner.Text())
		if name == "" {
			continue
		}

		if pos, ok := index[name]; ok {
			result[pos].Total++
			continue
		}

		index[name] = len(result)
		result = append(result, NameCount{Name: name, Total: 1})
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read names: %w", err)
	}

	return result, nil
}

func SortNames(counts []NameCount, mode SortType) error {
	switch mode {
	case SortNone:
		return nil
	case SortFrequency:
		sort.SliceStable(counts, func(i, j int) bool {
			if counts[i].Total == counts[j].Total {
				return counts[i].Name < counts[j].Name
			}
			return counts[i].Total > counts[j].Total
		})
		return nil
	case SortName:
		sort.SliceStable(counts, func(i, j int) bool {
			return counts[i].Name < counts[j].Name
		})
		return nil
	default:
		return fmt.Errorf("unknown sort mode %q", mode)
	}
}

func WriteNames(w io.Writer, counts []NameCount) error {
	for _, count := range counts {
		if _, err := fmt.Fprintf(w, "%s:%d\n", count.Name, count.Total); err != nil {
			return fmt.Errorf("write count: %w", err)
		}
	}

	return nil
}
