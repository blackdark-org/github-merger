package decide

import (
	"testing"
	"time"
)

func TestDecide(t *testing.T) {
	now := time.Date(2026, 9, 22, 12, 0, 0, 0, time.UTC)

	tests := []struct {
		name   string
		mutate func(cfg *Config, snap *Snapshot)
		merge  bool
		method Method
		reason string
	}{
		{
			name: "missing required label",
			mutate: func(_ *Config, snap *Snapshot) {
				snap.Labels = nil
			},
			reason: "missing-label",
		},
		{
			name: "blocked label",
			mutate: func(_ *Config, snap *Snapshot) {
				snap.Labels = []string{"automerge", "wip"}
			},
			reason: "blocked-label",
		},
		{
			name: "draft",
			mutate: func(_ *Config, snap *Snapshot) {
				snap.Draft = true
			},
			reason: "draft",
		},
		{
			name: "fork",
			mutate: func(_ *Config, snap *Snapshot) {
				snap.HeadOwner = "other"
			},
			reason: "fork",
		},
		{
			name: "null head repo",
			mutate: func(_ *Config, snap *Snapshot) {
				snap.HeadOwner = ""
				snap.HeadName = ""
			},
			reason: "fork",
		},
		{
			name: "squash label",
			mutate: func(_ *Config, snap *Snapshot) {
				snap.Labels = []string{"automerge", "squash"}
			},
			merge:  true,
			method: MethodSquash,
			reason: "ready",
		},
		{
			name:   "no squash label",
			merge:  true,
			method: MethodMerge,
			reason: "ready",
		},
		{
			name: "mergeable false",
			mutate: func(_ *Config, snap *Snapshot) {
				f := false
				snap.Mergeable = &f
			},
			reason: "conflict",
		},
		{
			name: "mergeable state dirty",
			mutate: func(_ *Config, snap *Snapshot) {
				snap.MergeableState = "dirty"
			},
			reason: "conflict",
		},
		{
			name: "mergeable null",
			mutate: func(_ *Config, snap *Snapshot) {
				snap.Mergeable = nil
			},
			reason: "unknown",
		},
		{
			name: "zero suites",
			mutate: func(_ *Config, snap *Snapshot) {
				snap.Suites = nil
			},
			reason: "no-suites",
		},
		{
			name: "suite not completed",
			mutate: func(_ *Config, snap *Snapshot) {
				snap.Suites[0].Status = "queued"
			},
			reason: "suites-pending",
		},
		{
			name: "queued suites without runs are ignored",
			mutate: func(_ *Config, snap *Snapshot) {
				snap.Suites = append(snap.Suites,
					CheckSuite{ID: 9, Status: "queued", CreatedAt: now.Add(-2 * time.Minute)},
					CheckSuite{ID: 10, Status: "queued", CreatedAt: now.Add(-2 * time.Minute)},
				)
			},
			merge:  true,
			method: MethodMerge,
			reason: "ready",
		},
		{
			name: "in progress suite without runs blocks",
			mutate: func(_ *Config, snap *Snapshot) {
				snap.Suites = append(snap.Suites, CheckSuite{
					ID: 9, Status: "in_progress", CreatedAt: now.Add(-2 * time.Minute),
				})
			},
			reason: "suites-pending",
		},
		{
			name: "only empty queued suites",
			mutate: func(_ *Config, snap *Snapshot) {
				snap.Suites = []CheckSuite{
					{ID: 9, Status: "queued", CreatedAt: now.Add(-2 * time.Minute)},
				}
				snap.Runs = nil
			},
			reason: "no-checks",
		},
		{
			name: "draft suite predates ready for review",
			mutate: func(_ *Config, snap *Snapshot) {
				snap.Suites[0].CreatedAt = now.Add(-10 * time.Minute)
				snap.ReadyAt = now.Add(-30 * time.Second)
			},
			reason: "stale-suites",
		},
		{
			name: "former draft with no ready event fails closed",
			mutate: func(_ *Config, snap *Snapshot) {
				snap.DraftAt = now.Add(-10 * time.Minute)
			},
			reason: "ready-unknown",
		},
		{
			name: "converted back to draft after last ready event",
			mutate: func(_ *Config, snap *Snapshot) {
				snap.ReadyAt = now.Add(-20 * time.Minute)
				snap.DraftAt = now.Add(-10 * time.Minute)
			},
			reason: "ready-unknown",
		},
		{
			name: "mixed pre and post readiness suites",
			mutate: func(_ *Config, snap *Snapshot) {
				snap.Suites[0].CreatedAt = now.Add(-10 * time.Minute)
				snap.DraftAt = now.Add(-15 * time.Minute)
				snap.ReadyAt = now.Add(-5 * time.Minute)
				snap.Suites = append(snap.Suites, CheckSuite{
					ID: 9, Status: "completed", CreatedAt: now.Add(-4 * time.Minute),
				})
				snap.Runs = append(snap.Runs, CheckRun{
					ID: 10, SuiteID: 9, Name: "fresh", Status: "completed", Conclusion: "success",
				})
			},
			reason: "stale-suites",
		},
		{
			name: "new empty suite is not evidence after ready",
			mutate: func(_ *Config, snap *Snapshot) {
				snap.Suites[0].CreatedAt = now.Add(-10 * time.Minute)
				snap.ReadyAt = now.Add(-5 * time.Minute)
				snap.Suites = append(snap.Suites, CheckSuite{
					ID: 9, Status: "queued", CreatedAt: now.Add(-4 * time.Minute),
				})
			},
			reason: "stale-suites",
		},
		{
			name: "new unrelated run cannot refresh old checks",
			mutate: func(_ *Config, snap *Snapshot) {
				snap.Suites[0].CreatedAt = now.Add(-10 * time.Minute)
				snap.ReadyAt = now.Add(-5 * time.Minute)
				snap.Suites = append(snap.Suites, CheckSuite{
					ID: 9, Status: "completed", CreatedAt: now.Add(-4 * time.Minute),
				})
				snap.Runs = append(snap.Runs, CheckRun{
					ID: 10, SuiteID: 9, Name: "unrelated", Status: "completed", Conclusion: "success",
				})
			},
			reason: "stale-suites",
		},
		{
			name: "no checks fallback after ready",
			mutate: func(cfg *Config, snap *Snapshot) {
				cfg.NoChecksAfter = 10 * time.Minute
				snap.ReadyAt = now.Add(-20 * time.Minute)
				snap.Suites = []CheckSuite{{ID: 9, Status: "queued", CreatedAt: now.Add(-11 * time.Minute)}}
				snap.Runs = nil
			},
			merge:  true,
			method: MethodMerge,
			reason: "ready-no-checks",
		},
		{
			name: "no checks fallback waits from readiness when suite older",
			mutate: func(cfg *Config, snap *Snapshot) {
				cfg.NoChecksAfter = 10 * time.Minute
				snap.ReadyAt = now.Add(-5 * time.Minute)
				snap.Suites = []CheckSuite{{ID: 9, Status: "queued", CreatedAt: now.Add(-20 * time.Minute)}}
				snap.Runs = nil
			},
			reason: "no-checks",
		},
		{
			name: "no checks fallback permits old suite after readiness delay",
			mutate: func(cfg *Config, snap *Snapshot) {
				cfg.NoChecksAfter = 10 * time.Minute
				snap.ReadyAt = now.Add(-11 * time.Minute)
				snap.Suites = []CheckSuite{{ID: 9, Status: "queued", CreatedAt: now.Add(-20 * time.Minute)}}
				snap.Runs = nil
			},
			merge:  true,
			method: MethodMerge,
			reason: "ready-no-checks",
		},
		{
			name: "no checks fallback waits from newer suite",
			mutate: func(cfg *Config, snap *Snapshot) {
				cfg.NoChecksAfter = 10 * time.Minute
				snap.ReadyAt = now.Add(-20 * time.Minute)
				snap.Suites = []CheckSuite{{ID: 9, Status: "queued", CreatedAt: now.Add(-5 * time.Minute)}}
				snap.Runs = nil
			},
			reason: "no-checks",
		},
		{
			name: "suite with run after ready is evidence",
			mutate: func(_ *Config, snap *Snapshot) {
				snap.Suites[0].CreatedAt = now.Add(-10 * time.Minute)
				snap.ReadyAt = now.Add(-5 * time.Minute)
				snap.Suites = append(snap.Suites, CheckSuite{
					ID: 9, Status: "completed", CreatedAt: now.Add(-4 * time.Minute),
				})
				snap.Runs = append(snap.Runs, CheckRun{
					ID: 10, SuiteID: 9, Name: "lint", Status: "completed", Conclusion: "success",
				})
			},
			merge:  true,
			method: MethodMerge,
			reason: "ready",
		},
		{
			name: "newest empty suite still settles",
			mutate: func(_ *Config, snap *Snapshot) {
				snap.Suites = append(snap.Suites, CheckSuite{
					ID: 9, Status: "queued", CreatedAt: now.Add(-30 * time.Second),
				})
			},
			reason: "settling",
		},
		{
			name: "newest suite inside settle",
			mutate: func(_ *Config, snap *Snapshot) {
				snap.Suites = []CheckSuite{
					{Status: "completed", CreatedAt: now.Add(-2 * time.Minute)},
					{Status: "completed", CreatedAt: now.Add(-30 * time.Second)},
				}
			},
			reason: "settling",
		},
		{
			name: "zero check runs",
			mutate: func(_ *Config, snap *Snapshot) {
				snap.Runs = nil
			},
			reason: "no-checks",
		},
		{
			name: "no checks before no-checks delay",
			mutate: func(cfg *Config, snap *Snapshot) {
				cfg.NoChecksAfter = 10 * time.Minute
				snap.Suites = []CheckSuite{{ID: 9, Status: "queued", CreatedAt: now.Add(-5 * time.Minute)}}
				snap.Runs = nil
			},
			reason: "no-checks",
		},
		{
			name: "no checks after no-checks delay",
			mutate: func(cfg *Config, snap *Snapshot) {
				cfg.NoChecksAfter = 10 * time.Minute
				snap.Suites = []CheckSuite{{ID: 9, Status: "queued", CreatedAt: now.Add(-11 * time.Minute)}}
				snap.Runs = nil
			},
			merge:  true,
			method: MethodMerge,
			reason: "ready-no-checks",
		},
		{
			name: "no-checks delay keeps in progress suite blocking",
			mutate: func(cfg *Config, snap *Snapshot) {
				cfg.NoChecksAfter = 10 * time.Minute
				snap.Suites = []CheckSuite{{ID: 9, Status: "in_progress", CreatedAt: now.Add(-time.Hour)}}
				snap.Runs = nil
			},
			reason: "suites-pending",
		},
		{
			name: "no-checks delay keeps combined status",
			mutate: func(cfg *Config, snap *Snapshot) {
				cfg.NoChecksAfter = 10 * time.Minute
				snap.Suites = []CheckSuite{{ID: 9, Status: "queued", CreatedAt: now.Add(-time.Hour)}}
				snap.Runs = nil
				snap.StatusTotal = 1
				snap.StatusState = "pending"
			},
			reason: "status",
		},
		{
			name: "check not completed",
			mutate: func(_ *Config, snap *Snapshot) {
				snap.Runs[0].Status = "in_progress"
				snap.Runs[0].Conclusion = ""
			},
			reason: "checks-pending",
		},
		{
			name: "failed conclusion",
			mutate: func(_ *Config, snap *Snapshot) {
				snap.Runs[0].Conclusion = "failure"
			},
			reason: "checks-failed",
		},
		{
			name: "cancelled conclusion",
			mutate: func(_ *Config, snap *Snapshot) {
				snap.Runs[0].Conclusion = "cancelled"
			},
			reason: "checks-failed",
		},
		{
			name: "cancelled run loses to higher id success",
			mutate: func(_ *Config, snap *Snapshot) {
				snap.Runs = []CheckRun{
					{ID: 1, Name: "lint", Status: "completed", Conclusion: "cancelled", CompletedAt: now},
					{ID: 2, Name: "lint", Status: "completed", Conclusion: "success", CompletedAt: now.Add(-time.Minute)},
				}
			},
			merge:  true,
			method: MethodMerge,
			reason: "ready",
		},
		{
			name: "skipped check",
			mutate: func(_ *Config, snap *Snapshot) {
				snap.Runs[0].Conclusion = "skipped"
			},
			merge:  true,
			method: MethodMerge,
			reason: "ready",
		},
		{
			name:   "combined status absent",
			merge:  true,
			method: MethodMerge,
			reason: "ready",
		},
		{
			name: "combined status failure",
			mutate: func(_ *Config, snap *Snapshot) {
				snap.StatusTotal = 2
				snap.StatusState = "failure"
			},
			reason: "status",
		},
		{
			name: "failure is not hidden by same name in another suite",
			mutate: func(_ *Config, snap *Snapshot) {
				snap.Runs[0].Conclusion = "failure"
				addSuite(snap, CheckSuite{ID: 9, CreatedAt: now.Add(-2 * time.Minute)}, "lint", "success")
			},
			reason: "checks-failed",
		},
		{
			name: "failure rerun in its own suite passes",
			mutate: func(_ *Config, snap *Snapshot) {
				snap.Runs[0].Conclusion = "failure"
				snap.Runs = append(snap.Runs, CheckRun{ID: 3, SuiteID: 1, Name: "lint", Status: "completed", Conclusion: "success"})
				addSuite(snap, CheckSuite{ID: 9, CreatedAt: now.Add(-2 * time.Minute)}, "lint", "success")
			},
			merge:  true,
			method: MethodMerge,
			reason: "ready",
		},
		{
			name: "cancelled run is superseded by another suite",
			mutate: func(_ *Config, snap *Snapshot) {
				snap.Runs[0].Conclusion = "cancelled"
				addSuite(snap, CheckSuite{ID: 9, CreatedAt: now.Add(-2 * time.Minute)}, "lint", "success")
			},
			merge:  true,
			method: MethodMerge,
			reason: "ready",
		},
		{
			name: "draft failure is superseded after ready",
			mutate: func(_ *Config, snap *Snapshot) {
				snap.Runs[0].Conclusion = "failure"
				snap.Suites[0].CreatedAt = now.Add(-10 * time.Minute)
				snap.ReadyAt = now.Add(-5 * time.Minute)
				addSuite(snap, CheckSuite{ID: 9, CreatedAt: now.Add(-4 * time.Minute)}, "lint", "success")
			},
			merge:  true,
			method: MethodMerge,
			reason: "ready",
		},
		{
			name: "suite that failed to start",
			mutate: func(_ *Config, snap *Snapshot) {
				snap.Suites = append(snap.Suites, CheckSuite{ID: 9, Status: "completed", Conclusion: "startup_failure", CreatedAt: now.Add(-2 * time.Minute)})
			},
			reason: "suite-failed",
		},
		{
			name: "draft suite that failed to start still blocks after ready",
			mutate: func(_ *Config, snap *Snapshot) {
				snap.ReadyAt = now.Add(-5 * time.Minute)
				snap.Suites[0].CreatedAt = now.Add(-4 * time.Minute)
				snap.Suites = append(snap.Suites, CheckSuite{ID: 9, Status: "completed", Conclusion: "startup_failure", CreatedAt: now.Add(-10 * time.Minute)})
			},
			reason: "suite-failed",
		},
		{
			name: "suite that failed without runs",
			mutate: func(_ *Config, snap *Snapshot) {
				snap.Suites = append(snap.Suites, CheckSuite{ID: 9, Status: "completed", Conclusion: "failure", CreatedAt: now.Add(-2 * time.Minute)})
			},
			reason: "suite-failed",
		},
		{
			name: "suite awaiting approval",
			mutate: func(_ *Config, snap *Snapshot) {
				snap.Suites = append(snap.Suites, CheckSuite{ID: 9, Status: "completed", Conclusion: "action_required", CreatedAt: now.Add(-2 * time.Minute)})
			},
			reason: "suite-failed",
		},
		{
			name: "no-checks delay keeps failed suite blocking",
			mutate: func(cfg *Config, snap *Snapshot) {
				cfg.NoChecksAfter = time.Minute
				snap.Suites[0].Conclusion = "startup_failure"
				snap.Runs = nil
			},
			reason: "suite-failed",
		},
		{
			name: "cancelled suite without runs is ignored",
			mutate: func(_ *Config, snap *Snapshot) {
				snap.Suites = append(snap.Suites, CheckSuite{ID: 9, Status: "completed", Conclusion: "cancelled", CreatedAt: now.Add(-2 * time.Minute)})
			},
			merge:  true,
			method: MethodMerge,
			reason: "ready",
		},
		{
			name: "blocked label in another case",
			mutate: func(_ *Config, snap *Snapshot) {
				snap.Labels = []string{"automerge", "WIP"}
			},
			reason: "blocked-label",
		},
		{
			name:   "happy path",
			merge:  true,
			method: MethodMerge,
			reason: "ready",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := readyConfig()
			snap := readySnapshot(now)
			if tt.mutate != nil {
				tt.mutate(&cfg, &snap)
			}
			got := Decide(cfg, snap)
			if got.Merge != tt.merge || got.Method != tt.method || got.Reason != tt.reason {
				t.Fatalf("Decide() = %+v, want merge=%v method=%q reason=%q", got, tt.merge, tt.method, tt.reason)
			}
		})
	}
}

func TestCandidate(t *testing.T) {
	cfg := readyConfig()
	tests := []struct {
		name string
		pr   PullRequest
		want string
	}{
		{name: "labeled", pr: PullRequest{Labels: []string{"automerge"}}, want: ""},
		{name: "unlabeled draft", pr: PullRequest{Draft: true}, want: "missing-label"},
		{name: "blocked", pr: PullRequest{Labels: []string{"automerge", "wip"}}, want: "blocked-label"},
		{name: "blocked in another case", pr: PullRequest{Labels: []string{"automerge", "WIP"}}, want: "blocked-label"},
		{name: "draft", pr: PullRequest{Draft: true, Labels: []string{"automerge"}}, want: "draft"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Candidate(cfg, tt.pr); got != tt.want {
				t.Fatalf("Candidate() = %q, want %q", got, tt.want)
			}
		})
	}
}

func readyConfig() Config {
	return Config{
		Settle:             60 * time.Second,
		DefaultMergeMethod: MethodMerge,
		Require:            []string{"automerge"},
		Block:              []string{"wip"},
		SquashLabel:        "squash",
	}
}

func addSuite(snap *Snapshot, suite CheckSuite, name, conclusion string) {
	suite.Status = "completed"
	suite.Conclusion = conclusion
	snap.Suites = append(snap.Suites, suite)
	snap.Runs = append(snap.Runs, CheckRun{
		ID: suite.ID + 1, SuiteID: suite.ID, Name: name, Status: "completed", Conclusion: conclusion,
	})
}

func readySnapshot(now time.Time) Snapshot {
	mergeable := true
	return Snapshot{
		Labels:         []string{"automerge"},
		HeadSHA:        "abc",
		HeadOwner:      "acme",
		HeadName:       "app",
		BaseOwner:      "acme",
		BaseName:       "app",
		Mergeable:      &mergeable,
		MergeableState: "clean",
		Suites: []CheckSuite{{
			ID:        1,
			Status:    "completed",
			CreatedAt: now.Add(-2 * time.Minute),
		}},
		Runs: []CheckRun{{
			ID:          2,
			SuiteID:     1,
			Name:        "lint",
			Status:      "completed",
			Conclusion:  "success",
			CompletedAt: now.Add(-time.Minute),
		}},
		StatusTotal: 0,
		StatusState: "pending",
		Now:         now,
	}
}
