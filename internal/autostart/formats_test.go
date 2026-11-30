package autostart

import (
	"encoding/xml"
	"errors"
	"io"
	"strings"
	"testing"
)

func TestLinuxDesktopEntryQuotesExecutable(t *testing.T) {
	entry := string(linuxDesktopEntry(`/opt/BOXD path/$bin"quoted\name%`))
	want := `Exec="/opt/BOXD path/\$bin\"quoted\\name%%"`
	if !strings.Contains(entry, want) {
		t.Fatalf("desktop entry = %q, want Exec line %q", entry, want)
	}
	if !strings.Contains(entry, "Terminal=false\n") {
		t.Fatalf("desktop entry = %q, want Terminal=false", entry)
	}
}

func TestDarwinLaunchAgentEscapesExecutable(t *testing.T) {
	agent := string(darwinLaunchAgent(`/Applications/BOXD & Co/boxd<desktop>.app`))
	if !strings.Contains(agent, "/Applications/BOXD &amp; Co/boxd&lt;desktop&gt;.app") {
		t.Fatalf("launch agent = %q, executable was not XML escaped", agent)
	}
	if !strings.Contains(agent, "<key>Label</key>\n  <string>"+launchAgentLabel+"</string>") {
		t.Fatalf("launch agent = %q, label missing", agent)
	}
	decoder := xml.NewDecoder(strings.NewReader(agent))
	for {
		if _, err := decoder.Token(); err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			t.Fatalf("launch agent is not valid XML: %v", err)
		}
	}
}
