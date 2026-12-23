# NotifyMe

[![Test](https://github.com/nicola-strappazzon/notifyme/actions/workflows/test.yaml/badge.svg?branch=main)](https://github.com/nicola-strappazzon/notifyme/actions/workflows/test.yaml)
[![Latest Release](https://img.shields.io/github/release/nicola-strappazzon/notifyme)](https://github.com/nicola-strappazzon/notifyme/releases)

Execute command in bash and wait to finished execution to send notification via slack. It is good to save time for custom
jobs when take much time to complete and have news when is finished and profit the time.

![Slack Message](assents/slack.png)

## Installation

### macOS

Using [Homebrew](https://brew.sh/):

```bash
brew install nicola-strappazzon/tap/notifyme
```

The Homebrew cask automatically removes the macOS quarantine attribute from the
installed binary. No manual `xattr` command is needed. This applies only on macOS.

### Linux

Install and activate [mise](https://mise.jdx.dev/getting-started), then run:

```bash
mise use -g github:nicola-strappazzon/notifyme@latest
```

#### Manual installation

```bash
curl -sL https://github.com/nicola-strappazzon/notifyme/releases/latest/download/notifyme_linux_amd64.tar.gz | tar -xz
sudo mv notifyme /usr/local/bin/notifyme
```

For ARM, replace `amd64` with `arm64`.

## Configure

Define this environment variables on bash before execute command.

```bash
export NOTIFYME_SLACK_TOKEN=x35QCtUUQ*B376M2D8F.JntD801gqXwOMTYuZTdGhNQ0
export NOTIFYME_SLACK_CHANNEL=alerts
```

## Usage

Is very easy to use:

```bash
notifyme "mysqldump --login-path=local foo | gzip > backup.tar.gz"
```

And work on something else until you wait for notification in slack. Maybe to not lost execution, run this command
into `tmux` or `screen`.

## Release

Push a tag that starts with `v`:

```bash
git tag v0.2.0
git push origin v0.2.0
```

GitHub Actions builds the binaries, creates the release and updates the cask in `nicola-strappazzon/homebrew-tap`. It
needs the `Release` environment with a `GH_TOKEN` secret that can write to both repositories.
