"""Automatic File Organizer."""

__version__ = "2.0.0"

from .core import MovePlan, find_duplicates, organize, plan_moves, undo_last

__all__ = ["MovePlan", "find_duplicates", "organize", "plan_moves", "undo_last", "__version__"]
