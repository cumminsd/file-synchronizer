package ui

import (
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"synchronizer/internal/controller"
)

type FilterBuilder struct {
	container *fyne.Container
	rows      []*filterRow
	listCont  *fyne.Container
}

type filterRow struct {
	mode    *widget.Select
	kind    *widget.Select
	pattern *widget.Entry
	ui      fyne.CanvasObject
}

func newFilterBuilder(existing []controller.FilterRuleDTO) *FilterBuilder {
	fb := &FilterBuilder{
		listCont: container.NewVBox(),
	}
	
	for _, f := range existing {
		fb.addFilterRow(f)
	}

	addBtn := widget.NewButtonWithIcon("Add Filter", theme.ContentAddIcon(), func() {
		fb.addFilterRow(controller.FilterRuleDTO{Mode: "exclude", Kind: "glob", Pattern: ""})
	})
	
	scroll := container.NewVScroll(fb.listCont)
	scroll.SetMinSize(fyne.NewSize(400, 150))
	
	fb.container = container.NewBorder(nil, addBtn, nil, nil, scroll)
	return fb
}

func (fb *FilterBuilder) addFilterRow(f controller.FilterRuleDTO) {
	modeRev := map[string]string{
		"exclude": "Exclude", "include": "Include",
	}
	
	mode := widget.NewSelect([]string{"Exclude", "Include"}, nil)
	if f.Mode == "" { f.Mode = "exclude" }
	mode.SetSelected(modeRev[f.Mode])
	
	kindRev := map[string]string{
		"dir_anywhere": "Folder", "glob": "File Pattern", "anchored_path": "Exact Path",
	}
	
	kind := widget.NewSelect([]string{"Folder", "File Pattern", "Exact Path"}, nil)
	if f.Kind == "" { f.Kind = "glob" }
	kind.SetSelected(kindRev[f.Kind])
	
	pattern := widget.NewEntry()
	pattern.SetText(f.Pattern)
	pattern.SetPlaceHolder("e.g. *.tmp")
	
	var row *filterRow
	
	delBtn := widget.NewButtonWithIcon("", theme.DeleteIcon(), func() {
		fb.removeRow(row)
	})
	
	rowUi := container.NewBorder(nil, nil, container.NewHBox(mode, kind), delBtn, pattern)
	
	row = &filterRow{
		mode:    mode,
		kind:    kind,
		pattern: pattern,
		ui:      rowUi,
	}
	
	fb.rows = append(fb.rows, row)
	fb.listCont.Add(rowUi)
}

func (fb *FilterBuilder) removeRow(r *filterRow) {
	for i, row := range fb.rows {
		if row == r {
			fb.rows = append(fb.rows[:i], fb.rows[i+1:]...)
			fb.listCont.Remove(r.ui)
			break
		}
	}
}

func (fb *FilterBuilder) GetFilters() []controller.FilterRuleDTO {
	modeOpts := map[string]string{"Exclude": "exclude", "Include": "include"}
	kindOpts := map[string]string{"Folder": "dir_anywhere", "File Pattern": "glob", "Exact Path": "anchored_path"}

	var filters []controller.FilterRuleDTO
	for _, row := range fb.rows {
		pat := strings.TrimSpace(row.pattern.Text)
		if pat != "" {
			filters = append(filters, controller.FilterRuleDTO{
				Mode:    modeOpts[row.mode.Selected],
				Kind:    kindOpts[row.kind.Selected],
				Pattern: pat,
			})
		}
	}
	return filters
}
