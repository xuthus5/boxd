package mygo

import (
	"embed"

	"github.com/egoist/mygo/ui"
)

//go:embed assets/icon-64.png assets/icon-256.png
var iconAssets embed.FS

var (
	logoBitmap = mustBitmap("assets/icon-64.png")

	iconOverview = mustIconShapes(`
		<rect width="7" height="9" x="3" y="3" rx="1"/>
		<rect width="7" height="5" x="14" y="3" rx="1"/>
		<rect width="7" height="9" x="14" y="12" rx="1"/>
		<rect width="7" height="5" x="3" y="16" rx="1"/>`)
	iconSubscriptions = mustIconShapes(`
		<path d="M4 11a9 9 0 0 1 9 9"/>
		<path d="M4 4a16 16 0 0 1 16 16"/>
		<circle cx="5" cy="19" r="1"/>`)
	iconNodes = mustIconShapes(`
		<rect x="16" y="16" width="6" height="6" rx="1"/>
		<rect x="2" y="16" width="6" height="6" rx="1"/>
		<rect x="9" y="2" width="6" height="6" rx="1"/>
		<path d="M5 16v-3a1 1 0 0 1 1-1h12a1 1 0 0 1 1 1v3"/>
		<path d="M12 12V8"/>`)
	iconEgress = mustIconShapes(`
		<rect width="8" height="8" x="3" y="3" rx="2"/>
		<path d="M7 11v4a2 2 0 0 0 2 2h4"/>
		<rect width="8" height="8" x="13" y="13" rx="2"/>`)
	iconRoutes = mustIconShapes(`
		<path d="M9 5h8.5a1 1 0 0 1 0 7h-11a1 1 0 0 0 0 7H15"/>
		<circle cx="18" cy="19" r="3"/>
		<circle cx="6" cy="5" r="3"/>`)
	iconDNS = mustIconShapes(`
		<circle cx="12" cy="12" r="10"/>
		<path d="M12 2a14.5 14.5 0 0 0 0 20 14.5 14.5 0 0 0 0-20"/>
		<path d="M2 12h20"/>`)
	iconRuleSets = mustIconShapes(`
		<path d="M13 5h8"/>
		<path d="M13 12h8"/>
		<path d="M13 19h8"/>
		<path d="m3 17 2 2 4-4"/>
		<path d="m3 7 2 2 4-4"/>`)
	iconLogs = mustIconShapes(`
		<path d="M15 12h-5"/>
		<path d="M15 8h-5"/>
		<path d="M19 17V5a2 2 0 0 0-2-2H4"/>
		<path d="M8 21h12a2 2 0 0 0 2-2v-1a1 1 0 0 0-1-1H11a1 1 0 0 0-1 1v1a2 2 0 1 1-4 0V5a2 2 0 1 0-4 0v2a1 1 0 0 0 1 1h3"/>`)
	iconConnections = mustIcon("M22 12h-4l-3 9L9 3l-3 9H2")
	iconTerminal    = mustIconShapes(`
		<path d="m7 11 2-2-2-2"/>
		<path d="M11 13h4"/>
		<rect width="18" height="18" x="3" y="3" rx="2" ry="2"/>`)
	iconSettings = mustIconShapes(`
		<path d="M9.671 4.136a2.34 2.34 0 0 1 4.659 0 2.34 2.34 0 0 0 3.319 1.915 2.34 2.34 0 0 1 2.33 4.033 2.34 2.34 0 0 0 0 3.831 2.34 2.34 0 0 1-2.33 4.033 2.34 2.34 0 0 0-3.319 1.915 2.34 2.34 0 0 1-4.659 0 2.34 2.34 0 0 0-3.32-1.915 2.34 2.34 0 0 1-2.33-4.033 2.34 2.34 0 0 0 0-3.831A2.34 2.34 0 0 1 6.35 6.051a2.34 2.34 0 0 0 3.319-1.915"/>
		<circle cx="12" cy="12" r="3"/>`)
	iconAbout = mustIconShapes(`
		<circle cx="12" cy="12" r="10"/>
		<path d="M12 16v-4"/>
		<path d="M12 8h.01"/>`)
	iconSun         = mustIcon("M12 7a5 5 0 1 0 0 10 5 5 0 0 0 0-10ZM12 2v2M12 20v2M2 12h2M20 12h2M5 5l1.5 1.5M17.5 17.5 19 19M19 5l-1.5 1.5M6.5 17.5 5 19")
	iconMoon        = mustIcon("M19 15.5A8 8 0 0 1 8.5 5 7 7 0 1 0 19 15.5Z")
	iconRefresh     = mustIcon("M20 7v5h-5M4 17v-5h5M6.1 9A7 7 0 0 1 18.7 7M17.9 15A7 7 0 0 1 5.3 17")
	iconCopy        = mustIcon("M9 8V5h11v11h-3M4 9h11v11H4z")
	iconPlus        = mustIcon("M12 5v14M5 12h14")
	iconEdit        = mustIcon("M4 20h4L19 9l-4-4L4 16v4ZM13.5 6.5l4 4")
	iconTrash       = mustIcon("M4 7h16M9 7V4h6v3M6 7l1 14h10l1-14M10 11v6M14 11v6")
	iconPlay        = mustIcon("M8 5v14l11-7L8 5Z")
	iconStop        = mustIcon("M6 6h12v12H6z")
	iconClose       = mustIcon("M6 6l12 12M18 6 6 18")
	iconChevronUp   = mustIcon("M6 15l6-6 6 6")
	iconChevronDown = mustIcon("M6 9l6 6 6-6")
	iconCheck       = mustIcon("M5 12l5 5L19 7")
	iconAlert       = mustIcon("M12 8v5M12 17h.01M10.3 4.6 3.2 17a2 2 0 0 0 1.7 3h14.2a2 2 0 0 0 1.7-3L13.7 4.6a2 2 0 0 0-3.4 0Z")
	iconRepository  = mustIcon("M6 4h9l4 4v12H6zM15 4v4h4M9 12h6M9 16h6")
	iconArrowRight  = mustIcon("M5 12h14M14 7l5 5-5 5")
	iconGrip        = mustIcon("M9 5h.01M9 12h.01M9 19h.01M15 5h.01M15 12h.01M15 19h.01")
)

func mustBitmap(path string) *ui.Bitmap {
	body, err := iconAssets.ReadFile(path)
	if err != nil {
		panic(err)
	}
	bitmap, err := ui.DecodeBitmap(body)
	if err != nil {
		panic(err)
	}
	return bitmap
}

func mustIcon(path string) *ui.SVG {
	return mustIconShapes(`<path d="` + path + `"/>`)
}

func mustIconShapes(shapes string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round">` + shapes + `</svg>`))
}

func navIcon(id string) *ui.SVG {
	switch id {
	case pageOverview:
		return iconOverview
	case pageSubscriptions:
		return iconSubscriptions
	case pageNodes:
		return iconNodes
	case pageEgress:
		return iconEgress
	case pageRoutes:
		return iconRoutes
	case pageDNS:
		return iconDNS
	case pageRuleSets:
		return iconRuleSets
	case pageLogs:
		return iconLogs
	case pageConnections:
		return iconConnections
	case pageTerminal:
		return iconTerminal
	case pageSettings:
		return iconSettings
	case pageAbout:
		return iconAbout
	default:
		return iconAbout
	}
}
