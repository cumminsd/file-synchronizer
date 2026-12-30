<script>
  import { createEventDispatcher } from 'svelte';
  import { X, FolderSearch, HelpCircle, Plus, Trash2 } from 'lucide-svelte';
  import { SelectDirectory } from '../bindings/synchronizer/app.js';

  export let show = false;
  export let mapping = null;
  export let processing = false;
  export let catalogId = null;

  const dispatch = createEventDispatcher();

  let formData = {
    id: 0,
    catalog_id: 0,
    source_type: 'local',
    source_path: '',
    destination_type: 'local',
    destination_path: '',
    destination_credentials: {},
    comparison_strategy: 'size_and_date',
    is_active: true,
    filters: []
  };

  let showFilterHelp = false;

  $: onShowChange(show);

  function onShowChange(isVisible) {
    if (isVisible) {
      if (mapping) {
        formData = JSON.parse(JSON.stringify(mapping));
        if (!formData.filters) {
          formData.filters = [];
        }
        if (!formData.source_credentials) formData.source_credentials = {};
        if (!formData.destination_credentials) formData.destination_credentials = {};
      } else {
        formData = {
          id: 0,
          catalog_id: catalogId || 0,
          name: '',
          source_type: 'local',
          source_path: '',
          destination_type: 'local',
          destination_path: '',
          source_credentials: {},
          destination_credentials: {},
          comparison_strategy: 'size_and_date',
          is_active: true,
          filters: []
        };
      }
    }
  }

  function addFilter() {
    const current = Array.isArray(formData.filters) ? formData.filters : [];
    formData = {
      ...formData,
      filters: [...current, { mode: 'exclude', kind: 'glob', pattern: '' }]
    };
  }

  function removeFilter(index) {
    const current = Array.isArray(formData.filters) ? formData.filters : [];
    formData = {
      ...formData,
      filters: current.filter((_, i) => i !== index)
    };
  }

  function handleClose() {
    dispatch('close');
  }

  function handleSave() {
    if (!formData.source_path || !formData.destination_path) {
      dispatch('error', "Source and Destination paths are required.");
      return;
    }
    const payload = {
      ...formData,
      filters: (formData.filters || []).map(f => ({
        mode: f.mode,
        kind: f.kind,
        pattern: f.pattern
      }))
    };
    dispatch('save', payload);
  }

  async function handleBrowse(type) {
    try {
      const path = await SelectDirectory();
      if (path) {
        if (type === 'source') {
          formData.source_path = path;
        } else if (type === 'destination') {
          formData.destination_path = path;
        }
      }
    } catch (err) {
      dispatch('error', "Failed to open folder picker: " + err);
    }
  }
</script>

{#if show}
  <div class="modal-backdrop" on:click|self={handleClose}>
    <div class="modal-content">
      <div class="modal-header">
        <h2>{mapping ? 'Edit Mapping' : 'New Mapping'}</h2>
        <button class="btn-icon" on:click={handleClose}>
          <X size={20} />
        </button>
      </div>
      
      <div class="modal-body">
        <div class="form-row" style="align-items: flex-end; margin-bottom: 16px;">
          <div class="form-group" style="flex: 1;">
            <label for="mappingName">Mapping Name</label>
            <input type="text" id="mappingName" class="text-input" bind:value={formData.name} placeholder="e.g., Documents Backup" style="width: 100%;" />
          </div>
          <div class="form-group" style="margin-left: 16px;">
            <label style="display: flex; align-items: center; gap: 8px; cursor: pointer; height: 38px;">
              <input type="checkbox" bind:checked={formData.is_active} style="margin: 0; width: 16px; height: 16px; cursor: pointer;" />
              <span>Active</span>
            </label>
          </div>
        </div>

        <div class="form-row">
          <div class="form-group" style="flex: 1;">
            <label for="src-type">Source Type</label>
            <select id="src-type" class="select-input" bind:value={formData.source_type} style="width: 100%;">
              <option value="local">Local Disk</option>
              <option value="s3">S3 / S3-Compatible</option>
              <option value="googledrive">Google Drive</option>
              <option value="dropbox">Dropbox</option>
            </select>
          </div>
          <div class="form-group" style="flex: 2;">
            <label for="src-path">Source Path <span style="color: #e81123;">*</span></label>
            <div style="display: flex; gap: 8px;">
              <input 
                id="src-path" 
                type="text" 
                class="text-input" 
                bind:value={formData.source_path} 
                placeholder="/home/user/Documents" 
              />
              {#if formData.source_type === 'local'}
                <button class="btn" title="Browse Folder" on:click={() => handleBrowse('source')}>
                  <FolderSearch size={16} />
                </button>
              {/if}
            </div>
            {#if formData.source_type === 's3'}
              <div style="display: flex; gap: 8px; margin-top: 8px;">
                <input type="text" class="text-input" bind:value={formData.source_credentials.region} placeholder="Region (e.g. us-east-1)" style="flex: 1;" />
                <input type="text" class="text-input" bind:value={formData.source_credentials.endpoint} placeholder="Custom Endpoint URL (Optional)" style="flex: 2;" />
              </div>
              <div style="display: flex; gap: 8px; margin-top: 8px;">
                <input type="text" class="text-input" bind:value={formData.source_credentials.access_key} placeholder="Access Key" style="flex: 1;" />
                <input type="password" class="text-input" bind:value={formData.source_credentials.secret_key} placeholder="Secret Key (Leave blank to keep existing)" style="flex: 1;" />
              </div>
            {/if}
            {#if formData.source_type === 'googledrive'}
              <div style="margin-top: 8px;">
                <textarea class="text-input" bind:value={formData.source_credentials.credentials_json} placeholder="Service Account JSON credentials (or OAuth token if supported)" style="width: 100%; height: 60px;"></textarea>
              </div>
            {/if}
            {#if formData.source_type === 'dropbox'}
              <div style="margin-top: 8px;">
                <input type="password" class="text-input" bind:value={formData.source_credentials.access_token} placeholder="Dropbox Access Token" style="width: 100%;" />
              </div>
            {/if}
          </div>
        </div>

        <div class="form-row">
          <div class="form-group" style="flex: 1;">
            <label for="dst-type">Dest Type</label>
            <select id="dst-type" class="select-input" bind:value={formData.destination_type} style="width: 100%;">
              <option value="local">Local Disk</option>
              <option value="s3">S3 / S3-Compatible</option>
              <option value="googledrive">Google Drive</option>
              <option value="dropbox">Dropbox</option>
            </select>
          </div>
          <div class="form-group" style="flex: 2;">
            <label for="dst-path">Dest Path <span style="color: #e81123;">*</span></label>
            <div style="display: flex; gap: 8px;">
              <input 
                id="dst-path" 
                type="text" 
                class="text-input" 
                bind:value={formData.destination_path} 
                placeholder="/media/backup/Documents" 
              />
              {#if formData.destination_type === 'local'}
                <button class="btn" title="Browse Folder" on:click={() => handleBrowse('destination')}>
                  <FolderSearch size={16} />
                </button>
              {/if}
            </div>
            {#if formData.destination_type === 's3'}
              <div style="display: flex; gap: 8px; margin-top: 8px;">
                <input type="text" class="text-input" bind:value={formData.destination_credentials.region} placeholder="Region (e.g. us-east-1)" style="flex: 1;" />
                <input type="text" class="text-input" bind:value={formData.destination_credentials.endpoint} placeholder="Custom Endpoint URL (Optional)" style="flex: 2;" />
              </div>
              <div style="display: flex; gap: 8px; margin-top: 8px;">
                <input type="text" class="text-input" bind:value={formData.destination_credentials.access_key} placeholder="Access Key" style="flex: 1;" />
                <input type="password" class="text-input" bind:value={formData.destination_credentials.secret_key} placeholder="Secret Key (Leave blank to keep existing)" style="flex: 1;" />
              </div>
            {/if}
            {#if formData.destination_type === 'googledrive'}
              <div style="margin-top: 8px;">
                <textarea class="text-input" bind:value={formData.destination_credentials.credentials_json} placeholder="Service Account JSON credentials (or OAuth token if supported)" style="width: 100%; height: 60px;"></textarea>
              </div>
            {/if}
            {#if formData.destination_type === 'dropbox'}
              <div style="margin-top: 8px;">
                <input type="password" class="text-input" bind:value={formData.destination_credentials.access_token} placeholder="Dropbox Access Token" style="width: 100%;" />
              </div>
            {/if}
          </div>
        </div>

        <div class="form-group">
          <label for="compare-strat">Comparison Strategy</label>
          <select id="compare-strat" class="select-input" bind:value={formData.comparison_strategy} style="width: 100%;">
            <option value="size_and_date">Modification Time & Size</option>
            <option value="size_only">Size Only</option>
            <option value="checksum">Checksum (Slower)</option>
          </select>
          {#if formData.comparison_strategy === 'size_and_date' && (formData.source_type === 's3' || formData.destination_type === 's3')}
            <div style="margin-top: 8px; padding: 8px; background: rgba(255, 193, 7, 0.1); border: 1px solid #ffc107; border-radius: 4px; color: #ffb84d; font-size: 13px;">
              <strong>Note:</strong> S3 does not preserve original modification times (it only records upload time). "Modification Time & Size" may be unreliable. Consider using "Size Only" or "Checksum".
            </div>
          {/if}
        </div>
        <div class="form-group" style="margin-top: 16px;">
          <div style="display: flex; justify-content: space-between; align-items: center; padding-bottom: 8px; border-bottom: 1px solid var(--border-color);">
            <div style="display: flex; align-items: center; gap: 8px;">
              <h3 style="margin: 0; font-size: 14px; color: var(--text-primary);">Per-Mapping Filters</h3>
              <button class="btn-icon" on:click={() => showFilterHelp = !showFilterHelp} title="Filter Help" style="padding: 2px;">
                <HelpCircle size={16} color="var(--text-secondary)" />
              </button>
            </div>
            <button type="button" class="btn" on:click|preventDefault={addFilter} style="padding: 4px 8px; font-size: 12px;">
              <Plus size={14} /> Add Rule
            </button>
          </div>

          {#if showFilterHelp}
            <div style="background: var(--bg-surface-hover); border-radius: 6px; padding: 12px; margin-top: 8px; font-size: 13px; color: var(--text-secondary); border: 1px solid var(--accent-glass);">
              <strong>Filter Types:</strong>
              <ul style="margin: 4px 0 0 16px; padding: 0;">
                <li><strong>Folder (dir_anywhere):</strong> Matches any directory named exactly this. Example: <code>node_modules</code></li>
                <li><strong>File Pattern (glob):</strong> Matches files using wildcards. Example: <code>*.tmp</code> or <code>**/*.log</code></li>
                <li><strong>Exact Path (anchored_path):</strong> Matches an exact relative path. Example: <code>/build/output.bin</code></li>
              </ul>
              <p style="margin: 8px 0 0 0;">Excludes run first, then includes run to re-allow specific subsets.</p>
            </div>
          {/if}

          <div style="display: flex; flex-direction: column; gap: 8px; margin-top: 12px; max-height: 200px; overflow-y: auto;">
            {#if formData.filters}
              {#each formData.filters as filter, index}
                <div style="display: flex; gap: 8px; align-items: center;">
                  <select class="select-input" bind:value={filter.mode} style="width: 100px;">
                    <option value="exclude">Exclude</option>
                    <option value="include">Include</option>
                  </select>
                  <select class="select-input" bind:value={filter.kind} style="width: 130px;">
                    <option value="dir_anywhere">Folder</option>
                    <option value="glob">File Pattern</option>
                    <option value="anchored_path">Exact Path</option>
                  </select>
                  <input 
                    type="text" 
                    class="text-input" 
                    bind:value={filter.pattern} 
                    placeholder="e.g. node_modules" 
                    style="flex: 1;"
                  />
                  <button type="button" class="btn-icon" on:click|preventDefault={() => removeFilter(index)} style="color: #e81123;">
                    <Trash2 size={16} />
                  </button>
                </div>
              {/each}
            {/if}
            {#if !formData.filters || formData.filters.length === 0}
              <div style="text-align: center; color: var(--text-muted); font-size: 13px; padding: 16px 0;">
                No custom filters for this mapping. All files will be processed.
              </div>
            {/if}
          </div>
        </div>
      </div>

      <div class="modal-footer" style="display: flex; justify-content: space-between;">
        <div style="display: flex; gap: 8px;">
          {#if formData.id !== 0}
            <button class="btn" on:click={() => dispatch('delete', formData.id)} style="color: #e81123; border-color: rgba(232, 17, 35, 0.3);" disabled={processing}>
              Delete Mapping
            </button>
            <button class="btn" on:click={() => dispatch('duplicate', formData.id)} disabled={processing}>
              Duplicate
            </button>
          {/if}
        </div>
        <div style="display: flex; gap: 8px;">
          <button class="btn" on:click={handleClose} disabled={processing}>Cancel</button>
          <button class="btn btn-primary" on:click={handleSave} disabled={processing}>
            {processing ? 'Processing...' : 'Save Mapping'}
          </button>
        </div>
      </div>
    </div>
  </div>
{/if}
