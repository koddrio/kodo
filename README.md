# kodo

The command line for [Koddrio Cloud](https://koddrio.com). It manages sites,
clients, domains, backups, staging, deploys and SSH keys through the
[Koddrio Cloud API](https://koddrio.com/docs/api/).

## Install

Download the binary for your system from the
[latest release](https://github.com/koddrio/kodo/releases/latest). On Linux:

```
curl -fsSL -o kodo https://github.com/koddrio/kodo/releases/latest/download/kodo-linux-amd64
chmod +x kodo
sudo mv kodo /usr/local/bin/
```

The other binaries are `kodo-linux-arm64`, `kodo-darwin-arm64`,
`kodo-darwin-amd64` and `kodo-windows-amd64.exe`. `checksums.txt` in the
release has the SHA-256 of each.

Or build it with Go 1.22 or later:

```
go install github.com/koddrio/kodo@latest
```

## Sign in

Add an API key in the dashboard, under Your account, API keys. Then:

```
kodo login
```

The key is saved in `~/.config/kodo/config` on Linux and macOS, and in
`%AppData%\kodo\config` on Windows. In CI, set `KODDRIO_API_KEY` instead. It
takes precedence over the saved key.

## Use

```
kodo sites list
kodo sites create "Acme Shop" php.version=8.4 --client "Acme Corporation"
kodo sites set shop.example.org php.workers=4
kodo domains add shop.example.org www.example.org
kodo backups create shop.example.org --name "Before the redesign"
kodo logs shop.example.org php-errors.log --follow
kodo wp shop.example.org plugin list
```

`kodo ssh` and `kodo wp` run the `ssh` on your machine, so one of your SSH keys
must be added first, with `kodo ssh-keys add`. To sign in with a particular
key, give it before the site: `kodo wp -i ~/keys/ci shop.example.org plugin list`.

A site is its ID or any of its domains. `kodo help` lists every command, and
`kodo <command> --help` lists a command's flags.

Commands that start longer work, such as creating a site or restoring a
backup, wait for it to finish. `--no-wait` returns at once.

| Flag | |
|---|---|
| `--json` | Print the API's response |
| `--yes`, `-y` | Do not ask before deleting or overwriting |
| `--no-wait` | Return as soon as the work has started |

`kodo ssh` and `kodo wp` use the `ssh` on your machine, so the site needs one
of your SSH keys: `kodo ssh-keys add ~/.ssh/id_ed25519.pub`.

## Build

```
go build -o kodo .
```
