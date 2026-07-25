<script>
  import { createEventDispatcher } from 'svelte';
  import { X, HelpCircle, Filter, BookOpen, Layers, FileText } from 'lucide-svelte';
  
  export let show = false;
  export let version = '';

  const dispatch = createEventDispatcher();

  function close() {
    dispatch('close');
  }

  // Allow closing when clicking outside the modal content
  function handleBackdropClick(e) {
    if (e.target.classList.contains('modal-backdrop')) {
      close();
    }
  }
</script>

{#if show}
<div class="modal-backdrop" on:click={handleBackdropClick} role="dialog" aria-modal="true" tabindex="-1" on:keydown={(e) => e.key === 'Escape' && close()}>
  <div class="modal-content help-modal">
    <div class="modal-header" style="align-items: center;">
      <h2 style="display: flex; align-items: center; gap: 8px;">
        <HelpCircle size={20} /> 
        Application Help & Guide
        {#if version}
          <span style="font-size: 0.75rem; background: var(--bg-tertiary); padding: 2px 6px; border-radius: 4px; color: var(--text-secondary); margin-left: 8px; font-weight: normal;">v{version}</span>
        {/if}
      </h2>
      <button class="btn-icon" on:click={close} aria-label="Close modal"><X size={20} /></button>
    </div>

    <div class="modal-body help-body">
      <section class="help-section">
        <h3><BookOpen size={18} /> Overview</h3>
        <p>
          Welcome to File Synchronizer! This application allows you to safely keep your files in sync across local disks, network drives, and eventually cloud storage.
        </p>
        <p>
          The basic workflow is:
        </p>
        <ol>
          <li><strong>Create a Catalog</strong>: A container for your synchronization rules (e.g., "Backup My Photos").</li>
          <li><strong>Add Mappings</strong>: Define source and destination folders within a catalog (e.g., <code>C:\Photos</code> to <code>D:\Backup\Photos</code>). You can add multiple mappings to a single catalog and they will all run together!</li>
          <li><strong>Run a Simulation</strong>: The app scans the folders and shows you exactly what it plans to copy, update, or delete.</li>
          <li><strong>Execute Sync</strong>: Only when you are confident in the plan, click "Execute Sync" to apply the changes.</li>
        </ol>
      </section>

      <section class="help-section">
        <h3><Filter size={18} /> Setting Up Filters</h3>
        <p>
          Filters let you exclude or explicitly include certain files and folders during synchronization. Filters can be set at the <strong>Catalog</strong> level (applying to all mappings inside) or at the <strong>Mapping</strong> level. The rules from both levels are combined when you run a sync.
        </p>
        <p>
          We offer three types of filter rules:
        </p>
        <ul class="filter-types-list">
          <li>
            <strong>Directory Anywhere (<code>dir_anywhere</code>)</strong><br>
            Excludes/Includes any directory with the exact name, regardless of where it is in the tree.<br>
            <em>Example 1</em>: <code>node_modules</code> will skip <code>/project/node_modules/</code> and <code>/project/src/node_modules/</code>.<br>
            <em>Example 2</em>: <code>.git</code> will skip any hidden git folders anywhere in the sync.
          </li>
          <li>
            <strong>Glob Pattern (<code>glob</code>)</strong><br>
            Excludes/Includes files matching a wildcard pattern.<br>
            <em>Example 1</em>: <code>*.log</code> will skip any file ending in .log.<br>
            <em>Example 2</em>: <code>temp/*</code> will skip files directly in temp folders.<br>
            <em>Example 3</em>: <code>**/*.tmp</code> will skip .tmp files in any subfolder.
          </li>
          <li>
            <strong>Anchored Path (<code>anchored_path</code>)</strong><br>
            Excludes/Includes a specific file or folder relative to the root of the synchronization mapping.<br>
            <em>Example 1</em>: <code>build/output.txt</code> will specifically match that file at the root, but not <code>src/build/output.txt</code>.<br>
            <em>Example 2</em>: <code>/config.json</code> ensures only the config.json at the exact top-level root is matched.
          </li>
        </ul>
        <div class="help-callout">
          <strong>Pro-Tip:</strong> Included rules always override Excluded rules if they match.
        </div>
      </section>

      <section class="help-section">
        <h3><Layers size={18} /> Sync Modes & Features</h3>
        <p>You can choose between <strong>Mirror</strong> (one-way copy and delete), <strong>Backup</strong> (one-way copy without deletes), or <strong>Two-Way</strong> synchronization in your Catalog Settings.</p>
        <p>In all modes, deletes are always processed <em>before</em> copies to ensure your destination disk does not run out of space during large syncs.</p>
      </section>

      <section class="help-section">
        <h3><FileText size={18} /> History & Logs</h3>
        <p>Every time you run a sync, a detailed log is saved. You can open the <strong>History</strong> to review past runs. If a run had errors, you can click on the red errors count in the summary to jump straight to the failed files. You can also <strong>Export to CSV</strong> from the Log Viewer if you need to analyze the run externally!</p>
      </section>
    </div>

    <div class="modal-footer">
      <button class="btn btn-primary" on:click={close}>Got It</button>
    </div>
  </div>
</div>
{/if}

<style>
  .help-modal {
    max-width: 650px;
    width: 90%;
    max-height: 85vh;
  }
  
  .help-body {
    overflow-y: auto;
    padding: 1rem 1.5rem;
    line-height: 1.6;
  }

  .help-section {
    margin-bottom: 2rem;
  }

  .help-section h3 {
    display: flex;
    align-items: center;
    gap: 8px;
    color: var(--primary-light);
    border-bottom: 1px solid var(--border-color);
    padding-bottom: 8px;
    margin-bottom: 12px;
    margin-top: 0;
  }

  .help-section p {
    margin-bottom: 12px;
    color: var(--text-color);
  }

  .help-section ol, .help-section ul {
    margin-left: 24px;
    margin-bottom: 16px;
  }

  .help-section li {
    margin-bottom: 8px;
  }
  
  .filter-types-list li {
    margin-bottom: 16px;
    background: var(--bg-darker);
    padding: 12px;
    border-radius: 6px;
    border-left: 3px solid var(--primary-color);
  }

  .filter-types-list strong {
    color: var(--text-color);
    font-size: 1.05em;
  }

  .filter-types-list code {
    background: rgba(255, 255, 255, 0.1);
    padding: 2px 6px;
    border-radius: 4px;
    font-family: monospace;
    font-size: 0.9em;
  }

  .help-callout {
    background-color: rgba(99, 102, 241, 0.1);
    border: 1px solid rgba(99, 102, 241, 0.3);
    padding: 12px 16px;
    border-radius: 6px;
    font-size: 0.9em;
    display: flex;
    gap: 8px;
    align-items: flex-start;
  }
</style>
