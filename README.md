# ZERO BAD LAUNCHER

A modern desktop launcher for **GTA San Andreas Multiplayer (SA-MP 0.3.7 R1)** on Windows. Save your favorite servers, check their status, and join with one click.

## Features

- **Server list:** save, select, and remove any server by `IP:port` or `hostname:port`.
- **Live status:** server name, player count, ping, jitter, packet loss, and ping history.
- **Direct launch:** starts `gta_sa.exe` and loads `samp.dll` without opening the SA-MP browser. *(Experimental)*
- **Classic launch:** optional fallback through `samp.exe`.
- **External ASI loading:** loads `.asi` plugins from any folder you choose, in direct mode only. *(Experimental)*
- **Themes:** red, purple, and green.

## Requirements

- Windows 10 or 11
- [Microsoft Edge WebView2 Runtime](https://developer.microsoft.com/microsoft-edge/webview2/)
- GTA San Andreas **v1.0**
- SA-MP **0.3.7 R1** installed in the game folder

GTA San Andreas and SA-MP are not included.

## Usage

1. Open `ZeroBadLauncher.exe`.
2. Enter your character name, for example `John_Doe`.
3. Click **Lokasi GTA** and select your game folder.
4. Enter a server name and address, then click **Simpan server**.
5. Select the server and click **Connect**.

The interface is currently in Indonesian.

To load ASI plugins, click **Folder ASI** and select a folder. Right-click the button to unset it. Subfolders are not scanned.

## Building from source

You need [Go](https://go.dev/dl/) 1.22 or later and [Wails v2](https://wails.io/).

```bash
go install github.com/wailsapp/wails/v2/cmd/wails@latest
go mod tidy
wails build
```

The executable is written to `build/bin/`.

If you change anything in `inject/`, rebuild the 32-bit helper first (Command Prompt):

```bat
set GOARCH=386
go build -ldflags "-H windowsgui" -o inject.bin ./inject
set GOARCH=
```

## Project structure

| Path | Purpose |
|---|---|
| `main.go` | Application window |
| `app.go` | Settings, server queries, game launch |
| `direct.go` | Direct launch and ASI discovery |
| `inject/` | 32-bit helper that loads `samp.dll` and ASI plugins |
| `frontend/dist/` | User interface (HTML, CSS, JavaScript) |

## Security and fair play

- ASI plugins run code on your computer. Only load files you trust.
- Many servers prohibit certain plugins. Follow each server's rules.
- Because the launcher loads DLLs into the game process, some antivirus software may flag it.

## Disclaimer

This is an unofficial project. It is not affiliated with or endorsed by Rockstar Games, Take-Two Interactive, or the SA-MP team.

## Credits

Copyright © 2026 ADAM GANTENG
