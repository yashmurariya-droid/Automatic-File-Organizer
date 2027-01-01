// Package protected provides functionality to determine if a file is protected
// based on its filename containing protected keywords.
package protected

import "testing"

// IsProtected returns true if the filename contains any protected keyword.
// The match is case-insensitive and uses plain substring containment.

func TestIsProtected_EachKeyword(t *testing.T) {
	// resume
	if !IsProtected("resume.pdf") {
		t.Error("expected resume.pdf to be protected")
	}
	// cv
	if !IsProtected("cv.txt") {
		t.Error("expected cv.txt to be protected")
	}
	// marksheet
	if !IsProtected("marksheet.pdf") {
		t.Error("expected marksheet.pdf to be protected")
	}
	// certificate
	if !IsProtected("certificate.pdf") {
		t.Error("expected certificate.pdf to be protected")
	}
	// admit
	if !IsProtected("admit.pdf") {
		t.Error("expected admit.pdf to be protected")
	}
	// hall-ticket
	if !IsProtected("hall-ticket.pdf") {
		t.Error("expected hall-ticket.pdf to be protected")
	}
	// invoice
	if !IsProtected("invoice.pdf") {
		t.Error("expected invoice.pdf to be protected")
	}
	// receipt
	if !IsProtected("receipt.pdf") {
		t.Error("expected receipt.pdf to be protected")
	}
	// agreement
	if !IsProtected("agreement.pdf") {
		t.Error("expected agreement.pdf to be protected")
	}
	// passport
	if !IsProtected("passport.pdf") {
		t.Error("expected passport.pdf to be protected")
	}
	// aadhaar
	if !IsProtected("aadhaar.pdf") {
		t.Error("expected aadhaar.pdf to be protected")
	}
	// aadhar
	if !IsProtected("aadhar.pdf") {
		t.Error("expected aadhar.pdf to be protected")
	}
	// pan
	if !IsProtected("pan.pdf") {
		t.Error("expected pan.pdf to be protected")
	}
	// id-card
	if !IsProtected("id-card.pdf") {
		t.Error("expected id-card.pdf to be protected")
	}
}

func TestIsProtected_CaseInsensitive(t *testing.T) {
	// Uppercase
	if !IsProtected("RESUME.pdf") {
		t.Error("expected RESUME.pdf to be protected (uppercase)")
	}
	// Lowercase
	if !IsProtected("resume.pdf") {
		t.Error("expected resume.pdf to be protected (lowercase)")
	}
	// Mixed case
	if !IsProtected("ReSuMe.pdf") {
		t.Error("expected ReSuMe.pdf to be protected (mixed case)")
	}
	// CV uppercase
	if !IsProtected("CV.txt") {
		t.Error("expected CV.txt to be protected (uppercase)")
	}
}

func TestIsProtected_PartialWordMatches(t *testing.T) {
	// "curriculum" should NOT match "cv" because "cv" is not a substring of "curriculum"
	if IsProtected("curriculum.pdf") {
		t.Error("expected curriculum.pdf NOT to be protected (cv is not a substring)")
	}

	// "myresume" should match "resume" because "resume" is a substring
	if !IsProtected("myresume.pdf") {
		t.Error("expected myresume.pdf to be protected (resume is a substring)")
	}

	// "mycv" should match "cv" because "cv" is a substring
	if !IsProtected("mycv.pdf") {
		t.Error("expected mycv.pdf to be protected (cv is a substring)")
	}

	// "hall-ticket" should match "hall-ticket"
	if !IsProtected("hall-ticket.pdf") {
		t.Error("expected hall-ticket.pdf to be protected")
	}

	// "id-card" should match "id-card"
	if !IsProtected("id-card.pdf") {
		t.Error("expected id-card.pdf to be protected")
	}

	// "identification" contains "id-card"? No, "identification" does not contain "id-card" as substring
	if IsProtected("identification.pdf") {
		t.Error("expected identification.pdf NOT to be protected (id-card is not a substring)")
	}
}

func TestIsProtected_Negatives(t *testing.T) {
	// Random filename that doesn't contain any protected keyword
	if IsProtected("project.pdf") {
		t.Error("expected project.pdf NOT to be protected")
	}
	// "document.pdf"
	if IsProtected("document.pdf") {
		t.Error("expected document.pdf NOT to be protected")
	}
	// "photo.jpg"
	if IsProtected("photo.jpg") {
		t.Error("expected photo.jpg NOT to be protected")
	}
}

func TestIsProtected_EmptyString(t *testing.T) {
	if IsProtected("") {
		t.Error("expected empty string NOT to be protected")
	}
}

func TestIsProtected_PartialSubstring(t *testing.T) {
	// "resume" as part of longer word should match
	if !IsProtected("useresume.pdf") {
		t.Error("expected useresume.pdf to be protected (resume is substring)")
	}

	// "cv" as part of longer word should match only if "cv" is a substring
	if !IsProtected("acv.pdf") {
		t.Error("expected acv.pdf to be protected (cv is substring)")
	}

	// "invoice" partial match
	if !IsProtected("myinvoice.pdf") {
		t.Error("expected myinvoice.pdf to be protected")
	}
}
