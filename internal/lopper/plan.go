package lopper

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

// Action is what clean does with one worktree.
type Action string

// The actions of a clean plan.
const (
	Remove     Action = "remove" // git worktree remove
	PruneEntry Action = "prune"  // the folder is gone: drop git's entry
	Skip       Action = "skip"
)

// Step is one row of a clean plan.
type Step struct {
	Action  Action
	Reason  string
	Row     Row
	Ignored []string // what git ignores in a worktree to remove: the removal deletes it too
}

// Decide checks a scanned worktree again, right before clean acts on it.
func Decide(wanted []Class, r Row, g Guards) (Action, string) {
	if why := g.Protected(r.Path); why != "" {
		return Skip, why
	}
	if r.Class == Prune {
		if !missing(r.Path) {
			return Skip, "folder exists again"
		}
		return PruneEntry, "folder missing"
	}
	// not locked: git itself refuses a locked worktree
	class, reason, _ := Inspect(Target{Repo: r.Repo, Path: r.Path, Branch: r.Branch, Base: r.Base, PR: r.PR, PRHead: r.PRHead, Head: "-"})
	if !accepts(wanted, r.Class, class) {
		return Skip, fmt.Sprintf("changed since the scan (now %s: %s)", class, reason)
	}
	if why := nested(r.Path); why != "" {
		return Skip, why
	}
	return Remove, reason
}

// accepts reports whether a worktree that the scan found in class was, and that
// is in class now right before the removal, may go. A KEEP worktree goes only
// when KEEP is wanted (the user picked it, with its work), whatever its class now.
// No other worktree goes when it has become KEEP. A REVIEW worktree goes only
// when REVIEW is wanted (the user picked it), also when it has become cleanable
// since. Any other worktree goes only when its class now is wanted, and never
// when it has become REVIEW.
func accepts(wanted []Class, was, now Class) bool {
	switch {
	case was == Keep:
		return slices.Contains(wanted, Keep)
	case now == Keep:
		return false
	case was == Review:
		return slices.Contains(wanted, Review) && (now == Review || slices.Contains(Cleanable, now))
	}
	return now != Review && slices.Contains(wanted, now)
}

// MakePlan decides what to do with each row of a wanted class.
func MakePlan(wanted []Class, rows []Row, g Guards, report Progress) []Step {
	var picked []Row
	for _, r := range rows {
		if slices.Contains(wanted, r.Class) {
			picked = append(picked, r)
		}
	}
	steps := make([]Step, len(picked))
	c := &counter{total: len(picked), report: report}
	forEach(len(picked), func(i int) {
		action, reason := Decide(wanted, picked[i], g)
		steps[i] = Step{Action: action, Reason: reason, Row: picked[i]}
		if action == Remove {
			steps[i].Ignored = Ignored(picked[i].Path)
		}
		c.step("checking " + filepath.Base(picked[i].Repo) + " · " + picked[i].Branch)
	})
	return steps
}

// Ignored lists what git ignores in a worktree, as .env, keys or vendor/. git
// worktree remove deletes it with the worktree. A folder that git ignores whole is
// one entry.
func Ignored(wt string) []string {
	out, err := git(wt, "ls-files", "--others", "--ignored", "--exclude-standard", "--directory", "-z")
	if err != nil {
		return nil
	}
	return OrderIgnored(strings.Split(out, "\x00"))
}

// OrderIgnored puts what looks like a secret first (.env files, keys), then the
// files at the top, the folders at the top, and the rest. It leaves out .DS_Store
// and empty entries.
func OrderIgnored(list []string) []string {
	list = slices.DeleteFunc(slices.Clone(list), func(p string) bool { return p == "" || filepath.Base(p) == ".DS_Store" })
	rank := func(p string) int {
		if base := filepath.Base(p); strings.HasPrefix(base, ".env") || slices.Contains([]string{".key", ".pem", ".p12"}, filepath.Ext(base)) {
			return -1
		}
		r := 2 * strings.Count(strings.TrimSuffix(p, "/"), "/")
		if strings.HasSuffix(p, "/") {
			r++
		}
		return r
	}
	slices.SortStableFunc(list, func(a, b string) int { return rank(a) - rank(b) })
	return list
}

// Todo counts the steps that remove something.
func Todo(steps []Step) int {
	n := 0
	for _, s := range steps {
		if s.Action != Skip {
			n++
		}
	}
	return n
}

// Result is the outcome of RunPlan.
type Result struct {
	Done, Skipped, Refused int
	Removed                []string // paths
	Errors                 []string // git's error lines
}

// RunPlan removes the planned worktrees one at a time. It checks each one again
// first, with fresh guards. git's output goes to log.
func RunPlan(wanted []Class, steps []Step, g Guards, log io.Writer, report Progress) Result {
	var res Result
	todo, n := Todo(steps), 0
	for _, s := range steps {
		if s.Action == Skip {
			continue
		}
		n++
		if report != nil {
			report(n, todo, filepath.Base(s.Row.Repo)+" · "+filepath.Base(s.Row.Path))
		}
		if action, why := Decide(wanted, s.Row, g); action == Skip {
			res.Skipped++
			fmt.Fprintf(log, "SKIPPED %s: %s\n", s.Row.Path, why)
			continue
		}
		// also for a missing folder: unlike `worktree prune`, it drops only this entry
		args := []string{"-C", s.Row.Repo, "worktree", "remove"}
		if s.Row.Class == Keep {
			// the user picked it with its work; the second --force also removes a locked one
			args = append(args, "--force", "--force")
		}
		cmd := exec.Command("git", append(args, s.Row.Path)...)
		cmd.Env = append(os.Environ(), "LC_ALL=C")
		out, err := cmd.CombinedOutput()
		_, _ = log.Write(out)
		if err != nil {
			res.Refused++
			fmt.Fprintf(log, "REFUSED %s\n", s.Row.Path)
			res.Errors = append(res.Errors, "REFUSED "+s.Row.Path)
			for _, l := range lines(string(out)) {
				if strings.HasPrefix(l, "fatal") || strings.HasPrefix(l, "error") {
					res.Errors = append(res.Errors, "  "+l)
				}
			}
			continue
		}
		res.Done++
		res.Removed = append(res.Removed, s.Row.Path)
	}
	return res
}

// Clean runs a plan with fresh guards, writes git's output to the clean log, and
// drops the removed worktrees from the saved scan of root.
func (c Config) Clean(root string, saved Saved, wanted []Class, steps []Step, report Progress) (Result, Saved, error) {
	if err := os.MkdirAll(c.CacheDir, 0o755); err != nil {
		return Result{}, saved, fmt.Errorf("cannot create %s: %w", c.CacheDir, err)
	}
	log, err := os.Create(c.LogPath())
	if err != nil {
		return Result{}, saved, fmt.Errorf("cannot write the log: %w", err)
	}
	defer log.Close()
	// guards again: things may have changed while the plan was on screen
	res := RunPlan(wanted, steps, LoadGuards(c.BloomDB, c.BloomDir), log, report)
	saved = saved.Without(res.Removed)
	return res, saved, Save(c.ScanPath(root), saved)
}
