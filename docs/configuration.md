# Configuration

## When a pull request merges

A pull request merges only when it has every required label, none of the blocked labels (in any case), is not a draft, comes from the same repository, and `mergeable` is true. Every suite in progress, or queued with runs, must be completed. A suite that failed to start or waits for approval, so it has no check runs, blocks, also when it dates from the draft phase; approve it or push a new commit to clear it. After a draft becomes ready, the highest-id run of each check name must come from a suite created since; draft history without a visible ready event blocks. The newest suite must be `settle` old and those runs `success` or `skipped`. A failed run also blocks when another suite has a newer run of the same name, because two workflows can share a check name; re-run the failed job to clear it. Cancelled runs and suites from before readiness do not block this way. With no check runs, it merges only if `merge_without_checks_after` is set and both the newest suite and readiness are that old. A `squash` label selects squash; otherwise `default_merge_method` (`merge` by default).

## Settings

Copy `config.example.yaml`. An unknown key stops the service at startup. `repos` entries are `owner/name`. `org` is an account name: at startup the service watches every repository the installation can access in that account, skips archived repositories, and combines the result with `repos` without duplicates. An explicitly named archived repo stays watched, so a merge into it fails each tick. Set at least one of `org` and `repos`. Discovery runs only at startup, so restart after adding a repository. Every watched repository costs one or more list calls per interval, one per 100 open pull requests.

Open pull requests without the required labels, with a blocked label, or in draft are skipped from the list response, so they cost no further API calls. Unlabeled skips log at debug. Failed reads are retried twice (after 1s and 2s) on 5xx, 429, or network errors. A merge call is never retried.

Environment:

- `GITHUB_MERGER_CONFIG`: path to the YAML file
- `GITHUB_APP_ID`
- `GITHUB_APP_INSTALLATION_ID`
- `GITHUB_APP_PRIVATE_KEY`: path to the PEM file

The app id and installation id are not secrets. The PEM is.
