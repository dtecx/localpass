<p align="center">
  <img src="docs/banner.webp" width="100%" alt="LocalPass, password manager for Windows">
</p>

<p align="center">
  Logins, payment cards, Wi-Fi passwords, documents and notes in <b>one encrypted file on your own disk</b>.<br>
  No account, no cloud, and everything works without a network.
</p>

<p align="center">
  <img alt="Windows 10 and 11" src="https://img.shields.io/badge/Windows-10%20%7C%2011-0c4a4e?style=flat-square&labelColor=083639">
  <img alt="Go 1.27" src="https://img.shields.io/badge/Go-1.27-0c4a4e?style=flat-square&labelColor=083639&logo=go&logoColor=white">
  <img alt="Wails 3" src="https://img.shields.io/badge/Wails-3-0c4a4e?style=flat-square&labelColor=083639&logo=wails&logoColor=white">
  <img alt="React 19" src="https://img.shields.io/badge/React-19-0c4a4e?style=flat-square&labelColor=083639&logo=react&logoColor=white">
  <img alt="TypeScript 7" src="https://img.shields.io/badge/TypeScript-7-0c4a4e?style=flat-square&labelColor=083639&logo=typescript&logoColor=white">
  <img alt="SQLite" src="https://img.shields.io/badge/SQLite-local%20file-0c4a4e?style=flat-square&labelColor=083639&logo=sqlite&logoColor=white">
  <br>
  <img alt="Encryption: XChaCha20-Poly1305" src="https://img.shields.io/badge/encryption-XChaCha20--Poly1305-b5391f?style=flat-square&labelColor=083639">
  <img alt="Key: Argon2id" src="https://img.shields.io/badge/key-Argon2id-b5391f?style=flat-square&labelColor=083639">
</p>

<p align="center">
  <img src="docs/entry.webp" width="100%" alt="The main window: sections on the left, the list of entries, and an open entry with its password shown">
  <br><sub>An open entry. Digits and symbols have their own colours, so <code>O</code> and <code>0</code>, or <code>l</code>, <code>1</code> and <code>I</code>, are easy to tell apart.</sub>
</p>

## What it does

<table>
  <tr>
    <td width="50%"><img src="docs/unlock.webp" alt="The locked window: a book cover of marbled paper with a label for the master password"></td>
    <td width="50%"><img src="docs/create.webp" alt="Creating a vault: the master password is rated as very weak"></td>
  </tr>
  <tr>
    <td valign="top"><b>Automatic lock.</b> A locked vault is a closed book. It closes by itself after 1 to 60 minutes without activity and when the computer goes to sleep.</td>
    <td valign="top"><b>Master password.</b> One password opens everything. It needs at least 12 characters and must not be easy to guess. LocalPass can suggest a phrase of five random words.</td>
  </tr>
  <tr>
    <td><img src="docs/search.webp" alt="Searching for lind@ shows six entries"></td>
    <td><img src="docs/generator.webp" alt="A new entry with the password generator open"></td>
  </tr>
  <tr>
    <td valign="top"><b>Search.</b> Looks through titles, usernames, addresses and folders while you type. "musee" finds "Musée d'Orsay" too, and Enter copies the password.</td>
    <td valign="top"><b>Password generator.</b> 8 to 64 characters, or a phrase of 4 to 10 words. The strength is shown in bits.</td>
  </tr>
  <tr>
    <td><img src="docs/check.webp" alt="The password check lists four entries and says what is wrong with each"></td>
    <td><img src="docs/card.webp" alt="A payment card with its number, security code and PIN covered"></td>
  </tr>
  <tr>
    <td valign="top"><b>Password check.</b> Finds passwords that are easy to guess, reused or over three years old, and websites without encryption.</td>
    <td valign="top"><b>Not only logins.</b> Payment cards, Wi-Fi networks, documents and notes, each with its own fields. Folders, favourites and a trash keep them in order.</td>
  </tr>
  <tr>
    <td><img src="docs/settings.webp" alt="The settings: automatic lock, backup, import and export"></td>
    <td><img src="docs/damaged.webp" alt="A damaged entry at the top of the list, with an explanation"></td>
  </tr>
  <tr>
    <td valign="top"><b>Backup, import, export.</b> Encrypted backups, and CSV files of Chrome, Edge, Firefox, Bitwarden, KeePassXC and LastPass.</td>
    <td valign="top"><b>Integrity.</b> One changed bit in the file is noticed. The entry is shown as damaged, and the others still work.</td>
  </tr>
</table>

It also has:

- **One-time codes** for two-factor authentication (TOTP), next to the password.
- **Password history:** the last ten passwords of every entry.
- **A clean clipboard.** A copied password stays out of the clipboard history of Windows and is removed after 20 seconds.
- **Typing instead of pasting.** LocalPass types the username and the password into the window that you used before it, and never presses Enter.

## How the data is protected

<p align="center">
  <img src="docs/how-it-works.svg" width="100%" alt="Argon2id turns the master password and a salt into the master key. The master key opens the vault key, and the vault key opens and seals the entries. The file contains only the salt, the sealed vault key and the sealed entries.">
</p>

- **The file says almost nothing.** Titles are sealed too. Without the master password, you see only how many entries there are and roughly how long they are.
- **The master password is not stored anywhere.** A wrong one gives a key that does not open the vault key.
- **A new master password** seals only the vault key again, so the change takes the same time for 10 and for 10,000 entries.
- **Nothing is sent anywhere.** The program has no network functions, and its interface is forbidden to make connections.
- **No cryptography of its own.** The algorithms come from `golang.org/x/crypto`. The script `tools/open_vault.py` opens the same file with other libraries and without LocalPass.

## Build and run

You need Windows 10 or 11, [Go](https://go.dev/dl/) 1.27, [Node.js](https://nodejs.org/) 22.12 or newer and the Wails command:

```powershell
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0
```

Then, in the folder of the project:

```powershell
wails3 build
.\bin\LocalPass.exe
```

The result is a single file that runs without an installer. The vault is made in `%AppData%\LocalPass\vault.db`.
To try the program out with another file, start it with `-vault path\to\file.db`.

Tests:

```powershell
wails3 task test
```

## Keyboard

| Key | Action |
|---|---|
| <kbd>Ctrl</kbd> <kbd>F</kbd> | Search |
| <kbd>Enter</kbd> in the search field | Copy the password (or the card number) of the selected entry |
| <kbd>↑</kbd> <kbd>↓</kbd> | Previous and next entry |
| <kbd>Ctrl</kbd> <kbd>B</kbd> | Copy the username |
| <kbd>Ctrl</kbd> <kbd>U</kbd> | Open the website |
| <kbd>Ctrl</kbd> <kbd>T</kbd> | Type the login into the previous window |
| <kbd>Ctrl</kbd> <kbd>N</kbd> | New entry |
| <kbd>Ctrl</kbd> <kbd>L</kbd> | Lock |

## Project layout

```text
main.go, desktop.go    start of the program, its window, the dialogs of Windows
internal/
  vault/               encryption, the file, entries, search, password check, backup, import
  app/                 what the interface can call, the automatic lock
  generator/           random passwords and phrases, their strength in bits
  totp/                one-time codes
  csvfile/             CSV files of browsers and other password managers
  clipboard/           copying, and clearing the clipboard afterwards
  autotype/            typing into another window
frontend/src/          the interface in React and TypeScript
packaging/             icon, manifest and version of the exe file
tools/
  open_vault.py        opens a vault without LocalPass
  marbling.py          draws the marbled paper and the icon
DESIGN.md              colours, type and components of the interface
```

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
