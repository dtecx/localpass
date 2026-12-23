# LocalPass

A password manager for Windows. It keeps logins, payment cards, Wi-Fi passwords,
documents and notes in one encrypted file on your own disk. There is no account
and no cloud, and everything works without a network.

## What it does

| Function | How it works |
|---|---|
| Encrypted store | Every entry is sealed as a whole, titles included. Without the master password, the file shows only how many entries there are and roughly how long they are. |
| Master password | One password opens everything. It needs at least 12 characters and must not be easy to guess. |
| Password generator | 8 to 64 characters, or a phrase of 4 to 10 words. The strength is shown in bits. |
| Search | Looks through titles, usernames, addresses and folders while you type. "zabka" finds "Żabka" too. |
| Automatic lock | After 1 to 60 minutes without activity, and when the computer goes to sleep. |

It also has:

- folders, favourites, a trash, and the last ten passwords of every entry;
- one-time codes for two-factor authentication (TOTP);
- a password check that finds weak, reused and old passwords and websites without encryption;
- copying with a clipboard that is cleared after 20 seconds, and typing a login into another window;
- encrypted backups, and CSV import and export for Chrome, Edge, Firefox, Bitwarden, KeePassXC and LastPass.

## How the data is protected

```
master password ── Argon2id (256 MiB, 3 passes) ──> master key
                                                        │ opens
random vault key <── sealed in the file ────────────────┘
      │ seals each entry
      └──> XChaCha20-Poly1305 ──> table "entries" in vault.db (SQLite)
```

- The master password is not stored anywhere. A wrong one produces a key that does not open the vault key.
- A changed bit in an entry is noticed. That entry is shown as damaged and the others still work.
- Changing the master password seals only the vault key again, so it takes the same time for 10 and for 10,000 entries.

The algorithms come from `golang.org/x/crypto`; the project contains no cryptography of its own.

## Build and run

You need Windows 10 or 11, [Go](https://go.dev/dl/) 1.27, [Node.js](https://nodejs.org/) 22.12 or newer
and the Wails command:

```powershell
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0
```

Then, in the folder of the project:

```powershell
wails3 build
.\bin\LocalPass.exe
```

The vault is made in `%AppData%\LocalPass\vault.db`. To use another file, for
example to try the program out, start it with `-vault path\to\file.db`.

Tests:

```powershell
wails3 task test
```

## Where to find things

| Place | What is there |
|---|---|
| `main.go`, `desktop.go` | Start of the program, its window, the dialogs of Windows |
| `internal/vault` | Encryption, the file, entries, search, password check, backup, import |
| `internal/app` | What the interface can call, the automatic lock |
| `internal/generator` | Random passwords and phrases, their strength in bits |
| `internal/totp` | One-time codes |
| `internal/csvfile` | CSV files of browsers and other password managers |
| `internal/clipboard`, `internal/autotype` | Copying and typing through the functions of Windows |
| `frontend/src` | The interface in React and TypeScript |
| `tools/open_vault.py` | Opens a vault without LocalPass, to prove that the format is what it claims to be |

## Keyboard

| Key | Action |
|---|---|
| Ctrl+F | Search |
| Enter in the search field | Copy the password (or the card number) of the selected entry |
| Up, Down | Previous and next entry |
| Ctrl+B, Ctrl+U, Ctrl+T | Copy the username, open the website, type the login into the previous window |
| Ctrl+N, Ctrl+L | New entry, lock |

## Limits

- A forgotten master password cannot be recovered. A backup opens with the master password from the day it was made.
- Go and JavaScript give no guarantee that secrets are wiped from memory after locking.
- A program that already runs under your Windows account with bad intentions can read what you type and see.
- A file exported to CSV is not encrypted.

## Made with

[Wails](https://wails.io), [React](https://react.dev), [Tailwind CSS](https://tailwindcss.com),
[SQLite](https://sqlite.org) through [modernc.org/sqlite](https://gitlab.com/cznic/sqlite),
[zxcvbn](https://github.com/trustelem/zxcvbn), [go-diceware](https://github.com/sethvargo/go-diceware)
with the word list of the [EFF](https://www.eff.org/dice) (CC BY),
[Atkinson Hyperlegible](https://www.brailleinstitute.org/freefont/) (SIL Open Font License)
and [Lucide](https://lucide.dev) icons (ISC). The marbled paper is drawn by `tools/marbling.py`.
