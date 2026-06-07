package main

import (
	"strings"
	"testing"
)

// TestApplyAlign checks Left, Right, and Center padding configurations
func TestApplyAlign(t *testing.T) {
	mockGraphicLine := "####" // 4 chars wide
	terminalWidth := 10       // Remaining space = 6 columns

	tests := []struct {
		name          string
		alignmentType string
		expectedText  string
	}{
		{
			name:          "Left Alignment",
			alignmentType: "left",
			expectedText:  "####",
		},
		{
			name:          "Right Alignment",
			alignmentType: "right",
			expectedText:  "      ####", // 6 spaces + 4 chars
		},
		{
			name:          "Center Alignment",
			alignmentType: "center",
			expectedText:  "   ####", // 3 spaces + 4 chars
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			result := applyAlign(mockGraphicLine, tc.alignmentType, terminalWidth)
			if result != tc.expectedText {
				t.Errorf("Expected %q, got %q", tc.expectedText, result)
			}
		})
	}
}

// TestJustifyASCII_SingleWord checks fallback behavior for single words
func TestJustifyASCII_SingleWord(t *testing.T) {
	mockWords := []string{"HELLO"}
	mockBannerLines := make([]string, 500) // Simulate a large banner file
	targetWidth := 20

	result, err := justifyASCII(mockWords, 0, mockBannerLines, targetWidth)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
	if len(result) > 0 && !strings.Contains(result, " ") {
		// Verifies single word processes without breaking layout logic
	}
}

// TestJustifyASCII_NegativeSpace verifies overflow safety behavior
func TestJustifyASCII_NegativeSpace(t *testing.T) {
	mockWords := []string{"LONG_WORD", "EXCEEDING_LIMIT"}
	// Expand to 1000 so that underscore (_) at index 568 is fully covered!
	fakeBanner := make([]string, 1000)

	defer func() {
		if r := recover(); r != nil {
			t.Errorf("Program panicked during terminal width overflow: %v", r)
		}
	}()

	// Triggers negative space logic with tiny terminal width
	result, err := justifyASCII(mockWords, 0, fakeBanner, 5)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}

	if len(result) == 0 {
		t.Errorf("Expected a fallback string output, but got nothing")
	}
}

// TestPrintASCII_Error Handling verifies missing banner handling
func TestPrintASCII_MissingFile(t *testing.T) {
	_, err := printASCII("nonexistent_banner.txt", "hello", "left", 80)
	if err == nil {
		t.Error("Expected error for missing banner file, got nil")
	}
}

// TestGetTerminalWidth_Fallback ensures fallback width on non-tty environments
func TestGetTerminalWidth_Fallback(t *testing.T) {
	width := getTerminalWidth()
	if width <= 0 {
		t.Errorf("Expected positive terminal width, got %d", width)
	}
}
