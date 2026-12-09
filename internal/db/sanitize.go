package db

import "strings"

// SanitizeText strips C0/C1 control characters (except newline and tab)
// so imported entry text cannot inject terminal escape sequences
// (OSC 52 clipboard writes, OSC 8 links, CSI) when rendered.
func SanitizeText(s string) string {
	return strings.Map(func(r rune) rune {
		if r == '\n' || r == '\t' {
			return r
		}
		if r < 0x20 || (r >= 0x7f && r <= 0x9f) {
			return -1
		}
		return r
	}, s)
}

func sanitizeEntry(e *Entry) {
	e.Category = SanitizeText(e.Category)
	e.CategoryTitle = SanitizeText(e.CategoryTitle)
	e.Command = SanitizeText(e.Command)
	e.Title = SanitizeText(e.Title)
	e.Description = SanitizeText(e.Description)
	e.Tags = SanitizeText(e.Tags)
	e.Example = SanitizeText(e.Example)
}
