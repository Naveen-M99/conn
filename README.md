# conn

A fast, concurrent TCP connectivity prober written in Go.

`conn` takes IP addresses, hostnames or files full of them, tries to open a TCP
connection to each on the ports you name, and tells you exactly how each attempt
failed: refused, timed out, blocked by a firewall, or something else. One
self-contained binary, no runtime dependencies.

```bash
conn 172.22.123.22 5444                 # one host, one port
conn ips.txt 443                         # a file of hosts
conn 10.0.0.5 ips.txt db.corp.local 22   # mix them
conn ips.txt 22,80,8000-8010             # port lists and ranges
conn -o . ips.txt 443                    # save the results to files
```

---

## Features

- **Zero runtime dependencies** — a single compiled binary. No Python, Node.js, netcat or libraries.
- **Concurrent** — a goroutine worker pool scans thousands of host/port pairs in seconds.
- **Useful failure detail** — separates refusals, resets, dropped packets and OS/firewall blocks instead of a generic "failed".
- **Flexible targets** — IPs, hostnames, IPv6, files, or any mix, with ports given as single values, lists or ranges.
- **Optional file output** — nothing is written to disk unless you pass `-o <dir>`.
- **Runs everywhere** — Linux (x86, x64, ARM64), Windows, macOS, and Windows POSIX shells like MobaXterm, Git Bash, Cygwin and MSYS2.
- **Clean interrupts** — `Ctrl+C` flushes buffered results to disk before exiting.

---

## Installation

### Linux and macOS

```bash
curl -fsSL https://raw.githubusercontent.com/Naveen-M99/conn/main/install.sh | bash
```

Installs into `/usr/local/bin` when you have root or sudo, otherwise into
`~/.local/bin`. Works on Ubuntu, Kali, Debian, RHEL, Alpine and anything else
with bash and curl.

### Windows — PowerShell

```powershell
irm https://raw.githubusercontent.com/Naveen-M99/conn/main/install.ps1 | iex
```

Installs `conn.exe` into `%LOCALAPPDATA%\Programs\conn` and adds it to your user
PATH. Open a new PowerShell window afterwards so the PATH change takes effect.

### Windows — MobaXterm, Git Bash, Cygwin, MSYS2

Use the same shell installer as Linux; it detects the platform from `uname -s`
and installs the native Windows build:

```bash
curl -fsSL https://raw.githubusercontent.com/Naveen-M99/conn/main/install.sh | bash
```

It installs `conn.exe` into `~/.local/bin`, because these shells can only run
Windows PE binaries and those must carry the `.exe` suffix. If `~/.local/bin` is
not on your PATH, the installer prints the line to add to `~/.bashrc`.

> **MobaXterm and the Windows PATH**
> MobaXterm does not see the Windows user PATH unless
> *Settings → Configuration → Terminal → Use Windows PATH* is enabled. Without
> it, a `conn.exe` installed by `install.ps1` will not be found inside
> MobaXterm — use `install.sh` there instead.

### Install options

Both installers accept the same environment overrides:

| Variable | Effect |
| --- | --- |
| `CONN_INSTALL_DIR` | Install into this directory instead of the default |
| `CONN_VERSION` | Install a specific release, e.g. `v1.1.0`, instead of the latest |

### From source

```bash
go install github.com/Naveen-M99/conn/cmd/conn@latest
```

---

## Usage

```
conn [options] <target>... <ports>
```

### Targets

Everything before the last argument is a target. Targets may be given in any
order and mixed freely:

| Form | Example |
| --- | --- |
| IP address | `172.22.123.22`, `2001:db8::1` |
| Hostname | `db.corp.local` |
| File | `ips.txt` — one host per line; blank lines and `#` comments are skipped |

Duplicate hosts are scanned once. In a file, anything after the first field on a
line is ignored, so `10.0.0.1 web01` works.

### Ports

The **last** argument is the port specification:

| Form | Example | Meaning |
| --- | --- | --- |
| Single | `5444` | one port |
| List | `22,80,443` | three ports |
| Range | `1000-1010` | eleven ports |
| Mixed | `22,80,8000-8010` | list and range together |

Every host is probed against every port.

### Options

| Option | Default | Description |
| --- | --- | --- |
| `-t`, `--timeout <sec>` | `3` | Connection timeout in seconds; accepts decimals such as `0.5` |
| `-c`, `--concurrency <n>` | `50` | Parallel workers, clamped to 1–1000 |
| `-o`, `--output <dir>` | *(none)* | Write result files into `<dir>`, created if missing. Without `-o`, nothing is written to disk |
| `-q`, `--quiet` | off | Print only the summary, not every probe |
| `--no-color` | off | Disable coloured output |
| `-v`, `--version` | | Print the version and exit |
| `-h`, `--help` | | Show help |

Options may appear before or after the targets: `conn ips.txt 443 -o .` and
`conn -o . ips.txt 443` are the same.

### Output files

Result files are written **only** when you pass `-o`:

```bash
conn -o .          ips.txt 443    # into the current directory
conn -o /home/app  ips.txt 443    # into /home/app
```

| File | Meaning |
| --- | --- |
| `success_ips.txt` | TCP connection established |
| `rejected_ips.txt` | Actively refused or reset — host reachable, port closed |
| `timeout_ips.txt` | No answer within the timeout — usually a dropped packet or silent firewall |
| `permission_denied_ips.txt` | Blocked by the local OS or a firewall policy |
| `unknown_ips.txt` | Anything else, including DNS resolution failures |

Files that receive no results are deleted at the end of the run, so an empty
`timeout_ips.txt` never lingers from a previous scan. When more than one port is
scanned, lines are written as `host:port`; with a single port they are bare
hosts, which keeps the files usable as input for the next run.

### Exit codes

| Code | Meaning |
| --- | --- |
| `0` | Scan completed, every probe connected |
| `1` | Runtime error |
| `2` | Bad arguments |
| `3` | Scan completed, but some probes did not connect |
| `130` | Interrupted with `Ctrl+C` |

So a single-target check works in a script:

```bash
if conn -q 172.22.123.22 5444; then echo "reachable"; fi
```

### Examples

```bash
# Is one service reachable?
conn 172.22.123.22 5444

# Check a whole host list against one port, saving results here
conn -o . ips.txt 443

# Several ports, results into an app directory, summary only
conn -o /home/app -q ips.txt 22,443,8080

# A port range with a shorter timeout and more workers
conn -t 1 -c 200 ips.txt 8000-8010

# Mix a file, a literal IP and a hostname
conn 10.0.0.5 ips.txt db.corp.local 22,443

# Feed the successes of one scan into the next
conn -o . ips.txt 443 && conn success_ips.txt 8443
```

---

## Troubleshooting

**`bash: conn: command not found`**
The install directory is not on your PATH. Add it and reload:
```bash
echo 'export PATH="$HOME/.local/bin:$PATH"' >> ~/.bashrc && source ~/.bashrc
```

**`bash: /home/you/.local/bin/conn: Permission denied` (Windows shells)**
On NTFS a downloaded file can inherit a folder's permissions without Execute,
even though `ls -l` shows `-rwxr-xr-x`. Fix it with:
```bash
chmod +x ~/.local/bin/conn.exe && hash -r
```

**`cannot execute binary file: Exec format error`**
A Linux build was installed on a Windows shell by an older installer. Re-run the
current `install.sh`, which detects the platform and replaces it.

**`conn` still runs an old version**
Your shell cached the old path. Run `hash -r`, or open a new shell.

**MobaXterm cannot find a `conn` installed from PowerShell**
Enable *Settings → Configuration → Terminal → Use Windows PATH*, or install with
`install.sh` inside MobaXterm.

---

## Building

```bash
git clone https://github.com/Naveen-M99/conn.git
cd conn
go test ./...
go build -o conn ./cmd/conn
```

Releases are built by `.github/workflows/release.yml` on every `v*` tag, which
publishes `conn-linux-{amd64,386,arm64}`, `conn-windows-{amd64,386}.exe`,
`conn-darwin-{amd64,arm64}` and a `SHA256SUMS` file. Both installers build their
download URL from exactly those names.

---

## License

See [LICENSE](LICENSE).
