package repository

import (
	"embed"
	"fmt"
	"strings"
)

//go:embed sql/*.sql
var sqlFiles embed.FS

var namedSQL = loadSQL()

func sqlQuery(name string) string {
	query, ok := namedSQL[name]
	if !ok {
		panic(fmt.Sprintf("sql query %q not found", name))
	}
	return query
}

func loadSQL() map[string]string {
	entries, err := sqlFiles.ReadDir("sql")
	if err != nil {
		panic(err)
	}

	queries := make(map[string]string)
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".sql") {
			continue
		}
		data, err := sqlFiles.ReadFile("sql/" + entry.Name())
		if err != nil {
			panic(err)
		}
		parseNamedSQL(entry.Name(), string(data), queries)
	}
	return queries
}

func parseNamedSQL(fileName string, content string, queries map[string]string) {
	var name string
	var lines []string

	flush := func() {
		if name == "" {
			return
		}
		query := strings.TrimSpace(strings.Join(lines, "\n"))
		if query == "" {
			panic(fmt.Sprintf("empty sql query %q in %s", name, fileName))
		}
		queries[name] = query
	}

	for _, line := range strings.Split(content, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "-- name:") {
			flush()
			name = strings.TrimSpace(strings.TrimPrefix(trimmed, "-- name:"))
			if name == "" {
				panic(fmt.Sprintf("empty sql name in %s", fileName))
			}
			lines = lines[:0]
			continue
		}
		if name != "" {
			lines = append(lines, line)
		}
	}
	flush()
}
