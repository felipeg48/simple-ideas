---
title: Install
description: Install si with Homebrew, a .deb or .rpm, winget or Scoop, or one file for any system; or run Studio in Docker without installing si.
---

# Install

The latest si is **v$SI_VERSION**:
[release notes](https://github.com/felipeg48/simple-ideas/releases/tag/v$SI_VERSION).
si is one program with nothing else to install; Chrome and ffmpeg are only
needed for PDF, picture and video exports.

## Run with Docker, without installing si

If Docker is already installed, run the versioned si image in the folder you
want to edit:

```bash
docker run --rm -p 8734:7070 \
  -v "$PWD:/workspace" \
  ghcr.io/felipeg48/si:v$SI_VERSION
```

The default is Studio. Command-click the **open** link in its startup log;
the link carries a one-time launch token. Press Ctrl+C to stop. The mounted
folder is your workspace, so edits appear on your computer. On Linux, give
UID 1000 write access to the folder. `-p 8734:7070` publishes on all host
interfaces; use `-p 127.0.0.1:8734:7070` to limit access to this computer.
Studio still requires its token.

The image's entry point is si, so the same image runs other commands:

```bash
docker run --rm -v "$PWD:/workspace" \
  ghcr.io/felipeg48/si:v$SI_VERSION check /workspace
docker run --rm -v "$PWD:/workspace" \
  ghcr.io/felipeg48/si:v$SI_VERSION \
  build /workspace -o /workspace/html
```

The image includes Git, SSH and a shell. Chrome and ffmpeg are not included,
so PDF and video exports need a separate environment. To publish Studio on
another host port, set `-e SI_STUDIO_PUBLIC_PORT=PORT` alongside the matching
`-p PORT:7070` so its printed link is correct. This general-purpose image is
different from `si dist --container`, which packages one finished project.

## macOS and Linux: Homebrew

```bash
brew install felipeg48/tap/si
si --version
```

`brew upgrade si` brings the next release.

## Debian, Ubuntu: a .deb

```bash
curl -LO https://github.com/felipeg48/simple-ideas/releases/download/v$SI_VERSION/simple-ideas_$SI_VERSION-1_amd64.deb
sudo apt install ./simple-ideas_$SI_VERSION-1_amd64.deb
```

On ARM (a Raspberry Pi, a Graviton server), take `_arm64.deb`. The package is
`simple-ideas`, the command `si`. Install the next release's `.deb` the same
way to upgrade; `sudo apt remove simple-ideas` takes it away.

## Fedora, RHEL, openSUSE: an .rpm

```bash
sudo dnf install https://github.com/felipeg48/simple-ideas/releases/download/v$SI_VERSION/simple-ideas-$SI_VERSION-1.x86_64.rpm
```

On ARM, take `.aarch64.rpm`; on openSUSE, `sudo zypper install` the same
address. `sudo dnf remove simple-ideas` takes it away.

## Windows: winget or Scoop

With winget, which comes with Windows 10 and 11:

```powershell
winget install simple-ideas.si
```

`winget upgrade simple-ideas.si` brings the next release. If winget cannot
find it, the package is still in Microsoft's review: use Scoop meanwhile.

With [Scoop](https://scoop.sh):

```powershell
scoop bucket add simple-ideas https://github.com/felipeg48/scoop-bucket
scoop install si
```

`scoop update si` brings the next release. Both install `si.exe` on your
`PATH`; open a new terminal and run `si --version`.

Or by hand: download `si_v$SI_VERSION_windows_amd64.exe` (or `_arm64.exe`)
from the [latest release](https://github.com/felipeg48/simple-ideas/releases/latest)
and run `.\si_v$SI_VERSION_windows_amd64.exe selfinstall`: it copies itself to
`%LOCALAPPDATA%\Programs\si\si.exe` and prints the line that puts that folder
on your `PATH`.

## One file, any system

Every release has the plain binaries, `si_v<version>_<os>_<arch>`, checked by
`SHA256SUMS.txt`:

```bash
chmod +x si_* && ./si_* selfinstall
```

On a Mac, a file downloaded in a browser is quarantined; clear it first with
`xattr -d com.apple.quarantine si_*` (one downloaded with `curl` is not).

`selfinstall` asks where to put si (Enter takes the default: the folder of an
si already on your `PATH`, else `~/.local/bin`; no sudo), copies it there, and
says whether that folder is on your `PATH`, with the line for your shell when
it is not. `si selfinstall /usr/local/bin` names the folder, `--yes` takes the
default without asking.

Installed this way, si updates itself in place, checksum verified, with a
progress bar:

```bash
si selfupdate
```

With Homebrew, a package, winget or Scoop, upgrade through it instead.
In an interactive terminal, si caches its newer-release check for a day and
prints the appropriate update command when one is available. The check has a
short timeout, stays silent if the network is unavailable, and does not run
with `--offline` or when output is piped. Set `SI_NO_UPDATE_CHECK=1` to turn
it off.

With Go 1.26 or newer:

```bash
go install github.com/felipeg48/simple-ideas/cmd/si@latest
```

## si Studio for the Mac

```bash
brew install --cask felipeg48/tap/si-studio
```

Or take `si-Studio-<version>-macos.zip` from the release, unzip it and move
**si Studio.app** to Applications. It runs the Studio for any folder you open
and tells you when a newer release is out. It is not notarised by Apple yet:
if macOS says it cannot be opened, run once
`xattr -dr com.apple.quarantine "/Applications/si Studio.app"`.

## First steps

```bash
si new talk          # a starter deck
si play talk.md --open
si --web .           # the Studio in the browser
```
