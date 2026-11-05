package device

import (
	"testing"
)

func TestGetUsageName(t *testing.T) {
	tests := []struct {
		page     uint32
		usage    uint32
		expected string
	}{
		{page: 0x1, usage: 0x1, expected: "Pointer"},
		{page: 0x1, usage: 0x2, expected: "Mouse"},
		{page: 0x1, usage: 0x30, expected: "X (Pointer X-axis Delta)"},
		{page: 0x1, usage: 0x31, expected: "Y (Pointer Y-axis Delta)"},
		{page: 0x1, usage: 0x32, expected: "Z"},
		{page: 0x1, usage: 0x38, expected: "Wheel (Vertical Scroll)"},
		{page: 0x1, usage: 0x99, expected: ""},
		{page: 0x9, usage: 1, expected: "Button 1"},
		{page: 0xc, usage: 0x238, expected: "AC Pan (Horizontal Scroll)"},
		{page: 0xc, usage: 0x99, expected: ""},
		{page: 0x99, usage: 0x99, expected: ""},
	}

	for _, tt := range tests {
		got := getUsageName(tt.page, tt.usage)
		if got != tt.expected {
			t.Errorf("getUsageName(0x%x, 0x%x) = %q, want %q", tt.page, tt.usage, got, tt.expected)
		}
	}
}

func TestFormatBCDVersion(t *testing.T) {
	tests := []struct {
		bcd  uint32
		want string
	}{
		{bcd: 0x0022, want: "0.2.2"},
		{bcd: 0x0021, want: "0.2.1"},
		{bcd: 0x0100, want: "1.0.0"},
		{bcd: 0x1234, want: "12.3.4"},
		{bcd: 0, want: "unknown"},
	}
	for _, tt := range tests {
		if got := FormatBCDVersion(tt.bcd); got != tt.want {
			t.Errorf("FormatBCDVersion(0x%04x) = %q, want %q", tt.bcd, got, tt.want)
		}
	}
}
