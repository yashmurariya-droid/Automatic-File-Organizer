from __future__ import annotations

import argparse
import json
from pathlib import Path

from . import __version__
from .config import PRESETS, example_config
from .core import find_duplicates, history, organize, plan_moves, undo_last, watch


def human_size(size: int) -> str:
    value = float(size)
    for unit in ["B", "KB", "MB", "GB", "TB"]:
        if value < 1024 or unit == "TB":
            return f"{value:.1f} {unit}" if unit != "B" else f"{int(value)} B"
        value /= 1024
    return f"{size} B"


def add_common(parser: argparse.ArgumentParser) -> None:
    parser.add_argument("folder", nargs="?", default=".", help="Folder to organize, default: current folder")
    parser.add_argument("--config", help="Path to a JSON rules file")
    parser.add_argument("--preset", choices=sorted(PRESETS), help="Use student, creator, or office preset")
    parser.add_argument("--recursive", action="store_true", help="Also organize files in subfolders")
    parser.add_argument("--include-hidden", action="store_true", help="Include hidden files")


def print_plan(plans) -> None:
    if not plans:
        print("Nothing to organize. This folder is already clean.")
        return
    print(f"Preview: {len(plans)} file(s), {human_size(sum(plan.size for plan in plans))}")
    print("-" * 72)
    for plan in plans:
        try:
            destination = plan.destination.relative_to(plan.source.parent)
        except ValueError:
            destination = plan.destination
        print(f"{plan.source.name}  ->  {destination}  [{plan.reason}]")


def build_parser() -> argparse.ArgumentParser:
    parser = argparse.ArgumentParser(prog="afo", description="Safe automatic file organizer with preview and undo")
    parser.add_argument("--version", action="version", version=f"%(prog)s {__version__}")
    subparsers = parser.add_subparsers(dest="command")

    preview = subparsers.add_parser("preview", help="Show what will move, without moving anything")
    add_common(preview)

    organize_parser = subparsers.add_parser("organize", help="Preview, confirm, and organize files")
    add_common(organize_parser)
    organize_parser.add_argument("--yes", action="store_true", help="Skip confirmation")

    undo = subparsers.add_parser("undo", help="Undo the last organize run")
    undo.add_argument("folder", nargs="?", help="Only undo the last run for this folder")

    subparsers.add_parser("history", help="Show previous organize runs")

    watch_parser = subparsers.add_parser("watch", help="Keep organizing new files automatically")
    add_common(watch_parser)
    watch_parser.add_argument("--interval", type=float, default=5.0, help="Seconds between checks")
    watch_parser.add_argument("--settle", type=float, default=3.0, help="Wait until a file stops changing")

    duplicates = subparsers.add_parser("duplicates", help="Find exact duplicate files by content hash")
    duplicates.add_argument("folder", nargs="?", default=".")
    duplicates.add_argument("--recursive", action="store_true")

    init = subparsers.add_parser("init", help="Create an example rules file")
    init.add_argument("path", nargs="?", default="afo.rules.json")

    subparsers.add_parser("gui", help="Open the simple desktop interface")
    return parser


def main(argv=None) -> int:
    parser = build_parser()
    args = parser.parse_args(argv)
    if not args.command:
        parser.print_help()
        return 0
    try:
        if args.command == "preview":
            print_plan(plan_moves(args.folder, config_path=args.config, preset=args.preset, recursive=args.recursive, include_hidden=args.include_hidden))
        elif args.command == "organize":
            plans = plan_moves(args.folder, config_path=args.config, preset=args.preset, recursive=args.recursive, include_hidden=args.include_hidden)
            print_plan(plans)
            if not plans:
                return 0
            if not args.yes:
                answer = input("Move these files? Type y to continue: ").strip().lower()
                if answer not in ("y", "yes"):
                    print("Cancelled. Nothing was moved.")
                    return 0
            run = organize(args.folder, config_path=args.config, preset=args.preset, recursive=args.recursive, include_hidden=args.include_hidden)
            print(f"Done. Moved {len(run['moves'])} file(s). Run ID: {run['id']}")
            print("Undo anytime with: afo undo " + str(Path(args.folder).expanduser()))
            if run["errors"]:
                print(f"Errors: {len(run['errors'])}")
                for error in run["errors"]:
                    print(error)
        elif args.command == "undo":
            result = undo_last(args.folder)
            print(f"Restored {len(result['restored'])} file(s).")
            for error in result["errors"]:
                print(error)
        elif args.command == "history":
            runs = history()
            if not runs:
                print("No organize history yet.")
            for run in reversed(runs[-20:]):
                print(f"{run.get('time')}  {run.get('id')}  {run.get('status')}  {len(run.get('moves', []))} file(s)  {run.get('target')}")
        elif args.command == "watch":
            watch(args.folder, interval=args.interval, settle_seconds=args.settle, config_path=args.config, preset=args.preset, recursive=args.recursive)
        elif args.command == "duplicates":
            groups = find_duplicates(args.folder, recursive=args.recursive)
            if not groups:
                print("No exact duplicates found.")
            for index, group in enumerate(groups, start=1):
                print(f"Duplicate group {index}:")
                for path in group:
                    print(f"  {path} ({human_size(path.stat().st_size)})")
        elif args.command == "init":
            path = Path(args.path).expanduser()
            if path.exists():
                print(f"File already exists: {path}")
                return 1
            path.write_text(json.dumps(example_config(), indent=2), encoding="utf-8")
            print(f"Created {path}")
        elif args.command == "gui":
            from .gui import run_gui
            run_gui()
    except (NotADirectoryError, ValueError, OSError) as error:
        print(f"Error: {error}")
        return 1
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
