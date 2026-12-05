package kernel

import (
	"errors"
	"testing"
)

func TestErrorIncludesUnderlyingCause(t *testing.T) {
	cause := errors.New("listen tcp 0.0.0.0:1080: bind: address already in use")
	err := WrapError(ErrCodeInternal, "driver.singbox.start", "start sing-box instance", cause)
	want := "start sing-box instance: listen tcp 0.0.0.0:1080: bind: address already in use"
	if got := err.Error(); got != want {
		t.Fatalf("Error() = %q, want %q", got, want)
	}
	if !errors.Is(err, cause) {
		t.Fatal("wrapped kernel error does not preserve its cause")
	}
}

func TestErrorMessageFallbacks(t *testing.T) {
	if got := NewError(ErrCodeConflict, "config.apply", "").Error(); got != string(ErrCodeConflict) {
		t.Fatalf("empty error = %q, want code", got)
	}
	cause := errors.New("permission denied")
	if got := WrapError(ErrCodeInternal, "kernel.start", "", cause).Error(); got != cause.Error() {
		t.Fatalf("message-less wrapped error = %q, want cause", got)
	}
	if got := NewError(ErrCodeConflict, "config.apply", "revision conflict").Error(); got != "revision conflict" {
		t.Fatalf("plain error = %q", got)
	}
}

func TestValidationErrorIncludesFirstDiagnostic(t *testing.T) {
	err := NewValidationError([]Diagnostic{
		{Message: `rule set "geoip-cn-loyalsoldier" is disabled`, Hint: "enable the rule set or remove it from the route rule"},
		{Message: "another problem", Hint: "fix it"},
	})
	want := `configuration validation failed: rule set "geoip-cn-loyalsoldier" is disabled (and 1 more)`
	if got := err.Error(); got != want {
		t.Fatalf("Error() = %q, want %q", got, want)
	}
	if err.Hint != "enable the rule set or remove it from the route rule" {
		t.Fatalf("Hint = %q", err.Hint)
	}
}
