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
)

func CountNames(r io.Reader) ([]NameCount, error) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 64*1024), MaxNameBytes)

	type nameInfo struct {
		total    int
		lastLine int
	}

	names := make(map[string]nameInfo)
	line := 0

	for scanner.Scan() {
		name := strings.TrimSpace(scanner.Text())
		if name == "" {
			continue
		}

		line++
		info := names[name]
		info.total++
		info.lastLine = line
		names[name] = info
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read names: %w", err)
	}

	type resultItem struct {
		NameCount
		lastLine int
	}

	items := make([]resultItem, 0, len(names))
	for name, info := range names {
		items = append(items, resultItem{
			NameCount: NameCount{Name: name, Total: info.total},
			lastLine:  info.lastLine,
		})
	}

	sort.Slice(items, func(i, j int) bool {
		return items[i].lastLine < items[j].lastLine
	})

	result := make([]NameCount, 0, len(items))
	for _, item := range items {
		result = append(result, item.NameCount)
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
