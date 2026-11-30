package merge

import "strings"

// CrontabEntries returns the meaningful lines of a crontab (jobs and
// variable assignments), without comments and blank lines.
func CrontabEntries(text string) []string {
	var out []string
	for _, l := range strings.Split(text, "\n") {
		t := strings.TrimSpace(l)
		if t == "" || strings.HasPrefix(t, "#") {
			continue
		}
		out = append(out, t)
	}
	return out
}

func cronKey(l string) string { return strings.Join(strings.Fields(l), " ") }

// Crontab appends the backed-up entries missing from current. Paths under
// oldHome are rewritten to newHome. Running it twice adds nothing the second
// time, so the restore step stays idempotent.
func Crontab(current string, entries []string, oldHome, newHome string) (merged string, added []string) {
	have := map[string]bool{}
	for _, l := range CrontabEntries(current) {
		have[cronKey(l)] = true
	}
	for _, e := range entries {
		if oldHome != "" && newHome != "" && oldHome != newHome {
			e = replaceHome(e, oldHome, newHome)
		}
		if k := cronKey(e); k != "" && !have[k] {
			have[k] = true
			added = append(added, e)
		}
	}
	merged = strings.TrimRight(current, "\n")
	if merged != "" {
		merged += "\n"
	}
	for _, a := range added {
		merged += a + "\n"
	}
	return merged, added
}

// replaceHome swaps oldHome for newHome only where it is a whole path prefix.
func replaceHome(s, oldHome, newHome string) string {
	var b strings.Builder
	for {
		i := strings.Index(s, oldHome)
		if i < 0 {
			b.WriteString(s)
			return b.String()
		}
		end := i + len(oldHome)
		b.WriteString(s[:i])
		if end == len(s) || strings.ContainsRune("/ \t\"';:", rune(s[end])) {
			b.WriteString(newHome)
		} else {
			b.WriteString(oldHome)
		}
		s = s[end:]
	}
}
