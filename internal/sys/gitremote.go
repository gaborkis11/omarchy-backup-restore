package sys

import (
	"context"
	"strings"
	"time"

	"github.com/gaborkis11/omarchy-backup-restore/internal/runner"
)

// GitRemoteHead returns the commit of a branch on the remote ("" if it
// cannot be reached). It never prompts for credentials and gives up after a
// few seconds.
func GitRemoteHead(ctx context.Context, e *Env, remote, branch string) string {
	if remote == "" || branch == "" || branch == "HEAD" {
		return ""
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	res, err := e.Runner.Run(ctx, runner.Cmd{Name: "git", Args: []string{"ls-remote", remote, "refs/heads/" + branch},
		Env: []string{"GIT_TERMINAL_PROMPT=0", "GIT_SSH_COMMAND=ssh -o BatchMode=yes"}})
	if err != nil {
		return ""
	}
	if f := strings.Fields(string(res.Stdout)); len(f) > 0 {
		return f[0]
	}
	return ""
}
