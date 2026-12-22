# Contributing

Tools come from `mise.toml`.

```sh
mise run check   # format, vet, race-enabled tests
mise run zizmor  # after changing workflows
```

After changing the container or startup configuration, build the Docker image.

## Releasing

release-please keeps a release PR (close and reopen it to start CI). Merging it tags `vX.Y.Z`, attaches the GoReleaser archives and pushes the signed image. The signature's certificate identity is `release.yml@refs/heads/main`.

If publishing fails, use **Re-run failed jobs**, or run `release.yml` from `main` with the tag. **Re-run all jobs** publishes nothing, because the release already exists. Running it from another branch changes the signing identity to that branch.
