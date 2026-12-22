<div align="center">

# github-merger

**Auto-merge labeled GitHub pull requests in private repositories once their checks pass.**<br>
A small self-hosted GitHub App poller, for repositories without GitHub's own auto-merge.

[![CI](https://github.com/blackdark-org/github-merger/actions/workflows/ci.yml/badge.svg)](https://github.com/blackdark-org/github-merger/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/blackdark-org/github-merger)](https://github.com/blackdark-org/github-merger/releases/latest)
[![License](https://img.shields.io/github/license/blackdark-org/github-merger)](LICENSE)

[Install](docs/install.md) · [Configuration](docs/configuration.md) · [Contributing](CONTRIBUTING.md)

</div>

## Why

GitHub does not offer auto-merge on private repositories of free plans, so green dependency pull requests wait for someone to click.

- **Label driven**: only pull requests with every required label and no blocked label merge.
- **Waits for checks**: queued suites without runs count only toward the settle time; the latest run of each check must be successful or skipped.
- **Few permissions**: no webhook, no Administration, Actions or pull request write access.
- **Whole account or a list**: watch named repositories, or every repository the app can access.

## Install

[Create a GitHub App and install it](docs/install.md#github-app), copy `config.example.yaml` to `config.yaml`, replace `owner/name` with your repositories (or set `org` and remove `repos`), then run the image:

```sh
docker run -d --name github-merger --restart unless-stopped --read-only \
  -e GITHUB_APP_ID=123456 -e GITHUB_APP_INSTALLATION_ID=12345678 \
  -e GITHUB_APP_PRIVATE_KEY=/secrets/app.pem -e GITHUB_MERGER_CONFIG=/config/config.yaml \
  -v "$PWD/app.pem:/secrets/app.pem:ro" -v "$PWD/config.yaml:/config/config.yaml:ro" \
  ghcr.io/blackdark-org/github-merger:0.1
```

The files must be readable by UID 65532. Compose, systemd and permissions: [docs/install.md](docs/install.md).

## Features

### Merge rules

- **Draft aware**: after a draft becomes ready, only checks started since then count.
- **Settle time**: the newest check suite must be a set age before merging.
- **Squash by label**: a `squash` label squashes; otherwise your default merge method applies.
- **Same repository only**: pull requests from forks never merge.

## More

- [Configuration](docs/configuration.md): every setting and the exact merge rules.
- [Contributing](CONTRIBUTING.md): dev setup and `mise run check`. Issues and PRs are welcome.

---

<p align="center">
<a href="https://github.com/blackdark-org/github-merger/issues/new">Report a bug</a> · License: <a href="LICENSE">MIT</a>
</p>
