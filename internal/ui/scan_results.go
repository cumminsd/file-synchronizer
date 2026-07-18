package ui

import (
	"fmt"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"fyne.io/fyne/v2/driver/desktop"

	"synchronizer/internal/controller"
)


type ClickableRow struct {
	widget.BaseWidget
	content        fyne.CanvasObject
	OnTapped       func(modifier fyne.KeyModifier)
	OnDoubleTapped func()
	lastModifier   fyne.KeyModifier
}

func NewClickableRow(content fyne.CanvasObject, tapped func(fyne.KeyModifier)) *ClickableRow {
	r := &ClickableRow{content: content, OnTapped: tapped}
	r.ExtendBaseWidget(r)
	return r
}

func (r *ClickableRow) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(r.content)
}

func (r *ClickableRow) MouseDown(ev *desktop.MouseEvent) {
	r.lastModifier = ev.Modifier
}
func (r *ClickableRow) MouseUp(ev *desktop.MouseEvent) {}
func (r *ClickableRow) MouseIn(ev *desktop.MouseEvent) {}
func (r *ClickableRow) MouseOut() {}
func (r *ClickableRow) MouseMoved(ev *desktop.MouseEvent) {}


func (r *ClickableRow) DoubleTapped(ev *fyne.PointEvent) {
	if r.OnDoubleTapped != nil {
		r.OnDoubleTapped()
	}
}

func (r *ClickableRow) Tapped(ev *fyne.PointEvent) {
	if r.OnTapped != nil {
		r.OnTapped(r.lastModifier)
	}
	r.lastModifier = 0
}

type Workspace struct {
	uiApp       *UIApp
	Container   *fyne.Container
	list       *widget.List
	items       []controller.PreviewItemDTO
	sessionID   string
	catalogID   int64
	
	overrides   map[int64]string // ID -> Chosen Action
	
	filteredItems []int
	searchQuery   string
	statusFilter  string
	
	selectedItems map[int64]bool
	lastSelectedIdx int
	
	filterBar     *fyne.Container
	counterLabel  *widget.Label
	updateStateBanner *fyne.Container
	bannerLabel   *widget.Label
}


type flexLayout struct {
	colWidths []float32
}

func (f *flexLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	var w, h float32
	for i, obj := range objects {
		if i >= len(f.colWidths) {
			break
		}
		min := obj.MinSize()
		if f.colWidths[i] > 0 {
			w += f.colWidths[i]
		} else {
			w += min.Width
		}
		if min.Height > h {
			h = min.Height
		}
	}
	return fyne.NewSize(w, h)
}

func (f *flexLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	var fixedWidth float32
	var flexCount int
	for _, cw := range f.colWidths {
		if cw > 0 {
			fixedWidth += cw
		} else {
			flexCount++
		}
	}

	flexWidth := float32(0)
	if flexCount > 0 && size.Width > fixedWidth {
		flexWidth = (size.Width - fixedWidth) / float32(flexCount)
	}

	x := float32(0)
	for i, obj := range objects {
		if i >= len(f.colWidths) {
			break
		}
		cw := f.colWidths[i]
		if cw == 0 {
			cw = flexWidth
		}
		obj.Resize(fyne.NewSize(cw, size.Height))
		obj.Move(fyne.NewPos(x, 0))
		x += cw
	}
}


func (w *Workspace) applyFilters() {
	w.filteredItems = make([]int, 0, len(w.items))
	updateStateCount := 0
	
	for i, item := range w.items {
		if item.ChosenAction == "update_state" {
			updateStateCount++
		}
	
		if w.statusFilter != "all" && w.statusFilter != "" {
			if w.statusFilter == "changed" {
				if item.Status == "unchanged" {
					continue
				}
			} else if item.Status != w.statusFilter {
				continue
			}
		}
		if w.searchQuery != "" {
			if !strings.Contains(strings.ToLower(item.RelativePath), strings.ToLower(w.searchQuery)) {
				continue
			}
		}
		w.filteredItems = append(w.filteredItems, i)
	}
	
	w.lastSelectedIdx = -1
	
	if w.counterLabel != nil {
		w.counterLabel.SetText(fmt.Sprintf("Found %d items (%d showing)", len(w.items), len(w.filteredItems)))
	}
	
	if w.updateStateBanner != nil && w.bannerLabel != nil {
		if updateStateCount > 0 && w.statusFilter == "changed" {
			w.bannerLabel.SetText(fmt.Sprintf("%d items were identical on both sides but missing from the database. Click Sync to update their records instantly.", updateStateCount))
			w.updateStateBanner.Show()
		} else {
			w.updateStateBanner.Hide()
		}
	}
	
	if w.list != nil {
		w.list.Refresh()
	}
}

func NewWorkspace(u *UIApp) *Workspace {
	w := &Workspace{
		uiApp:     u,
		overrides: make(map[int64]string),
		statusFilter: "changed",
	}

	
	layoutCols := []float32{40, 0, 140, 100, 160, 160} // 0 means flex
	
		selectAllCheck := widget.NewCheck("", nil)
	selectAllCheck.OnChanged = func(checked bool) {
		for _, idx := range w.filteredItems {
			item := w.items[idx]
			w.selectedItems[item.ID] = checked
		}
		w.list.Refresh()
	}

	header := container.New(&flexLayout{colWidths: layoutCols},
		selectAllCheck,
		widget.NewLabelWithStyle("File Path", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		widget.NewLabelWithStyle("Status", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		widget.NewLabelWithStyle("Size", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		widget.NewLabelWithStyle("Proposed", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		widget.NewLabelWithStyle("Override", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
	)

	w.list = widget.NewList(
		func() int {
			return len(w.filteredItems)
		},
				func() fyne.CanvasObject {
			rowContent := container.New(&flexLayout{colWidths: layoutCols},
				widget.NewCheck("", nil),
				widget.NewRichText(),
				widget.NewRichText(),
				widget.NewRichText(),
				widget.NewRichText(),
				widget.NewRichText(),
			)
			// Return our custom clickable wrapper
			return NewClickableRow(rowContent, nil)
		},
		func(id widget.ListItemID, o fyne.CanvasObject) {
			row := o.(*ClickableRow)
			c := row.content.(*fyne.Container)
			
			row.OnTapped = func(modifier fyne.KeyModifier) {
				isShift := (modifier & fyne.KeyModifierShift) != 0
				
				if isShift && w.lastSelectedIdx >= 0 {
					start := w.lastSelectedIdx
					end := id
					if start > end {
						start, end = end, start
					}
					
					for i := start; i <= end; i++ {
						idx := w.filteredItems[i]
						w.selectedItems[w.items[idx].ID] = true
					}
				} else {
					// Normal click toggles
					item := w.items[w.filteredItems[id]]
					w.selectedItems[item.ID] = !w.selectedItems[item.ID]
				}
				
				w.lastSelectedIdx = id
				w.list.Refresh()
			}
			
			row.OnDoubleTapped = func() {
				item := w.items[w.filteredItems[id]]
				ShowFileDetailsModal(w.uiApp, item)
			}
			chk := c.Objects[0].(*widget.Check)
			l0 := c.Objects[1].(*widget.RichText)
			l1 := c.Objects[2].(*widget.RichText)
			l2 := c.Objects[3].(*widget.RichText)
			l3 := c.Objects[4].(*widget.RichText)
			l4 := c.Objects[5].(*widget.RichText)
			
			fyne.Do(func() {
				l0.Truncation = fyne.TextTruncateEllipsis
			})

			item := w.items[w.filteredItems[id]]
			
			fyne.Do(func() { 
				chk.OnChanged = nil // Disable temporarily
				chk.SetChecked(w.selectedItems[item.ID])
				chk.OnChanged = func(checked bool) {
					w.selectedItems[item.ID] = checked
				}
			})
			
			fyne.Do(func() {
				l0.Segments = []widget.RichTextSegment{
					&widget.TextSegment{Text: fmt.Sprintf("[%s] ", item.MappingName), Style: widget.RichTextStyle{ColorName: theme.ColorNameDisabled, TextStyle: fyne.TextStyle{Bold: true}}},
					&widget.TextSegment{Text: item.RelativePath, Style: widget.RichTextStyle{ColorName: theme.ColorNameForeground}},
				}
				l0.Refresh()
			})
			
			fyne.Do(func() {
				var text string
				displayStatus := formatStatus(item.Status)
				cName := theme.ColorNameForeground
				switch item.Status {
				case "new":
					text = "➕ " + displayStatus
					cName = theme.ColorNameSuccess
				case "modified":
					text = "✏️ " + displayStatus
					cName = theme.ColorNameWarning
				case "deleted":
					text = "❌ " + displayStatus
					cName = theme.ColorNameError
				case "conflict":
					text = "⚠️ " + displayStatus
					cName = theme.ColorNameError
				default:
					text = displayStatus
				}
				l1.Segments = []widget.RichTextSegment{
					&widget.TextSegment{Text: text, Style: widget.RichTextStyle{ColorName: cName, TextStyle: fyne.TextStyle{Bold: true}}},
				}
				l1.Refresh()
			})
			
			fyne.Do(func() {
				l2.Segments = []widget.RichTextSegment{
					&widget.TextSegment{Text: formatBytes(item.SizeBytes), Style: widget.RichTextStyle{ColorName: theme.ColorNameDisabled}},
				}
				l2.Refresh()
			})
			
			fyne.Do(func() {
				var text string
				displayAction := formatActionText(item.ProposedAction)
				cName := theme.ColorNameForeground
				switch item.ProposedAction {
				case "copy_to_dest":
					text = "➡️ " + displayAction
					cName = theme.ColorNameSuccess
				case "copy_to_source":
					text = "⬅️ " + displayAction
					cName = theme.ColorNameSuccess
				case "delete_dest", "delete_source":
					text = "❌ " + displayAction
					cName = theme.ColorNameError
				case "conflict":
					text = "⚠️ " + displayAction
					cName = theme.ColorNameError
				default:
					text = "🚫 " + displayAction
					cName = theme.ColorNameDisabled
				}
				l3.Segments = []widget.RichTextSegment{
					&widget.TextSegment{Text: text, Style: widget.RichTextStyle{ColorName: cName}},
				}
				l3.Refresh()
			})
			
			val, ok := w.overrides[item.ID]
			if !ok {
				val = item.ChosenAction
			}
			fyne.Do(func() {
				var text string
				displayVal := formatActionText(val)
				cName := theme.ColorNameForeground
				switch val {
				case "copy_to_dest":
					text = "➡️ " + displayVal
					cName = theme.ColorNameSuccess
				case "copy_to_source":
					text = "⬅️ " + displayVal
					cName = theme.ColorNameSuccess
				case "delete_dest", "delete_source":
					text = "❌ " + displayVal
					cName = theme.ColorNameError
				case "conflict":
					text = "⚠️ " + displayVal
					cName = theme.ColorNameError
				default:
					text = "🚫 " + displayVal
					cName = theme.ColorNameDisabled
				}
				l4.Segments = []widget.RichTextSegment{
					&widget.TextSegment{Text: text, Style: widget.RichTextStyle{ColorName: cName}},
				}
				l4.Refresh()
			})
		},
	)
	
		w.list.OnSelected = func(id widget.ListItemID) {
		w.list.Unselect(id)
	}

	scanBtn := widget.NewButtonWithIcon("Analyze Files", theme.SearchIcon(), func() {
		if w.catalogID == 0 {
			dialog.ShowError(fmt.Errorf("please select a catalog first"), w.uiApp.Window)
			return
		}
		w.runScan()
	})
	scanBtn.Importance = widget.HighImportance

	topBar := container.NewHBox(
		scanBtn,
		widget.NewButtonWithIcon("Dry Run", theme.MediaPlayIcon(), func() {
			w.runSync(true)
		}),
		widget.NewButtonWithIcon("Sync", theme.WarningIcon(), func() {
			w.runSync(false)
		}),
		widget.NewButtonWithIcon("History", theme.HistoryIcon(), func() {
			w.showHistory()
		}),
		layout.NewSpacer(),
		widget.NewButtonWithIcon("Help", theme.HelpIcon(), func() {
			ShowHelpDialog(w.uiApp)
		}),
		widget.NewButtonWithIcon("Settings", theme.SettingsIcon(), func() {
			ShowSettingsDialog(w.uiApp)
		}),
	)

	
	w.counterLabel = widget.NewLabel("Found 0 items (0 showing)")
	
	searchEntry := widget.NewEntry()
	searchEntry.PlaceHolder = "Search files..."
	searchEntry.OnChanged = func(s string) {
		w.searchQuery = s
		w.applyFilters()
	}
	
		statusSelect := widget.NewSelect([]string{"Changed", "All", "New", "Modified", "Deleted", "Conflict"}, func(s string) {
		w.statusFilter = strings.ToLower(s)
		w.applyFilters()
	})
	statusSelect.SetSelected("Changed")
	
	
		bulkSelect := widget.NewSelect([]string{"Copy to Dest", "Copy to Source", "Delete Dest", "Delete Source", "Ignore"}, func(s string) {
		if s == "" {
			return
		}
		action := unformatAction(s)
		for id, checked := range w.selectedItems {
			if checked {
				w.overrides[id] = action
			}
		}
		w.list.Refresh()
		// clear selection so it doesn't stay highlighted
	})
	bulkSelect.PlaceHolder = "Bulk Action..."
	
	rigidCounter := container.NewGridWrap(fyne.NewSize(240, 36), w.counterLabel)
	w.filterBar = container.NewBorder(nil, nil, rigidCounter, container.NewHBox(bulkSelect, statusSelect), searchEntry)


	
	w.bannerLabel = widget.NewLabel("")
	w.bannerLabel.Importance = widget.WarningImportance
	w.bannerLabel.TextStyle = fyne.TextStyle{Bold: true}
	w.updateStateBanner = container.NewHBox(
		widget.NewIcon(theme.InfoIcon()),
		w.bannerLabel,
	)
	w.updateStateBanner.Hide()
	
	listWithHeader := container.NewBorder(container.NewVBox(w.updateStateBanner, w.filterBar, header), nil, nil, nil, w.list)


	w.Container = container.NewBorder(topBar, nil, nil, nil, listWithHeader)
	return w
}

func (w *Workspace) SetCatalog(id int64) {
	w.catalogID = id
	w.items = nil
	w.applyFilters()
	w.overrides = make(map[int64]string)
	w.selectedItems = make(map[int64]bool)
	w.lastSelectedIdx = -1
	w.sessionID = ""
	w.list.Refresh()
}

func (w *Workspace) runScan() {
	var prog dialog.Dialog
	var updateFn func(src, dest int)
	prog, updateFn = ShowScanProgressDialog(w.uiApp, func() {
		w.uiApp.Backend.CancelSync()
		if prog != nil {
			prog.Hide()
		}
	})
	prog.Show()
	
	go func() {
		defer fyne.Do(func() { prog.Hide() })
		sessionID, err := w.uiApp.Backend.RunScan(w.catalogID, updateFn)
		if err != nil {
			fyne.Do(func() { dialog.ShowError(err, w.uiApp.Window) })
			return
		}
		
		items, err := w.uiApp.Backend.GetScanResults(sessionID)
		if err != nil {
			fyne.Do(func() { dialog.ShowError(err, w.uiApp.Window) })
			return
		}
		
		fyne.Do(func() {
			w.sessionID = sessionID
			w.items = items
			w.overrides = make(map[int64]string)
	w.selectedItems = make(map[int64]bool)
	w.lastSelectedIdx = -1
			w.applyFilters()
		})
	}()
}

func (w *Workspace) runSync(dryRun bool) {
	if w.sessionID == "" || len(w.items) == 0 {
		dialog.ShowError(fmt.Errorf("please run a scan first"), w.uiApp.Window)
		return
	}
	
	if !dryRun {
		unresolvedConflicts := 0
		for _, item := range w.items {
			val, ok := w.overrides[item.ID]
			if !ok {
				val = item.ChosenAction
			}
			if item.Status == "conflict" && val == "conflict" {
				unresolvedConflicts++
			}
		}
		if unresolvedConflicts > 0 {
			dialog.ShowInformation("Unresolved Conflicts", fmt.Sprintf("There are %d unresolved conflict(s). Please resolve or ignore them before syncing.", unresolvedConflicts), w.uiApp.Window)
			return
		}
		
		destFilesCount := 0
		deleteCount := 0
		for _, item := range w.items {
			if item.Status != "new" {
				destFilesCount++
			}
			val, ok := w.overrides[item.ID]
			if !ok {
				val = item.ChosenAction
			}
			if val == "delete_dest" {
				deleteCount++
			}
		}
		
		if destFilesCount > 0 && deleteCount > 0 {
			percentage := (float64(deleteCount) / float64(destFilesCount)) * 100
			if percentage >= 25.0 {
				dialog.ShowConfirm("High Deletion Volume", fmt.Sprintf("This sync will delete %d of %d destination files (%.0f%%).\\n\\nThis exceeds your safety threshold. Are you absolutely sure you want to proceed?", deleteCount, destFilesCount, percentage), func(b bool) {
					if b {
						w.executeSync(dryRun)
					}
				}, w.uiApp.Window)
				return
			}
		}
	}
	
	w.executeSync(dryRun)
}

func (w *Workspace) executeSync(dryRun bool) {
	var prog dialog.Dialog
	var updateFn func(controller.SyncProgress)
	prog, updateFn = ShowSyncProgressDialog(w.uiApp, dryRun, func() {
		w.uiApp.Backend.CancelSync()
		if prog != nil {
			prog.Hide()
		}
	})
	prog.Show()
	
	go func() {
		defer fyne.Do(func() { prog.Hide() })
		summary, err := w.uiApp.Backend.Sync(w.sessionID, dryRun, w.overrides, updateFn)
		
		var msg []string
		if err != nil {
			msg = append(msg, fmt.Sprintf("Error: %v", err))
		}
		if summary != nil {
			msg = append(msg, fmt.Sprintf("Files Copied: %d", summary.FilesCopied))
			msg = append(msg, fmt.Sprintf("Files Deleted: %d", summary.FilesDeleted))
			msg = append(msg, fmt.Sprintf("Files Errored: %d", summary.FilesErrored))
			msg = append(msg, fmt.Sprintf("Status: %s", summary.Status))
		}
		
		fyne.Do(func() { dialog.ShowInformation("Sync Complete", strings.Join(msg, "\\n"), w.uiApp.Window) })
	}()
}

func (w *Workspace) showHistory() {
	if w.catalogID == 0 {
		dialog.ShowError(fmt.Errorf("please select a catalog first"), w.uiApp.Window)
		return
	}

	logs, err := w.uiApp.Backend.GetSyncLogs(w.catalogID, 50)
	if err != nil {
		dialog.ShowError(err, w.uiApp.Window)
		return
	}

	if len(logs) == 0 {
		dialog.ShowInformation("History", "No sync history found for this catalog.", w.uiApp.Window)
		return
	}

	list := widget.NewList(
		func() int { return len(logs) },
		func() fyne.CanvasObject {
			btn := widget.NewButton("Export CSV", nil)
			lbl := widget.NewLabel("Template....................................................")
			return container.NewBorder(nil, nil, nil, btn, lbl)
		},
		func(i widget.ListItemID, o fyne.CanvasObject) {
			c := o.(*fyne.Container)
			lbl := c.Objects[0].(*widget.Label)
			btn := c.Objects[1].(*widget.Button)
			log := logs[i]
			
			lbl.SetText(fmt.Sprintf("%s - %s (Copied: %d, Deleted: %d)", log.StartedAt.Format("2006-01-02 15:04:05"), log.Status, log.FilesCopied, log.FilesDeleted))
			btn.OnTapped = func() {
				dialog.ShowFileSave(func(uri fyne.URIWriteCloser, err error) {
					if err != nil || uri == nil {
						return
					}
					defer uri.Close()
					err = w.uiApp.Backend.ExportSyncLogCSV(log.ID, uri.URI().Path())
					fyne.Do(func() {
						if err != nil {
							dialog.ShowError(err, w.uiApp.Window)
						} else {
							dialog.ShowInformation("Export Successful", "Log exported to "+uri.URI().Path(), w.uiApp.Window)
						}
					})
				}, w.uiApp.Window)
			}
		},
	)

	d := dialog.NewCustom("Sync History", "Close", container.NewVScroll(list), w.uiApp.Window)
	d.Resize(fyne.NewSize(600, 400))
	d.Show()
}


func formatActionText(action string) string {
	switch action {
	case "copy_to_dest":
		return "Copy to Dest"
	case "copy_to_source":
		return "Copy to Source"
	case "delete_dest":
		return "Delete Dest"
	case "delete_source":
		return "Delete Source"
	case "skip", "ignore":
		return "Ignore"
	case "conflict":
		return "Conflict"
	default:
		return "Ignore"
	}
}

func unformatAction(display string) string {
	switch display {
	case "Copy to Dest":
		return "copy_to_dest"
	case "Copy to Source":
		return "copy_to_source"
	case "Delete Dest":
		return "delete_dest"
	case "Delete Source":
		return "delete_source"
	case "Ignore":
		return "skip"
	default:
		return "skip"
	}
}

func formatStatus(status string) string {
	if status == "" {
		return ""
	}
	return strings.ToUpper(status[:1]) + status[1:]
}
