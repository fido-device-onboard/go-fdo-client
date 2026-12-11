// SPDX-FileCopyrightText: (C) 2026 Red Hat Inc.
// SPDX-License-Identifier: Apache 2.0

package cmd

import (
	"strings"
	"testing"

	"github.com/fido-device-onboard/go-fdo/protocol"
	"github.com/fido-device-onboard/go-fdo/tpm"
)

var testGUID = protocol.GUID{0xa8, 0xca, 0x03, 0xe8, 0xc1, 0x0d, 0x52, 0xb6, 0x33, 0x5b, 0xf5, 0x54, 0x9b, 0x3d, 0x2a, 0xaa}

const testGUIDHex = "a8ca03e8c10d52b6335bf5549b3d2aaa"

// guidField mimics the e2e scripts: grep GUID | awk '{print $2}'.
func guidField(t *testing.T, out string) string {
	t.Helper()
	var fields []string
	for _, line := range strings.Split(out, "\n") {
		if strings.Contains(line, "GUID") {
			fields = append(fields, strings.Fields(line)[1])
		}
	}
	if len(fields) != 1 {
		t.Fatalf("expected exactly one GUID line, got %d in:\n%s", len(fields), out)
	}
	return fields[0]
}

func TestFormatBlobCredGUID(t *testing.T) {
	var c fdoDeviceCredential
	c.DC.GUID = testGUID
	c.DC.DeviceInfo = "gotest"
	c.State = FDO_STATE_PRE_TO1
	out := formatBlobCred(c)
	if got := guidField(t, out); got != testGUIDHex {
		t.Errorf("GUID = %q, want %q", got, testGUIDHex)
	}
	if !strings.HasPrefix(out, "{DC:blobcred[") || !strings.HasSuffix(out, "] State:2}") {
		t.Errorf("unexpected layout:\n%s", out)
	}
}

func TestFormatTpmCredGUID(t *testing.T) {
	var c fdoTpmDeviceCredential
	c.DC.GUID = testGUID
	c.DC.DeviceKey = tpm.FdoDeviceKey
	c.State = FDO_STATE_IDLE
	out := formatTpmCred(c)
	if got := guidField(t, out); got != testGUIDHex {
		t.Errorf("GUID = %q, want %q", got, testGUIDHex)
	}
	if !strings.HasPrefix(out, "{DC:tpmcred[") || !strings.HasSuffix(out, "] State:3}") {
		t.Errorf("unexpected layout:\n%s", out)
	}
}
