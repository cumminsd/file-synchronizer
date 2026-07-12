<script>
  import { Search, RefreshCw, XCircle } from 'lucide-svelte';
  import { createEventDispatcher } from 'svelte';
  
  const dispatch = createEventDispatcher();
  
  export let show = false;
  export let data = {
    sourceCount: 0,
    destCount: 0,
    phase: 'scanning', // 'scanning', 'comparing', 'hashing'
    totalComparisons: 0,
    srcCompleted: 0,
    dstCompleted: 0,
    srcHashingPath: '',
    srcHashingProcessed: 0,
    srcHashingTotal: 0,
    dstHashingPath: '',
    dstHashingProcessed: 0,
    dstHashingTotal: 0
  };
  
  export let isCanceling = false;

  let compareStartTime = null;
  let srcEtaSeconds = null;
  let dstEtaSeconds = null;

  $: if (show && (data.phase === 'comparing' || data.phase === 'hashing') && !compareStartTime) {
    compareStartTime = Date.now();
  } else if (!show || data.phase === 'scanning') {
    compareStartTime = null;
    srcEtaSeconds = null;
    dstEtaSeconds = null;
  }

  $: if (show && (data.phase === 'comparing' || data.phase === 'hashing') && compareStartTime && data.sourceCount > 0) {
    const elapsedMs = Date.now() - compareStartTime;
    if (elapsedMs > 1000 && data.srcCompleted > 0) {
      const itemsPerSecond = data.srcCompleted / (elapsedMs / 1000);
      const remainingItems = Math.max(0, data.sourceCount - data.srcCompleted);
      if (itemsPerSecond > 0) {
        srcEtaSeconds = Math.round(remainingItems / itemsPerSecond);
      }
    }
  }

  $: if (show && (data.phase === 'comparing' || data.phase === 'hashing') && compareStartTime && data.destCount > 0) {
    const elapsedMs = Date.now() - compareStartTime;
    if (elapsedMs > 1000 && data.dstCompleted > 0) {
      const itemsPerSecond = data.dstCompleted / (elapsedMs / 1000);
      const remainingItems = Math.max(0, data.destCount - data.dstCompleted);
      if (itemsPerSecond > 0) {
        dstEtaSeconds = Math.round(remainingItems / itemsPerSecond);
      }
    }
  }

  function formatTime(seconds) {
    if (seconds === null) return 'Calculating...';
    if (seconds < 60) return `${seconds}s remaining`;
    const m = Math.floor(seconds / 60);
    const s = seconds % 60;
    if (m < 60) return `${m}m ${s}s remaining`;
    const h = Math.floor(m / 60);
    return `${h}h ${m % 60}m remaining`;
  }

  function formatBytes(bytes) {
    if (bytes === 0) return '0 B';
    const k = 1024;
    const sizes = ['B', 'KB', 'MB', 'GB', 'TB'];
    const i = Math.floor(Math.log(bytes) / Math.log(k));
    return parseFloat((bytes / Math.pow(k, i)).toFixed(1)) + ' ' + sizes[i];
  }
  
  $: srcHashingPercentage = data.srcHashingTotal > 0 ? Math.round((data.srcHashingProcessed / data.srcHashingTotal) * 100) : 0;
  $: dstHashingPercentage = data.dstHashingTotal > 0 ? Math.round((data.dstHashingProcessed / data.dstHashingTotal) * 100) : 0;
  $: srcPercentage = data.sourceCount > 0 ? Math.round((data.srcCompleted / data.sourceCount) * 100) : (data.srcCompleted > 0 ? 100 : 0);
  $: dstPercentage = data.destCount > 0 ? Math.round((data.dstCompleted / data.destCount) * 100) : (data.dstCompleted > 0 ? 100 : 0);
</script>

<style>
  @keyframes spin {
    from { transform: rotate(0deg); }
    to { transform: rotate(360deg); }
  }
  .spin {
    animation: spin 1.5s linear infinite;
  }
</style>

{#if show}
  <div class="modal-backdrop">
    <div class="modal-content" style="width: 600px; text-align: center;">
      <div style="padding: 40px 24px;">
        <div style="margin-bottom: 24px; color: var(--accent-base); display: flex; justify-content: center;">
          {#if data.phase === 'scanning'}
            <Search size={48} />
          {:else}
            <RefreshCw size={48} class="spin" />
          {/if}
        </div>
        
        <h2 style="margin: 0 0 16px 0; font-size: 1.25rem; color: var(--text-primary);">
          {#if data.phase === 'scanning'}
            Scanning Directories...
          {:else if data.phase === 'hashing'}
            Computing Checksums...
          {:else}
            Comparing Files...
          {/if}
        </h2>
        
        <div style="display: flex; flex-direction: column; gap: 16px; margin-top: 32px; align-items: stretch;">
          
          <!-- Source Card -->
          <div style="background: var(--bg-tertiary); padding: 20px; border-radius: 8px; border: 1px solid var(--border-color); display: flex; flex-direction: column; min-height: 140px;">
            <div style="font-size: 0.9rem; font-weight: 600; color: var(--text-secondary); margin-bottom: 12px; text-transform: uppercase; text-align: left;">Source</div>
            <div style="display: flex; justify-content: space-between; align-items: baseline; margin-bottom: 16px;">
              <span style="font-size: 0.85rem; color: var(--text-muted);">Discovered</span>
              <span style="font-size: 1.5rem; font-weight: 600; color: var(--text-primary); font-family: monospace;">{data.sourceCount}</span>
            </div>
            
            {#if data.phase === 'comparing' || data.phase === 'hashing'}
              <div style="margin-top: auto;">
                <div style="display: flex; justify-content: space-between; align-items: flex-end; margin-bottom: 8px; font-size: 12px;">
                  <span style="color: var(--text-secondary);">Progress ({data.srcCompleted} / {data.sourceCount})</span>
                  <div style="display: flex; gap: 12px; align-items: flex-end;">
                    <span style="color: var(--text-muted); font-size: 11px;">{formatTime(srcEtaSeconds)}</span>
                    <span style="font-weight: 500; color: var(--text-primary);">{srcPercentage}%</span>
                  </div>
                </div>
                <div style="width: 100%; height: 6px; background: var(--bg-secondary); border-radius: 3px; overflow: hidden; margin-bottom: 16px;">
                  <div style="height: 100%; width: {srcPercentage}%; background: var(--accent-base); transition: width 0.1s linear;"></div>
                </div>

                <div style="visibility: {data.srcHashingPath ? 'visible' : 'hidden'};">
                  <div style="background: var(--bg-secondary); padding: 12px; border-radius: 6px; border: 1px solid var(--border-color);">
                    <div style="font-size: 11px; font-weight: 500; color: var(--text-muted); margin-bottom: 4px; text-transform: uppercase; text-align: left;">Hashing File</div>
                    <div style="font-size: 13px; font-weight: 500; color: var(--text-primary); margin-bottom: 8px; text-overflow: ellipsis; overflow: hidden; white-space: nowrap; text-align: left;" title={data.srcHashingPath}>{data.srcHashingPath || '\u00A0'}</div>
                    
                    <div style="display: flex; justify-content: space-between; align-items: flex-end; margin-bottom: 6px; font-size: 12px;">
                      <span style="color: var(--text-secondary);">{formatBytes(data.srcHashingProcessed)} / {formatBytes(data.srcHashingTotal)}</span>
                      <span style="font-weight: 500; color: var(--text-primary);">{srcHashingPercentage}%</span>
                    </div>
                    <div style="width: 100%; height: 4px; background: var(--bg-tertiary); border-radius: 2px; overflow: hidden; margin-bottom: 6px;">
                      <div style="height: 100%; width: {srcHashingPercentage}%; background: var(--success-base); transition: width 0.1s linear;"></div>
                    </div>
                  </div>
                </div>
              </div>
            {/if}
          </div>

          <!-- Destination Card -->
          <div style="background: var(--bg-tertiary); padding: 20px; border-radius: 8px; border: 1px solid var(--border-color); display: flex; flex-direction: column; min-height: 140px;">
            <div style="font-size: 0.9rem; font-weight: 600; color: var(--text-secondary); margin-bottom: 12px; text-transform: uppercase; text-align: left;">Destination</div>
            <div style="display: flex; justify-content: space-between; align-items: baseline; margin-bottom: 16px;">
              <span style="font-size: 0.85rem; color: var(--text-muted);">Discovered</span>
              <span style="font-size: 1.5rem; font-weight: 600; color: var(--text-primary); font-family: monospace;">{data.destCount}</span>
            </div>
            
            {#if data.phase === 'comparing' || data.phase === 'hashing'}
              <div style="margin-top: auto;">
                <div style="display: flex; justify-content: space-between; align-items: flex-end; margin-bottom: 8px; font-size: 12px;">
                  <span style="color: var(--text-secondary);">Progress ({data.dstCompleted} / {data.destCount})</span>
                  <div style="display: flex; gap: 12px; align-items: flex-end;">
                    <span style="color: var(--text-muted); font-size: 11px;">{formatTime(dstEtaSeconds)}</span>
                    <span style="font-weight: 500; color: var(--text-primary);">{dstPercentage}%</span>
                  </div>
                </div>
                <div style="width: 100%; height: 6px; background: var(--bg-secondary); border-radius: 3px; overflow: hidden; margin-bottom: 16px;">
                  <div style="height: 100%; width: {dstPercentage}%; background: var(--accent-base); transition: width 0.1s linear;"></div>
                </div>

                <div style="visibility: {data.dstHashingPath ? 'visible' : 'hidden'};">
                  <div style="background: var(--bg-secondary); padding: 12px; border-radius: 6px; border: 1px solid var(--border-color);">
                    <div style="font-size: 11px; font-weight: 500; color: var(--text-muted); margin-bottom: 4px; text-transform: uppercase; text-align: left;">Hashing File</div>
                    <div style="font-size: 13px; font-weight: 500; color: var(--text-primary); margin-bottom: 8px; text-overflow: ellipsis; overflow: hidden; white-space: nowrap; text-align: left;" title={data.dstHashingPath}>{data.dstHashingPath || '\u00A0'}</div>
                    
                    <div style="display: flex; justify-content: space-between; align-items: flex-end; margin-bottom: 6px; font-size: 12px;">
                      <span style="color: var(--text-secondary);">{formatBytes(data.dstHashingProcessed)} / {formatBytes(data.dstHashingTotal)}</span>
                      <span style="font-weight: 500; color: var(--text-primary);">{dstHashingPercentage}%</span>
                    </div>
                    <div style="width: 100%; height: 4px; background: var(--bg-tertiary); border-radius: 2px; overflow: hidden; margin-bottom: 6px;">
                      <div style="height: 100%; width: {dstHashingPercentage}%; background: var(--success-base); transition: width 0.1s linear;"></div>
                    </div>
                  </div>
                </div>
              </div>
            {/if}
          </div>

        </div>

        <div style="margin-top: 32px; display: flex; justify-content: center;">
          <button class="btn btn-danger" disabled={isCanceling} on:click={() => dispatch('cancel')}>
            <XCircle size={16} /> {isCanceling ? 'Canceling...' : 'Cancel Scan'}
          </button>
        </div>
      </div>
    </div>
  </div>
{/if}
