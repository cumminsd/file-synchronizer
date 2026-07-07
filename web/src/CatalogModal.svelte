<script>
  import { createEventDispatcher, onMount } from 'svelte';
  import { X } from 'lucide-svelte';

  export let show = false;
  export let catalog = null;

  const dispatch = createEventDispatcher();

  let formData = {
    id: 0,
    name: '',
    description: '',
    sync_mode: 'mirror',
    case_sensitivity: 'sensitive'
  };

  // Reset form when modal opens
  $: if (show) {
    if (catalog) {
      formData = { ...catalog };
    } else {
      formData = {
        id: 0,
        name: '',
        description: '',
        sync_mode: 'mirror',
        case_sensitivity: 'sensitive'
      };
    }
  }

  function handleClose() {
    dispatch('close');
  }

  function handleSave() {
    // Basic validation
    if (!formData.name.trim()) {
      alert("Catalog Name is required.");
      return;
    }
    dispatch('save', formData);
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
      </div>

      <div class="modal-footer">
        <button class="btn" on:click={handleClose}>Cancel</button>
        <button class="btn btn-primary" on:click={handleSave}>Save Catalog</button>
      </div>
    </div>
  </div>
{/if}
