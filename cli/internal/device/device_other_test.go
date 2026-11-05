//go:build !darwin

package device

import "testing"

func TestDeviceOperationsRequireMacOS(t *testing.T) {
	if devices, err := ListPointingDevices(); err == nil || devices != nil {
		t.Fatalf("ListPointingDevices = %v, %v; want unsupported error", devices, err)
	}
	if device, err := InspectDevice("Imprint"); err == nil || device != nil {
		t.Fatalf("InspectDevice = %v, %v; want unsupported error", device, err)
	}
	if displays, err := ListDisplays(); err == nil || displays != nil {
		t.Fatalf("ListDisplays = %v, %v; want unsupported error", displays, err)
	}
}
