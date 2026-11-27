package control

import (
	"context"
	"time"
)

// TerminalFamily identifies the address family exposed by a terminal proxy endpoint.
type TerminalFamily string

const (
	TerminalFamilyIPv4 TerminalFamily = "ipv4"
	TerminalFamilyIPv6 TerminalFamily = "ipv6"
)

// TerminalSource describes the Mixed inbound selected for terminal commands.
type TerminalSource struct {
	ID     string        `json:"id"`
	Name   string        `json:"name"`
	Listen ListenAddress `json:"listen"`
}

// TerminalCommand is a copy-ready shell snippet for one terminal environment.
type TerminalCommand struct {
	ID      string `json:"id"`
	Label   string `json:"label"`
	Command string `json:"command"`
}

// TerminalEndpoint is one resolved proxy address and its shell commands.
type TerminalEndpoint struct {
	Family    TerminalFamily    `json:"family"`
	Host      string            `json:"host"`
	Port      uint16            `json:"port"`
	URL       string            `json:"url"`
	Available bool              `json:"available"`
	Reason    string            `json:"reason,omitempty"`
	Commands  []TerminalCommand `json:"commands,omitempty"`
}

// TerminalAccess is the client-facing result for the terminal page.
type TerminalAccess struct {
	Configured     bool               `json:"configured"`
	Source         *TerminalSource    `json:"source,omitempty"`
	Endpoints      []TerminalEndpoint `json:"endpoints"`
	CheckedAt      time.Time          `json:"checked_at"`
	CacheExpiresAt time.Time          `json:"cache_expires_at,omitempty"`
	Error          string             `json:"error,omitempty"`
}

// TerminalAPI resolves a managed Mixed inbound into shell proxy commands.
type TerminalAPI interface {
	Access(ctx context.Context, refresh bool) (TerminalAccess, error)
}
