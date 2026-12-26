from __future__ import annotations

import json
from dataclasses import dataclass, field
from pathlib import Path
from typing import Dict, List, Optional


DEFAULT_CATEGORIES: Dict[str, List[str]] = {
    "Images": [".jpg", ".jpeg", ".png", ".gif", ".webp", ".bmp", ".svg", ".ico", ".heic", ".tiff"],
    "Videos": [".mp4", ".mkv", ".mov", ".avi", ".webm", ".wmv", ".flv", ".m4v"],
    "Audio": [".mp3", ".wav", ".flac", ".aac", ".ogg", ".m4a", ".opus"],
    "Documents": [".pdf", ".doc", ".docx", ".txt", ".md", ".rtf", ".odt", ".xls", ".xlsx", ".csv", ".ppt", ".pptx"],
    "Ebooks": [".epub", ".mobi", ".azw", ".azw3"],
    "Archives": [".zip", ".rar", ".7z", ".tar", ".gz", ".bz2", ".xz"],
    "Installers": [".exe", ".msi", ".dmg", ".pkg", ".deb", ".rpm", ".apk", ".appimage"],
    "Code": [".py", ".js", ".ts", ".html", ".css", ".java", ".c", ".cpp", ".json", ".xml", ".yml", ".yaml", ".ipynb"],
    "Fonts": [".ttf", ".otf", ".woff", ".woff2"],
    "Design": [".psd", ".ai", ".fig", ".sketch", ".xd", ".blend"],
}

INCOMPLETE_EXTENSIONS = {".crdownload", ".part", ".partial", ".tmp", ".download", ".opdownload"}
DEFAULT_IGNORE_NAMES = {"desktop.ini", "thumbs.db", ".ds_store", ".afo-history.json"}


@dataclass
class Rule:
    name: str
    folder: str
    keywords: List[str] = field(default_factory=list)
    extensions: List[str] = field(default_factory=list)
    pattern: Optional[str] = None
    min_size_mb: Optional[float] = None
    max_size_mb: Optional[float] = None
    older_than_days: Optional[float] = None

    @classmethod
    def from_dict(cls, data: dict) -> "Rule":
        return cls(
            name=str(data.get("name") or data.get("folder") or "Custom rule"),
            folder=str(data["folder"]),
            keywords=[str(x).lower() for x in data.get("keywords", [])],
            extensions=[normalize_extension(str(x)) for x in data.get("extensions", [])],
            pattern=data.get("pattern"),
            min_size_mb=data.get("min_size_mb"),
            max_size_mb=data.get("max_size_mb"),
            older_than_days=data.get("older_than_days"),
        )


@dataclass
class Config:
    categories: Dict[str, List[str]] = field(default_factory=lambda: {k: list(v) for k, v in DEFAULT_CATEGORIES.items()})
    rules: List[Rule] = field(default_factory=list)
    ignore_names: set = field(default_factory=lambda: set(DEFAULT_IGNORE_NAMES))
    ignore_extensions: set = field(default_factory=lambda: set(INCOMPLETE_EXTENSIONS))


PRESETS: Dict[str, List[Rule]] = {
    "student": [
        Rule("Assignments", "Student/Assignments", keywords=["assignment", "homework", "practical", "lab record"]),
        Rule("Notes", "Student/Notes", keywords=["notes", "note", "syllabus", "unit-", "chapter"]),
        Rule("Exam documents", "Student/Exam", keywords=["admit card", "admit-card", "result", "marksheet", "hall ticket"]),
        Rule("Screenshots", "Student/Screenshots", keywords=["screenshot", "screen shot"]),
        Rule("Recordings", "Student/Recordings", keywords=["lecture", "class recording", "recorded class"]),
    ],
    "creator": [
        Rule("Thumbnails", "Creator/Thumbnails", keywords=["thumbnail", "thumb"]),
        Rule("Scripts", "Creator/Scripts", keywords=["script", "hook", "caption"]),
        Rule("Voiceovers", "Creator/Voiceovers", keywords=["voiceover", "voice over", "vo-"]),
        Rule("Raw footage", "Creator/Raw", keywords=["raw", "footage", "b-roll", "broll"]),
        Rule("Exports", "Creator/Exports", keywords=["export", "final", "reel", "shorts", "short-"]),
    ],
    "office": [
        Rule("Invoices", "Office/Invoices", keywords=["invoice", "bill", "receipt"]),
        Rule("GST", "Office/GST", keywords=["gst", "gstr"]),
        Rule("Quotations", "Office/Quotations", keywords=["quotation", "quote", "estimate"]),
        Rule("Resumes", "Office/Resumes", keywords=["resume", "cv-", "curriculum vitae"]),
    ],
}


def normalize_extension(value: str) -> str:
    value = value.strip().lower()
    return value if value.startswith(".") else "." + value


def load_config(path: Optional[str] = None) -> Config:
    config = Config()
    if not path:
        return config
    data = json.loads(Path(path).expanduser().read_text(encoding="utf-8"))
    for category, extensions in data.get("categories", {}).items():
        merged = list(dict.fromkeys(config.categories.get(category, []) + [normalize_extension(x) for x in extensions]))
        config.categories[str(category)] = merged
    config.rules = [Rule.from_dict(item) for item in data.get("rules", [])]
    ignore = data.get("ignore", {})
    config.ignore_names.update(str(x).lower() for x in ignore.get("names", []))
    config.ignore_extensions.update(normalize_extension(str(x)) for x in ignore.get("extensions", []))
    return config


def example_config() -> dict:
    return {
        "categories": {"Images": [".avif"], "Study": [".pdf"]},
        "rules": [
            {"name": "Assignments", "folder": "Student/Assignments/{year}", "keywords": ["assignment", "practical"]},
            {"name": "Big videos", "folder": "Videos/Big", "extensions": [".mp4", ".mkv"], "min_size_mb": 500},
            {"name": "Old installers", "folder": "Installers/Old", "extensions": [".exe", ".msi"], "older_than_days": 90},
        ],
        "ignore": {"names": ["keep-this-file.txt"], "extensions": [".crdownload", ".part"]},
    }
