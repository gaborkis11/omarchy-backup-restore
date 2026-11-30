package config

import (
	"strings"
	"testing"
)

func TestRetentionFlags(t *testing.T) {
	for _, c := range []struct {
		r    Retention
		want string
	}{
		{Retention{}, "--keep-last 3"},
		{Retention{KeepAll: true, KeepLast: 5}, ""},
		{Retention{KeepLast: 5}, "--keep-last 5"},
		{Retention{KeepDaily: 7, KeepMonthly: 2}, "--keep-daily 7 --keep-monthly 2"},
	} {
		if got := strings.Join(c.r.Flags(), " "); got != c.want {
			t.Errorf("%+v: %q, várt: %q", c.r, got, c.want)
		}
	}
}
