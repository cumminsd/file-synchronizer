<script>
  import { onMount, onDestroy } from 'svelte';
  import { ListCatalogs, GetMappings, RunScan, GetScanResults, Sync, CancelSync, GetSetting, SetSetting, SaveCatalog, DeleteCatalog, SaveMapping, DeleteMapping } from '../wailsjs/go/main/App.js';
  import { EventsOn, EventsOff } from '../wailsjs/runtime/runtime.js';
  import { Settings, Plus, Play, CheckCircle, Save, XCircle, Search, Moon, Sun, ShieldAlert, ArrowRight, CornerDownRight, Edit2, Trash2 } from 'lucide-svelte';
  import CatalogModal from './CatalogModal.svelte';
  import MappingModal from './MappingModal.svelte';
  import SettingsModal from './SettingsModal.svelte';
  import ConfirmModal from './ConfirmModal.svelte';
  import AlertModal from './AlertModal.svelte';
  import SyncProgressModal from './SyncProgressModal.svelte';
  import SyncSummaryModal from './SyncSummaryModal.svelte';
  import './style.css';

  let catalogs = [];
  let selectedCatalogId = null;
  let mappings = [];
  let scanResults = [];
  
  let isScanning = false;
  let isSyncing = false;
  let syncComplete = false;
  let syncProgress = null;
  let syncSummary = null;
  let showSummaryModal = false;
  
  // Scan Results Filters
  let searchQuery = '';
  let statusFilter = 'all';

  $: filteredResults = scanResults.filter(item => {
    const matchesSearch = item.relative_path.toLowerCase().includes(searchQuery.toLowerCase());
    const matchesStatus = statusFilter === 'all' || item.status === statusFilter;
    return matchesSearch && matchesStatus;
  });
  
  // Modals state
  
  let showCatalogModal = false;
  let editingCatalog = null;
  
  let showMappingModal = false;
  let editingMapping = null;

  let showSettingsModal = false;

  let confirmDialog = { show: false, title: '', message: '', isDanger: false, resolve: null };
  let alertDialog = { show: false, title: '', message: '' };

  function promptConfirm(title, message, isDanger = true) {
    return new Promise(resolve => {
      confirmDialog = { show: true, title, message, isDanger, resolve };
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

  onMount(async () => {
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

    // Listen for sync progress events
    EventsOn("sync_progress", (data) => {
      syncProgress = data;
    });
  });

  onDestroy(() => {
    EventsOff("sync_progress");
  });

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

  async function startScan() {
    isScanning = true;
    scanResults = [];
    syncComplete = false;
    currentSessionId = null;
    
    try {
      currentSessionId = await RunScan(parseInt(selectedCatalogId));
      scanResults = await GetScanResults(currentSessionId);
    } catch (e) {
      console.error(e);
      promptAlert("Error", "Failed to start scan: " + e);
    } finally {
      isScanning = false;
    }
  }

  async function handleCancelSync() {
    try {
      await CancelSync();
    } catch(e) {
      console.error("Failed to cancel sync", e);
    }
  }

  async function startSync() {
    if (!currentSessionId) return;
    
    isSyncing = true;
    syncProgress = {
      processed_items: 0,
      total_items: scanResults.length,
      current_file: '',
      action: '',
      error: ''
    };
    
    try {
      syncSummary = await Sync(currentSessionId, isDryRun);
      syncComplete = true;
      showSummaryModal = true;
      scanResults = [];
      currentSessionId = null;
    } catch (e) {
      console.error(e);
      promptAlert("Error", "Failed to run sync: " + e);
    } finally {
      isSyncing = false;
    }
  }

  function getStatusClass(status) {
    if (status === 'new') return 'status-new';
    if (status === 'different') return 'status-different';
    if (status === 'conflict') return 'status-conflict';
    if (status === 'deleted') return 'status-deleted';
    return '';
  }

  async function handleCatalogSave(event) {
    try {
      const savedCatalog = await SaveCatalog(event.detail);
      showCatalogModal = false;
      await loadCatalogs(); // Refresh the list
      selectCatalog(savedCatalog);
    } catch (err) {
      promptAlert("Error", "Failed to save catalog: " + err);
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
      try {
        await DeleteCatalog(id);
        if (selectedCatalogId === id) selectedCatalogId = null;
        showCatalogModal = false;
        await loadCatalogs();
      } catch (err) {
        promptAlert("Error", "Failed to delete catalog: " + err);
      }
    }
  }

  async function handleMappingSave(event) {
    const m = event.detail;
    try {
      // Force the catalog ID to ensure it is never lost
      m.catalog_id = selectedCatalogId;
      await SaveMapping(m);
      showMappingModal = false;
      await loadMappings(selectedCatalogId);
    } catch (err) {
      promptAlert("Error", "Failed to save mapping: " + err);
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
      try {
        await DeleteMapping(id);
        showMappingModal = false;
        await loadMappings(selectedCatalogId);
      } catch (err) {
        promptAlert("Error", "Failed to delete mapping: " + err);
      }
    }
  }
</script>

<CatalogModal 
  show={showCatalogModal} 
  catalog={editingCatalog} 
  on:close={() => showCatalogModal = false} 
  on:save={handleCatalogSave} 
  on:delete={(e) => handleDeleteCatalog(e.detail)}
  on:error={(e) => promptAlert("Error", e.detail)}
/>

<MappingModal
  show={showMappingModal}
  mapping={editingMapping}
  catalogId={selectedCatalogId}
  on:close={() => showMappingModal = false}
  on:save={handleMappingSave}
  on:delete={(e) => handleDeleteMapping(e.detail)}
  on:error={(e) => promptAlert("Error", e.detail)}
/>

<SettingsModal
  show={showSettingsModal}
  on:close={() => showSettingsModal = false}
  on:save={handleSettingsSave}
  on:error={(e) => promptAlert("Error", e.detail)}
/>

<ConfirmModal 
  show={confirmDialog.show} 
  title={confirmDialog.title} 
  message={confirmDialog.message} 
  isDanger={confirmDialog.isDanger} 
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
  on:cancel={handleCancelSync}
/>

<SyncSummaryModal
  show={showSummaryModal}
  summary={syncSummary}
  on:close={() => showSummaryModal = false}
/>

<div id="app">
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
      <button class="btn-icon" on:click={openEditCatalogModal} disabled={!selectedCatalogId} title="Catalog Settings"><Settings size={16} /></button>
      
      <div style="width: 1px; height: 24px; background: var(--border-color); margin: 0 8px;"></div>
      
      <button class="btn" on:click={openNewCatalogModal}><Plus size={16} /> New Catalog</button>
      
      <div style="width: 1px; height: 24px; background: var(--border-color); margin: 0 8px;"></div>

      <button class="btn" on:click={() => showSettingsModal = true}><Settings size={16} /> Global Settings</button>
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

      <button class="btn">History</button>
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
        {#each mappings as m}
          <div class="mapping-card" on:click={() => openEditMappingModal(m)} style="cursor: pointer;">
            <div class="mapping-header" style="display: flex; justify-content: space-between; align-items: center;">
              <div class="mapping-name" style="font-weight: 500; font-size: 0.95rem;">
                {m.name || 'Unnamed Mapping'}
              </div>
            </div>
            <div style="margin-top: 6px; font-size: 0.8rem; color: var(--text-secondary);">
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
          disabled={isScanning || isSyncing || mappings.length === 0}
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
              <select class="select-input" bind:value={statusFilter} style="height: 36px;">
                <option value="all">All Items</option>
                <option value="new">New</option>
                <option value="modified">Modified</option>
                <option value="deleted">Deleted</option>
                <option value="conflict">Conflicts</option>
              </select>
            </div>

            <div>
              <button class="btn btn-primary" on:click={startSync} disabled={isSyncing}>
                {#if isSyncing}
                  <Save size={16} /> {isDryRun ? 'Simulating...' : 'Synchronizing...'}
                {:else}
                  <Play size={16} /> {isDryRun ? 'Run Simulation' : 'Execute Sync'}
                {/if}
              </button>
            </div>
          </div>
          
          <div class="table-container">
            <table>
              <thead>
                <tr>
                  <th>State</th>
                  <th>File Path</th>
                  <th>Size</th>
                  <th>Planned Action</th>
                </tr>
              </thead>
              <tbody>
                {#each filteredResults as item}
                  <tr>
                    <td>
                      <span class="status-badge {getStatusClass(item.status)}">
                        {item.status}
                      </span>
                    </td>
                    <td style="font-weight: 500; color: var(--text-primary);">{item.relative_path}</td>
                    <td style="color: var(--text-secondary);">
                      {(item.size_bytes / 1024).toFixed(1)} KB
                    </td>
                    <td>
                      {#if item.status === 'conflict'}
                        <select class="action-select" style="border-color: var(--warning-base);">
                          <option disabled selected>Resolve Conflict...</option>
                          <option value="copy_to_dest">Overwrite Destination</option>
                          <option value="copy_to_source">Overwrite Source</option>
                          <option value="ignore">Ignore</option>
                        </select>
                      {:else}
                        <select class="action-select" bind:value={item.chosen_action}>
                          <option value="copy_to_dest">Copy to Dest</option>
                          <option value="copy_to_source">Copy to Source</option>
                          <option value="delete_dest">Delete Dest</option>
                          <option value="delete_source">Delete Source</option>
                          <option value="ignore">Ignore</option>
                        </select>
                      {/if}
                    </td>
                  </tr>
                {/each}
              </tbody>
            </table>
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
