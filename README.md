# SortVault

Preview-first Downloads cleaner that protects important files, never deletes,
and can undo everything.

## Commands

- `sortvault [path]` — Preview only. Default path is your Downloads folder.
- `sortvault apply [path]` — Show preview, ask `y/N`, then move files.
- `sortvault undo` — Reverse the last apply run.
- `sortvault duplicates [path]` — Report duplicates only; move nothing.

## Safety

- Never deletes and never overwrites (clashes become `name (1)`, `name (2)`…).
- Apply saves a JSON undo manifest in your config dir under `sortvault/history`.
- Protected filenames (resume, cv, marksheet, certificate, admit, hall-ticket,
  invoice, receipt, agreement, passport, aadhaar, aadhar, pan, id-card) are
  listed separately and never moved.

## Categories

Documents, Images, Images/Screenshots, Videos, Audio, Archives, Installers,
Code, eBooks. Unknown types go to Review.

Non-recursive: top-level files only.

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
git clone https://github.com/yashmurariya-droid/Automatic-File-Organizer.git
cd Automatic-File-Organizer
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
