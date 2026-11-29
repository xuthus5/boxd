package mygo

import "strings"

const (
	CloseBehaviorMinimize = "minimize"
	CloseBehaviorExit     = "exit"
)

// NormalizeCloseBehavior accepts persisted or callback values and falls back
// to the least destructive behavior for missing or unknown configuration.
func NormalizeCloseBehavior(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case CloseBehaviorExit:
		return CloseBehaviorExit
	default:
		return CloseBehaviorMinimize
	}
}

func closeBehaviorLabel(value string) string {
	if NormalizeCloseBehavior(value) == CloseBehaviorExit {
		return "退出应用"
	}
	return "最小化到托盘"
}

func closeShouldHide(quitting bool, behavior string) bool {
	return !quitting && NormalizeCloseBehavior(behavior) != CloseBehaviorExit
}
