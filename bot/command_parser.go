package bot

import (
	"strconv"
	"strings"
)

func parseUserIDs(raw string) ([]int64, []string) {
	parts := strings.FieldsFunc(raw, func(r rune) bool {
		return r == ',' || r == ' ' || r == '\n' || r == '\t' || r == ';'
	})

	seen := make(map[int64]struct{}, len(parts))
	ids := make([]int64, 0, len(parts))
	invalid := make([]string, 0)

	for _, part := range parts {
		p := strings.TrimSpace(part)
		if p == "" {
			continue
		}

		id, err := strconv.ParseInt(p, 10, 64)
		if err != nil || id <= 0 {
			invalid = append(invalid, p)
			continue
		}

		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		ids = append(ids, id)
	}

	return ids, invalid
}

func joinInt64(ids []int64) string {
	if len(ids) == 0 {
		return ""
	}
	parts := make([]string, 0, len(ids))
	for _, id := range ids {
		parts = append(parts, strconv.FormatInt(id, 10))
	}
	return strings.Join(parts, ",")
}
