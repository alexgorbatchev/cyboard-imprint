//go:build darwin

package device

import "testing"

func TestListDisplays(t *testing.T) {
	displays, err := ListDisplays()
	if err != nil {
		t.Fatalf("ListDisplays error: %v", err)
	}
	if len(displays) == 0 {
		t.Logf("no displays returned (may happen in headless CI)")
		return
	}
	for i, d := range displays {
		t.Logf("Display %d: ID=%d Main=%v Bounds=(%.0f, %.0f, %.0f x %.0f)",
			i, d.ID, d.IsMain, d.Bounds.X, d.Bounds.Y, d.Bounds.Width, d.Bounds.Height)
	}
}

func TestListPointingDevices(t *testing.T) {
	devices, err := ListPointingDevices()
	if err != nil {
		t.Fatalf("ListPointingDevices error: %v", err)
	}
	if len(devices) == 0 {
		t.Logf("no pointing devices found")
		return
	}
	for _, dev := range devices {
		t.Logf("Device: %s [%s] VID=0x%04x PID=0x%04x Version=%s Serial=%s",
			dev.Name, dev.Manufacturer, dev.VendorID, dev.ProductID, FormatBCDVersion(dev.VersionNumber), dev.SerialNumber)
	}
}
