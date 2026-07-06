<script>
  import { onMount } from 'svelte';
  import { ListCatalogs, GetMappings, RunScan, GetScanResults, Sync } from '../wailsjs/go/main/App.js';
  import { Settings, Plus, Play, CheckCircle, Save, XCircle, Search } from 'lucide-svelte';
  import './style.css';

  let catalogs = [];
  let selectedCatalogId = null;
  let mappings = [];
  let scanResults = [];
  
  let isScanning = false;
  let isSyncing = false;
  let syncComplete = false;

  onMount(async () => {
    // Load catalogs
    try {
      catalogs = await ListCatalogs();
      if (catalogs.length > 0) {
        selectedCatalogId = catalogs[0].id;
        await loadMappings(selectedCatalogId);
      }
    } catch (e) {
      console.error(e);
    }
  });

  async function loadMappings(catalogId) {
    if (!catalogId) return;
    try {
      mappings = await GetMappings(parseInt(catalogId));
      scanResults = []; // clear results when changing catalog
      syncComplete = false;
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
    
    try {
      const previewId = await RunScan(parseInt(selectedCatalogId));
      scanResults = await GetScanResults(previewId);
    } catch (e) {
      console.error(e);
    } finally {
      isScanning = false;
    }
  }

  async function startSync() {
    isSyncing = true;
    try {
      await Sync("dummy-preview-id");
      syncComplete = true;
      scanResults = [];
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
</script>

<div id="app">
  <!-- Top Bar -->
  <div class="topbar">
    <div class="topbar-left">
      <select class="select-catalog" bind:value={selectedCatalogId}>
        {#each catalogs as cat}
          <option value={cat.id}>{cat.name}</option>
        {/each}
      </select>
      <button class="btn"><Plus size={16} /> New Catalog</button>
      <button class="btn"><Settings size={16} /> Settings</button>
    </div>
    <div>
      <button class="btn">History</button>
    </div>
  </div>

  <!-- Workspace -->
  <div class="workspace">
    <!-- Left Sidebar -->
    <div class="sidebar">
      <div class="sidebar-header">
        <h3 style="margin: 0; font-size: 0.875rem; text-transform: uppercase; color: var(--text-secondary);">Mappings</h3>
        <button class="btn"><Plus size={14} /> Add</button>
      </div>
      
      <div class="mapping-list">
        {#each mappings as m}
          <div class="mapping-card">
            <div class="mapping-header">
              <input type="checkbox" checked />
              <div class="mapping-path">{m.source_path}</div>
            </div>
            <div class="mapping-dest">→ {m.destination_path}</div>
            <div class="mapping-dest" style="margin-top: 4px; font-weight: 600;">{m.comparison_strategy}</div>
          </div>
        {/each}
        {#if mappings.length === 0}
          <div style="text-align: center; color: var(--text-secondary); margin-top: 24px;">
            No mappings configured.
          </div>
        {/if}
      </div>

      <div class="sidebar-footer">
        <button 
          class="btn btn-primary" 
          style="width: 100%; justify-content: center;"
          on:click={startScan}
          disabled={isScanning || isSyncing}
        >
          {#if isScanning}
            <Search size={16} /> Scanning...
          {:else}
            <Search size={16} /> Scan Files
          {/if}
        </button>
      </div>
    </div>

    <!-- Main Area -->
    <div class="main-area">
      {#if isScanning}
        <div class="empty-state">
          <Search size={48} />
          <h2>Scanning files...</h2>
          <p>Comparing source and destination...</p>
        </div>
      {:else if syncComplete}
        <div class="empty-state">
          <CheckCircle size={48} color="var(--success-color)" />
          <h2>Sync Complete</h2>
          <p>All files have been successfully synchronized.</p>
        </div>
      {:else if scanResults.length > 0}
        <div class="scan-results">
          <div class="results-header">
            <div>
              <h2 style="margin: 0;">Scan Results</h2>
              <div style="font-size: 0.875rem; color: var(--text-secondary); margin-top: 4px;">Found {scanResults.length} items to sync</div>
            </div>
            <div>
              <button class="btn btn-primary" on:click={startSync} disabled={isSyncing}>
                {#if isSyncing}
                  <Save size={16} /> Syncing...
                {:else}
                  <Play size={16} /> Start Sync
                {/if}
              </button>
            </div>
          </div>
          
          <div class="table-container">
            <table>
              <thead>
                <tr>
                  <th>Status</th>
                  <th>File Path</th>
                  <th>Action</th>
                  <th>Size</th>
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
                    <td style="font-weight: 500;">{item.relative_path}</td>
                    <td>
                      {#if item.status === 'conflict'}
                        <select class="action-select" style="border-color: var(--danger-color);">
                          <option>Resolve Conflict...</option>
                          <option value="copy_to_dest">Keep Source</option>
                          <option value="copy_to_source">Keep Destination</option>
                          <option value="ignore">Ignore</option>
                        </select>
                      {:else}
                        <select class="action-select" bind:value={item.chosen_action}>
                          <option value="copy_to_dest">→ Copy to Dest</option>
                          <option value="copy_to_source">← Copy to Source</option>
                          <option value="delete_dest">Delete Dest</option>
                          <option value="ignore">Ignore</option>
                        </select>
                      {/if}
                    </td>
                    <td style="color: var(--text-secondary);">
                      {(item.size_bytes / 1024).toFixed(1)} KB
                    </td>
                  </tr>
                {/each}
              </tbody>
            </table>
          </div>
        </div>
      {:else}
        <div class="empty-state">
          <Play size={48} opacity={0.5} />
          <h2>Ready to Sync</h2>
          <p>Click "Scan Files" to see what has changed.</p>
        </div>
      {/if}
    </div>
  </div>
</div>
