# KeyManager

KeyManager (`kmng`) is a small command-line tool for saving credentials in your desktop keyring and copying passwords to your clipboard.

## Requirements

- Go 1.27.4 or later to build from source.
- On Linux, a desktop session with a Secret Service provider and an unlocked `login` collection. The `get` command also needs a clipboard utility such as `wl-clipboard` on Wayland or `xclip` or `xsel` on X11.

## Install from source

From the project directory, build and install the executable:

```sh
go build -o keymanager .
mkdir -p "$HOME/.local/bin"
install -m 0755 keymanager "$HOME/.local/bin/kmng"
```

If `$HOME/.local/bin` is missing from your `PATH`, add the following line to your shell startup file and open a new terminal:

```sh
export PATH="$HOME/.local/bin:$PATH"
```

Run `kmng --help` to confirm the installation.

## Usage

| Command | What it does |
| --- | --- |
| `kmng set example --user alice` | Prompts for the password without echoing it, then saves the credential. Reusing a service name updates its credential. |
| `kmng get example` | Copies the password to your clipboard and shows the service and login. |
| `kmng list` | Prints saved service names in alphabetical order, one per line. |
| `kmng remove example` | Deletes the saved credential. If the service is missing, the command reports an error and exits with status `1`. |

Use `--session` with `set` to attach an optional URL or session value. It is displayed by `get`.

```sh
kmng set example --user alice --session https://example.com
```

## Bash completion

Install the completion script if you use Bash with `bash-completion`:

```sh
completion_dir="${BASH_COMPLETION_USER_DIR:-${XDG_DATA_HOME:-$HOME/.local/share}/bash-completion}/completions"
mkdir -p "$completion_dir"
kmng completion bash > "$completion_dir/kmng"
```

In a new terminal, type `kmng get` followed by the start of a saved service name and press Tab. To cycle through matches with repeated Tab presses, run `bind 'TAB: menu-complete'`. This changes Tab behavior for the entire Bash session.

## Run the tests

```sh
go test ./...
go test -race -coverpkg=./... -coverprofile=coverage.out ./...
go tool cover -func=coverage.out
```

The unit tests use an in-memory keyring and a clipboard stub.
