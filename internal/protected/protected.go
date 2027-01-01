// Package protected provides functionality to determine if a file is protected
// based on its filename containing protected keywords.
package protected

// IsProtected returns true if the filename contains any protected keyword.
// The match is case-insensitive and uses plain substring containment.
func IsProtected(name string) bool {
	keywords := []string{
		"resume",
		"cv",
		"marksheet",
		"certificate",
		"admit",
		"hall-ticket",
		"invoice",
		"receipt",
		"agreement",
		"passport",
		"aadhaar",
		"aadhar",
		"pan",
		"id-card",
	}

	nameLower := lowerCase(name)

	for _, keyword := range keywords {
		if contains(nameLower, keyword) {
			return true
		}
	}
	return false
}

// lowerCase returns the lowercase version of the string.
func lowerCase(s string) string {
	runes := []rune(s)
	result := make([]rune, 0, len(runes))
	for _, r := range runes {
		if 'A' <= r && r <= 'Z' {
			result = append(result, r+32)
		} else {
			result = append(result, r)
		}
	}
	return string(result)
}

// contains returns true if the text contains the substring.
func contains(text, substr string) bool {
	for i := 0; i <= len(text)-len(substr); i++ {
		if text[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
