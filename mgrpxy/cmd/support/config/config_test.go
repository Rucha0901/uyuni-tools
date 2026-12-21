// SPDX-FileCopyrightText: 2024 SUSE LLC
//
// SPDX-License-Identifier: Apache-2.0

package config

import (
	"testing"

	"github.com/spf13/cobra"
	"github.com/uyuni-project/uyuni-tools/shared/podman"
	"github.com/uyuni-project/uyuni-tools/shared/testutils"
	"github.com/uyuni-project/uyuni-tools/shared/types"
)

func TestParamsParsing(t *testing.T) {
	args := []string{
		"--output", "path/to/output.tar.gz",
		"--backend", "kubectl",
	}

	// Test function asserting that the args are properly parsed
	tester := func(_ *types.GlobalFlags, flags *configFlags,
		_ *cobra.Command, _ []string,
	) error {
		testutils.AssertEquals(t, "Error parsing --output", "path/to/output.tar.gz", flags.Output)
		testutils.AssertEquals(t, "Error parsing --backend", "kubectl", flags.Backend)
		return nil
	}

	globalFlags := types.GlobalFlags{}
	cmd := newCmd(&globalFlags, tester)

	testutils.AssertHasAllFlags(t, cmd, args)

	cmd.SetArgs(args)
	if err := cmd.Execute(); err != nil {
		t.Errorf("command failed with error: %s", err)
	}
}

func TestExtractNoProxy(t *testing.T) {
	oldSystemd := systemd
	defer func() { systemd = oldSystemd }()

	systemd = podman.NewSystemdWithDriver(&testutils.FakeSystemdDriver{})
	t.Setenv("PATH", t.TempDir())

	err := extract(&types.GlobalFlags{}, &configFlags{Output: t.TempDir()}, nil, nil)
	if err == nil {
		t.Fatal("expected error when no proxy is detected, got nil")
	}
	testutils.AssertEquals(t, "unexpected error message", "no installed proxy detected", err.Error())
}
