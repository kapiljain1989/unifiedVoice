package service

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/unifiedvoice/services/transcript/internal/domain"
)

func exportSRT(t *domain.Transcript) []byte {
	var b strings.Builder
	for i, seg := range t.Segments {
		b.WriteString(fmt.Sprintf("%d\n", i+1))
		b.WriteString(fmt.Sprintf("%s --> %s\n", formatSRTTime(seg.StartMs), formatSRTTime(seg.EndMs)))
		b.WriteString(strings.TrimSpace(seg.Text))
		b.WriteString("\n\n")
	}
	return []byte(b.String())
}

func exportVTT(t *domain.Transcript) []byte {
	var b strings.Builder
	b.WriteString("WEBVTT\n\n")
	for _, seg := range t.Segments {
		b.WriteString(fmt.Sprintf("%s --> %s\n", formatVTTTime(seg.StartMs), formatVTTTime(seg.EndMs)))
		b.WriteString(strings.TrimSpace(seg.Text))
		b.WriteString("\n\n")
	}
	return []byte(b.String())
}

func exportJSON(t *domain.Transcript) []byte {
	data, _ := json.MarshalIndent(t, "", "  ")
	return data
}

func formatSRTTime(ms int64) string {
	h := ms / 3600000
	ms %= 3600000
	m := ms / 60000
	ms %= 60000
	s := ms / 1000
	ms %= 1000
	return fmt.Sprintf("%02d:%02d:%02d,%03d", h, m, s, ms)
}

func formatVTTTime(ms int64) string {
	h := ms / 3600000
	ms %= 3600000
	m := ms / 60000
	ms %= 60000
	s := ms / 1000
	ms %= 1000
	return fmt.Sprintf("%02d:%02d:%02d.%03d", h, m, s, ms)
}
