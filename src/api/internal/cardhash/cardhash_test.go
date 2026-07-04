package cardhash

import "testing"

func TestGenerateNormalizesWhitespaceAndLineEndings(t *testing.T) {
	left, ok := Generate("  TEST-CARD-001\r\n")
	if !ok {
		t.Fatal("expected hash for non-empty card secret")
	}
	right, ok := Generate("\ufeffTEST-CARD-001\n")
	if !ok {
		t.Fatal("expected hash for non-empty card secret")
	}
	if left != right {
		t.Fatal("equivalent card secrets should generate the same hash")
	}
}

func TestGenerateKeepsCaseSensitiveSecretsDistinct(t *testing.T) {
	lower, ok := Generate("test-card-001")
	if !ok {
		t.Fatal("expected hash for non-empty card secret")
	}
	upper, ok := Generate("TEST-CARD-001")
	if !ok {
		t.Fatal("expected hash for non-empty card secret")
	}
	if lower == upper {
		t.Fatal("case-sensitive card secrets must not collapse to one hash")
	}
}

func TestGenerateRejectsBlankSecret(t *testing.T) {
	if _, ok := Generate(" \r\n\t "); ok {
		t.Fatal("blank card secret must not generate a hash")
	}
}
