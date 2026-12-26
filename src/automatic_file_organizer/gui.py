from __future__ import annotations

from pathlib import Path


def run_gui() -> None:
    try:
        import tkinter as tk
        from tkinter import filedialog, messagebox, ttk
    except ImportError as error:
        raise RuntimeError("Tkinter is not available in this Python installation") from error

    from .core import organize, plan_moves, undo_last

    root = tk.Tk()
    root.title("Automatic File Organizer")
    root.geometry("860x560")
    root.minsize(720, 460)
    root.configure(bg="#f6f3ec")

    folder_var = tk.StringVar(value=str(Path.home() / "Downloads"))
    preset_var = tk.StringVar(value="")
    status_var = tk.StringVar(value="Choose a folder and click Preview. Nothing moves until you confirm.")

    style = ttk.Style()
    style.theme_use("clam")
    style.configure("Title.TLabel", font=("Segoe UI", 20, "bold"), background="#f6f3ec", foreground="#1d2733")
    style.configure("Sub.TLabel", font=("Segoe UI", 10), background="#f6f3ec", foreground="#5b6672")
    style.configure("TButton", font=("Segoe UI", 10, "bold"), padding=8)
    style.configure("Treeview", font=("Segoe UI", 10), rowheight=26)

    frame = ttk.Frame(root, padding=20)
    frame.pack(fill="both", expand=True)
    ttk.Label(frame, text="Automatic File Organizer", style="Title.TLabel").pack(anchor="w")
    ttk.Label(frame, text="Preview first. Organize safely. Undo anytime.", style="Sub.TLabel").pack(anchor="w", pady=(2, 16))

    row = ttk.Frame(frame)
    row.pack(fill="x", pady=4)
    ttk.Entry(row, textvariable=folder_var).pack(side="left", fill="x", expand=True)
    ttk.Button(row, text="Browse", command=lambda: folder_var.set(filedialog.askdirectory() or folder_var.get())).pack(side="left", padx=(8, 0))
    ttk.Combobox(row, textvariable=preset_var, values=["", "student", "creator", "office"], width=12, state="readonly").pack(side="left", padx=(8, 0))

    tree = ttk.Treeview(frame, columns=("file", "destination", "reason"), show="headings")
    tree.heading("file", text="File")
    tree.heading("destination", text="Will move to")
    tree.heading("reason", text="Reason")
    tree.column("file", width=260)
    tree.column("destination", width=280)
    tree.column("reason", width=260)
    tree.pack(fill="both", expand=True, pady=12)

    def selected_preset():
        return preset_var.get() or None

    def preview():
        tree.delete(*tree.get_children())
        try:
            plans = plan_moves(folder_var.get(), preset=selected_preset())
        except Exception as error:
            messagebox.showerror("Preview failed", str(error))
            return
        for plan in plans:
            try:
                destination = plan.destination.relative_to(Path(folder_var.get()).expanduser().resolve())
            except ValueError:
                destination = plan.destination
            tree.insert("", "end", values=(plan.source.name, str(destination), plan.reason))
        status_var.set(f"Preview ready: {len(plans)} file(s). Nothing has moved yet.")

    def run_organize():
        preview()
        if not tree.get_children():
            return
        if not messagebox.askyesno("Organize files", "Move the previewed files now? You can undo later."):
            return
        run = organize(folder_var.get(), preset=selected_preset())
        status_var.set(f"Done. Moved {len(run['moves'])} file(s). Run ID: {run['id']}")
        preview()

    def run_undo():
        result = undo_last(folder_var.get())
        status_var.set(f"Restored {len(result['restored'])} file(s).")
        preview()

    buttons = ttk.Frame(frame)
    buttons.pack(fill="x")
    ttk.Button(buttons, text="Preview", command=preview).pack(side="left")
    ttk.Button(buttons, text="Organize", command=run_organize).pack(side="left", padx=8)
    ttk.Button(buttons, text="Undo last run", command=run_undo).pack(side="left")
    ttk.Label(frame, textvariable=status_var, style="Sub.TLabel").pack(anchor="w", pady=(12, 0))
    root.mainloop()
