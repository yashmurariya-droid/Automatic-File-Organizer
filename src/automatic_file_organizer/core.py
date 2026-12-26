from __future__ import annotations

import hashlib
import json
import os
import re
import shutil
import time
import uuid
from dataclasses import asdict, dataclass
from datetime import datetime
from pathlib import Path
from typing import Dict, Iterable, List, Optional

from .config import PRESETS, Config, Rule, load_config


@dataclass
class MovePlan:
    source: Path
    destination: Path
    category: str
    reason: str
    size: int

    def to_dict(self) -> dict:
        data = asdict(self)
        data["source"] = str(self.source)
        data["destination"] = str(self.destination)
        return data


def default_journal_path() -> Path:
    override = os.environ.get("AFO_HISTORY")
    if override:
        return Path(override).expanduser()
    return Path.home() / ".automatic-file-organizer" / "history.json"


def _unique_destination(destination: Path, planned: set) -> Path:
    if not destination.exists() and destination not in planned:
        return destination
    stem = destination.stem
    suffix = destination.suffix
    counter = 1
    while True:
        candidate = destination.with_name(f"{stem} ({counter}){suffix}")
        if not candidate.exists() and candidate not in planned:
            return candidate
        counter += 1


def _rule_matches(rule: Rule, path: Path, stat_result, now: float) -> bool:
    name = path.name.lower()
    if rule.keywords and not any(keyword in name for keyword in rule.keywords):
        return False
    if rule.extensions and path.suffix.lower() not in rule.extensions:
        return False
    if rule.pattern and not re.search(rule.pattern, path.name, flags=re.IGNORECASE):
        return False
    size_mb = stat_result.st_size / (1024 * 1024)
    if rule.min_size_mb is not None and size_mb < rule.min_size_mb:
        return False
    if rule.max_size_mb is not None and size_mb > rule.max_size_mb:
        return False
    if rule.older_than_days is not None:
        age_days = (now - stat_result.st_mtime) / 86400
        if age_days < rule.older_than_days:
            return False
    return bool(rule.keywords or rule.extensions or rule.pattern or rule.min_size_mb is not None or rule.max_size_mb is not None or rule.older_than_days is not None)


def _category_for(path: Path, config: Config) -> str:
    extension = path.suffix.lower()
    for category, extensions in config.categories.items():
        if extension in extensions:
            return category
    return "Others"


def _render_folder(template: str, path: Path, category: str, stat_result) -> str:
    modified = datetime.fromtimestamp(stat_result.st_mtime)
    values = {
        "category": category,
        "year": modified.strftime("%Y"),
        "month": modified.strftime("%m"),
        "day": modified.strftime("%d"),
        "ext": path.suffix.lower().lstrip(".") or "no-extension",
    }
    rendered = template
    for key, value in values.items():
        rendered = rendered.replace("{" + key + "}", value)
    # Prevent a rule from escaping the selected folder.
    parts = [part for part in Path(rendered).parts if part not in ("", ".", "..", "/", "\\")]
    return str(Path(*parts)) if parts else category


def plan_moves(
    target: str | Path,
    config: Optional[Config] = None,
    config_path: Optional[str] = None,
    preset: Optional[str] = None,
    recursive: bool = False,
    include_hidden: bool = False,
) -> List[MovePlan]:
    target = Path(target).expanduser().resolve()
    if not target.exists() or not target.is_dir():
        raise NotADirectoryError(f"Folder not found: {target}")
    config = config or load_config(config_path)
    rules: List[Rule] = []
    if preset:
        if preset not in PRESETS:
            raise ValueError(f"Unknown preset: {preset}. Choose from: {', '.join(sorted(PRESETS))}")
        rules.extend(PRESETS[preset])
    rules.extend(config.rules)

    known_top_folders = {name.lower() for name in config.categories}
    known_top_folders.update(rule.folder.split("/")[0].split("\\")[0].lower() for rule in rules)
    candidates: Iterable[Path] = target.rglob("*") if recursive else target.iterdir()
    plans: List[MovePlan] = []
    planned_destinations = set()
    now = time.time()

    for path in sorted(candidates, key=lambda item: str(item).lower()):
        if path.is_dir() or path.is_symlink():
            continue
        if not include_hidden and path.name.startswith("."):
            continue
        if path.name.lower() in config.ignore_names:
            continue
        if path.suffix.lower() in config.ignore_extensions:
            continue
        if recursive and path.parent != target:
            try:
                first_part = path.relative_to(target).parts[0].lower()
            except ValueError:
                first_part = ""
            if first_part in known_top_folders:
                continue
        stat_result = path.stat()
        category = _category_for(path, config)
        folder = category
        reason = f"Extension {path.suffix.lower() or '(none)'} belongs to {category}"
        for rule in rules:
            if _rule_matches(rule, path, stat_result, now):
                category = rule.name
                folder = _render_folder(rule.folder, path, category, stat_result)
                reason = f"Matched rule: {rule.name}"
                break
        else:
            folder = _render_folder(folder, path, category, stat_result)
        destination = _unique_destination(target / folder / path.name, planned_destinations)
        if destination.resolve() == path.resolve():
            continue
        planned_destinations.add(destination)
        plans.append(MovePlan(path, destination, category, reason, stat_result.st_size))
    return plans


def _load_journal(path: Path) -> List[dict]:
    if not path.exists():
        return []
    try:
        data = json.loads(path.read_text(encoding="utf-8"))
        return data if isinstance(data, list) else []
    except (json.JSONDecodeError, OSError):
        return []


def _save_journal(path: Path, runs: List[dict]) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(json.dumps(runs, indent=2), encoding="utf-8")


def organize(
    target: str | Path,
    config: Optional[Config] = None,
    config_path: Optional[str] = None,
    preset: Optional[str] = None,
    recursive: bool = False,
    include_hidden: bool = False,
    journal_path: Optional[str | Path] = None,
) -> dict:
    target = Path(target).expanduser().resolve()
    plans = plan_moves(target, config, config_path, preset, recursive, include_hidden)
    moved = []
    errors = []
    planned = set()
    for plan in plans:
        destination = _unique_destination(plan.destination, planned)
        planned.add(destination)
        try:
            destination.parent.mkdir(parents=True, exist_ok=True)
            shutil.move(str(plan.source), str(destination))
            moved.append({
                "source": str(plan.source),
                "destination": str(destination),
                "category": plan.category,
                "reason": plan.reason,
                "size": plan.size,
            })
        except OSError as error:
            errors.append({"source": str(plan.source), "error": str(error)})
    run = {
        "id": uuid.uuid4().hex[:12],
        "time": datetime.now().isoformat(timespec="seconds"),
        "target": str(target),
        "preset": preset,
        "status": "completed" if not errors else "completed_with_errors",
        "moves": moved,
        "errors": errors,
    }
    if moved:
        journal = Path(journal_path).expanduser() if journal_path else default_journal_path()
        runs = _load_journal(journal)
        runs.append(run)
        _save_journal(journal, runs)
    return run


def history(journal_path: Optional[str | Path] = None) -> List[dict]:
    journal = Path(journal_path).expanduser() if journal_path else default_journal_path()
    return _load_journal(journal)


def undo_last(target: Optional[str | Path] = None, journal_path: Optional[str | Path] = None) -> dict:
    journal = Path(journal_path).expanduser() if journal_path else default_journal_path()
    runs = _load_journal(journal)
    target_text = str(Path(target).expanduser().resolve()) if target else None
    for run in reversed(runs):
        if run.get("status") == "undone":
            continue
        if target_text and run.get("target") != target_text:
            continue
        restored = []
        errors = []
        for move in reversed(run.get("moves", [])):
            source = Path(move["source"])
            destination = Path(move["destination"])
            if not destination.exists():
                errors.append({"destination": str(destination), "error": "Moved file no longer exists"})
                continue
            if source.exists():
                errors.append({"source": str(source), "error": "Original location already has a file"})
                continue
            try:
                source.parent.mkdir(parents=True, exist_ok=True)
                shutil.move(str(destination), str(source))
                restored.append(move)
            except OSError as error:
                errors.append({"destination": str(destination), "error": str(error)})
        if restored and not errors:
            run["status"] = "undone"
            run["undone_at"] = datetime.now().isoformat(timespec="seconds")
            _save_journal(journal, runs)
        return {"run_id": run.get("id"), "restored": restored, "errors": errors}
    return {"run_id": None, "restored": [], "errors": [{"error": "No completed run found to undo"}]}


def _sha256(path: Path) -> str:
    digest = hashlib.sha256()
    with path.open("rb") as handle:
        for chunk in iter(lambda: handle.read(1024 * 1024), b""):
            digest.update(chunk)
    return digest.hexdigest()


def find_duplicates(target: str | Path, recursive: bool = False) -> List[List[Path]]:
    target = Path(target).expanduser().resolve()
    if not target.exists() or not target.is_dir():
        raise NotADirectoryError(f"Folder not found: {target}")
    by_size: Dict[int, List[Path]] = {}
    candidates = target.rglob("*") if recursive else target.iterdir()
    for path in candidates:
        if path.is_file() and not path.is_symlink() and not path.name.startswith("."):
            size = path.stat().st_size
            if size > 0:
                by_size.setdefault(size, []).append(path)
    duplicates = []
    for paths in by_size.values():
        if len(paths) < 2:
            continue
        by_hash: Dict[str, List[Path]] = {}
        for path in paths:
            by_hash.setdefault(_sha256(path), []).append(path)
        duplicates.extend(group for group in by_hash.values() if len(group) > 1)
    return duplicates


def watch(
    target: str | Path,
    interval: float = 5.0,
    settle_seconds: float = 3.0,
    config_path: Optional[str] = None,
    preset: Optional[str] = None,
    recursive: bool = False,
) -> None:
    target = Path(target).expanduser().resolve()
    seen: Dict[Path, tuple] = {}
    print(f"Watching {target}. Press Ctrl+C to stop.")
    try:
        while True:
            plans = plan_moves(target, config_path=config_path, preset=preset, recursive=recursive)
            ready = []
            now = time.time()
            current = {}
            for plan in plans:
                stat_result = plan.source.stat()
                signature = (stat_result.st_size, stat_result.st_mtime)
                current[plan.source] = signature
                first_seen, old_signature = seen.get(plan.source, (now, signature))
                if old_signature != signature:
                    first_seen = now
                seen[plan.source] = (first_seen, signature)
                if now - first_seen >= settle_seconds:
                    ready.append(plan)
            seen = {path: value for path, value in seen.items() if path in current}
            if ready:
                run = organize(target, config_path=config_path, preset=preset, recursive=recursive)
                print(f"Organized {len(run['moves'])} file(s). Run ID: {run['id']}")
            time.sleep(max(interval, 0.5))
    except KeyboardInterrupt:
        print("Stopped watching.")
