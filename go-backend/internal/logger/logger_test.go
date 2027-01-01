// Copyright The gittuf Authors
// SPDX-License-Identifier: Apache-2.0

package logger

import "testing"

func TestInitializeAndSync(t *testing.T) {
	origSugar := Sugar
	t.Cleanup(func() {
		Sugar = origSugar
	})

	Sugar = nil
	Sync()

	Initialize()
	if Sugar == nil {
		t.Fatal("Initialize() left Sugar nil")
	}
	Sugar.Infof("logger smoke test")
	Sync()
}
