<script>
  import { onMount, onDestroy } from 'svelte';
  import { 
    ListCatalogs, SaveCatalog, DeleteCatalog, DuplicateCatalog,
    GetMappings, SaveMapping, DeleteMapping, DuplicateMapping, ReorderMappings, ValidateMapping,
    RunScan, GetScanResults, Sync, CancelSync,
    GetSetting, SetSetting, GetSyncLogs, GetSyncLogEntries, ExportSyncLogCSV, GetVersion,
    CheckForUpdate, PerformUpdate, OpenReleasePage, RestartApp
  } from '../bindings/synchronizer/app.js';
  import { Events } from '@wailsio/runtime';
  import { createVirtualizer } from '@tanstack/svelte-virtual';
  import { Settings, Plus, Play, CheckCircle, Save, XCircle, Search, Moon, Sun, ShieldAlert, ArrowRight, ArrowLeft, CornerDownRight, Edit2, Trash2, HelpCircle, History, Ban, AlertCircle, Info } from 'lucide-svelte';
  import CatalogModal from './CatalogModal.svelte';
  import MappingModal from './MappingModal.svelte';
  import SettingsModal from './SettingsModal.svelte';
  import ConfirmModal from './ConfirmModal.svelte';
  import AlertModal from './AlertModal.svelte';
  import SyncProgressModal from './SyncProgressModal.svelte';
  import SyncSummaryModal from './SyncSummaryModal.svelte';
  import ScanProgressModal from './ScanProgressModal.svelte';
  import HelpModal from './HelpModal.svelte';
  import HistoryModal from './HistoryModal.svelte';
  import LogViewerModal from './LogViewerModal.svelte';
  import FileDetailsModal from './FileDetailsModal.svelte';
  import './style.css';

  let catalogs = [];
  let selectedCatalogId = null;
  let mappings = [];
  let scanResults = [];
  
  let isScanning = false;
  let isSyncing = false;
  let isCanceling = false;
  let syncComplete = false;
  let syncProgress = null;
  let syncSummary = null;
  let showSummaryModal = false;
  let scanProgress = null;
  let updateInfo = null;
  let isUpdating = false;
  let updateSuccess = false;
  let updatePlatform = '';
  
  let draggedMappingIndex = null;
  let dragOverIndex = null;

  // Scan Results Filters
  let searchQuery = '';
  let statusFilter = 'changed';

  $: lowerSearchQuery = searchQuery.toLowerCase();
  $: updateStateCount = scanResults.filter(i => i.chosen_action === 'update_state').length;
  $: filteredResults = scanResults.filter(item => {
    let matchesStatus = true;
    if (statusFilter === 'changed') {
      matchesStatus = item.status !== 'unchanged' || (item.chosen_action !== 'skip' && item.chosen_action !== 'update_state');
    } else if (statusFilter !== 'all') {
      matchesStatus = item.status === statusFilter;
    }
    
    if (!matchesStatus) return false;
    
    if (lowerSearchQuery !== '') {
      return item.relative_path.toLowerCase().includes(lowerSearchQuery);
    }
    return true;
  });

  let virtualListEl;
  $: virtualizer = createVirtualizer({
    count: filteredResults.length,
    getScrollElement: () => virtualListEl,
    estimateSize: () => 36, // compact row height
    overscan: 20,
  });
  
  
  // Selection State
  let selectedIndices = new Set();
  let lastSelectedIndex = null;
  let currentFilteredLength = 0;
  
  // Clear selection when filters change
  $: {
    if (filteredResults.length !== currentFilteredLength) {
        selectedIndices = new Set();
        lastSelectedIndex = null;
        currentFilteredLength = filteredResults.length;
    }
  }

  function handleRowClick(event, index) {
    if (event.target.tagName === 'SELECT' || event.target.tagName === 'OPTION' || event.target.tagName === 'INPUT') return;

    if (event.shiftKey && lastSelectedIndex !== null) {
      const start = Math.min(lastSelectedIndex, index);
      const end = Math.max(lastSelectedIndex, index);
      
      if (!event.ctrlKey && !event.metaKey) {
        selectedIndices.clear();
      }
      
      for (let i = start; i <= end; i++) {
        selectedIndices.add(i);
      }
    } else {
      if (selectedIndices.has(index)) {
        selectedIndices.delete(index);
      } else {
        selectedIndices.add(index);
      }
      lastSelectedIndex = index;
    }
    
    selectedIndices = new Set(selectedIndices);
  }

  function toggleAllSelection() {
    if (selectedIndices.size === filteredResults.length && filteredResults.length > 0) {
      selectedIndices = new Set();
    } else {
      selectedIndices = new Set(filteredResults.map((_, i) => i));
    }
    lastSelectedIndex = null;
  }
  
  function applyBulkAction(event) {
    const action = event.target.value;
    if (!action) return;
    
    for (const idx of selectedIndices) {
      if (filteredResults[idx].status !== 'conflict' || action === 'copy_to_dest' || action === 'copy_to_source' || action === 'ignore') {
        filteredResults[idx].chosen_action = action;
      }
    }
    
    scanResults = scanResults; 
    event.target.value = ""; 
  }

  // Modals state
  
  let showCatalogModal = false;
  let editingCatalog = null;
  let catalogModalProcessing = false;
  
  let showMappingModal = false;
  let editingMapping = null;
  let mappingModalProcessing = false;
  let showSettingsModal = false;
  let showHelpModal = false;
  let showHistoryModal = false;
  let showLogViewerModal = false;
  let currentLogId = null;

  let confirmDialog = { show: false, title: '', message: '', isDanger: false, resolve: null, processing: false };
  let showDetailsModal = false;
  let selectedFileDetail = null;
  let alertDialog = { show: false, title: '', message: '' };

  function promptConfirm(title, message, isDanger = true) {
    return new Promise(resolve => {
      confirmDialog = { show: true, title, message, isDanger, resolve, processing: false };
    });
  }

  function handleConfirmClose(confirmed) {
    if (confirmDialog.resolve) confirmDialog.resolve(confirmed);
    confirmDialog = { ...confirmDialog, show: false, resolve: null };
  }

  function promptAlert(title, message) {
    alertDialog = { show: true, title, message };
  }

  function formatStorageType(type) {
    if (!type) return 'Unknown';
    if (type === 'local') return 'Local Disk';
    if (type === 's3') return 'Amazon S3';
    return type.charAt(0).toUpperCase() + type.slice(1);
  }

  let isDarkMode = true; // Default
  let isDryRun = true;   // Default
  let currentSessionId = null;
  let appVersion = '';

  onMount(async () => {
    try {
      loadCatalogs();
      GetVersion().then(v => appVersion = v);
      CheckForUpdate().then(info => {
        if (info && info.available) {
          updateInfo = info;
        }
      }).catch(() => {});

      Events.On("update-available", (ev) => {
        updateInfo = ev.data;
      });
    } catch (err) {}

    // Load UI Preferences from Backend Database
    try {
      const theme = await GetSetting('ui.theme');
      if (theme === 'system' || !theme) {
        isDarkMode = window.matchMedia && window.matchMedia('(prefers-color-scheme: dark)').matches;
      } else {
        isDarkMode = theme === 'dark';
      }

      const dryRun = await GetSetting('ui.dryRun');
      if (dryRun !== undefined && dryRun !== '') {
        isDryRun = dryRun === 'true';
      }
    } catch (e) {
      console.error("Failed to load settings:", e);
    }
    
    // Apply initial theme
    updateTheme();
    
    
    // Load catalogs
    await loadCatalogs();

    Events.On("sync_progress", (ev) => {
      syncProgress = ev.data;
    });
    Events.On("scan-progress", (ev) => {
      const data = ev.data;
      if (data.phase === 'scanning' || data.phase === 'comparing') {
        scanProgress = { 
          ...scanProgress, 
          ...data, 
          srcHashingPath: '', srcHashingProcessed: 0, srcHashingTotal: 0,
          dstHashingPath: '', dstHashingProcessed: 0, dstHashingTotal: 0
        };
      } else {
        scanProgress = { ...scanProgress, ...data };
      }
    });
    Events.On("scan-hashing", (ev) => {
      const data = ev.data;
      if (data.side === 'source') {
        scanProgress = { 
          ...scanProgress, 
          phase: 'hashing',
          srcHashingPath: data.path,
          srcHashingProcessed: data.bytesProcessed,
          srcHashingTotal: data.totalBytes
        };
      } else {
        scanProgress = { 
          ...scanProgress, 
          phase: 'hashing',
          dstHashingPath: data.path,
          dstHashingProcessed: data.bytesProcessed,
          dstHashingTotal: data.totalBytes
        };
      }
    });
  });

  onDestroy(() => {
    Events.Off("sync_progress", "scan-progress", "scan-hashing", "update-available");
  });

  async function performUpdate() {
    isUpdating = true;
    const platform = updateInfo?.platform || '';
    try {
      await PerformUpdate();
      updatePlatform = platform;
      updateSuccess = true;
      updateInfo = null;
    } catch (err) {
      promptAlert("Update Failed", "Failed to perform update: " + err);
    } finally {
      isUpdating = false;
    }
  }

  async function openReleasePage() {
    try {
      await OpenReleasePage();
      updateInfo = null;
    } catch (err) {
      promptAlert("Update Failed", "Failed to open release page: " + err);
    }
  }

  async function loadCatalogs() {
    try {
      catalogs = await ListCatalogs();
      if (catalogs.length > 0 && !selectedCatalogId) {
        // Try to restore the last selected catalog
        const lastIdStr = await GetSetting('ui.lastSelectedCatalogId');
        if (lastIdStr) {
          const lastId = parseInt(lastIdStr, 10);
          if (catalogs.some(c => c.id === lastId)) {
            selectedCatalogId = lastId;
          }
        }
        
        // Fallback to the first catalog if no valid last selection
        if (!selectedCatalogId) {
          selectedCatalogId = catalogs[0].id;
        }
      }
    } catch (e) {
      console.error(e);
    }
  }

  $: if (selectedCatalogId) {
    loadMappings(selectedCatalogId);
    SetSetting('ui.lastSelectedCatalogId', selectedCatalogId.toString()).catch(console.error);
  }

  function selectCatalog(catalog) {
    selectedCatalogId = catalog.id;
  }

  function updateTheme() {
    if (isDarkMode) {
      document.documentElement.setAttribute('data-theme', 'dark');
    } else {
      document.documentElement.removeAttribute('data-theme');
    }
  }

  function toggleTheme() {
    isDarkMode = !isDarkMode;
    SetSetting('ui.theme', isDarkMode ? 'dark' : 'light');
    updateTheme();
  }

  function handleViewLog(e) {
    currentLogId = e.detail.logId;
    showHistoryModal = false;
    showLogViewerModal = true;
  }

  function handleLogViewerClose() {
    showLogViewerModal = false;
    currentLogId = null;
    showHistoryModal = true; // Go back to history
  }

  function toggleDryRun() {
    isDryRun = !isDryRun;
    SetSetting('ui.dryRun', isDryRun.toString());
  }

  function handleSettingsSave() {
    showSettingsModal = false;
  }

  async function loadMappings(catalogId) {
    if (!catalogId) return;
    try {
      mappings = await GetMappings(parseInt(catalogId));
      scanResults = []; // clear results when changing catalog
      syncComplete = false;
      currentSessionId = null;
    } catch (e) {
      console.error(e);
      promptAlert("Error", "Failed to load mappings: " + e);
    }
  }

  $: {
    if (selectedCatalogId) {
      loadMappings(selectedCatalogId);
    }
  }

  $: itemsToProcessCount = scanResults ? scanResults.filter(i => 
    ['copy_to_dest', 'copy_to_source', 'delete_dest', 'delete_source'].includes(i.chosen_action)
  ).length : 0;

  async function startScan() {
    isScanning = true;
    scanProgress = { sourceCount: 0, destCount: 0, phase: 'scanning', mappingIndex: 1, totalMappings: 1, mappingName: '' };
    scanResults = [];
    syncComplete = false;
    currentSessionId = null;
    
    try {
      currentSessionId = await RunScan(parseInt(selectedCatalogId));
      scanResults = await GetScanResults(currentSessionId);
    } catch (e) {
      console.error(e);
      if (!isCanceling && !e.toString().includes("context canceled")) {
        promptAlert("Error", "Failed to start scan: " + e);
      }
    } finally {
      isScanning = false;
      isCanceling = false;
    }
  }

  async function handleCancelSync() {
    if (isCanceling) return;
    isCanceling = true;
    try {
      await CancelSync();
    } catch(e) {
      console.error("Failed to cancel sync", e);
    }
  }

  async function startSync() {
    if (!currentSessionId) return;

    if (!isDryRun) {
      const unresolvedConflicts = scanResults.filter(i => i.status === 'conflict' && i.chosen_action === 'conflict').length;
      if (unresolvedConflicts > 0) {
        alertDialog = {
          show: true,
          title: "Unresolved Conflicts",
          message: `There are ${unresolvedConflicts} unresolved conflict(s). Please resolve or ignore them before syncing.`
        };
        return;
      }

      const destFilesCount = scanProgress.destCount || scanResults.filter(i => i.status !== 'new').length;
      const deleteCount = scanResults.filter(i => i.chosen_action === 'delete_dest').length;
      
      if (destFilesCount > 0 && deleteCount > 0) {
        let threshold = 25;
        try {
          const thresholdStr = await GetSetting('app.deletionThreshold');
          if (thresholdStr) threshold = parseInt(thresholdStr, 10);
        } catch (e) {
          console.error("Failed to load deletion threshold:", e);
        }

        const percentage = Math.round((deleteCount / destFilesCount) * 100);
        if (percentage >= threshold) {
          const confirmed = await promptConfirm(
            "High Deletion Volume Detected",
            `This sync will delete ${deleteCount} of ${destFilesCount} destination files (${percentage}%).\n\nThis exceeds your safety threshold of ${threshold}%. Are you absolutely sure you want to proceed?`,
            true
          );
          if (!confirmed) return;
        }
      }
    }
    
    isSyncing = true;
    
    const itemsToProcess = scanResults.filter(i => 
      ['copy_to_dest', 'copy_to_source', 'delete_dest', 'delete_source'].includes(i.chosen_action)
    );
    const initialTotalItems = itemsToProcess.length;
    const initialTotalBytes = itemsToProcess.reduce((sum, item) => {
      if (item.chosen_action === 'copy_to_dest' || item.chosen_action === 'copy_to_source') {
        return sum + (item.size_bytes || 0);
      }
      return sum;
    }, 0);

    syncProgress = {
      processed_items: 0,
      total_items: initialTotalItems,
      processed_bytes: 0,
      total_bytes: initialTotalBytes,
      current_file: '',
      action: '',
      error: ''
    };
    
    try {
      const overrides = {};
      for (const item of scanResults) {
        overrides[item.id] = item.chosen_action;
      }
      syncSummary = await Sync(currentSessionId, isDryRun, overrides);
      syncComplete = true;
      showSummaryModal = true;
      scanResults = [];
      currentSessionId = null;
    } catch (e) {
      console.error(e);
      if (!isCanceling) {
        promptAlert("Error", "Failed to run sync: " + e);
      }
    } finally {
      isSyncing = false;
      isCanceling = false;
    }
  }

  function getStatusClass(status) {
    if (status === 'new') return 'status-new';
    if (status === 'different') return 'status-different';
    if (status === 'conflict') return 'status-conflict';
    if (status === 'deleted') return 'status-deleted';
    return '';
  }

  function formatBytes(bytes) {
    if (bytes === 0) return '0 B';
    const k = 1024;
    const sizes = ['B', 'KB', 'MB', 'GB', 'TB'];
    const i = Math.floor(Math.log(bytes) / Math.log(k));
    return parseFloat((bytes / Math.pow(k, i)).toFixed(1)) + ' ' + sizes[i];
  }

  async function handleCatalogSave(event) {
    catalogModalProcessing = true;
    const cat = event.detail;
    try {
      const savedId = await SaveCatalog(cat);
      showCatalogModal = false;
      await loadCatalogs();
      if (!selectedCatalogId || savedId !== selectedCatalogId) {
        selectedCatalogId = savedId;
        await loadMappings(savedId);
      }
    } catch (err) {
      promptAlert("Error", "Failed to save catalog: " + err);
    } finally {
      catalogModalProcessing = false;
    }
  }

  function openNewCatalogModal() {
    editingCatalog = null;
    showCatalogModal = true;
  }

  function openEditCatalogModal() {
    editingCatalog = catalogs.find(c => c.id === selectedCatalogId);
    showCatalogModal = true;
  }

  async function handleDeleteCatalog(id) {
    if (!id) return;
    const confirmed = await promptConfirm("Delete Catalog", "Are you sure you want to delete this catalog and all its mappings? This action cannot be undone.", true);
    if (confirmed) {
      // Optimistically close the modal and update UI
      showCatalogModal = false;
      if (selectedCatalogId === id) selectedCatalogId = null;
      catalogs = catalogs.filter(c => c.id !== id);
      
      try {
        await DeleteCatalog(id);
        await loadCatalogs();
      } catch (err) {
        promptAlert("Error", "Failed to delete catalog: " + err);
        // Reload catalogs to revert any incorrect optimistic state
        await loadCatalogs();
      }
    }
  }

  async function handleDuplicateCatalog(id) {
    if (!id) return;
    catalogModalProcessing = true;
    try {
      const newCat = await DuplicateCatalog(id);
      showCatalogModal = false;
      await loadCatalogs();
      selectedCatalogId = newCat.id; // Switch to the duplicated catalog
      await loadMappings(newCat.id);
    } catch (err) {
      promptAlert("Error", "Failed to duplicate catalog: " + err);
    } finally {
      catalogModalProcessing = false;
    }
  }

  async function handleMappingSave(event) {
    const m = event.detail;
    try {
      m.catalog_id = selectedCatalogId;
      const warnings = await ValidateMapping(m);
      if (warnings && warnings.length > 0) {
        let msg = "This mapping has potential overlaps with other mappings:\n\n";
        warnings.forEach(w => msg += `- ${w.description}\n`);
        msg += "\nDo you still want to save it?";
        const confirmed = await promptConfirm("Mapping Overlap Detected", msg, true);
        if (!confirmed) {
          return;
        }
      }

      await SaveMapping(m);
      showMappingModal = false;
      await loadMappings(selectedCatalogId);
    } catch (err) {
      promptAlert("Error", "Failed to save mapping: " + err);
    }
  }

  async function toggleMappingActive(mapping, isActive) {
    try {
      mapping.is_active = isActive;
      await SaveMapping(mapping);
      scanResults = [];
      currentSessionId = null;
      mappings = mappings; // trigger reactivity
    } catch (e) {
      promptAlert("Error", "Failed to update mapping: " + e);
      mapping.is_active = !isActive; // revert
      mappings = mappings;
    }
  }

  function openNewMappingModal() {
    editingMapping = null;
    showMappingModal = true;
  }

  function openEditMappingModal(m) {
    editingMapping = m;
    showMappingModal = true;
  }

  async function handleDeleteMapping(id) {
    const confirmed = await promptConfirm("Delete Mapping", "Are you sure you want to delete this mapping? This action cannot be undone.", true);
    if (confirmed) {
      mappingModalProcessing = true;
      
      // Optimistic UI update
      mappings = mappings.filter(m => m.id !== id);
      showMappingModal = false;

      try {
        await DeleteMapping(id);
      } catch (err) {
        // If the backend fails, we need to reload to get accurate state
        mappings = await GetMappings(parseInt(selectedCatalogId));
        promptAlert("Error", "Failed to delete mapping: " + err);
      } finally {
        mappingModalProcessing = false;
      }
    }
  }

  async function handleDuplicateMapping(id) {
    try {
      mappingModalProcessing = true;
      try {
        const newMap = await DuplicateMapping(id);
        mappings = [...mappings, newMap];
        showMappingModal = false;
      } catch (err) {
        promptAlert("Error", "Failed to duplicate mapping: " + err);
      } finally {
        mappingModalProcessing = false;
      }
    } catch (e) {
      console.error(e);
    }
  }

  function handleDragStart(e, index) {
    draggedMappingIndex = index;
    dragOverIndex = index;
    if (e.dataTransfer) {
      e.dataTransfer.effectAllowed = 'move';
      e.dataTransfer.setData('text/plain', index);
    }
  }

  function handleDragEnter(e, targetIndex) {
    if (draggedMappingIndex === null || dragOverIndex === targetIndex) {
      return;
    }
    dragOverIndex = targetIndex;
  }

  function handleDragEnd(e) {
    draggedMappingIndex = null;
    dragOverIndex = null;
  }

  async function handleDrop(e, targetIndex) {
    e.preventDefault();
    if (draggedMappingIndex === null || targetIndex === null || draggedMappingIndex === targetIndex) {
      draggedMappingIndex = null;
      dragOverIndex = null;
      return;
    }

    const newMappings = [...mappings];
    const [movedItem] = newMappings.splice(draggedMappingIndex, 1);
    newMappings.splice(targetIndex, 0, movedItem);
    mappings = newMappings;
    
    draggedMappingIndex = null;
    dragOverIndex = null;

    const orderedIDs = mappings.map(m => m.id);
    try {
      await ReorderMappings(orderedIDs);
    } catch (err) {
      promptAlert("Error", "Failed to save mapping order: " + err);
      await loadMappings(selectedCatalogId);
    }
  }
</script>

<CatalogModal 
  show={showCatalogModal} 
  catalog={editingCatalog} 
  processing={catalogModalProcessing}
  on:close={() => showCatalogModal = false} 
  on:save={handleCatalogSave} 
  on:delete={(e) => handleDeleteCatalog(e.detail)}
  on:duplicate={(e) => handleDuplicateCatalog(e.detail)}
  on:error={(e) => promptAlert("Error", e.detail)}
/>

<MappingModal
  show={showMappingModal}
  mapping={editingMapping}
  processing={mappingModalProcessing}
  catalogId={selectedCatalogId ? parseInt(selectedCatalogId) : null}
  on:close={() => showMappingModal = false}
  on:save={handleMappingSave}
  on:delete={(e) => handleDeleteMapping(e.detail)}
  on:duplicate={(e) => handleDuplicateMapping(e.detail)}
  on:error={(e) => promptAlert("Error", e.detail)}
/>

<SettingsModal
  show={showSettingsModal}
  on:close={() => showSettingsModal = false}
  on:save={handleSettingsSave}
  on:error={(e) => promptAlert("Error", e.detail)}
  on:success={(e) => promptAlert("Export Successful", e.detail)}
/>

<HelpModal
  bind:show={showHelpModal}
  version={appVersion}
  on:close={() => showHelpModal = false}
/>

<ConfirmModal 
  show={confirmDialog.show} 
  title={confirmDialog.title} 
  message={confirmDialog.message} 
  isDanger={confirmDialog.isDanger}
  processing={confirmDialog.processing}
  on:confirm={() => handleConfirmClose(true)} 
  on:cancel={() => handleConfirmClose(false)} 
/>

<AlertModal 
  show={alertDialog.show} 
  title={alertDialog.title} 
  message={alertDialog.message} 
  on:close={() => alertDialog.show = false} 
/>

<SyncProgressModal
  show={isSyncing}
  data={syncProgress || {}}
  isDryRun={isDryRun}
  isCanceling={isCanceling}
  on:cancel={handleCancelSync}
/>

<SyncSummaryModal
  show={showSummaryModal}
  summary={syncSummary}
  on:close={() => { showSummaryModal = false; syncSummary = null; }}
  on:viewLog={(e) => { showSummaryModal = false; handleViewLog(e); }}
/>

<HistoryModal
  show={showHistoryModal}
  catalogId={selectedCatalogId}
  on:close={() => showHistoryModal = false}
  on:viewLog={handleViewLog}
/>

<LogViewerModal
  show={showLogViewerModal}
  logId={currentLogId}
  mappings={mappings}
  on:close={handleLogViewerClose}
/>

<FileDetailsModal
  show={showDetailsModal}
  item={selectedFileDetail}
  on:close={() => { showDetailsModal = false; selectedFileDetail = null; }}
/>

<ScanProgressModal
  show={isScanning}
  data={scanProgress}
  isCanceling={isCanceling}
  on:cancel={handleCancelSync}
/>

<div id="app">
  <!-- Update Banners -->
  {#if updateInfo && updateInfo.available}
    <div class="banner" style="background: var(--accent-base); color: white; display: flex; justify-content: space-between; align-items: center; z-index: 100;">
      <div style="display: flex; align-items: center; gap: 8px;">
        <Info size={18} />
        A new version ({updateInfo.version}) is available.
      </div>
      <div style="display: flex; gap: 8px; align-items: center;">
        {#if isUpdating}
          <div class="spinner" style="width: 16px; height: 16px; border-color: rgba(255,255,255,0.3); border-top-color: white;"></div>
          <span>Updating...</span>
        {:else if updateInfo.platform === 'linux'}
          <button class="btn" style="background: rgba(255,255,255,0.2); border: none; color: white; padding: 4px 12px; height: auto;" on:click={performUpdate}>Replace Binary</button>
          <button class="btn" style="background: rgba(255,255,255,0.2); border: none; color: white; padding: 4px 12px; height: auto;" on:click={openReleasePage}>Re-install</button>
          <button class="btn" style="background: transparent; border: none; color: white; padding: 4px 12px; height: auto;" on:click={() => updateInfo = null}>Dismiss</button>
        {:else}
          <button class="btn" style="background: rgba(255,255,255,0.2); border: none; color: white; padding: 4px 12px; height: auto;" on:click={performUpdate}>Update Now</button>
          <button class="btn" style="background: transparent; border: none; color: white; padding: 4px 12px; height: auto;" on:click={() => updateInfo = null}>Dismiss</button>
        {/if}
      </div>
    </div>
  {/if}
  
  {#if updateSuccess}
    <div class="banner" style="background: #10b981; color: white; display: flex; justify-content: space-between; align-items: center; z-index: 100;">
      <div style="display: flex; align-items: center; gap: 8px;">
        <CheckCircle size={18} />
        {#if updatePlatform === 'linux'}
          Binary updated! Restart the app to apply changes.
        {:else}
          Installer opened. Follow the prompts to complete the update.
        {/if}
      </div>
      {#if updatePlatform === 'linux'}
        <button class="btn" style="background: rgba(255,255,255,0.2); border: none; color: white; padding: 4px 12px; height: auto;" on:click={RestartApp}>Restart</button>
      {:else}
        <button class="btn" style="background: rgba(255,255,255,0.2); border: none; color: white; padding: 4px 12px; height: auto;" on:click={() => updateSuccess = false}>Dismiss</button>
      {/if}
    </div>
  {/if}

  <!-- Warning Banner for Dry Run -->
  {#if isDryRun}
    <div class="banner">
      <ShieldAlert size={18} />
      DRY RUN MODE IS ACTIVE. No files will actually be modified or deleted.
    </div>
  {/if}

  <!-- Top Bar -->
  <div class="topbar">
    <div class="topbar-left">
      <select class="select-input" bind:value={selectedCatalogId}>
        {#each catalogs as cat}
          <option value={cat.id}>{cat.name}</option>
        {/each}
        {#if catalogs.length === 0}
          <option disabled>No Catalogs Found</option>
        {/if}
      </select>
      <button class="btn-icon" on:click={openEditCatalogModal} disabled={!selectedCatalogId} title="Edit Catalog"><Edit2 size={16} /></button>
      <button class="btn-icon" on:click={openNewCatalogModal} title="New Catalog"><Plus size={16} /></button>
      
      <div style="width: 1px; height: 24px; background: var(--border-color); margin: 0 8px;"></div>

      <button class="btn" on:click={() => showSettingsModal = true}><Settings size={16} /> Global Settings</button>
      <button class="btn-icon" title="Help & Guides" on:click={() => showHelpModal = true}><HelpCircle size={16} /></button>
    </div>
    
    <div class="topbar-right">
      <!-- Dry Run Toggle -->
      <label class="toggle-container" style="margin-right: 16px;">
        <span style="display: flex; align-items: center; gap: 6px;">
          <ShieldAlert size={16} /> Dry Run
        </span>
        <input type="checkbox" class="toggle-input danger" checked={isDryRun} on:change={toggleDryRun}>
        <div class="toggle-switch"></div>
      </label>

      <!-- Theme Toggle -->
      <button class="btn-icon" on:click={toggleTheme} title="Toggle Theme">
        {#if isDarkMode}
          <Sun size={20} />
        {:else}
          <Moon size={20} />
        {/if}
      </button>

      <button class="btn" on:click={() => showHistoryModal = true} disabled={!selectedCatalogId}>
        <History size={16} /> History
      </button>
    </div>
  </div>

  <!-- Workspace -->
  <div class="workspace">
    <!-- Left Sidebar -->
    <div class="sidebar">
      <div class="sidebar-header">
        <h3>Active Mappings</h3>
        <button class="btn-icon" title="Add Mapping" on:click={openNewMappingModal} disabled={!selectedCatalogId}>
          <Plus size={16} />
        </button>
      </div>
      
      <div class="mapping-list">
        {#each mappings as m, i (m.id)}
          <!-- svelte-ignore a11y-click-events-have-key-events -->
          <!-- svelte-ignore a11y-no-static-element-interactions -->
          <div 
            class="mapping-card {dragOverIndex === i ? (draggedMappingIndex !== null && draggedMappingIndex < i ? 'drag-over-bottom' : 'drag-over-top') : ''}" 
            draggable="true"
            on:dragstart={(e) => handleDragStart(e, i)}
            on:dragend={handleDragEnd}
            on:dragover|preventDefault
            on:drop|preventDefault={(e) => handleDrop(e, i)}
            on:dragenter|preventDefault={(e) => handleDragEnter(e, i)}
            on:click={() => openEditMappingModal(m)} 
            style="cursor: grab; opacity: {m.is_active ? 1 : 0.6};"
          >
            <div class="mapping-header" style="display: flex; align-items: center; gap: 10px; margin-bottom: 4px;">
              <input 
                type="checkbox" 
                checked={m.is_active} 
                on:click|stopPropagation 
                on:change={(e) => toggleMappingActive(m, e.target.checked)} 
                style="width: 15px; height: 15px; margin: 0; cursor: pointer; flex-shrink: 0;"
              />
              <div class="mapping-name" style="font-weight: 500; font-size: 0.9rem; white-space: nowrap; overflow: hidden; text-overflow: ellipsis;">
                {m.name || 'Unnamed Mapping'}
              </div>
            </div>
            <div style="font-size: 0.75rem; color: var(--text-secondary); margin-left: 25px; line-height: 1.3;">
              {formatStorageType(m.source_type)} → {formatStorageType(m.destination_type)}
            </div>
          </div>
        {/each}
        {#if mappings.length === 0}
          <div style="text-align: center; color: var(--text-muted); margin-top: 24px; font-size: 0.875rem;">
            No mappings configured for this catalog.
          </div>
        {/if}
      </div>

      <div class="sidebar-footer">
        <button 
          class="btn btn-primary" 
          style="width: 100%; height: 44px; font-size: 1rem;"
          on:click={startScan}
          disabled={isScanning || isSyncing || mappings.filter(m => m.is_active).length === 0}
        >
          {#if isScanning}
            <Search size={18} class="icon-pulse" /> Scanning System...
          {:else}
            <Search size={18} /> Analyze Files
          {/if}
        </button>
      </div>
    </div>

    <!-- Main Area -->
    <div class="main-area">
      {#if isScanning}
        <div class="empty-state">
          <Search size={64} class="icon-pulse" />
          <h2>Scanning files...</h2>
          <p>Comparing source and destination directories to find changes.</p>
        </div>
      {:else if syncComplete}
        <div class="empty-state">
          <CheckCircle size={64} color="var(--success-base)" />
          <h2>Sync Complete</h2>
          <p>All requested actions have been executed successfully.</p>
          <button class="btn" style="margin-top: 16px;" on:click={startScan}>
            Scan Again
          </button>
        </div>
      {:else if scanResults.length > 0}
        <div class="scan-results">
          <div class="results-header">
            <div>
              <h2 style="margin: 0; font-size: 1.25rem;">Synchronization Plan</h2>
              <div style="font-size: 0.875rem; color: var(--text-secondary); margin-top: 4px;">
                Found {scanResults.length} items ({filteredResults.length} showing)
              </div>
            </div>
            
            <div style="display: flex; gap: 12px; flex: 1; max-width: 500px; margin: 0 24px;">
              <div style="position: relative; flex: 1;">
                <Search size={16} style="position: absolute; left: 10px; top: 10px; color: var(--text-muted);" />
                <input 
                  type="text" 
                  class="text-input" 
                  placeholder="Search files..." 
                  bind:value={searchQuery}
                  style="width: 100%; padding-left: 36px; height: 36px;"
                />
              </div>
              <select class="select-input" bind:value={statusFilter} style="height: 36px; padding-top: 0; padding-bottom: 0;">
                <option value="changed">Changed (New/Diff/Del)</option>
                <option value="all">All Items</option>
                <option value="new">New</option>
                <option value="different">Different</option>
                <option value="deleted">Deleted</option>
                <option value="conflict">Conflicts</option>
              </select>
            </div>

            <div>
              <button class="btn btn-primary" on:click={startSync} disabled={isSyncing || (itemsToProcessCount === 0 && updateStateCount === 0)}>
                {#if isSyncing}
                  <Save size={16} /> {isDryRun ? 'Simulating...' : 'Synchronizing...'}
                {:else if itemsToProcessCount === 0 && updateStateCount > 0}
                  <Save size={16} /> {isDryRun ? 'Simulating...' : 'Update Database'}
                {:else}
                  <Play size={16} /> {isDryRun ? 'Run Simulation' : 'Execute Sync'}
                {/if}
              </button>
            </div>
          </div>

          {#if updateStateCount > 0 && statusFilter === 'changed'}
            <div style="margin: 0 0 16px 0; padding: 12px 16px; background: rgba(var(--accent-base-rgb, 59, 130, 246), 0.1); border: 1px solid var(--accent-base); border-radius: var(--radius-md); display: flex; align-items: center; gap: 12px; color: var(--text-primary); font-size: 0.85rem;">
              <ShieldAlert size={18} style="color: var(--accent-base);" />
              <div>
                <strong>{updateStateCount} items</strong> were identical on both sides but missing from the database. Click <strong>Sync</strong> to update their database records instantly without copying.
              </div>
            </div>
          {/if}
          
          <div style="display: flex; flex-direction: column; flex: 1; min-height: 0; background: var(--bg-surface); border: 1px solid var(--border-color); border-radius: var(--radius-md); overflow: hidden;">
            <div style="background: {selectedIndices.size > 0 ? 'rgba(var(--accent-base-rgb, 59, 130, 246), 0.1)' : 'var(--bg-surface)'}; padding: 8px 16px; display: flex; justify-content: space-between; align-items: center; border-bottom: 1px solid var(--border-color); transition: background-color 0.2s;">
              <div style="font-weight: 600; color: {selectedIndices.size > 0 ? 'var(--accent-base)' : 'var(--text-muted)'}; font-size: 0.85rem;">
                {selectedIndices.size} items selected
              </div>
              <div>
                <select class="select-input" on:change={applyBulkAction} disabled={selectedIndices.size === 0} style="height: 28px; padding: 0 8px; font-size: 0.8rem; border-color: {selectedIndices.size > 0 ? 'var(--accent-base)' : 'var(--border-color)'}; opacity: {selectedIndices.size > 0 ? '1' : '0.5'};">
                  <option value="">Set action for selected...</option>
                  <option value="copy_to_dest">Copy to Dest</option>
                  <option value="copy_to_source">Copy to Source</option>
                  <option value="delete_dest">Delete Dest</option>
                  <option value="delete_source">Delete Source</option>
                  <option value="ignore">Ignore</option>
                </select>
              </div>
            </div>

            <div style="display: flex; padding: 8px 16px; border-bottom: 1px solid var(--border-color); font-size: 0.75rem; font-weight: 600; color: var(--text-secondary); text-transform: uppercase; letter-spacing: 0.05em; background: rgba(var(--bg-surface), 0.95); z-index: 10;">
              <div style="width: 32px;">
                <input type="checkbox" 
                       checked={selectedIndices.size > 0 && selectedIndices.size === filteredResults.length}
                       on:click={toggleAllSelection} />
              </div>
              <div style="width: 100px;">State</div>
              <div style="flex: 1;">File Path</div>
              <div style="width: 100px; text-align: right;">Size</div>
              <div style="width: 160px; text-align: right; padding-right: 16px;">Planned Action</div>
            </div>
            
            <div bind:this={virtualListEl} style="overflow-y: auto; flex: 1;">
              <div style="height: {$virtualizer.getTotalSize()}px; width: 100%; position: relative;">
                {#each $virtualizer.getVirtualItems() as virtualRow (virtualRow.index)}
                  {@const item = filteredResults[virtualRow.index]}
                  <div 
                    on:click={(e) => handleRowClick(e, virtualRow.index)}
                    on:keydown={(e) => { if(e.key === 'Enter') handleRowClick(e, virtualRow.index); }}
                    role="button"
                    tabindex="0"
                    style="position: absolute; top: 0; left: 0; width: 100%; height: {virtualRow.size}px; transform: translateY({virtualRow.start}px); display: flex; align-items: center; padding: 0 16px; border-bottom: 1px solid var(--border-color); box-sizing: border-box; background: {selectedIndices.has(virtualRow.index) ? 'rgba(var(--accent-base-rgb, 59, 130, 246), 0.1)' : 'var(--bg-surface)'}; cursor: pointer; user-select: none;"
                  >
                    
                    <div style="width: 32px;">
                      <input type="checkbox" 
                             checked={selectedIndices.has(virtualRow.index)}
                             on:change={(e) => {
                               if (e.target.checked) selectedIndices.add(virtualRow.index);
                               else selectedIndices.delete(virtualRow.index);
                               selectedIndices = new Set(selectedIndices);
                               lastSelectedIndex = virtualRow.index;
                             }} />
                    </div>
                    
                    <div style="width: 100px;">
                      <span class="status-badge {getStatusClass(item.status)}" style="padding: 2px 6px; font-size: 0.7rem;">
                        {item.status}
                      </span>
                    </div>
                    
                    <div style="flex: 1; display: flex; flex-direction: column; overflow: hidden;" title={item.relative_path}>
                      <div style="font-weight: 500; font-size: 0.85rem; color: var(--text-primary); white-space: nowrap; overflow: hidden; text-overflow: ellipsis;">
                        <span style="color: var(--text-muted); margin-right: 6px; font-size: 0.8rem; font-weight: 400;">[{item.mapping_name}]</span>
                        {item.relative_path}
                      </div>
                    </div>
                    
                    <div style="width: 100px; color: var(--text-secondary); text-align: right; font-size: 0.85rem;">
                      {formatBytes(item.size_bytes)}
                    </div>
                    
                    <div style="width: 160px; text-align: right; padding-left: 16px; display: flex; justify-content: flex-end; align-items: center; gap: 8px;">
                      <span style="font-size: 0.8rem; color: var(--text-secondary);">
                        {#if item.chosen_action === 'copy_to_dest'}
                          Copy to Dest
                        {:else if item.chosen_action === 'copy_to_source'}
                          Copy to Source
                        {:else if item.chosen_action === 'delete_dest'}
                          Delete Dest
                        {:else if item.chosen_action === 'delete_source'}
                          Delete Source
                        {:else if item.chosen_action === 'conflict'}
                          Conflict
                        {:else}
                          Ignore
                        {/if}
                      </span>
                      <button 
                        class="btn-icon" 
                        title="View Details"
                        style="padding: 4px; margin-left: 4px; color: var(--text-secondary);"
                        on:click|stopPropagation={() => { selectedFileDetail = item; showDetailsModal = true; }}
                      >
                        <Info size={16} />
                      </button>
                      {#if item.chosen_action === 'copy_to_dest'}
                        <ArrowRight size={18} color="var(--accent-base)" />
                      {:else if item.chosen_action === 'copy_to_source'}
                        <ArrowLeft size={18} color="var(--accent-base)" />
                      {:else if item.chosen_action === 'delete_dest' || item.chosen_action === 'delete_source'}
                        <Trash2 size={18} color="var(--error-base)" />
                      {:else if item.chosen_action === 'conflict'}
                        <AlertCircle size={18} color="var(--warning-base)" />
                      {:else}
                        <Ban size={18} color="var(--text-muted)" />
                      {/if}
                    </div>
                  </div>
                {/each}
              </div>
            </div>
          </div>
        </div>
      {:else}
        <div class="empty-state">
          <ShieldAlert size={64} opacity={0.2} />
          <h2>Workspace Ready</h2>
          <p>Select a catalog and click "Analyze Files" to build a synchronization plan.</p>
        </div>
      {/if}
    </div>
  </div>
</div>
