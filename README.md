# UFC TUI

Browse upcoming UFC events, fight cards, and recent results from your terminal.

This demo shows how to launch `ufc tui` and switch between all five tabs.

![UFC TUI demo showing navigation through all five tabs](assets/ufc-tui.gif)

## Install, update, or uninstall

Choose [Linux](#linux) (including Omarchy) or [Windows](#windows). The installers are published with the [latest release](https://github.com/offluisangel/UFC/releases/latest); you do not need Go. If you want a specific release, see [all releases](https://github.com/offluisangel/UFC/releases).

### Linux

The installer supports x86-64 and ARM64 and installs to `/usr/local/bin` when you pass `--system`.

#### Install on Linux

Download the [Linux installer](https://github.com/offluisangel/UFC/releases/latest/download/install.sh) and inspect it:

```sh
curl -fLO https://github.com/offluisangel/UFC/releases/latest/download/install.sh
less install.sh
```

Press `q` to exit `less`, then install and check the version:

```sh
sudo sh install.sh --system
ufc --version
```

#### Update on Linux

Download and inspect the latest installer as above. Use `--force` to replace the existing binary:

```sh
sudo sh install.sh --system --force
ufc --version
```

#### Uninstall on Linux

Remove the binary installed by `--system`:

```sh
sudo rm -- /usr/local/bin/ufc
```

This leaves cached event data in place.

### Windows

The installer supports x64 Windows. Run these commands in PowerShell; administrator privileges are not required.

#### Install on Windows

Download the [Windows installer](https://github.com/offluisangel/UFC/releases/latest/download/install.ps1) and inspect it:

```powershell
Invoke-WebRequest 'https://github.com/offluisangel/UFC/releases/latest/download/install.ps1' -OutFile install.ps1
Get-Content .\install.ps1
```

Install to `%LOCALAPPDATA%\Programs\UFC` and add it to your user `Path`:

```powershell
.\install.ps1 -AddToPath
ufc --version
```

#### Update on Windows

Download and inspect the latest installer as above. Use `-Force` to replace the existing executable:

```powershell
.\install.ps1 -AddToPath -Force
ufc --version
```

#### Uninstall on Windows

Close any running UFC TUI, then remove the executable:

```powershell
$ufcDir = Join-Path $env:LOCALAPPDATA 'Programs\UFC'
Remove-Item -LiteralPath (Join-Path $ufcDir 'ufc.exe')
```

In **Edit environment variables for your account**, remove the `%LOCALAPPDATA%\Programs\UFC` entry from your user `Path` (it may appear as a full path), then reopen PowerShell. This leaves cached event data in place.

## Use

From any directory:

```sh
ufc tui
```

Internet access is needed to fetch fresh event data; saved data can be browsed offline.

| Key | Action |
|---|---|
| `1` … `5` | Jump to a view. |
| `←` / `→` | Switch views. |
| `↑` / `↓` | Move through fights or events. |
| `e` | Export the next event to your calendar. |
| `q` | Quit. |

To export without opening the TUI:

```sh
ufc export
ufc export -o my.ics
```
