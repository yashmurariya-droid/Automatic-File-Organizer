import os
import tempfile
import unittest
from pathlib import Path

from automatic_file_organizer.core import find_duplicates, organize, plan_moves, undo_last


class OrganizerTests(unittest.TestCase):
    def setUp(self):
        self.temp = tempfile.TemporaryDirectory()
        self.folder = Path(self.temp.name)
        self.journal = self.folder / "history.json"

    def tearDown(self):
        self.temp.cleanup()

    def write(self, name, content=b"data"):
        path = self.folder / name
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_bytes(content)
        return path

    def test_preview_does_not_move_files(self):
        photo = self.write("photo.png")
        plans = plan_moves(self.folder)
        self.assertEqual(len(plans), 1)
        self.assertTrue(photo.exists())
        self.assertEqual(plans[0].destination.parent.name, "Images")

    def test_organize_and_undo(self):
        self.write("notes.pdf")
        run = organize(self.folder, journal_path=self.journal)
        self.assertEqual(len(run["moves"]), 1)
        self.assertTrue((self.folder / "Documents" / "notes.pdf").exists())
        result = undo_last(self.folder, journal_path=self.journal)
        self.assertEqual(len(result["restored"]), 1)
        self.assertTrue((self.folder / "notes.pdf").exists())

    def test_never_overwrites_existing_file(self):
        self.write("Images/photo.png", b"old")
        self.write("photo.png", b"new")
        run = organize(self.folder, journal_path=self.journal)
        destinations = [Path(move["destination"]).name for move in run["moves"]]
        self.assertIn("photo (1).png", destinations)
        self.assertEqual((self.folder / "Images" / "photo.png").read_bytes(), b"old")

    def test_student_preset_keyword_rule(self):
        self.write("maths-assignment.pdf")
        plans = plan_moves(self.folder, preset="student")
        self.assertEqual(plans[0].destination.parent.name, "Assignments")

    def test_incomplete_download_is_skipped(self):
        self.write("movie.mp4.crdownload")
        self.assertEqual(plan_moves(self.folder), [])

    def test_find_duplicates_by_content(self):
        self.write("a.txt", b"same content")
        self.write("b.txt", b"same content")
        self.write("c.txt", b"different")
        groups = find_duplicates(self.folder)
        self.assertEqual(len(groups), 1)
        self.assertEqual(len(groups[0]), 2)


if __name__ == "__main__":
    unittest.main()
