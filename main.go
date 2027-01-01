package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/yashmurariya-droid/sortvault/internal/classify"
	"github.com/yashmurariya-droid/sortvault/internal/duplicates"
	"github.com/yashmurariya-droid/sortvault/internal/history"
	"github.com/yashmurariya-droid/sortvault/internal/protected"
	"github.com/yashmurariya-droid/sortvault/internal/rename"
	"github.com/yashmurariya-droid/sortvault/internal/scan"
)

const oldInstallerDays = 90

// version is the semantic version of the binary. It is intended to be
// overwritten at build time with:
//
//	go build -ldflags "-X main.version=v0.1.0"
var version = "dev"

func printVersion(w io.Writer) {
	fmt.Fprintf(w, "sortvault version %s\n", version)
}

type previewRow struct {
	Name     string
	Category string
	Reason   string
	Size     int64
	ModTime  time.Time
}

func main() {
	args := os.Args[1:]
	switch {
	case len(args) == 0:
		preview(downloadsDir())
	case args[0] == "apply":
		path := downloadsDir()
		if len(args) > 1 {
			path = args[1]
		}
		apply(path)
	case args[0] == "undo":
		undo()
	case args[0] == "duplicates":
		path := downloadsDir()
		if len(args) > 1 {
			path = args[1]
		}
		duplicatesCmd(path)
	case args[0] == "version", args[0] == "--version", args[0] == "-version":
		printVersion(os.Stdout)
	default:
		// Treat first argument as a path for preview.
		preview(args[0])
	}
}

func downloadsDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return "."
	}
	return filepath.Join(home, "Downloads")
}

// runPreview scans dir, builds and prints the preview table and summary, and
// returns the scanned files so callers (apply) can reuse them without a second scan.
func runPreview(dir string) ([]scan.File, error) {
	files, err := scan.Scan(dir)
	if err != nil {
		return nil, err
	}

	rows := make([]previewRow, 0, len(files))
	var totalSize int64
	var protectedCount, oldInstallerCount, screenshotCount int

	for _, f := range files {
		if protected.IsProtected(f.Name) {
			rows = append(rows, previewRow{Name: f.Name, Category: "—", Reason: "protected — skipped", Size: f.Size, ModTime: f.ModTime})
			protectedCount++
			continue
		}
		cat, reason := classify.Classify(f.Name)
		days := int(time.Since(f.ModTime).Hours() / 24)
		if cat == classify.Installers && days > oldInstallerDays {
			reason = fmt.Sprintf("installer, %d days old", days)
			oldInstallerCount++
		}
		if cat == classify.Screenshots {
			screenshotCount++
		}
		rows = append(rows, previewRow{Name: f.Name, Category: string(cat), Reason: reason, Size: f.Size, ModTime: f.ModTime})
		totalSize += f.Size
	}

	printPreviewTable(rows)

	// Duplicates wasted space (report only).
	_, totalWasted := duplicates.FindDuplicates(files)

	fmt.Println()
	fmt.Println("Summary")
	fmt.Println("-------")
	fmt.Printf("File count:              %d\n", len(files))
	fmt.Printf("Total size:              %s\n", formatBytes(totalSize))
	fmt.Printf("Protected (skipped):     %d\n", protectedCount)
	fmt.Printf("Old installers (>90d):   %d\n", oldInstallerCount)
	fmt.Printf("Screenshots:             %d\n", screenshotCount)
	fmt.Printf("Duplicate wasted space:  %s\n", formatBytes(totalWasted))

	return files, nil
}

func printPreviewTable(rows []previewRow) {
	if len(rows) == 0 {
		fmt.Println("Preview")
		fmt.Println("-------")
		fmt.Println("No files found.")
		return
	}
	nameW := 4
	catW := 8
	reasonW := 6
	for _, r := range rows {
		if len(r.Name) > nameW {
			nameW = len(r.Name)
		}
		if len(r.Category) > catW {
			catW = len(r.Category)
		}
		if len(r.Reason) > reasonW {
			reasonW = len(r.Reason)
		}
	}
	fmt.Println("Preview")
	fmt.Println("-------")
	format := "%-" + strconv.Itoa(nameW) + "s  %-" + strconv.Itoa(catW) + "s  %s\n"
	fmt.Printf(format, "File", "Category", "Reason")
	fmt.Printf(format, strings.Repeat("-", nameW), strings.Repeat("-", catW), strings.Repeat("-", reasonW))
	for _, r := range rows {
		fmt.Printf(format, r.Name, r.Category, r.Reason)
	}
}

func preview(dir string) {
	if _, err := runPreview(dir); err != nil {
		fmt.Fprintf(os.Stderr, "error scanning %s: %v\n", dir, err)
		os.Exit(1)
	}
}

func apply(dir string) {
	files, err := runPreview(dir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error scanning %s: %v\n", dir, err)
		os.Exit(1)
	}

	type movePlan struct {
		file     scan.File
		category classify.Category
		destDir  string
	}
	plans := make([]movePlan, 0, len(files))
	protectedCount := 0
	for _, f := range files {
		if protected.IsProtected(f.Name) {
			protectedCount++
			continue
		}
		cat, _ := classify.Classify(f.Name)
		plans = append(plans, movePlan{file: f, category: cat, destDir: filepath.Join(dir, string(cat))})
	}

	fmt.Printf("\nTo move: %d file(s) (protected skipped: %d)\n", len(plans), protectedCount)
	if len(plans) == 0 {
		fmt.Println("Nothing to apply.")
		return
	}

	fmt.Print("Apply these changes? (y/N) ")
	reader := bufio.NewReader(os.Stdin)
	line, _ := reader.ReadString('\n')
	line = strings.TrimSpace(strings.ToLower(line))
	if line != "y" && line != "yes" {
		fmt.Println("Aborted.")
		return
	}

	entries := make([]history.Entry, 0, len(plans))
	moved := 0
	for _, p := range plans {
		if err := os.MkdirAll(p.destDir, 0o755); err != nil {
			fmt.Fprintf(os.Stderr, "error creating %s: %v\n", p.destDir, err)
			os.Exit(1)
		}
		destName := rename.UniqueName(p.destDir, p.file.Name)
		destPath := filepath.Join(p.destDir, destName)
		if err := os.Rename(p.file.Path, destPath); err != nil {
			fmt.Fprintf(os.Stderr, "error moving %s -> %s: %v\n", p.file.Path, destPath, err)
			os.Exit(1)
		}
		entries = append(entries, history.Entry{Source: p.file.Path, Destination: destPath})
		moved++
	}

	configDir, err := os.UserConfigDir()
	if err != nil {
		configDir = os.TempDir()
	}
	runID := time.Now().UTC().Format("20060102-150405")
	manifestPath, err := history.SaveManifest(configDir, runID, dir, entries)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error saving undo manifest: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("\nApplied %d file(s). Protected skipped: %d\n", moved, protectedCount)
	fmt.Printf("Undo manifest saved: %s\n", manifestPath)
}

func undo() {
	configDir, err := os.UserConfigDir()
	if err != nil {
		configDir = os.TempDir()
	}
	historyDir := filepath.Join(configDir, "sortvault", "history")
	manifests, err := history.ListManifests(historyDir)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			fmt.Println("No undo history found.")
			return
		}
		fmt.Fprintf(os.Stderr, "error listing history: %v\n", err)
		os.Exit(1)
	}
	if len(manifests) == 0 {
		fmt.Println("No undo history found.")
		return
	}

	manifestPath := filepath.Join(historyDir, manifests[0])
	m, err := history.LoadManifest(manifestPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error loading manifest: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Reversing run %s (source: %s)\n", m.RunID, m.Source)

	var restored int
	type problem struct {
		entry  history.Entry
		reason string
	}
	var problems []problem

	// Restore in reverse order (last moved first).
	for i := len(m.Entries) - 1; i >= 0; i-- {
		e := m.Entries[i]

		if _, err := os.Stat(e.Destination); err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				problems = append(problems, problem{e, "destination file missing"})
			} else {
				problems = append(problems, problem{e, err.Error()})
			}
			continue
		}

		srcDir := filepath.Dir(e.Source)
		srcBase := filepath.Base(e.Source)
		if err := os.MkdirAll(srcDir, 0o755); err != nil {
			problems = append(problems, problem{e, err.Error()})
			continue
		}

		target := e.Source
		if _, err := os.Stat(target); err == nil {
			// Clash at original location: pick a unique name in the source dir.
			target = filepath.Join(srcDir, rename.UniqueName(srcDir, srcBase))
		}

		if err := os.Rename(e.Destination, target); err != nil {
			problems = append(problems, problem{e, err.Error()})
			continue
		}
		restored++
	}

	fmt.Printf("Restored %d file(s).\n", restored)
	if len(problems) > 0 {
		fmt.Println("Could not restore:")
		for _, p := range problems {
			fmt.Printf("  %s -> %s: %s\n", p.entry.Destination, p.entry.Source, p.reason)
		}
	}
}

func duplicatesCmd(dir string) {
	files, err := scan.Scan(dir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error scanning %s: %v\n", dir, err)
		os.Exit(1)
	}
	groups, totalWasted := duplicates.FindDuplicates(files)

	fmt.Println("Duplicates (report only — nothing moved)")
	fmt.Println("----------------------------------------")
	if len(groups) == 0 {
		fmt.Println("No duplicates found.")
		return
	}
	for _, g := range groups {
		keepName := "<none>"
		if g.Keep != nil {
			keepName = g.Keep.Name
		}
		fmt.Printf("Group (size %s, %d files, wasted %s, keep %s):\n", formatBytes(g.Size), len(g.Files), formatBytes(g.Wasted), keepName)
		for _, f := range g.Files {
			marker := "  "
			if g.Keep != nil && f.Path == g.Keep.Path {
				marker = "* "
			}
			fmt.Printf("%s%s\n", marker, f.Name)
		}
	}
	fmt.Println()
	fmt.Printf("Total wasted space: %s\n", formatBytes(totalWasted))
}

func formatBytes(b int64) string {
	const unit = 1024
	if b < unit {
		return fmt.Sprintf("%d B", b)
	}
	div := int64(unit)
	exp := 0
	for n := b / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	units := []string{"KB", "MB", "GB", "TB"}
	if exp >= len(units) {
		exp = len(units) - 1
	}
	return fmt.Sprintf("%.2f %s", float64(b)/float64(div), units[exp])
}
