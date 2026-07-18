<script>
  import { createEventDispatcher, onMount } from 'svelte';
  import { X, Plus, Trash2, HelpCircle } from 'lucide-svelte';

  export let show = false;
  export let catalog = null;
  export let processing = false;

  const dispatch = createEventDispatcher();

  let formData = {
    id: 0,
    name: '',
    description: '',
    sync_mode: 'mirror',
    case_sensitivity: 'sensitive',
    filters: []
  };

  let showFilterHelp = false;

  $: onShowChange(show);

  function onShowChange(isVisible) {
    if (isVisible) {
      if (catalog) {
        formData = JSON.parse(JSON.stringify(catalog));
        if (!formData.filters) formData.filters = [];
      } else {
        formData = {
          id: 0,
          name: '',
          description: '',
          sync_mode: 'mirror',
          case_sensitivity: 'sensitive',
          filters: [
            { mode: 'exclude', pattern: '**/.DS_Store', kind: 'glob' },
            { mode: 'exclude', pattern: '**/Thumbs.db', kind: 'glob' },
            { mode: 'exclude', pattern: '**/.Trash/**', kind: 'glob' },
            { mode: 'exclude', pattern: '**/desktop.ini', kind: 'glob' }
          ]
        };
      }
    }
  }

  function handleClose() {
    dispatch('close');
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

  function handleSave() {
    // Basic validation
    if (!formData.name.trim()) {
      dispatch('error', "Catalog Name is required.");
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
</script>

{#if show}
  <div class="modal-backdrop" on:click|self={handleClose}>
    <div class="modal-content">
      <div class="modal-header">
        <h2>{catalog ? 'Edit Catalog' : 'New Catalog'}</h2>
        <button class="btn-icon" on:click={handleClose}>
          <X size={20} />
        </button>
      </div>
      
      <div class="modal-body">
        <div class="form-group">
          <label for="catalog-name">Name <span style="color: #e81123;">*</span></label>
          <input 
            id="catalog-name" 
            type="text" 
            class="text-input" 
            bind:value={formData.name} 
            placeholder="e.g., Photos Backup" 
            autofocus
          />
        </div>

        <div class="form-group">
          <label for="catalog-desc">Description</label>
          <input 
            id="catalog-desc" 
            type="text" 
            class="text-input" 
            bind:value={formData.description} 
            placeholder="e.g., Syncs local photos to NAS" 
          />
        </div>

        <div class="form-row">
          <div class="form-group" style="flex: 1;">
            <label for="sync-mode">Sync Mode</label>
            <select id="sync-mode" class="select-input" bind:value={formData.sync_mode} style="width: 100%;">
              <option value="mirror">Mirror (Source -> Dest)</option>
              <option value="twoway">Two-way Sync</option>
              <option value="backup">Backup (Keep deleted)</option>
            </select>
          </div>

          <div class="form-group" style="flex: 1;">
            <label for="case-sense">Case Sensitivity</label>
            <select id="case-sense" class="select-input" bind:value={formData.case_sensitivity} style="width: 100%;">
              <option value="sensitive">Case Sensitive</option>
              <option value="insensitive">Case Insensitive</option>
            </select>
          </div>
        </div>

        <div class="form-group" style="margin-top: 16px;">
          <div style="display: flex; justify-content: space-between; align-items: center; padding-bottom: 8px; border-bottom: 1px solid var(--border-color);">
            <div style="display: flex; align-items: center; gap: 8px;">
              <h3 style="margin: 0; font-size: 14px; color: var(--text-primary);">Global Catalog Filters</h3>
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
              <p style="margin: 8px 0 0 0;">These rules apply to all mappings in this catalog. Excludes run first, then includes run to re-allow specific subsets.</p>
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
                No global filters for this catalog. All files will be processed.
              </div>
            {/if}
          </div>
        </div>
      </div>

      <div class="modal-footer" style="display: flex; justify-content: space-between;">
        <div style="display: flex; gap: 8px;">
          {#if formData.id !== 0}
            <button class="btn" on:click={() => dispatch('delete', formData.id)} style="color: #e81123; border-color: rgba(232, 17, 35, 0.3);" disabled={processing}>
              Delete Catalog
            </button>
            <button class="btn" on:click={() => dispatch('duplicate', formData.id)} disabled={processing}>
              Duplicate
            </button>
          {/if}
        </div>
        <div style="display: flex; gap: 8px;">
          <button class="btn" on:click={handleClose} disabled={processing}>Cancel</button>
          <button class="btn btn-primary" on:click={handleSave} disabled={processing}>
            {processing ? 'Processing...' : 'Save Catalog'}
          </button>
        </div>
      </div>
    </div>
  </div>
{/if}
