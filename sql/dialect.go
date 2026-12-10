package sql

import (
	"strconv"
	"strings"
)

// Dialect selects the SQL flavour to generate.
type Dialect int

// Supported dialects.
const (
	Postgres Dialect = iota + 1
	MySQL
	SQLite
)

// String returns the dialect name.
func (d Dialect) String() string {
	switch d {
	case Postgres:
		return "postgres"
	case MySQL:
		return "mysql"
	case SQLite:
		return "sqlite"
	default:
		return "unknown"
	}
}

func (d Dialect) valid() bool { return d == Postgres || d == MySQL || d == SQLite }

// Quote quotes a single identifier, doubling any embedded quote character.
func (d Dialect) Quote(ident string) string {
	if d == MySQL {
		return "`" + strings.ReplaceAll(ident, "`", "``") + "`"
	}
	return `"` + strings.ReplaceAll(ident, `"`, `""`) + `"`
}

// QuoteTable quotes a possibly schema-qualified table name ("public.articles").
func (d Dialect) QuoteTable(name string) string {
	parts := strings.Split(name, ".")
	for i, p := range parts {
		parts[i] = d.Quote(p)
	}
	return strings.Join(parts, ".")
}

// placeholder returns the bind marker for the n-th (1-based) argument.
func (d Dialect) placeholder(n int) string {
	if d == Postgres {
		return "$" + strconv.Itoa(n)
	}
	return "?"
}

// SnakeCase converts a camelCase or PascalCase name to snake_case:
// "createdAt" → "created_at", "userID" → "user_id", "HTTPServer" → "http_server".
// It is the default [Builder.Column] mapping.
func SnakeCase(s string) string {
	var sb strings.Builder
	sb.Grow(len(s) + 4)

	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'A' && c <= 'Z' {
			lowerBefore := i > 0 && (s[i-1] >= 'a' && s[i-1] <= 'z' || s[i-1] >= '0' && s[i-1] <= '9')
			acronymEnd := i > 0 && s[i-1] >= 'A' && s[i-1] <= 'Z' && i+1 < len(s) && s[i+1] >= 'a' && s[i+1] <= 'z'
			if lowerBefore || acronymEnd {
				sb.WriteByte('_')
			}
			c += 'a' - 'A'
		}
		sb.WriteByte(c)
	}

	return sb.String()
}
