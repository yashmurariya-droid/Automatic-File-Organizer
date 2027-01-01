# SortVault

Preview-first Downloads cleaner that protects important files, never deletes,
and can undo everything.

![SortVault preview demo](docs/demo.svg)

[![Go CI](https://github.com/yashmurariya-droid/sortvault/actions/workflows/go.yml/badge.svg)](https://github.com/yashmurariya-droid/sortvault/actions/workflows/go.yml)
[![License: MIT](https://img.shields.io/badge/license-MIT-green.svg)](LICENSE)
[![Go version](https://img.shields.io/badge/go-1.21+-00ADD8.svg?logo=go)](https://go.dev/)

## Install

### Windows (Scoop)

```powershell
scoop bucket add yashmurariya https://github.com/yashmurariya-droid/scoop-bucket
scoop install sortvault
```

### macOS / Linux (Homebrew)

```bash
brew tap yashmurariya/tap https://github.com/yashmurariya-droid/homebrew-tap
brew install sortvault
```

### Go (all platforms)

```bash
go install github.com/yashmurariya-droid/sortvault@latest
```

### Manual (all platforms)

Download the archive for your platform from the
[v0.1.0 release](https://github.com/yashmurariya-droid/sortvault/releases/tag/v0.1.0),
unzip, and run `sortvault`.

## One-word run

```
sortvault
```

Opens the interactive TUI: pick a folder, select files with checkboxes, press
Enter to apply after confirmation.

## Safety promises

- **Preview first** — See exactly what will move before anything happens.
- **Protected locked** — Resumes, CVs, certificates, IDs, invoices and more
  are listed separately and can never be selected or moved.
- **Never deletes** — Files are only moved, never deleted.
- **Never overwrites** — Clashes become `name (1)`, `name (2)`, …
- **Undo always** — Every apply run saves a JSON manifest; `sortvault undo`
  reverses it completely, including cleanup of empty folders.

### Commands

| Command | What it does |
|---------|--------------|
| `sortvault [path]` | Preview only. Default path: your Downloads folder. |
| `sortvault apply [path]` | Show preview, ask `y/N`, then move files. |
| `sortvault undo` | Reverse the last apply run via a JSON undo manifest. |
| `sortvault duplicates [path]` | Report duplicate files only; move nothing. |

### Protected files (never moved)

Filenames containing any of these keywords are listed separately and skipped:

`resume`, `cv`, `marksheet`, `certificate`, `admit`, `hall-ticket`,
`invoice`, `receipt`, `agreement`, `passport`, `aadhaar`, `aadhar`,
`pan`, `id-card`

### Categories

`Documents`, `Images`, `Images/Screenshots`, `Videos`, `Audio`, `Archives`,
`Installers`, `Code`, `eBooks`. Unknown types go to `Review`.

### Safety rules

- Never deletes.
- Never overwrites — clashes become `name (1)`, `name (2)`, …
- Skips hidden files, symlinks, `.git`, `node_modules`, system folders.
- Apply saves a JSON undo manifest under `<configDir>/sortvault/history`.
- Undo handles missing files and destination clashes safely, reporting what
  it could not restore.
- Duplicates are grouped by size, then SHA-256; only wasted space is
  reported — nothing is moved.

## Demo

Run `sortvault D:\sortvault-demo` on a sample Downloads folder:

```
> sortvault D:\sortvault-demo
Preview
-------
File                 Category            Reason
-------------------  ------------------  -----------------------
Screenshot 2026.png  Images/Screenshots  screenshot
data (1).txt         Documents           document
data.txt             Documents           document
marksheet.pdf        —                   protected — skipped
notes.pdf            Documents           document
resume.pdf           —                   protected — skipped
setup.exe            Installers          installer, 142 days old
unknown.xyz          Review              unknown type

Summary
-------
File count:              8
Total size:              143 B
Protected (skipped):     2
Old installers (>90d):   1
Screenshots:             1
Duplicate wasted space:  27 B
```

## Install

### Scoop (Windows)

```powershell
scoop bucket add yashmurariya https://github.com/yashmurariya-droid/scoop-bucket
scoop install sortvault
```

### Homebrew (macOS / Linux)

```bash
brew tap yashmurariya/tap https://github.com/yashmurariya-droid/homebrew-tap
brew install sortvault
```

### Go (all platforms)

```bash
go install github.com/yashmurariya-droid/sortvault@latest
```

The binary is installed to `$(go env GOPATH)/bin` (Windows: `%USERPROFILE%\go\bin`).
Add that directory to your `PATH` so the `sortvault` command is available:

```powershell
# Windows PowerShell (add once)
$env:Path += ";$env:USERPROFILE\go\bin"
[Environment]::SetEnvironmentVariable("Path", $env:Path, "User")

# macOS / Linux
export PATH="$(go env GOPATH)/bin:$PATH"
```

### Manual (all platforms)

1. Download the archive for your platform from the
   [v0.1.0 release](https://github.com/yashmurariya-droid/sortvault/releases/tag/v0.1.0).
2. Unzip/untar the archive.
3. Run `sortvault` (or `sortvault.exe` on Windows).

> **Note:** The binary is unsigned. Windows SmartScreen or macOS Gatekeeper may
> warn on first run. This is expected for an unsigned self-distributed binary.

## Usage examples

```powershell
# Preview your Downloads folder (default path)
sortvault

# Preview a specific folder
sortvault C:\Users\you\Downloads

# Apply after confirming (y/N)
sortvault apply C:\Users\you\Downloads

# Reverse the last apply run
sortvault undo

# Report duplicates only (nothing moved)
sortvault duplicates C:\Users\you\Downloads
```

## Why SortVault exists

Most auto-organizers move files immediately. One wrong rule can scatter
important documents, overwrite a file, or move a download that is still in
progress. SortVault is built around safety:

- **Preview default** — see the full plan before anything moves.
- **Protected files** — resumes, certificates, IDs, invoices and more are
  listed separately and never moved.
- **Review folder** — unknown file types go to `Review`, not discarded.
- **Undo** — reverse the last run with a single command.
- **Never delete or overwrite** — conflicts are renamed, never clobbered.
- **Local only** — no account, no tracking, no network.

## Roadmap

- Release binaries for Windows, macOS, Linux
- Watch mode (organize files when they stop changing)
- Presets (student, creator, office)

## Comparison

| | SortVault | Rule-based organizers | Paid tray organizers |
|---|---|---|---|
| Zero config | ✅ | ❌ | ❌ |
| Protected files | ✅ | ❌ | ⚠️ |
| Preview default | ✅ | ❌ | ⚠️ |
| Undo last run | ✅ | ❌ | ⚠️ |
| Cross-platform | ✅ | ⚠️ | ❌ |
| Free / open source | ✅ | ⚠️ | ❌ |

_No price claims are made about paid organizers._

---

# Automatic File Organizer (Legacy Python version)

A safe, offline file organizer for messy Downloads, Desktop, and project folders.

**Preview first. Organize safely. Undo anytime.**

Automatic File Organizer sorts files by type, filename keywords, size, age, and your own rules. It never overwrites an existing file, skips incomplete downloads, and records every run so the last organize action can be undone.

## Why this exists

Most beginner file organizers move files immediately. One wrong rule can scatter important documents, overwrite a file, or move a download that is still in progress.

This tool is built around safety:

- Preview the full plan before anything moves
- Confirm before organizing
- Undo the last run
- Never overwrite existing files
- Skip incomplete downloads such as `.crdownload` and `.part`
- Skip hidden files by default
- Work fully offline, with no account and no tracking

## Features

- Sort images, videos, audio, documents, archives, installers, code, fonts, design files, ebooks, and more
- Student, creator, and office presets based on filename keywords
- Custom JSON rules using keywords, extensions, regex patterns, file size, and file age
- Destination templates such as `Student/Assignments/{year}` and `Videos/{year}/{month}`
- Watch mode that waits for a file to stop changing before organizing it
- Exact duplicate finder using SHA-256 content hashing
- Organize history with run IDs
- Simple desktop GUI
- Cross-platform Python CLI for Windows, macOS, and Linux

## Install from source

```bash
git clone https://github.com/yashmurariya-droid/sortvault.git
cd sortvault
pip install .
```

After installation, the command is `afo`.

## Quick start

Preview your Downloads folder without moving anything:

```bash
afo preview ~/Downloads
```

Organize after confirmation:

```bash
afo organize ~/Downloads
```

Use a preset:

```bash
afo preview ~/Downloads --preset student
afo organize ~/Downloads --preset creator
afo organize ~/Downloads --preset office
```

Undo the last run:

```bash
afo undo ~/Downloads
```

Keep watching a folder:

```bash
afo watch ~/Downloads
```

Find exact duplicates:

```bash
afo duplicates ~/Downloads --recursive
```

Open the GUI:

```bash
afo gui
```

On Windows PowerShell, a typical path looks like this:

```powershell
afo preview "$env:USERPROFILE\Downloads" --preset student
afo organize "$env:USERPROFILE\Downloads" --preset student
```

## Presets

### Student

- Assignment, homework, practical, and lab record files go to `Student/Assignments`
- Notes, syllabus, unit, and chapter files go to `Student/Notes`
- Admit card, result, marksheet, and hall ticket files go to `Student/Exam`
- Screenshots and class recordings get separate folders

### Creator

- Thumbnails, scripts, voiceovers, raw footage, and exports get separate folders

### Office

- Invoices, GST files, quotations, and resumes get separate folders

## Custom rules

Create an example rules file:

```bash
afo init
```

Then edit `afo.rules.json` and run:

```bash
afo preview ~/Downloads --config afo.rules.json
afo organize ~/Downloads --config afo.rules.json
```

Example rule:

```json
{
  "rules": [
    {
      "name": "Assignments",
      "folder": "Student/Assignments/{year}",
      "keywords": ["assignment", "practical"]
    },
    {
      "name": "Big videos",
      "folder": "Videos/Big",
      "extensions": [".mp4", ".mkv"],
      "min_size_mb": 500
    }
  ]
}
```

Supported destination placeholders: `{category}`, `{year}`, `{month}`, `{day}`, and `{ext}`.

## Safety model

- `preview` never moves files
- `organize` shows the plan and asks for confirmation unless `--yes` is used
- Existing files are never overwritten; conflicts become `file (1).pdf`, `file (2).pdf`, and so on
- Symbolic links are skipped
- Hidden files are skipped unless `--include-hidden` is used
- Incomplete download extensions are skipped
- Every completed run is stored in local history for undo

## Development

```bash
pip install -e .
python -m unittest discover -s tests -v
```

## Roadmap

- Windows tray app and one-click installer
- Visual rule editor
- PyPI release
- Scheduled cleanup reports
- More presets for teachers, photographers, and developers
- Optional local AI filename suggestions, always with preview

## Contributing

Bug reports, preset ideas, and pull requests are welcome. Please include your operating system, Python version, the command you ran, and a small example filename that caused the problem. Never attach private documents to an issue.

## License

MIT License. See [LICENSE](LICENSE).
