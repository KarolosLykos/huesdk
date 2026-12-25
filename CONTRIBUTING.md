# Contributing to huesdk

Thanks for wanting to help! Bug reports, hardware test reports, docs fixes
and pull requests are all welcome.

## Before you start

- **Bugs and ideas:** open an [issue](https://github.com/karoloslykos/huesdk/issues/new/choose)
  first, so we can agree on the approach before you write code.
- **Own Hue hardware beyond lights and a dimmer?** The
  [hardware testing](https://karoloslykos.github.io/huesdk/hardware-testing/)
  page lists features that have never run on a real device. A "Hardware test
  report" issue is one of the most useful contributions there is.
- **Security issues:** please don't open a public issue. See [SECURITY.md](SECURITY.md).

## Making a change

1. Fork the repo and create a branch from `main`.
2. Make your change, with tests. The repo holds four Go modules (the library
   at the root, `cmd/huectl`, `cmd/huetui` and `cmd/huemcp`); run the checks in each one you
   touched:

   ```sh
   go build ./... && go vet ./... && test -z "$(gofmt -l .)" && go test ./... -race && golangci-lint run ./...
   ```

3. Update the docs under `website/` if you changed behavior, commands or keys.
   Preview them with `pip install zensical && zensical serve`.
4. Open a pull request against `main` and fill in the template.

All changes reach `main` through pull requests, and CI must pass before one can
be merged. A maintainer reviews and merges it.

## Commit messages

Use [Conventional Commits](https://www.conventionalcommits.org/) subjects,
like the existing history:

```text
feat: add sunset start times to huetui's smart scene editor
fix: send the second field in smart scene clock times
docs: document huetui's activity log
```

## More detail

[Contributing](https://karoloslykos.github.io/huesdk/contributing/) on the docs
site covers the repo layout and how each module is tested, including the
real-bridge integration tests.

By contributing, you agree that your contributions are licensed under the
[MIT License](LICENSE), and to follow the [Code of Conduct](CODE_OF_CONDUCT.md).
