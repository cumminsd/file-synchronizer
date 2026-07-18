package ui

import (
	"fmt"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"synchronizer/internal/controller"
)

func ShowAddCatalogDialog(u *UIApp, existing *controller.CatalogDTO, onSaved func()) {
	syncModeOpts := map[string]string{"Mirror (Source -> Dest)": "mirror", "Two-way Sync": "twoway", "Backup (Keep deleted)": "backup"}
	syncModeRev := map[string]string{"mirror": "Mirror (Source -> Dest)", "twoway": "Two-way Sync", "backup": "Backup (Keep deleted)"}
	
	caseSensOpts := map[string]string{"Case Sensitive": "sensitive", "Case Insensitive": "insensitive"}
	caseSensRev := map[string]string{"sensitive": "Case Sensitive", "insensitive": "Case Insensitive"}

	nameEntry := widget.NewEntry()
	descEntry := widget.NewEntry()
	syncMode := widget.NewSelect([]string{"Mirror (Source -> Dest)", "Two-way Sync", "Backup (Keep deleted)"}, nil)
	syncMode.SetSelected("Mirror (Source -> Dest)")
	caseSens := widget.NewSelect([]string{"Case Sensitive", "Case Insensitive"}, nil)
	caseSens.SetSelected("Case Sensitive")

	var existingFilters []controller.FilterRuleDTO
	if existing != nil {
		existingFilters = existing.Filters
	}
	fb := newFilterBuilder(existingFilters)

	if existing != nil {
		nameEntry.SetText(existing.Name)
		descEntry.SetText(existing.Description)
		syncMode.SetSelected(syncModeRev[existing.SyncMode])
		caseSens.SetSelected(caseSensRev[existing.CaseSensitivity])
	}

	items := []*widget.FormItem{
		widget.NewFormItem("Name", nameEntry),
		widget.NewFormItem("Description", descEntry),
		widget.NewFormItem("Sync Mode", syncMode),
		widget.NewFormItem("Case Sensitivity", caseSens),
		widget.NewFormItem("Filters", fb.container),
	}

	d := dialog.NewForm("Add Catalog", "Save", "Cancel", items, func(b bool) {
		if !b {
			return
		}
		
		filters := fb.GetFilters()
		
		dto := controller.CatalogDTO{
			Name:            nameEntry.Text,
			Description:     descEntry.Text,
			SyncMode:        syncModeOpts[syncMode.Selected],
			CaseSensitivity: caseSensOpts[caseSens.Selected],
			Filters:         filters,
		}
		if existing != nil {
			dto.ID = existing.ID
		}
		
		_, err := u.Backend.SaveCatalog(dto)
		if err != nil {
			dialog.ShowError(err, u.Window)
			return
		}
		if onSaved != nil {
			onSaved()
		}
	}, u.Window)
	d.Resize(fyne.NewSize(600, 450))
	d.Show()
}

func ShowAddMappingDialog(u *UIApp, catalogID int64, existing *controller.MappingDTO, onSaved func()) {
	typeOpts := map[string]string{"Local Disk": "local", "S3 / S3-Compatible": "s3", "Google Drive": "googledrive", "Dropbox": "dropbox"}
	typeRev := map[string]string{"local": "Local Disk", "s3": "S3 / S3-Compatible", "googledrive": "Google Drive", "dropbox": "Dropbox"}
	
	compOpts := map[string]string{"Modification Time & Size": "size_and_date", "Size Only": "size_only", "Checksum (Slower)": "checksum"}
	compRev := map[string]string{"size_and_date": "Modification Time & Size", "size_only": "Size Only", "checksum": "Checksum (Slower)"}

	nameEntry := widget.NewEntry()
	
	srcType := widget.NewSelect([]string{"Local Disk", "S3 / S3-Compatible", "Google Drive", "Dropbox"}, nil)
	srcType.SetSelected("Local Disk")
	srcPath := widget.NewEntry()
	
	srcBrowseBtn := widget.NewButton("Browse...", func() {
		dialog.ShowFolderOpen(func(uri fyne.ListableURI, err error) {
			if err != nil || uri == nil {
				return
			}
			fyne.Do(func() { srcPath.SetText(uri.Path()) })
		}, u.Window)
	})
	
	destType := widget.NewSelect([]string{"Local Disk", "S3 / S3-Compatible", "Google Drive", "Dropbox"}, nil)
	destType.SetSelected("Local Disk")
	destPath := widget.NewEntry()
	
	destBrowseBtn := widget.NewButton("Browse...", func() {
		dialog.ShowFolderOpen(func(uri fyne.ListableURI, err error) {
			if err != nil || uri == nil {
				return
			}
			fyne.Do(func() { destPath.SetText(uri.Path()) })
		}, u.Window)
	})

	compStrat := widget.NewSelect([]string{"Modification Time & Size", "Size Only", "Checksum (Slower)"}, nil)
	compStrat.SetSelected("Modification Time & Size")

	var existingFilters []controller.FilterRuleDTO
	if existing != nil {
		existingFilters = existing.Filters
	}
	fb := newFilterBuilder(existingFilters)

	if existing != nil {
		nameEntry.SetText(existing.Name)
		srcType.SetSelected(typeRev[existing.SourceType])
		srcPath.SetText(existing.SourcePath)
		destType.SetSelected(typeRev[existing.DestinationType])
		destPath.SetText(existing.DestinationPath)
		compStrat.SetSelected(compRev[existing.ComparisonStrategy])
	}

	items := []*widget.FormItem{
		widget.NewFormItem("Name", nameEntry),
		widget.NewFormItem("Source Type", srcType),
		widget.NewFormItem("Source Path", container.NewBorder(nil, nil, nil, srcBrowseBtn, srcPath)),
		widget.NewFormItem("Dest Type", destType),
		widget.NewFormItem("Dest Path", container.NewBorder(nil, nil, nil, destBrowseBtn, destPath)),
		widget.NewFormItem("Comparison", compStrat),
		widget.NewFormItem("Filters", fb.container),
	}

	d := dialog.NewForm("Add Mapping", "Save", "Cancel", items, func(b bool) {
		if !b {
			return
		}
		
		filters := fb.GetFilters()
		
		dto := controller.MappingDTO{
			CatalogID:          catalogID,
			Name:               nameEntry.Text,
			SourceType:         typeOpts[srcType.Selected],
			SourcePath:         srcPath.Text,
			DestinationType:    typeOpts[destType.Selected],
			DestinationPath:    destPath.Text,
			ComparisonStrategy: compOpts[compStrat.Selected],
			Filters:            filters,
		}
		if existing != nil {
			dto.ID = existing.ID
		}
		
		_, err := u.Backend.SaveMapping(dto)
		if err != nil {
			dialog.ShowError(err, u.Window)
			return
		}
		if onSaved != nil {
			onSaved()
		}
	}, u.Window)
	d.Resize(fyne.NewSize(700, 550))
	d.Show()
}

func ShowSettingsDialog(u *UIApp) {
	logRetStr, _ := u.Backend.GetSetting("app.logRetention")
	if logRetStr == "" { logRetStr = "50" }
	delThreshStr, _ := u.Backend.GetSetting("app.deletionThreshold")
	if delThreshStr == "" { delThreshStr = "25" }
	retriesStr, _ := u.Backend.GetSetting("app.transferRetries")
	if retriesStr == "" { retriesStr = "3" }
	
	themeStr, _ := u.Backend.GetSetting("app.theme")
	if themeStr == "" { themeStr = "dark" }

	logRetEntry := widget.NewEntry()
	logRetEntry.SetText(logRetStr)
	
	delThreshEntry := widget.NewEntry()
	delThreshEntry.SetText(delThreshStr)
	
	retriesEntry := widget.NewEntry()
	retriesEntry.SetText(retriesStr)
	
	themeSelect := widget.NewSelect([]string{"dark", "light"}, nil)
	themeSelect.SetSelected(themeStr)

	items := []*widget.FormItem{
		widget.NewFormItem("Theme", themeSelect),
		widget.NewFormItem("Log Retention", logRetEntry),
		widget.NewFormItem("Deletion Threshold (%)", delThreshEntry),
		widget.NewFormItem("Transfer Retries", retriesEntry),
	}

	d := dialog.NewForm("Global Settings", "Save", "Cancel", items, func(b bool) {
		if !b { return }
		
		_ = u.Backend.SetSetting("app.logRetention", logRetEntry.Text)
		_ = u.Backend.SetSetting("app.deletionThreshold", delThreshEntry.Text)
		_ = u.Backend.SetSetting("app.transferRetries", retriesEntry.Text)
		_ = u.Backend.SetSetting("app.theme", themeSelect.Selected)
		
		if themeSelect.Selected == "dark" {
			u.App.Settings().SetTheme(&SyncTheme{})
		} else {
			u.App.Settings().SetTheme(theme.LightTheme())
		}
	}, u.Window)
	d.Resize(fyne.NewSize(500, 400))
	d.Show()
}

func ShowHelpDialog(u *UIApp) {
	helpText := `# Application Help & Guide

## Overview
Welcome to File Synchronizer! This application allows you to safely keep your files in sync across local disks, network drives, and eventually cloud storage.

The basic workflow is:
1. **Create a Catalog**: A container for your synchronization rules (e.g., "Backup My Photos").
2. **Add Mappings**: Define source and destination folders within a catalog. You can add multiple mappings to a single catalog and they will all run together!
3. **Run a Simulation**: The app scans the folders and shows you exactly what it plans to copy, update, or delete.
4. **Execute Sync**: Only when you are confident in the plan, click "Sync" to apply the changes.

## Setting Up Filters
Filters let you exclude or explicitly include certain files and folders during synchronization. Filters can be set at the **Catalog** level (applying to all mappings inside) or at the **Mapping** level. The rules from both levels are combined when you run a sync.

We offer three types of filter rules:

* **Directory Anywhere ('dir_anywhere')**: Excludes/Includes any directory with the exact name, regardless of where it is in the tree.
  * *Example 1*: 'node_modules' will skip '/project/node_modules/' and '/project/src/node_modules/'.
  * *Example 2*: '.git' will skip any hidden git folders anywhere in the sync.

* **Glob Pattern ('glob')**: Excludes/Includes files matching a wildcard pattern.
  * *Example 1*: '*.log' will skip any file ending in .log.
  * *Example 2*: 'temp/*' will skip files directly in temp folders.
  * *Example 3*: '**/*.tmp' will skip .tmp files in any subfolder.

* **Anchored Path ('anchored_path')**: Excludes/Includes a specific file or folder relative to the root of the synchronization mapping.
  * *Example 1*: 'build/output.txt' will specifically match that file at the root, but not 'src/build/output.txt'.
  * *Example 2*: '/config.json' ensures only the config.json at the exact top-level root is matched.

> **Pro-Tip:** Included rules always override Excluded rules if they match.

## Sync Modes & Features
You can choose between **Mirror** (one-way copy and delete), **Backup** (one-way copy without deletes), or **Two-Way** synchronization in your Catalog Settings.

In all modes, deletes are always processed *before* copies to ensure your destination disk does not run out of space during large syncs.

## History & Logs
Every time you run a sync, a detailed log is saved. You can open the **History** to review past runs. If a run had errors, you can click on the red errors count in the summary to jump straight to the failed files. You can also **Export to CSV** from the Log Viewer if you need to analyze the run externally!
`
	
	w := widget.NewRichTextFromMarkdown(helpText)
	w.Wrapping = fyne.TextWrapWord
	d := dialog.NewCustom("Help & Workflow", "Got it", container.NewVScroll(w), u.Window)
	d.Resize(fyne.NewSize(700, 600))
	d.Show()
}

func ShowScanProgressDialog(u *UIApp, onCancel func()) (dialog.Dialog, func(src, dest int)) {
	srcCount := widget.NewLabelWithStyle("0", fyne.TextAlignCenter, fyne.TextStyle{Bold: true, Monospace: true})
	destCount := widget.NewLabelWithStyle("0", fyne.TextAlignCenter, fyne.TextStyle{Bold: true, Monospace: true})

	srcCard := container.NewVBox(
		widget.NewLabelWithStyle("SOURCE", fyne.TextAlignCenter, fyne.TextStyle{Bold: true}),
		srcCount,
		widget.NewLabelWithStyle("Items Discovered", fyne.TextAlignCenter, fyne.TextStyle{}),
	)

	destCard := container.NewVBox(
		widget.NewLabelWithStyle("DESTINATION", fyne.TextAlignCenter, fyne.TextStyle{Bold: true}),
		destCount,
		widget.NewLabelWithStyle("Items Discovered", fyne.TextAlignCenter, fyne.TextStyle{}),
	)

	cards := container.NewHBox(
		layout.NewSpacer(),
		srcCard,
		layout.NewSpacer(),
		destCard,
		layout.NewSpacer(),
	)

	cancelBtn := widget.NewButtonWithIcon("Cancel Scan", theme.CancelIcon(), func() {
		if onCancel != nil {
			onCancel()
		}
	})

	content := container.NewVBox(
		widget.NewLabelWithStyle("Scanning System...", fyne.TextAlignCenter, fyne.TextStyle{Bold: true}),
		widget.NewProgressBarInfinite(),
		layout.NewSpacer(),
		cards,
		layout.NewSpacer(),
		container.NewCenter(cancelBtn),
	)

	d := dialog.NewCustom("", "", content, u.Window)
	d.Resize(fyne.NewSize(450, 250))

	updateFn := func(src, dest int) {
		fyne.Do(func() {
			srcCount.SetText(fmt.Sprintf("%d", src))
			destCount.SetText(fmt.Sprintf("%d", dest))
		})
	}
	
	return d, updateFn
}

func ShowSyncProgressDialog(u *UIApp, isDryRun bool, onCancel func()) (dialog.Dialog, func(controller.SyncProgress)) {
	title := "Synchronizing Files..."
	if isDryRun {
		title = "Simulating Synchronization..."
	}

	filesLbl := widget.NewLabel("0 / 0 Files")
	bytesLbl := widget.NewLabel("0 B / 0 B")
	
	globalProg := widget.NewProgressBar()
	globalProg.Min = 0
	globalProg.Max = 1

	fileActionLbl := widget.NewLabel("Preparing...")
	filePathLbl := widget.NewLabel("")
	filePathLbl.Wrapping = fyne.TextTruncate

	fileProg := widget.NewProgressBar()
	fileProg.Min = 0
	fileProg.Max = 1

	cancelBtn := widget.NewButtonWithIcon("Cancel Sync", theme.CancelIcon(), func() {
		if onCancel != nil {
			onCancel()
		}
	})

	content := container.NewVBox(
		widget.NewLabelWithStyle(title, fyne.TextAlignCenter, fyne.TextStyle{Bold: true}),
		container.NewHBox(filesLbl, layout.NewSpacer(), bytesLbl),
		globalProg,
		widget.NewSeparator(),
		fileActionLbl,
		filePathLbl,
		fileProg,
		layout.NewSpacer(),
		container.NewCenter(cancelBtn),
	)

	d := dialog.NewCustom("", "", content, u.Window)
	d.Resize(fyne.NewSize(550, 300))

	updateFn := func(p controller.SyncProgress) {
		fyne.Do(func() {
			filesLbl.SetText(fmt.Sprintf("%d / %d Files", p.ProcessedItems, p.TotalItems))
			bytesLbl.SetText(fmt.Sprintf("%s / %s", formatBytes(p.ProcessedBytes), formatBytes(p.TotalBytes)))
			
			if p.TotalBytes > 0 {
				globalProg.SetValue(float64(p.ProcessedBytes) / float64(p.TotalBytes))
			} else if p.TotalItems > 0 {
				globalProg.SetValue(float64(p.ProcessedItems) / float64(p.TotalItems))
			} else {
				globalProg.SetValue(0)
			}

			actionStr := formatAction(p.Action)
			fileActionLbl.SetText(fmt.Sprintf("%s: %s / %s", actionStr, formatBytes(p.CurrentFileProcessedBytes), formatBytes(p.CurrentFileSize)))
			filePathLbl.SetText(p.CurrentFile)

			if p.CurrentFileSize > 0 {
				fileProg.SetValue(float64(p.CurrentFileProcessedBytes) / float64(p.CurrentFileSize))
			} else {
				fileProg.SetValue(0)
			}
		})
	}
	
	return d, updateFn
}

func formatBytes(b int64) string {
	if b == 0 {
		return "0 B"
	}
	const unit = 1024
	if b < unit {
		return fmt.Sprintf("%d B", b)
	}
	div, exp := int64(unit), 0
	for n := b / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(b)/float64(div), "KMGTPE"[exp])
}

func formatAction(action string) string {
	if action == "" {
		return ""
	}
	switch action {
	case "copy_to_dest":
		return "Copy to dest"
	case "copy_to_source":
		return "Copy to source"
	case "delete_dest":
		return "Delete from dest"
	case "delete_source":
		return "Delete from source"
	}
	return action
}

func ShowFileDetailsModal(app *UIApp, item controller.PreviewItemDTO) {
	srcSize := "Missing"
	if item.SourceSizeBytes >= 0 && item.Status != "deleted" {
		srcSize = formatBytes(item.SourceSizeBytes)
	}
	srcTime := "N/A"
	if item.SourceModified != nil {
		srcTime = item.SourceModified.Format(time.RFC1123)
	}

	dstSize := "Missing"
	if item.DestinationSizeBytes >= 0 && item.Status != "new" {
		dstSize = formatBytes(item.DestinationSizeBytes)
	}
	dstTime := "N/A"
	if item.DestinationModified != nil {
		dstTime = item.DestinationModified.Format(time.RFC1123)
	}

	content := container.NewVBox(
		widget.NewLabelWithStyle("Path:", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		widget.NewLabel(item.RelativePath),
		widget.NewLabelWithStyle("Status / Detail:", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		widget.NewLabel(fmt.Sprintf("%s - %s", formatStatus(item.Status), item.Detail)),
		layout.NewSpacer(),
		container.NewGridWithColumns(2,
			container.NewVBox(
				widget.NewLabelWithStyle("Source", fyne.TextAlignCenter, fyne.TextStyle{Bold: true}),
				widget.NewLabel(fmt.Sprintf("Size: %s", srcSize)),
				widget.NewLabel(fmt.Sprintf("Modified:\n%s", srcTime)),
			),
			container.NewVBox(
				widget.NewLabelWithStyle("Destination", fyne.TextAlignCenter, fyne.TextStyle{Bold: true}),
				widget.NewLabel(fmt.Sprintf("Size: %s", dstSize)),
				widget.NewLabel(fmt.Sprintf("Modified:\n%s", dstTime)),
			),
		),
	)

	d := dialog.NewCustom("File Details", "Close", content, app.Window)
	d.Resize(fyne.NewSize(500, 300))
	d.Show()
}
