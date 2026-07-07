<script>
  import { createEventDispatcher } from 'svelte';
  import { X } from 'lucide-svelte';

  export let show = false;
  export let mapping = null;
  export let catalogId = null;

  const dispatch = createEventDispatcher();

  let formData = {
    id: 0,
    catalog_id: 0,
    source_type: 'local',
    source_path: '',
    destination_type: 'local',
    destination_path: '',
    comparison_strategy: 'size_and_date'
  };

  $: if (show) {
    if (mapping) {
      formData = { ...mapping };
    } else {
      formData = {
        id: 0,
        catalog_id: catalogId || 0,
        source_type: 'local',
        source_path: '',
        destination_type: 'local',
        destination_path: '',
        comparison_strategy: 'size_and_date'
      };
    }
  }

  function handleClose() {
    dispatch('close');
  }

  function handleSave() {
    if (!formData.source_path || !formData.destination_path) {
      alert("Source and Destination paths are required.");
      return;
    }
    dispatch('save', formData);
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
        <div class="form-row">
          <div class="form-group" style="flex: 1;">
            <label for="src-type">Source Type</label>
            <select id="src-type" class="select-input" bind:value={formData.source_type} style="width: 100%;">
              <option value="local">Local Disk</option>
              <option value="s3">S3 / S3-Compatible</option>
            </select>
          </div>
          <div class="form-group" style="flex: 2;">
            <label for="src-path">Source Path <span style="color: #e81123;">*</span></label>
            <input 
              id="src-path" 
              type="text" 
              class="text-input" 
              bind:value={formData.source_path} 
              placeholder="/home/user/Documents" 
            />
          </div>
        </div>

        <div class="form-row">
          <div class="form-group" style="flex: 1;">
            <label for="dst-type">Dest Type</label>
            <select id="dst-type" class="select-input" bind:value={formData.destination_type} style="width: 100%;">
              <option value="local">Local Disk</option>
              <option value="s3">S3 / S3-Compatible</option>
            </select>
          </div>
          <div class="form-group" style="flex: 2;">
            <label for="dst-path">Dest Path <span style="color: #e81123;">*</span></label>
            <input 
              id="dst-path" 
              type="text" 
              class="text-input" 
              bind:value={formData.destination_path} 
              placeholder="/media/backup/Documents" 
            />
          </div>
        </div>

        <div class="form-group">
          <label for="compare-strat">Comparison Strategy</label>
          <select id="compare-strat" class="select-input" bind:value={formData.comparison_strategy} style="width: 100%;">
            <option value="size_and_date">Modification Time & Size</option>
            <option value="size_only">Size Only</option>
            <option value="checksum">Checksum (Slower)</option>
          </select>
        </div>
      </div>

      <div class="modal-footer">
        <button class="btn" on:click={handleClose}>Cancel</button>
        <button class="btn btn-primary" on:click={handleSave}>Save Mapping</button>
      </div>
    </div>
  </div>
{/if}
