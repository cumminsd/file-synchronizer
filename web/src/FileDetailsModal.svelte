<script>
  import { FileText, ArrowRight, XCircle } from 'lucide-svelte';
  import { createEventDispatcher } from 'svelte';

  const dispatch = createEventDispatcher();

  export let show = false;
  export let item = null;

  function handleClose() {
    dispatch('close');
  }

  function formatBytes(bytes) {
    if (bytes === undefined || bytes === null) return 'Not found';
    if (bytes === 0) return '0 B';
    const k = 1024;
    const sizes = ['B', 'KB', 'MB', 'GB', 'TB'];
    const i = Math.floor(Math.log(bytes) / Math.log(k));
    const formattedStr = parseFloat((bytes / Math.pow(k, i)).toFixed(1)) + ' ' + sizes[i];
    return formattedStr;
  }

  function formatDate(dateStr) {
    if (!dateStr) return 'Not found';
    return new Date(dateStr).toLocaleString();
  }

  function formatAction(action) {
    if (!action) return '';
    if (action === 'copy_to_dest') return 'Copy to Dest';
    if (action === 'copy_to_source') return 'Copy to Source';
    if (action === 'delete_dest') return 'Delete from Dest';
    if (action === 'delete_source') return 'Delete from Source';
    if (action === 'conflict') return 'Conflict';
    if (action === 'ignore') return 'Ignore';
    return action;
  }
</script>

{#if show && item}
  <div class="modal-backdrop" on:click|self={handleClose} role="dialog" tabindex="-1" on:keydown={(e) => { if(e.key === 'Escape') handleClose(); }}>
    <div class="modal-content" style="width: 700px; padding: 0; overflow: hidden; background: var(--bg-surface);">
      <!-- Header -->
      <div style="padding: 20px 24px; border-bottom: 1px solid var(--border-color); display: flex; align-items: center; justify-content: space-between; background: var(--bg-primary);">
        <div style="display: flex; align-items: center; gap: 12px; overflow: hidden;">
          <FileText size={24} color="var(--accent-base)" style="flex-shrink: 0;" />
          <div style="overflow: hidden;">
            <h2 style="margin: 0; font-size: 1.1rem; color: var(--text-primary); white-space: nowrap; overflow: hidden; text-overflow: ellipsis;">
              {item.relative_path}
            </h2>
            <div style="font-size: 0.85rem; color: var(--text-secondary); margin-top: 4px;">
              Mapping: {item.mapping_name} &bull; Action: <span style="color: var(--accent-base); font-weight: 500;">{formatAction(item.chosen_action)}</span>
            </div>
          </div>
        </div>
        <button class="btn-icon" on:click={handleClose} style="flex-shrink: 0;">
          <XCircle size={20} />
        </button>
      </div>

      <!-- Body -->
      <div style="padding: 24px; display: grid; grid-template-columns: 1fr 40px 1fr; gap: 16px; align-items: stretch;">
        <!-- Source Column -->
        <div style="background: var(--bg-tertiary); border: 1px solid var(--border-color); border-radius: 8px; padding: 20px;">
          <h3 style="margin: 0 0 16px 0; font-size: 1rem; color: var(--text-primary); display: flex; align-items: center; gap: 8px;">
            <span style="display: inline-block; width: 8px; height: 8px; border-radius: 50%; background: var(--text-muted);"></span> Source
          </h3>
          <div style="display: flex; flex-direction: column; gap: 12px; font-size: 0.9rem;">
            <div>
              <div style="color: var(--text-secondary); font-size: 0.8rem; margin-bottom: 4px;">File Size</div>
              <div style="color: var(--text-primary); font-family: monospace; font-size: 1rem;">
                {item.source_size_bytes > 0 || item.source_modified ? formatBytes(item.source_size_bytes) : 'Not found'}
              </div>
              {#if item.source_size_bytes !== undefined && item.source_size_bytes !== null && (item.source_size_bytes > 0 || item.source_modified)}
                <div style="color: var(--text-secondary); font-size: 0.8rem; font-family: monospace; margin-top: 2px;">
                  {new Intl.NumberFormat('en-US').format(item.source_size_bytes)} bytes
                </div>
              {/if}
            </div>
            <div>
              <div style="color: var(--text-secondary); font-size: 0.8rem; margin-bottom: 4px;">Last Modified</div>
              <div style="color: var(--text-primary); font-family: monospace;">
                {formatDate(item.source_modified)}
              </div>
            </div>
          </div>
        </div>

        <!-- Arrow Divider -->
        <div style="display: flex; align-items: center; justify-content: center; color: var(--text-muted);">
          <ArrowRight size={24} opacity={0.5} />
        </div>

        <!-- Destination Column -->
        <div style="background: var(--bg-tertiary); border: 1px solid var(--border-color); border-radius: 8px; padding: 20px;">
          <h3 style="margin: 0 0 16px 0; font-size: 1rem; color: var(--text-primary); display: flex; align-items: center; gap: 8px;">
            <span style="display: inline-block; width: 8px; height: 8px; border-radius: 50%; background: var(--accent-base);"></span> Destination
          </h3>
          <div style="display: flex; flex-direction: column; gap: 12px; font-size: 0.9rem;">
            <div>
              <div style="color: var(--text-secondary); font-size: 0.8rem; margin-bottom: 4px;">File Size</div>
              <div style="color: var(--text-primary); font-family: monospace; font-size: 1rem;">
                {item.destination_size_bytes > 0 || item.destination_modified ? formatBytes(item.destination_size_bytes) : 'Not found'}
              </div>
              {#if item.destination_size_bytes !== undefined && item.destination_size_bytes !== null && (item.destination_size_bytes > 0 || item.destination_modified)}
                <div style="color: var(--text-secondary); font-size: 0.8rem; font-family: monospace; margin-top: 2px;">
                  {new Intl.NumberFormat('en-US').format(item.destination_size_bytes)} bytes
                </div>
              {/if}
            </div>
            <div>
              <div style="color: var(--text-secondary); font-size: 0.8rem; margin-bottom: 4px;">Last Modified</div>
              <div style="color: var(--text-primary); font-family: monospace;">
                {formatDate(item.destination_modified)}
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Footer -->
      <div style="padding: 16px 24px; border-top: 1px solid var(--border-color); background: var(--bg-primary); display: flex; justify-content: flex-end;">
        <button class="btn btn-secondary" on:click={handleClose}>Close</button>
      </div>
    </div>
  </div>
{/if}
