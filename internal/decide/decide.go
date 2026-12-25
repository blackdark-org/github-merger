package decide

import (
	"strings"
	"time"
)

type Method string

const (
	MethodMerge  Method = "merge"
	MethodSquash Method = "squash"
)

type Config struct {
	Settle             time.Duration
	NoChecksAfter      time.Duration
	DefaultMergeMethod Method
	Require            []string
	Block              []string
	SquashLabel        string
}

type PullRequest struct {
	Number int
	Draft  bool
	Labels []string
}

type CheckRun struct {
	ID          int64
	SuiteID     int64
	Name        string
	Status      string
	Conclusion  string
	CompletedAt time.Time
}

type CheckSuite struct {
	ID         int64
	Status     string
	Conclusion string
	CreatedAt  time.Time
}

type Snapshot struct {
	Draft          bool
	Labels         []string
	HeadSHA        string
	HeadOwner      string
	HeadName       string
	BaseOwner      string
	BaseName       string
	Mergeable      *bool
	MergeableState string
	ReadyAt        time.Time
	DraftAt        time.Time // latest convert_to_draft event
	Suites         []CheckSuite
	Runs           []CheckRun
	StatusTotal    int
	StatusState    string
	Now            time.Time
}

type Decision struct {
	Merge  bool
	Method Method
	Reason string
}

func Decide(cfg Config, snap Snapshot) Decision {
	switch {
	case snap.Draft:
		return skip("draft")
	case snap.HeadOwner == "" || snap.HeadName == "":
		return skip("fork")
	case snap.HeadOwner != snap.BaseOwner || snap.HeadName != snap.BaseName:
		return skip("fork")
	case isBlocked(snap.Labels, cfg.Block):
		return skip("blocked-label")
	case !hasAll(snap.Labels, cfg.Require):
		return skip("missing-label")
	case snap.Mergeable == nil:
		return skip("unknown")
	case !*snap.Mergeable || snap.MergeableState == "dirty":
		return skip("conflict")
	case len(snap.Suites) == 0:
		return skip("no-suites")
	case !suitesCompleted(snap.Suites, snap.Runs):
		return skip("suites-pending")
	case hasFailedEmptySuite(snap.Suites, snap.Runs):
		return skip("suite-failed")
	case !snap.DraftAt.IsZero() && !snap.ReadyAt.After(snap.DraftAt):
		// Draft history without a later visible ready_for_review event: fail closed.
		return skip("ready-unknown")
	case !currentSuites(snap.ReadyAt, snap.Suites, snap.Runs):
		return skip("stale-suites")
	case !settled(cfg.Settle, snap.Now, snap.Suites):
		return skip("settling")
	}

	reason := "ready"
	kept := latestRuns(snap.Runs)
	if len(kept) == 0 {
		if cfg.NoChecksAfter <= 0 || !settledAfter(cfg.NoChecksAfter, snap.Now, snap.Suites, snap.ReadyAt) {
			return skip("no-checks")
		}
		reason = "ready-no-checks"
	}
	for _, run := range kept {
		if run.Status != "completed" {
			return skip("checks-pending")
		}
		if !passed(run) {
			return skip("checks-failed")
		}
	}
	if hasFailureInAnySuite(snap.ReadyAt, snap.Suites, snap.Runs) {
		return skip("checks-failed")
	}
	if snap.StatusTotal > 0 && snap.StatusState != "success" {
		return skip("status")
	}

	method := cfg.DefaultMergeMethod
	if method == "" {
		method = MethodMerge
	}
	if cfg.SquashLabel != "" && hasLabel(snap.Labels, cfg.SquashLabel) {
		method = MethodSquash
	}
	return Decision{Merge: true, Method: method, Reason: reason}
}

// Candidate filters on list fields only. Decide re-checks them on the full pull request.
func Candidate(cfg Config, pr PullRequest) string {
	switch {
	case !hasAll(pr.Labels, cfg.Require):
		return "missing-label"
	case isBlocked(pr.Labels, cfg.Block):
		return "blocked-label"
	case pr.Draft:
		return "draft"
	}
	return ""
}

func skip(reason string) Decision {
	return Decision{Reason: reason}
}

func suitesCompleted(suites []CheckSuite, runs []CheckRun) bool {
	for _, suite := range suites {
		if suite.Status == "completed" {
			continue
		}
		// GitHub opens a suite for every installed app. An app that never
		// creates a run leaves it queued. The checks UI does not show it.
		if suite.Status == "queued" && !suiteHasRuns(suite.ID, runs) {
			continue
		}
		return false
	}
	return true
}

// A workflow that cannot start or waits for approval completes its suite without
// a check run. A cancelled empty suite is normal: concurrency replaced it.
func hasFailedEmptySuite(suites []CheckSuite, runs []CheckRun) bool {
	for _, suite := range suites {
		switch suite.Conclusion {
		case "failure", "startup_failure", "action_required", "timed_out":
			if !suiteHasRuns(suite.ID, runs) {
				return true
			}
		}
	}
	return false
}

// Check runs do not name their workflow, so a same-named run in another suite may
// belong to a different workflow and must not hide a failure. Two cases are safe:
// concurrency cancels runs it replaces, and readiness replaces draft suites.
func hasFailureInAnySuite(readyAt time.Time, suites []CheckSuite, runs []CheckRun) bool {
	draftSuites := make(map[int64]bool)
	for _, suite := range suites {
		draftSuites[suite.ID] = suite.CreatedAt.Before(readyAt)
	}
	bySuite := make(map[int64][]CheckRun)
	for _, run := range runs {
		if !draftSuites[run.SuiteID] {
			bySuite[run.SuiteID] = append(bySuite[run.SuiteID], run)
		}
	}
	for _, suiteRuns := range bySuite {
		for _, run := range latestRuns(suiteRuns) {
			if !passed(run) && run.Conclusion != "cancelled" {
				return true
			}
		}
	}
	return false
}

func passed(run CheckRun) bool {
	return run.Conclusion == "success" || run.Conclusion == "skipped"
}

func suiteHasRuns(id int64, runs []CheckRun) bool {
	for _, run := range runs {
		if run.SuiteID == id {
			return true
		}
	}
	return false
}

func currentSuites(readyAt time.Time, suites []CheckSuite, runs []CheckRun) bool {
	if readyAt.IsZero() {
		return true
	}
	kept := latestRuns(runs)
	if len(kept) == 0 {
		// No checks provide evidence. The opt-in no-checks delay handles
		// readiness and the latest suite separately in Decide.
		return true
	}
	// Every selected check must belong to a suite created after readiness.
	// An unrelated new check must not make older draft-run checks current.
	for _, run := range kept {
		current := false
		for _, suite := range suites {
			if suite.ID == run.SuiteID && !suite.CreatedAt.IsZero() && !suite.CreatedAt.Before(readyAt) {
				current = true
				break
			}
		}
		if !current {
			return false
		}
	}
	return true
}

func settled(settle time.Duration, now time.Time, suites []CheckSuite) bool {
	return settledAfter(settle, now, suites, time.Time{})
}

func settledAfter(settle time.Duration, now time.Time, suites []CheckSuite, after time.Time) bool {
	var newest time.Time
	for _, suite := range suites {
		if suite.CreatedAt.After(newest) {
			newest = suite.CreatedAt
		}
	}
	if newest.IsZero() {
		return false
	}
	if after.After(newest) {
		newest = after
	}
	return now.Sub(newest) >= settle
}

func latestRuns(runs []CheckRun) []CheckRun {
	best := make(map[string]CheckRun)
	for _, run := range runs {
		if run.Name == "" {
			continue
		}
		prev, ok := best[run.Name]
		if !ok || run.ID > prev.ID {
			best[run.Name] = run
		}
	}
	out := make([]CheckRun, 0, len(best))
	for _, run := range best {
		out = append(out, run)
	}
	return out
}

func hasAll(labels, want []string) bool {
	for _, name := range want {
		if !hasLabel(labels, name) {
			return false
		}
	}
	return true
}

func isBlocked(labels, block []string) bool {
	for _, name := range block {
		for _, label := range labels {
			if strings.EqualFold(label, name) {
				return true
			}
		}
	}
	return false
}

func hasLabel(labels []string, name string) bool {
	for _, label := range labels {
		if label == name {
			return true
		}
	}
	return false
}
