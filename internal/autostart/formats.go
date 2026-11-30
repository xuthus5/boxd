package autostart

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"strings"
)

const launchAgentLabel = "com.xuthus5.boxd.desktop"

func linuxDesktopEntry(executable string) []byte {
	return []byte(fmt.Sprintf(`[Desktop Entry]
Type=Application
Name=BOXD
Comment=Start BOXD after login
Exec=%s
Terminal=false
X-GNOME-Autostart-enabled=true
`, quoteDesktopExec(executable)))
}

func quoteDesktopExec(value string) string {
	replacer := strings.NewReplacer(
		`\`, `\\`,
		`"`, `\"`,
		"`", "\\`",
		`$`, `\$`,
		`%`, `%%`,
	)
	return `"` + replacer.Replace(value) + `"`
}

func darwinLaunchAgent(executable string) []byte {
	var escaped bytes.Buffer
	_ = xml.EscapeText(&escaped, []byte(executable))
	return []byte(fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>Label</key>
  <string>%s</string>
  <key>ProgramArguments</key>
  <array>
    <string>%s</string>
  </array>
  <key>RunAtLoad</key>
  <true/>
  <key>KeepAlive</key>
  <false/>
  <key>ProcessType</key>
  <string>Interactive</string>
</dict>
</plist>
`, launchAgentLabel, escaped.String()))
}
