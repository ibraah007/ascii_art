package render

import (
	"bytes"
	"os"
	"testing"
)

func TestRenderChars_BasicFunctionality(t *testing.T) {
	// Create mock letters (ASCII 32-126, 95 characters)
	letters := make([][]string, 95)
	for i := range letters {
		letters[i] = make([]string, 8)
		for j := range letters[i] {
			// Create a simple pattern: character code repeated
			letters[i][j] = string(rune(i + 32))
		}
	}

	// Capture stdout
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	RenderChars("ABC", letters)

	// Restore stdout
	w.Close()
	os.Stdout = old

	// Read captured output
	var buf bytes.Buffer
	buf.ReadFrom(r)
	output := buf.String()

	// Should have 8 lines (0-7)
	lines := countLines(output)
	if lines != 8 {
		t.Errorf("Expected 8 lines, got %d", lines)
	}

	// Each line should contain "ABC" (since our mock returns the character itself)
	expectedPerLine := "ABC"
	lineCount := 0
	start := 0
	for i, c := range output {
		if c == '\n' {
			line := output[start:i]
			if line != expectedPerLine {
				t.Errorf("Line %d: expected '%s', got '%s'", lineCount, expectedPerLine, line)
			}
			start = i + 1
			lineCount++
			if lineCount >= 8 {
				break
			}
		}
	}
}

func TestRenderChars_EmptyString(t *testing.T) {
	letters := make([][]string, 95)
	for i := range letters {
		letters[i] = []string{"", "", "", "", "", "", "", ""}
	}

	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	RenderChars("", letters)

	w.Close()
	os.Stdout = old

	var buf bytes.Buffer
	buf.ReadFrom(r)
	output := buf.String()

	// Empty string should still produce 8 newlines
	lines := countLines(output)
	if lines != 8 {
		t.Errorf("Empty string should produce 8 lines, got %d", lines)
	}

	// Each line should be empty
	lineCount := 0
	start := 0
	for i, c := range output {
		if c == '\n' {
			line := output[start:i]
			if line != "" {
				t.Errorf("Line %d should be empty, got '%s'", lineCount, line)
			}
			start = i + 1
			lineCount++
			if lineCount >= 8 {
				break
			}
		}
	}
}

func TestRenderChars_SpaceCharacter(t *testing.T) {
	letters := make([][]string, 95)
	for i := range letters {
		letters[i] = make([]string, 8)
		for j := range letters[i] {
			if i == 0 { // Space is at index 0 (ASCII 32 - 32 = 0)
				letters[i][j] = "_" // Visual representation of space
			} else {
				letters[i][j] = string(rune(i + 32))
			}
		}
	}

	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	RenderChars(" A", letters) // Space followed by 'A'

	w.Close()
	os.Stdout = old

	var buf bytes.Buffer
	buf.ReadFrom(r)
	output := buf.String()

	// Should have 8 lines
	lines := countLines(output)
	if lines != 8 {
		t.Errorf("Expected 8 lines, got %d", lines)
	}

	// Each line should start with "_" (space) followed by "A"
	expectedPerLine := "_A"
	lineCount := 0
	start := 0
	for i, c := range output {
		if c == '\n' {
			line := output[start:i]
			if line != expectedPerLine {
				t.Errorf("Line %d: expected '%s', got '%s'", lineCount, expectedPerLine, line)
			}
			start = i + 1
			lineCount++
			if lineCount >= 8 {
				break
			}
		}
	}
}

func TestRenderChars_MultipleCharacters(t *testing.T) {
	letters := make([][]string, 95)
	for i := range letters {
		letters[i] = make([]string, 8)
		for j := range letters[i] {
			// Different pattern for each row
			letters[i][j] = string(rune((i+j)%26 + 65)) // A-Z pattern
		}
	}

	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	RenderChars("HELLO", letters)

	w.Close()
	os.Stdout = old

	var buf bytes.Buffer
	buf.ReadFrom(r)
	output := buf.String()

	// Verify we have 8 lines
	lines := countLines(output)
	if lines != 8 {
		t.Errorf("Expected 8 lines, got %d", lines)
	}

	// Each line should have exactly 5 characters (for "HELLO")
	lineCount := 0
	start := 0
	for i, c := range output {
		if c == '\n' {
			line := output[start:i]
			if len(line) != 5 {
				t.Errorf("Line %d should have 5 characters, got %d: '%s'", 
					lineCount, len(line), line)
			}
			start = i + 1
			lineCount++
			if lineCount >= 8 {
				break
			}
		}
	}
}

// Helper function to count lines
func countLines(s string) int {
	count := 0
	for _, c := range s {
		if c == '\n' {
			count++
		}
	}
	return count
}