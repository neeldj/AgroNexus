package bootstrap

import (
	"testing"
)

func TestCRLFToLF(t *testing.T) {
	input := []byte("line1\r\nline2\r\nline3")
	normalized, err := NormalizeSQL(input)
	if err != nil {
		t.Fatalf("NormalizeSQL failed: %v", err)
	}
	expected := "line1\nline2\nline3"
	if string(normalized) != expected {
		t.Errorf("CRLF normalization: got %q, want %q", string(normalized), expected)
	}
}

func TestStandaloneCRToLF(t *testing.T) {
	input := []byte("line1\rline2\rline3")
	normalized, err := NormalizeSQL(input)
	if err != nil {
		t.Fatalf("NormalizeSQL failed: %v", err)
	}
	expected := "line1\nline2\nline3"
	if string(normalized) != expected {
		t.Errorf("Standalone CR normalization: got %q, want %q", string(normalized), expected)
	}
}

func TestMixedLineEndings(t *testing.T) {
	input := []byte("line1\r\nline2\rline3\nline4\r\n")
	normalized, err := NormalizeSQL(input)
	if err != nil {
		t.Fatalf("NormalizeSQL failed: %v", err)
	}
	expected := "line1\nline2\nline3\nline4"
	if string(normalized) != expected {
		t.Errorf("Mixed line endings: got %q, want %q", string(normalized), expected)
	}
}

func TestTrimUnicodeWhitespace(t *testing.T) {
	input := []byte("  \t\n  SELECT * FROM users;  \n  ")
	normalized, err := NormalizeSQL(input)
	if err != nil {
		t.Fatalf("NormalizeSQL failed: %v", err)
	}
	expected := "SELECT * FROM users;"
	if string(normalized) != expected {
		t.Errorf("Trim whitespace: got %q, want %q", string(normalized), expected)
	}
}

func TestInvalidUTF8(t *testing.T) {
	input := []byte{0xFF, 0xFE, 0x00, 0x01}
	_, err := NormalizeSQL(input)
	if err == nil {
		t.Error("Expected error for invalid UTF-8, got nil")
	}
}

func TestChecksumDeterminism(t *testing.T) {
	input := []byte("CREATE TABLE test (id INTEGER);")
	c1, err := ChecksumSQL(input)
	if err != nil {
		t.Fatalf("First ChecksumSQL failed: %v", err)
	}
	c2, err := ChecksumSQL(input)
	if err != nil {
		t.Fatalf("Second ChecksumSQL failed: %v", err)
	}
	if c1 != c2 {
		t.Errorf("Checksum not deterministic: %s vs %s", c1, c2)
	}
}

func TestChecksumDifferent(t *testing.T) {
	input1 := []byte("CREATE TABLE test (id INTEGER);")
	input2 := []byte("CREATE TABLE test (name TEXT);")
	c1, _ := ChecksumSQL(input1)
	c2, _ := ChecksumSQL(input2)
	if c1 == c2 {
		t.Error("Different SQL should produce different checksums")
	}
}

func TestCRLFvsLFChecksum(t *testing.T) {
	crlf := []byte("SELECT 1;\r\nSELECT 2;\r\n")
	lf := []byte("SELECT 1;\nSELECT 2;\n")
	c1, _ := ChecksumSQL(crlf)
	c2, _ := ChecksumSQL(lf)
	if c1 != c2 {
		t.Errorf("CRLF and LF should produce same checksum: %s vs %s", c1, c2)
	}
}

func TestRawPackageLockHash(t *testing.T) {
	input := []byte("{\n  \"name\": \"test\",\n  \"version\": \"1.0.0\"\n}")
	hash := ChecksumRaw(input)
	if len(hash) != 64 {
		t.Errorf("SHA256 hex should be 64 chars, got %d", len(hash))
	}
	for _, c := range hash {
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')) {
			t.Errorf("Hash contains non-hex char: %c", c)
		}
	}
}

func TestRawHashDeterminism(t *testing.T) {
	input := []byte("some content")
	h1 := ChecksumRaw(input)
	h2 := ChecksumRaw(input)
	if h1 != h2 {
		t.Errorf("Raw hash not deterministic: %s vs %s", h1, h2)
	}
}

func TestNoNormalizeInternalSpaces(t *testing.T) {
	input := []byte("SELECT  *  FROM  users  WHERE  id  =  1;")
	normalized, err := NormalizeSQL(input)
	if err != nil {
		t.Fatalf("NormalizeSQL failed: %v", err)
	}
	expected := "SELECT  *  FROM  users  WHERE  id  =  1;"
	if string(normalized) != expected {
		t.Errorf("Internal spaces changed: got %q, want %q", string(normalized), expected)
	}
}

func TestNoNormalizeSQLComments(t *testing.T) {
	input := []byte("-- This is a comment\nSELECT 1;")
	normalized, err := NormalizeSQL(input)
	if err != nil {
		t.Fatalf("NormalizeSQL failed: %v", err)
	}
	expected := "-- This is a comment\nSELECT 1;"
	if string(normalized) != expected {
		t.Errorf("Comments changed: got %q, want %q", string(normalized), expected)
	}
}
