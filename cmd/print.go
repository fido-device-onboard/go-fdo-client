// SPDX-FileCopyrightText: (C) 2025 Intel Corporation
// SPDX-License-Identifier: Apache 2.0

package cmd

import (
	"crypto"
	"fmt"
	"log/slog"
	"path/filepath"
	"strings"

	"github.com/fido-device-onboard/go-fdo-client/internal/tpm_utils"
	"github.com/fido-device-onboard/go-fdo/protocol"
	"github.com/spf13/cobra"
)

var printCmd = &cobra.Command{
	Use:   "print",
	Short: "Print device credentials",
	Long: `Print the contents of the device's credential store.

The device credentials are read from either a file (--blob) or a TPM device (--tpm)
and printed to standard output.`,
	Example: `  # Print credentials from a blob file:
  go-fdo-client print --blob cred.bin

  # Print credentials from a TPM:
  go-fdo-client print --tpm /dev/tpmrm0`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if rootConfig.Debug {
			level.Set(slog.LevelDebug)
		}
		if rootConfig.TPM != "" {
			var err error
			tpmc, err = tpm_utils.TpmOpen(rootConfig.TPM)
			if err != nil {
				return err
			}
			defer tpmc.Close()
			var tpmCred fdoTpmDeviceCredential
			if err = readTpmCred(&tpmCred); err != nil {
				return fmt.Errorf("failed to read credential from TPM: %w", err)
			}
			fmt.Println(formatTpmCred(tpmCred))
		} else {
			if !isValidPath(rootConfig.Blob) {
				return fmt.Errorf("invalid blob file path: %s", rootConfig.Blob)
			}
			var fileCred fdoDeviceCredential
			if err := readCredFile(&fileCred); err != nil {
				return fmt.Errorf("failed to read credential from file: %w", err)
			}
			fmt.Println(formatBlobCred(fileCred))
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(printCmd)
}

// formatBlobCred and formatTpmCred render the credential in the same layout
// as the String methods of blob.DeviceCredential and tpm.DeviceCredential,
// wrapped like "%+v" of the struct. They are kept here so the GUID line is
// always the plain hex GUID that scripts read back with
// "grep GUID | awk '{print $2}'", regardless of how go-fdo formats a GUID.
func formatBlobCred(c fdoDeviceCredential) string {
	dc := c.DC
	var key crypto.PrivateKey
	if dc.PrivateKey.IsValid() {
		key = dc.PrivateKey.Signer
	}
	var s strings.Builder
	fmt.Fprintf(&s, `{DC:blobcred[
  Active        %t
  Version       %d
  DeviceInfo   %q
  GUID          %s
  PublicKeyHash
    Algorithm   %s
    Value       %x
  HmacSecret    %x
  PrivateKey    %T
    %+v
  RvInfo
`, dc.Active, dc.Version, dc.DeviceInfo, formatGUID(dc.GUID), dc.PublicKeyHash.Algorithm, dc.PublicKeyHash.Value, dc.HmacSecret, key, key)
	writeRvInfo(&s, dc.RvInfo)
	fmt.Fprintf(&s, "] State:%d}", c.State)
	return s.String()
}

func formatTpmCred(c fdoTpmDeviceCredential) string {
	dc := c.DC
	var s strings.Builder
	fmt.Fprintf(&s, `{DC:tpmcred[
  Version          %d
  DeviceInfo      %q
  GUID             %s
  PublicKeyHash
    Algorithm      %s
    Value          %x
  DeviceKey        %d
  DeviceKeyHandle  %d
  RvInfo
`, dc.Version, dc.DeviceInfo, formatGUID(dc.GUID), dc.PublicKeyHash.Algorithm, dc.PublicKeyHash.Value, dc.DeviceKey, dc.DeviceKeyHandle)
	writeRvInfo(&s, dc.RvInfo)
	fmt.Fprintf(&s, "] State:%d}", c.State)
	return s.String()
}

// formatGUID hex-encodes the GUID bytes. Slicing keeps "%x" on the bytes even
// when protocol.GUID implements fmt.Stringer.
func formatGUID(guid protocol.GUID) string {
	return fmt.Sprintf("%x", guid[:])
}

func writeRvInfo(s *strings.Builder, rvInfo [][]protocol.RvInstruction) {
	for _, directive := range rvInfo {
		s.WriteString("    >\n")
		for _, instruction := range directive {
			fmt.Fprintf(s, "      %d = %x\n", instruction.Variable, instruction.Value)
		}
	}
}

func isValidPath(p string) bool {
	if p == "" {
		return false
	}
	absPath, err := filepath.Abs(p)
	return err == nil && absPath != ""
}
