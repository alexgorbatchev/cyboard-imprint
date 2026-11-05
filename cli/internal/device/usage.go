package device

import "fmt"

func getUsageName(page, usage uint32) string {
	switch page {
	case 0x1: // Generic Desktop
		switch usage {
		case 0x1:
			return "Pointer"
		case 0x2:
			return "Mouse"
		case 0x30:
			return "X (Pointer X-axis Delta)"
		case 0x31:
			return "Y (Pointer Y-axis Delta)"
		case 0x32:
			return "Z"
		case 0x38:
			return "Wheel (Vertical Scroll)"
		}
	case 0x9: // Button
		return fmt.Sprintf("Button %d", usage)
	case 0xc: // Consumer
		switch usage {
		case 0x238:
			return "AC Pan (Horizontal Scroll)"
		}
	}
	return ""
}
