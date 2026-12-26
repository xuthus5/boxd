package mygo

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func textInput(value *string) *ui.TextInputElement {
	sig := ui.NewSignal(*value)
	el := ui.TextInput(sig)
	el.OnChange(func() { *value = sig.Peek() })
	return el
}

func textInputApply(value string, apply func(string)) *ui.TextInputElement {
	sig := ui.NewSignal(value)
	el := ui.TextInput(sig)
	el.OnChange(func() { apply(sig.Peek()) })
	return el
}

func textArea(value *string) *ui.TextAreaElement {
	sig := ui.NewSignal(*value)
	el := ui.TextArea(sig)
	el.OnChange(func() { *value = sig.Peek() })
	return el
}

func searchField(value *string) *ui.TextInputElement {
	sig := ui.NewSignal(*value)
	el := ui.SearchField(sig)
	el.OnChange(func() { *value = sig.Peek() })
	return el
}

func searchFieldApply(value string, apply func(string)) *ui.TextInputElement {
	sig := ui.NewSignal(value)
	el := ui.SearchField(sig)
	el.OnChange(func() { apply(sig.Peek()) })
	return el
}

// rowSource is the slice-based list this migrated UI still uses. The
// retained UI of MyGo 1.0 keys rows by item, so a row is identified by its
// index and shown again when the slice changes.
type rowSource[T any] struct {
	items  []T
	height float32
	label  func(int) string
	move   func([]int, int)
}

func rowsOf[T any](items []T) *rowSource[T] {
	return &rowSource[T]{items: items}
}

func (r *rowSource[T]) RowHeight(h float32) *rowSource[T] {
	r.height = h
	return r
}

func (r *rowSource[T]) Label(fn func(int) string) *rowSource[T] {
	r.label = fn
	return r
}

func (r *rowSource[T]) Reorder(fn func([]int, int)) *rowSource[T] {
	r.move = fn
	return r
}

type rowKey struct {
	index int
	tag   uint64
}

func rowList[T any](r *rowSource[T], fn func(int)) *ui.ListElement[rowKey, int] {
	keys := make([]rowKey, len(r.items))
	for i := range keys {
		keys[i] = rowKey{index: i, tag: uint64(i + 1)}
	}
	el := ui.List(keys, func(k rowKey) int { return k.index }, func(k rowKey, _ ui.ListRow) {
		fn(k.index)
	})
	if r.height > 0 {
		el.RowHeight(r.height)
	}
	if r.label != nil {
		el.RowLabel(func(k rowKey) string { return r.label(k.index) })
	}
	if r.move != nil {
		el.Reorder(r.move)
	}
	return el
}

type rowTableSource[T any] struct {
	items   []T
	columns []ui.TableColumn
}

func tableOf[T any](items []T, columns []ui.TableColumn) *rowTableSource[T] {
	return &rowTableSource[T]{items: items, columns: tableColumns(columns)}
}

// tableColumns avoids a MyGo 1.0-beta.6 layout regression: when several
// columns share the room left and the fixed columns leave too little of
// it, a large MinWidth on a later flexible column can collapse the first
// one to zero. Only the first flexible column keeps a wide minimum; the
// others may still share extra room but can shrink to the table minimum.
func tableColumns(columns []ui.TableColumn) []ui.TableColumn {
	cols := append([]ui.TableColumn(nil), columns...)
	firstFlex := true
	for i := range cols {
		if cols[i].Width > 0 || cols[i].Fixed {
			continue
		}
		if firstFlex {
			firstFlex = false
			continue
		}
		cols[i].MinWidth = min(cols[i].MinWidth, float32(60))
	}
	return cols
}

func rowTable[T any](t *rowTableSource[T], fn func(int, int)) *ui.TableElement[rowKey, int] {
	return rowTableWithBackground(t, nil, fn)
}

func stripedRowTable[T any](t *rowTableSource[T], background func(int) style.Color, fn func(int, int)) *ui.TableElement[rowKey, int] {
	return rowTableWithBackground(t, background, fn)
}

func rowTableWithBackground[T any](t *rowTableSource[T], background func(int) style.Color, fn func(int, int)) *ui.TableElement[rowKey, int] {
	keys := make([]rowKey, len(t.items))
	for i := range keys {
		keys[i] = rowKey{index: i, tag: uint64(i + 1)}
	}
	return ui.Table(keys, func(k rowKey) int { return k.index }, t.columns, func(k rowKey, col int) {
		if background != nil {
			ui.Box().Style(
				style.Position(style.Absolute),
				style.Left(0),
				style.Right(0),
				style.Top(0),
				style.Bottom(0),
				style.Background(background(k.index)),
			).IgnoreInput(true)
		}
		fn(k.index, col)
	})
}

func stringSignal(value *string) *ui.Signal[string] {
	sig := ui.NewSignal(*value)
	ui.Effect(func() { *value = sig.Get() })
	return sig
}

func boolSignal(value *bool) *ui.Signal[bool] {
	sig := ui.NewSignal(*value)
	ui.Effect(func() { *value = sig.Get() })
	return sig
}

func intSignal(value *int) *ui.Signal[int] {
	sig := ui.NewSignal(*value)
	ui.Effect(func() { *value = sig.Get() })
	return sig
}

func bindString(sig *ui.Signal[string], value *string) *ui.Signal[string] {
	if sig == nil {
		sig = ui.NewSignal(*value)
	}
	sig.Set(*value)
	ui.Effect(func() { *value = sig.Get() })
	return sig
}

func bindBool(sig *ui.Signal[bool], value *bool) *ui.Signal[bool] {
	if sig == nil {
		sig = ui.NewSignal(*value)
	}
	sig.Set(*value)
	ui.Effect(func() { *value = sig.Get() })
	return sig
}

func bindInt(sig *ui.Signal[int], value *int) *ui.Signal[int] {
	if sig == nil {
		sig = ui.NewSignal(*value)
	}
	sig.Set(*value)
	ui.Effect(func() { *value = sig.Get() })
	return sig
}

func chooseString(value *string, current string, options []string, apply func(string)) *ui.Element {
	sig := ui.NewSignal(current)
	el := ui.Select(sig, options)
	el.OnChange(func() {
		v := sig.Peek()
		*value = v
		if apply != nil {
			apply(v)
		}
	})
	return &el
}

func selectString(value *string, current string, options []string, label string, apply func(string)) *ui.Element {
	el := chooseString(value, current, options, apply)
	el.Label(label)
	return el
}

func switchBool(value *bool, label string, apply func(bool)) ui.Element {
	sig := ui.NewSignal(*value)
	el := ui.Switch(sig, label)
	el.OnChange(func() {
		v := sig.Peek()
		*value = v
		if apply != nil {
			apply(v)
		}
	})
	return el
}

func switchBoolCompact(value *bool, label string, apply func(bool)) ui.Element {
	sig := ui.NewSignal(*value)
	el := ui.Switch(sig, "")
	el.Label(label)
	el.OnChange(func() {
		v := sig.Peek()
		*value = v
		if apply != nil {
			apply(v)
		}
	})
	return el
}

func segmentedInt(value *int, labels []string, apply func(int)) *ui.ChoiceElement {
	sig := ui.NewSignal(*value)
	el := ui.Segmented(sig, labels...)
	el.OnChange(func() {
		v := sig.Peek()
		*value = v
		if apply != nil {
			apply(v)
		}
	})
	return el
}

func segmented(value *int, labels []string, label string, apply func(int)) *ui.ChoiceElement {
	el := segmentedInt(value, labels, apply)
	el.Label(label)
	return el
}

func styledBackground(el ui.Element, color style.Color) ui.Element {
	return el.Style(style.Background(color))
}
