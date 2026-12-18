package main

import "os"

// applyRenderingPreference configures MyGo's renderer before App.Run initializes
// the native backend. An explicit MYGO_GPU value always wins so operators can
// override the persisted desktop preference when troubleshooting.
func applyRenderingPreference(gpuAcceleration bool) {
	if _, explicit := os.LookupEnv("MYGO_GPU"); explicit {
		return
	}
	if !gpuAcceleration {
		_ = os.Setenv("MYGO_GPU", "0")
	}
}
