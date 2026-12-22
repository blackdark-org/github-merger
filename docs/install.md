# Install

## GitHub App

Create the app on the account that owns the repositories. Leave the webhook disabled. For a fixed `repos` list, install it on those repositories. For `org`, install it on all repositories in that account. One installation covers one account, so run one process per account.

Repository permissions:

- Contents: Read and write. Write is required. `PUT /pulls/{n}/merge` is granted by Contents, not by Pull requests.
- Pull requests: Read. The poller only lists and loads pull requests.
- Checks: Read
- Commit statuses: Read
- Metadata: Read. GitHub adds this to every app.

No other permissions. No webhook. Pull requests write, Actions, and Administration are unused.

Put the private key outside the git checkout.

## Docker

The image is `ghcr.io/blackdark-org/github-merger`. Use an exact version tag, or `0.1` to follow the 0.1 line. The process runs as UID 65532 and does not write to disk, so the mounted PEM and config must be readable by that user.

```sh
chown 65532:65532 app.pem config.yaml
chmod 400 app.pem
```

```sh
docker run -d --name github-merger --restart unless-stopped \
  --read-only \
  -e GITHUB_APP_ID=123456 \
  -e GITHUB_APP_INSTALLATION_ID=12345678 \
  -e GITHUB_APP_PRIVATE_KEY=/secrets/app.pem \
  -e GITHUB_MERGER_CONFIG=/config/config.yaml \
  -v "$PWD/app.pem:/secrets/app.pem:ro" \
  -v "$PWD/config.yaml:/config/config.yaml:ro" \
  ghcr.io/blackdark-org/github-merger:0.1
```

```yaml
services:
  github-merger:
    image: ghcr.io/blackdark-org/github-merger:0.1
    restart: unless-stopped
    read_only: true
    environment:
      GITHUB_APP_ID: "123456"
      GITHUB_APP_INSTALLATION_ID: "12345678"
      GITHUB_APP_PRIVATE_KEY: /secrets/app.pem
      GITHUB_MERGER_CONFIG: /config/config.yaml
    volumes:
      - ./app.pem:/secrets/app.pem:ro
      - ./config.yaml:/config/config.yaml:ro
```

`config.yaml` is `config.example.yaml` with your `owner/name` repos or `org`. The container logs `start` and then skips or merges each open pull request. It exits immediately if `GITHUB_MERGER_CONFIG` is unset.

## Binary and systemd

```sh
mise exec -- go run ./cmd/github-merger
```

`github-merger.service` is a systemd unit for the same process. Install the binary at `/usr/local/bin/github-merger` and point the unit at the config and PEM.
