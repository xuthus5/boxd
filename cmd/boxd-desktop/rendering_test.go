package main

import (
	"os"
	"testing"
)

func TestApplyRenderingPreference(t *testing.T) {
	tests := []struct {
		name         string
		env          string
		envSet       bool
		gpu          bool
		wantValue    string
		wantEnvValue bool
	}{
		{name: "disabled selects CPU renderer", gpu: false, wantValue: "0", wantEnvValue: true},
		{name: "enabled leaves MyGo default", gpu: true, wantEnvValue: false},
		{name: "explicit environment enables GPU", env: "1", envSet: true, gpu: false, wantValue: "1", wantEnvValue: true},
		{name: "explicit environment disables GPU", env: "0", envSet: true, gpu: true, wantValue: "0", wantEnvValue: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			previous, hadPrevious := os.LookupEnv("MYGO_GPU")
			t.Cleanup(func() {
				if hadPrevious {
					_ = os.Setenv("MYGO_GPU", previous)
				} else {
					_ = os.Unsetenv("MYGO_GPU")
				}
			})

			if test.envSet {
				_ = os.Setenv("MYGO_GPU", test.env)
			} else {
				_ = os.Unsetenv("MYGO_GPU")
			}
			applyRenderingPreference(test.gpu)

			value, set := os.LookupEnv("MYGO_GPU")
			if set != test.wantEnvValue || value != test.wantValue {
				t.Fatalf("MYGO_GPU = %q (set %v), want %q (set %v)", value, set, test.wantValue, test.wantEnvValue)
			}
		})
	}
}
