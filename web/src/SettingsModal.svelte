<script>
  import { createEventDispatcher, onMount } from 'svelte';
  import { X } from 'lucide-svelte';
  import { GetSetting, SetSetting } from '../wailsjs/go/main/App.js';

  export let show = false;

  const dispatch = createEventDispatcher();

  let logRetention = 50;
  let globalExcludes = '';

  $: if (show) {
    loadSettings();
  }

  async function loadSettings() {
    try {
      const retention = await GetSetting('app.logRetention');
      if (retention) logRetention = parseInt(retention, 10);

      const excludes = await GetSetting('app.globalExcludes');
      if (excludes) globalExcludes = excludes;
    } catch (err) {
      console.error("Failed to load settings:", err);
    }
  }

  async function handleSave() {
    try {
      await SetSetting('app.logRetention', logRetention.toString());
      await SetSetting('app.globalExcludes', globalExcludes);
      
      dispatch('save');
    } catch (err) {
      alert("Failed to save settings: " + err);
    }
  }

  function handleClose() {
    dispatch('close');
  }
</script>

{#if show}
  <div class="modal-backdrop" on:click|self={handleClose}>
    <div class="modal-content">
      <div class="modal-header">
        <h2>Global Settings</h2>
        <button class="btn-icon" on:click={handleClose}>
          <X size={20} />
        </button>
      </div>
      
      <div class="modal-body">
        <div class="form-group">
          <label for="log-retention">Sync Log Retention</label>
          <div style="display: flex; align-items: center; gap: 8px;">
            <input 
              id="log-retention" 
              type="number" 
              class="text-input" 
              bind:value={logRetention} 
              min="1" 
              max="1000"
              style="width: 100px;"
            />
            <span style="color: var(--text-secondary); font-size: 14px;">runs per catalog</span>
          </div>
        </div>

        <div class="form-group">
          <label for="global-excludes">Global Excludes (one per line)</label>
          <textarea 
            id="global-excludes" 
            class="text-input" 
            bind:value={globalExcludes} 
            placeholder="**/node_modules/**&#10;**/.DS_Store&#10;**/Thumbs.db"
            rows="5"
            style="resize: vertical; font-family: monospace;"
          ></textarea>
        </div>
      </div>

      <div class="modal-footer">
        <button class="btn" on:click={handleClose}>Cancel</button>
        <button class="btn btn-primary" on:click={handleSave}>Save Settings</button>
      </div>
    </div>
  </div>
{/if}
