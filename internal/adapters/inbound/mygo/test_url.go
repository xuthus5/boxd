package mygo

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/xuthus5/boxd/internal/testurl"
)

const nodeTestControlHeight float32 = 34

type testURLSelector struct {
	urlValue      *string
	customValue   *string
	customMode    *bool
	choice        *ui.Signal[string]
	customModeSig *ui.Signal[bool]
	currentURL    *ui.Signal[string]
}

func newTestURLSelector(urlValue, customValue *string, customMode *bool) *testURLSelector {
	return &testURLSelector{
		urlValue:      urlValue,
		customValue:   customValue,
		customMode:    customMode,
		choice:        ui.NewSignal(testurl.Choice(*urlValue, *customMode)),
		customModeSig: ui.NewSignal(*customMode),
		currentURL:    ui.NewSignal(strings.TrimSpace(*urlValue)),
	}
}

func (picker *testURLSelector) selectElement(label string) *ui.Element {
	options := append(testurl.OptionIDs(), testurl.CustomOption)
	selectEl := ui.SelectNamed(picker.choice, options, testurl.OptionLabel)
	selectEl.Label(label)
	selectEl.Tooltip(picker.hint)
	selectEl.OnChange(func() {
		choice := picker.choice.Peek()
		if choice == testurl.CustomOption {
			*picker.customMode = true
			picker.customModeSig.Set(true)
			*picker.urlValue = *picker.customValue
			picker.currentURL.Set(strings.TrimSpace(*picker.customValue))
			return
		}
		preset, ok := testurl.ByID(choice)
		if !ok {
			return
		}
		*picker.customMode = false
		picker.customModeSig.Set(false)
		*picker.urlValue = preset.URL
		picker.currentURL.Set(preset.URL)
	})
	return &selectEl
}

func (picker *testURLSelector) customInput(label string) *ui.TextInputElement {
	inputSig := ui.NewSignal(*picker.customValue)
	input := ui.TextInput(inputSig)
	input.Placeholder("https://example.com/generate_204").Label(label)
	input.OnChange(func() {
		raw := inputSig.Peek()
		*picker.customValue = raw
		trimmed := strings.TrimSpace(raw)
		*picker.urlValue = trimmed
		picker.currentURL.Set(trimmed)
	})
	return input
}

func (picker *testURLSelector) hint() string {
	return "当前地址：" + testurl.Effective(picker.currentURL.Get())
}

// testURLPicker renders a preset dropdown with a custom URL input and the
// selected URL hint below it for dialog forms.
func (c *Controller) testURLPicker(urlValue, customValue *string, customMode *bool, label, customLabel string) {
	p := c.colors()
	picker := newTestURLSelector(urlValue, customValue, customMode)
	selectEl := picker.selectElement(label)
	selectEl.Style(s.Width(s.Fill))
	ui.Show(picker.customModeSig.Get, func() {
		input := picker.customInput(customLabel)
		input.Style(s.Width(s.Fill))
	}, func() {
		ui.Text(picker.hint).Style(s.FontSize(10.5), s.TextColor(p.TextFaint), s.SingleLine(true)).Tooltip(picker.hint)
	})
}

// testURLPickerInline keeps the preset dropdown, custom URL input, and node
// test controls on one fixed-height line. The exact URL remains available as
// a tooltip instead of adding a hint line under the dropdown.
func (c *Controller) testURLPickerInline(urlValue, customValue *string, customMode *bool, label, customLabel string) {
	picker := newTestURLSelector(urlValue, customValue, customMode)
	ui.Row().Style(s.Width(s.Fill), s.Height(nodeTestControlHeight), s.Gap(8), s.Align(s.Center)).Children(func() {
		selectEl := picker.selectElement(label)
		selectEl.Style(
			s.Height(nodeTestControlHeight),
			s.Width(func() s.Length {
				if picker.customModeSig.Get() {
					return s.Px(190)
				}
				return s.Fill
			}),
		)
		ui.Show(picker.customModeSig.Get, func() {
			input := picker.customInput(customLabel)
			input.Style(s.Grow(1), s.MinWidth(140), s.Height(nodeTestControlHeight))
		})
	})
}
