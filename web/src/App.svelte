<script>
  import { onMount } from 'svelte';
  import { ListCatalogs, GetMappings, RunScan, GetScanResults, Sync, GetSetting, SetSetting, SaveCatalog, DeleteCatalog, SaveMapping, DeleteMapping } from '../wailsjs/go/main/App.js';
  import { Settings, Plus, Play, CheckCircle, Save, XCircle, Search, Moon, Sun, ShieldAlert, ArrowRight, CornerDownRight, Edit2, Trash2 } from 'lucide-svelte';
  import CatalogModal from './CatalogModal.svelte';
  import MappingModal from './MappingModal.svelte';
  import './style.css';

  let catalogs = [];
  let selectedCatalogId = null;
  let mappings = [];
  let scanResults = [];
  
  let isScanning = false;
  let isSyncing = false;
  let syncComplete = false;
  
  // Modals state
  let showCatalogModal = false;
  let editingCatalog = null;
  
  let showMappingModal = false;
  let editingMapping = null;

  let isDarkMode = true; // Default
  let isDryRun = true;   // Default
  let currentSessionId = null;

  onMount(async () => {
    // Load UI Preferences from Backend Database
    try {
      const dbDarkMode = await GetSetting('ui.darkMode');
      if (dbDarkMode !== "") isDarkMode = dbDarkMode === 'true';
      
      const dbDryRun = await GetSetting('ui.dryRun');
      if (dbDryRun !== "") isDryRun = dbDryRun === 'true';
    } catch (e) {
      console.error("Failed to load settings:", e);
    }
    
    // Apply initial theme
    updateTheme();
    
    // Load catalogs
    await loadCatalogs();
  });

  async function loadCatalogs() {
    try {
      catalogs = await ListCatalogs();
      if (catalogs.length > 0 && !selectedCatalogId) {
        selectedCatalogId = catalogs[0].id;
      }
    } catch (e) {
      console.error(e);
    }
  }

  $: if (selectedCatalogId) {
    loadMappings(selectedCatalogId);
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
    SetSetting('ui.darkMode', isDarkMode.toString());
    updateTheme();
  }

  function toggleDryRun() {
    isDryRun = !isDryRun;
    SetSetting('ui.dryRun', isDryRun.toString());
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
    } finally {
      isScanning = false;
    }
  }

  async function startSync() {
    if (!currentSessionId) return;
    
    isSyncing = true;
    try {
      await Sync(currentSessionId, isDryRun);
      syncComplete = true;
      scanResults = [];
      currentSessionId = null;
    } catch (e) {
      console.error(e);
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
      alert("Failed to save catalog: " + err);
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

  async function handleDeleteCatalog() {
    if (!selectedCatalogId) return;
    if (confirm("Are you sure you want to delete this catalog and all its mappings?")) {
      try {
        await DeleteCatalog(selectedCatalogId);
        selectedCatalogId = null;
        await loadCatalogs();
      } catch (err) {
        alert("Failed to delete catalog: " + err);
      }
    }
  }

  async function handleMappingSave(event) {
    try {
      await SaveMapping(event.detail);
      showMappingModal = false;
      await loadMappings(selectedCatalogId);
    } catch (err) {
      alert("Failed to save mapping: " + err);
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
    if (confirm("Are you sure you want to delete this mapping?")) {
      try {
        await DeleteMapping(id);
        await loadMappings(selectedCatalogId);
      } catch (err) {
        alert("Failed to delete mapping: " + err);
      }
    }
  }
</script>

<CatalogModal 
  show={showCatalogModal} 
  catalog={editingCatalog} 
  on:close={() => showCatalogModal = false} 
  on:save={handleCatalogSave} 
/>

<MappingModal
  show={showMappingModal}
  mapping={editingMapping}
  catalogId={selectedCatalogId}
  on:close={() => showMappingModal = false}
  on:save={handleMappingSave}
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
      <button class="btn" on:click={openNewCatalogModal}><Plus size={16} /> New Catalog</button>
      <button class="btn-icon" on:click={openEditCatalogModal} disabled={!selectedCatalogId} title="Edit Catalog"><Edit2 size={16} /></button>
      <button class="btn-icon" on:click={handleDeleteCatalog} disabled={!selectedCatalogId} title="Delete Catalog" style="color: #e81123;"><Trash2 size={16} /></button>
      <button class="btn"><Settings size={16} /> Settings</button>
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
          <div class="mapping-card">
            <div class="mapping-header" style="display: flex; justify-content: space-between; align-items: flex-start;">
              <div class="mapping-path" style="word-break: break-all;">{m.source_path}</div>
              <div style="display: flex; gap: 4px; flex-shrink: 0;">
                <button class="btn-icon" style="padding: 2px;" on:click={() => openEditMappingModal(m)}><Edit2 size={14} /></button>
                <button class="btn-icon" style="padding: 2px; color: #e81123;" on:click={() => handleDeleteMapping(m.id)}><Trash2 size={14} /></button>
              </div>
            </div>
            <div class="mapping-dest">
              <CornerDownRight size={14} color="var(--text-secondary)" />
              {m.destination_path}
            </div>
            <div class="mapping-strategy">{m.comparison_strategy.replace(/_/g, ' ')}</div>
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
                Found {scanResults.length} items that require attention
              </div>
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
                {#each scanResults as item}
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
