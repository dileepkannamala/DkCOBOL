package lexer

import (
	"strings"
)

type Format int

const (
	FormatFree Format = iota
	FormatFixed
)

func Normalize(src string, format Format) string {
	src = strings.ReplaceAll(src, "\r\n", "\n")
	src = strings.ReplaceAll(src, "\r", "\n")
	lines := strings.Split(src, "\n")
	var out []string
	if format == FormatFixed {
		var cur strings.Builder
		continuation := false
		for _, ln := range lines {
			r := []rune(ln)
			if len(r) < 6 {
				continue
			}
			extend := func() []rune {
				if len(r) < 72 {
					pad := make([]rune, 72-len(r))
					for i := range pad {
						pad[i] = ' '
					}
					return append(r, pad...)
				}
				return r
			}
			r = extend()
			indicator := r[6]
			if indicator == '*' || indicator == '/' {
				continue
			}
			content := string(r[7:72])
			if indicator == '-' {
				if continuation {
					cur.WriteString(strings.TrimRight(content, " "))
				} else {
					out = append(out, strings.TrimRight(cur.String(), " "))
					cur.Reset()
					cur.WriteString(content)
				}
				continuation = true
				continue
			}
			if cur.Len() > 0 {
				out = append(out, strings.TrimRight(cur.String(), " "))
			}
			cur.Reset()
			cur.WriteString(content)
			continuation = false
		}
		if cur.Len() > 0 {
			out = append(out, strings.TrimRight(cur.String(), " "))
		}
		return strings.Join(out, "\n")
	}

	for _, ln := range lines {
		trimmed := strings.TrimRight(ln, " \t")
		lt := strings.TrimLeft(trimmed, " \t")
		if strings.HasPrefix(lt, ">>") {
			out = append(out, lt)
			continue
		}
		if strings.HasPrefix(lt, "*") {
			continue
		}
		if strings.TrimSpace(lt) == "" {
			continue
		}
		out = append(out, trimmed)
	}
	return strings.Join(out, "\n")
}

func FormatFromDirectives(src string) (string, Format) {
	format := FormatFree
	lines := strings.Split(strings.ReplaceAll(src, "\r\n", "\n"), "\n")
	for _, ln := range lines {
		lt := strings.ToUpper(strings.TrimSpace(ln))
		if strings.HasPrefix(lt, ">>SOURCE") {
			if strings.Contains(lt, "FIXED") {
				format = FormatFixed
			} else if strings.Contains(lt, "FREE") {
				format = FormatFree
			}
		}
		if strings.HasPrefix(lt, ">>") {
			continue
		}
		break
	}
	return src, format
}
