package tts

import (
	"strings"
	"unicode"
)

// DefaultMaxCharsPerChunk is the default maximum characters per TTS chunk.
// About 10-20 seconds of audio at normal speed.
const DefaultMaxCharsPerChunk = 300

// MinCharsPerChunk is the minimum characters per chunk to avoid tiny requests.
const MinCharsPerChunk = 50

// SplitTextForTTS splits text into chunks suitable for TTS synthesis.
// It tries to break at sentence boundaries (。！？.!?), then at commas (，,;；),
// then at spaces, preserving sentence integrity.
func SplitTextForTTS(text string, maxChars int) []string {
	if maxChars <= 0 {
		maxChars = DefaultMaxCharsPerChunk
	}
	if maxChars < MinCharsPerChunk {
		maxChars = MinCharsPerChunk
	}

	text = strings.TrimSpace(text)
	if text == "" {
		return nil
	}

	// If text fits in one chunk, return as-is.
	if len([]rune(text)) <= maxChars {
		return []string{text}
	}

	var chunks []string
	remaining := text

	for len(remaining) > 0 {
		if len([]rune(remaining)) <= maxChars {
			chunks = append(chunks, strings.TrimSpace(remaining))
			break
		}

		// Find the best split point within maxChars.
		cut := remaining[:maxChars]
		splitAt := findBestSplitPoint(cut)

		if splitAt <= 0 {
			// No good split point found, force split at maxChars.
			splitAt = maxChars
		}

		chunk := strings.TrimSpace(remaining[:splitAt])
		if chunk != "" {
			chunks = append(chunks, chunk)
		}
		remaining = strings.TrimSpace(remaining[splitAt:])
	}

	return chunks
}

// findBestSplitPoint finds the best position to split text within the given range.
// Priority: sentence endings > commas > spaces.
func findBestSplitPoint(text string) int {
	runes := []rune(text)
	n := len(runes)

	// Search backwards from the end for sentence endings.
	for i := n - 1; i >= n/2; i-- {
		if isSentenceEnding(runes[i]) {
			return i + 1
		}
	}

	// Search backwards for commas.
	for i := n - 1; i >= n/2; i-- {
		if isComma(runes[i]) {
			return i + 1
		}
	}

	// Search backwards for spaces.
	for i := n - 1; i >= n/2; i-- {
		if runes[i] == ' ' || runes[i] == '\n' {
			return i + 1
		}
	}

	// No good split point, return 0 to indicate force split.
	return 0
}

func isSentenceEnding(r rune) bool {
	switch r {
	case '。', '！', '？', '.', '!', '?', '…', '」', '』', ')', '）':
		return true
	}
	return false
}

func isComma(r rune) bool {
	switch r {
	case '，', ',', '；', ';', '、':
		return true
	}
	return false
}

// StripMarkdown removes common Markdown formatting that should not be spoken.
func StripMarkdown(text string) string {
	// Remove code blocks.
	for {
		start := strings.Index(text, "```")
		if start < 0 {
			break
		}
		end := strings.Index(text[start+3:], "```")
		if end < 0 {
			text = text[:start]
		} else {
			text = text[:start] + text[start+3+end+3:]
		}
	}

	// Remove inline code.
	text = strings.ReplaceAll(text, "`", "")

	// Remove bold/italic markers.
	text = strings.ReplaceAll(text, "**", "")
	text = strings.ReplaceAll(text, "__", "")
	text = strings.ReplaceAll(text, "*", "")
	text = strings.ReplaceAll(text, "_", "")

	// Remove link syntax but keep text: [text](url) -> text.
	for {
		start := strings.Index(text, "[")
		if start < 0 {
			break
		}
		end := strings.Index(text[start:], "](")
		if end < 0 {
			break
		}
		endURL := strings.Index(text[start+end+2:], ")")
		if endURL < 0 {
			break
		}
		linkText := text[start+1 : start+end]
		text = text[:start] + linkText + text[start+end+2+endURL+1:]
	}

	// Remove image syntax: ![alt](url) -> alt.
	for {
		start := strings.Index(text, "![")
		if start < 0 {
			break
		}
		end := strings.Index(text[start:], "](")
		if end < 0 {
			break
		}
		endURL := strings.Index(text[start+end+2:], ")")
		if endURL < 0 {
			break
		}
		altText := text[start+2 : start+end]
		text = text[:start] + altText + text[start+end+2+endURL+1:]
	}

	// Remove heading markers.
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		trimmed := strings.TrimLeft(line, "#")
		if len(trimmed) < len(line) {
			lines[i] = strings.TrimSpace(trimmed)
		}
	}
	text = strings.Join(lines, "\n")

	// Remove blockquote markers.
	lines = strings.Split(text, "\n")
	for i, line := range lines {
		if strings.HasPrefix(line, "> ") {
			lines[i] = line[2:]
		} else if strings.HasPrefix(line, ">") {
			lines[i] = line[1:]
		}
	}
	text = strings.Join(lines, "\n")

	// Remove horizontal rules.
	text = strings.ReplaceAll(text, "---", "")
	text = strings.ReplaceAll(text, "***", "")
	text = strings.ReplaceAll(text, "___", "")

	// Collapse multiple newlines.
	for strings.Contains(text, "\n\n\n") {
		text = strings.ReplaceAll(text, "\n\n\n", "\n\n")
	}

	return strings.TrimSpace(text)
}

// IsEmptyOrWhitespace reports whether text is empty or only whitespace.
func IsEmptyOrWhitespace(text string) bool {
	for _, r := range text {
		if !unicode.IsSpace(r) {
			return false
		}
	}
	return true
}
