package classify

// Category represents the type of a file.
type Category string

const (
	// Documents represents text/documents.
	Documents Category = "Documents"
	// Images represents image files.
	Images Category = "Images"
	// Screenshots represents screenshot files.
	Screenshots Category = "Images/Screenshots"
	// Videos represents video files.
	Videos Category = "Videos"
	// Audio represents audio files.
	Audio Category = "Audio"
	// Archives represents archive files.
	Archives Category = "Archives"
	// Installers represents installer files.
	Installers Category = "Installers"
	// Code represents source code files.
	Code Category = "Code"
	// eBooks represents e-book files.
	eBooks Category = "eBooks"
	// Review represents files that don't match any other category.
	Review Category = "Review"
)

// Classify returns the category and reason for a given filename.
func Classify(name string) (category Category, reason string) {
	lower := lowercase(name)

	// 1. Screenshot priority: check if filename contains "screenshot", "screen shot", or "screen_shot"
	if contains(lower, "screenshot") || contains(lower, "screen shot") || contains(lower, "screen_shot") {
		return Screenshots, "screenshot"
	}

	// 2. Get extension (case-insensitive, after last "."), includes the leading dot
	ext := extension(name)

	// 3. No extension -> Review
	if ext == "" {
		return Review, "unknown type"
	}

	// 4. Installers: .exe, .msi, .dmg, .pkg, .deb, .rpm, .app, .bat, .cmd, .sh
	switch ext {
	case ".exe", ".msi", ".dmg", ".pkg", ".deb", ".rpm", ".app", ".bat", ".cmd", ".sh":
		return Installers, "installer"
	}

	// 5. Documents: .pdf, .doc, .docx, .xls, .xlsx, .ppt, .pptx, .txt, .rtf, .odt, .md
	switch ext {
	case ".pdf", ".doc", ".docx", ".xls", ".xlsx", ".ppt", ".pptx", ".txt", ".rtf", ".odt", ".md":
		return Documents, "document"
	}

	// 6. Images: .jpg, .jpeg, .png, .gif, .bmp, .tiff, .webp, .svg, .ico
	// (screenshot already handled above)
	switch ext {
	case ".jpg", ".jpeg", ".png", ".gif", ".bmp", ".tiff", ".webp", ".svg", ".ico":
		return Images, "image"
	}

	// 7. Videos: .mp4, .mkv, .mov, .avi, .wmv, .flv, .webm
	switch ext {
	case ".mp4", ".mkv", ".mov", ".avi", ".wmv", ".flv", ".webm":
		return Videos, "video"
	}

	// 8. Audio: .mp3, .wav, .aac, .flac, .ogg, .wma
	switch ext {
	case ".mp3", ".wav", ".aac", ".flac", ".ogg", ".wma":
		return Audio, "audio"
	}

	// 9. Archives: .zip, .rar, .7z, .tar, .gz, .bz2, .xz
	switch ext {
	case ".zip", ".rar", ".7z", ".tar", ".gz", ".bz2", ".xz":
		return Archives, "archive"
	}

	// 10. Code: .go, .py, .js, .ts, .java, .c, .cpp, .cs, .rb, .php, .html, .css, .json, .xml, .yaml, .yml, .sh
	switch ext {
	case ".go", ".py", ".js", ".ts", ".java", ".c", ".cpp", ".cs", ".rb", ".php", ".html", ".css", ".json", ".xml", ".yaml", ".yml", ".sh":
		return Code, "code"
	}

	// 11. eBooks: .epub, .mobi, .azw, .azw3
	// Note: .pdf is already handled as Document above
	switch ext {
	case ".epub", ".mobi", ".azw", ".azw3":
		return eBooks, "ebook"
	}

	// 12. Anything else -> Review
	return Review, "unknown type"
}

// lowercase returns the lowercase version of the string.
func lowercase(s string) string {
	runes := []rune(s)
	for i, r := range runes {
		if r >= 'A' && r <= 'Z' {
			runes[i] = rune(r + ('a' - 'A'))
		}
	}
	return string(runes)
}

// contains checks if the string contains the substring.
func contains(s, substr string) bool {
	return len(s) >= len(substr) && containsStr(s, substr)
}

func containsStr(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// extension returns the file extension after the last ".", case-insensitive,
// including the leading dot. Returns empty string if no extension found.
func extension(name string) string {
	lower := lowercase(name)
	dotIdx := lastIndex(lower, '.')
	if dotIdx < 0 {
		return ""
	}
	// Extension is everything from the last dot onward (includes the dot)
	return lower[dotIdx:]
}

// lastIndex returns the index of the last occurrence of the rune in the string, or -1.
func lastIndex(s string, r byte) int {
	for i := len(s) - 1; i >= 0; i-- {
		if s[i] == r {
			return i
		}
	}
	return -1
}
