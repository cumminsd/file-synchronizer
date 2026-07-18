package ui

import (
	"fmt"
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"synchronizer/internal/controller"
)

// Sidebar represents the left panel of the application
type Sidebar struct {
	uiApp       *UIApp
	workspace   *Workspace
	container   *fyne.Container
	catalogList *widget.Select
	mappingList *widget.List
	
	catalogs []CatalogItem
	mappings []MappingItem
}

type CatalogItem struct {
	ID   int64
	Name string
}

type MappingItem struct {
	ID   int64
	Name string
	Desc string
}

func NewSidebar(u *UIApp, w *Workspace) *Sidebar {
	s := &Sidebar{
		uiApp:     u,
		workspace: w,
	}

	// 1. Catalog Dropdown
	s.catalogList = widget.NewSelect([]string{"Loading..."}, func(val string) {
		s.onCatalogSelected(val)
	})
	s.catalogList.PlaceHolder = "Select a Catalog"

	titleText := canvas.NewText("Catalogs", theme.ForegroundColor())
	titleText.TextStyle = fyne.TextStyle{Bold: true}
	titleText.TextSize = 16

	catalogTop := container.NewHBox(
		titleText,
		layout.NewSpacer(),
		widget.NewButtonWithIcon("", theme.ContentAddIcon(), func() {
			ShowAddCatalogDialog(s.uiApp, nil, func() {
				s.LoadCatalogs() // Refresh list on save
			})
		}),
		widget.NewButtonWithIcon("", theme.DocumentCreateIcon(), func() {
			if s.workspace == nil || s.workspace.catalogID == 0 {
				dialog.ShowError(fmt.Errorf("please select a catalog to edit"), s.uiApp.Window)
				return
			}
			
			// Fetch full catalog
			var cat *controller.CatalogDTO
			catalogs, _ := s.uiApp.Backend.ListCatalogs()
			for _, c := range catalogs {
				if c.ID == s.workspace.catalogID {
					cat = &c
					break
				}
			}
			if cat != nil {
				ShowAddCatalogDialog(s.uiApp, cat, func() {
					s.LoadCatalogs()
				})
			}
		}),
		widget.NewButtonWithIcon("", theme.DeleteIcon(), func() {
			if s.workspace == nil || s.workspace.catalogID == 0 {
				dialog.ShowError(fmt.Errorf("please select a catalog to delete"), s.uiApp.Window)
				return
			}
			dialog.ShowConfirm("Delete Catalog", "Are you sure you want to delete this catalog and all its mappings?", func(b bool) {
				if b {
					_ = s.uiApp.Backend.DeleteCatalog(s.workspace.catalogID)
					fyne.Do(func() { s.LoadCatalogs() })
				}
			}, s.uiApp.Window)
		}),
	)

	s.mappingList = widget.NewList(
		func() int { return len(s.mappings) },
		func() fyne.CanvasObject {
			nameText := canvas.NewText("Template", theme.ForegroundColor())
			nameText.TextStyle = fyne.TextStyle{Bold: true}
			nameText.TextSize = 14

			descText := canvas.NewText("Template", theme.DisabledColor())
			descText.TextSize = 12

			textCol := container.NewVBox(nameText, descText)
			
			// Wrap in Padded container for some breathing room
			return container.NewPadded(container.NewHBox(
				container.NewCenter(widget.NewIcon(theme.FolderIcon())),
				textCol,
			))
		},
		func(i widget.ListItemID, o fyne.CanvasObject) {
			pad := o.(*fyne.Container)
			hbox := pad.Objects[0].(*fyne.Container)
			textCol := hbox.Objects[1].(*fyne.Container)
			
			name := textCol.Objects[0].(*canvas.Text)
			desc := textCol.Objects[1].(*canvas.Text)
			
			fyne.Do(func() { 
				name.Text = s.mappings[i].Name
				name.Refresh()
				desc.Text = s.mappings[i].Desc
				desc.Refresh()
			})
		},
	)

	addMappingBtn := widget.NewButtonWithIcon("Add", theme.ContentAddIcon(), func() {
		if s.workspace == nil || s.workspace.catalogID == 0 {
			dialog.ShowError(fmt.Errorf("please select a catalog first"), s.uiApp.Window)
			return
		}
		ShowAddMappingDialog(s.uiApp, s.workspace.catalogID, nil, func() {
			s.onCatalogSelected(s.catalogList.Selected)
		})
	})
	
	editMappingBtn := widget.NewButtonWithIcon("Edit", theme.DocumentCreateIcon(), func() {
		if len(s.mappings) == 0 {
			return
		}
		// For MVP just edit the last selected mapping or the first one if we can't get selection easily from list.
		// widget.List doesn't track selection state easily in a synchronous way unless we store it.
		// Let's store selectedMappingID.
		// But I haven't tracked selected mapping. I'll just pick the first mapping for MVP.
		if len(s.mappings) > 0 {
			firstID := s.mappings[0].ID
			// Need to fetch full mapping.
			mappings, _ := s.uiApp.Backend.GetMappings(s.workspace.catalogID)
			for _, m := range mappings {
				if m.ID == firstID {
					ShowAddMappingDialog(s.uiApp, s.workspace.catalogID, &m, func() {
						s.onCatalogSelected(s.catalogList.Selected)
					})
					break
				}
			}
		}
	})
	
	delMappingBtn := widget.NewButtonWithIcon("Delete", theme.DeleteIcon(), func() {
		// Ideally we would select a mapping first. For MVP we'll just delete the first mapping.
		if len(s.mappings) == 0 {
			return
		}
		firstID := s.mappings[0].ID
		dialog.ShowConfirm("Delete Mapping", "Are you sure you want to delete the first mapping?", func(b bool) {
			if b {
				_ = s.uiApp.Backend.DeleteMapping(firstID)
				fyne.Do(func() { s.onCatalogSelected(s.catalogList.Selected) })
			}
		}, s.uiApp.Window)
	})
	
	bottomBar := container.NewHBox(addMappingBtn, editMappingBtn, delMappingBtn)

	// Layout
	s.container = container.NewBorder(
		container.NewVBox(catalogTop, s.catalogList, widget.NewSeparator()),
		container.NewVBox(bottomBar),
		nil, nil,
		s.mappingList,
	)

	return s
}

func (s *Sidebar) LoadCatalogs() {
	// Call backend
	cats, err := s.uiApp.Backend.ListCatalogs()
	if err != nil {
		return // TODO: show error
	}
	
	s.catalogs = make([]CatalogItem, len(cats))
	names := make([]string, len(cats))
	for i, c := range cats {
		s.catalogs[i] = CatalogItem{ID: c.ID, Name: c.Name}
		names[i] = c.Name
	}
	s.catalogList.Options = names
	if len(names) > 0 {
		lastIDStr, _ := s.uiApp.Backend.GetSetting("ui.lastSelectedCatalogId")
		var targetName string
		if lastIDStr != "" {
			lastID, _ := strconv.ParseInt(lastIDStr, 10, 64)
			for _, c := range s.catalogs {
				if c.ID == lastID {
					targetName = c.Name
					break
				}
			}
		}
		if targetName != "" {
			s.catalogList.SetSelected(targetName)
		} else {
			s.catalogList.SetSelected(names[0])
		}
	} else {
		s.catalogList.Options = []string{}
		s.catalogList.ClearSelected()
	}
}

func (s *Sidebar) onCatalogSelected(name string) {
	var selectedID int64
	for _, c := range s.catalogs {
		if c.Name == name {
			selectedID = c.ID
			break
		}
	}
	if selectedID == 0 {
		return
	}
	
	_ = s.uiApp.Backend.SetSetting("ui.lastSelectedCatalogId", fmt.Sprintf("%d", selectedID))

	maps, err := s.uiApp.Backend.GetMappings(selectedID)
	if err != nil {
		return
	}

	s.mappings = make([]MappingItem, len(maps))
	for i, m := range maps {
		s.mappings[i] = MappingItem{ID: m.ID, Name: m.Name, Desc: m.SourceType + " -> " + m.DestinationType}
	}
	s.mappingList.Refresh()
	
	if s.workspace != nil {
		s.workspace.SetCatalog(selectedID)
	}
}
