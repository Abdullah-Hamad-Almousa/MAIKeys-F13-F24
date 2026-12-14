<script lang="ts">
  import type { LogEntry } from './types';

  interface Props {
    entries: readonly LogEntry[];
    onClear: () => void;
  }

  let { entries, onClear }: Props = $props();
</script>

<section class="log-card" aria-label="Recent sends">
  <div class="log-header">
    <h2>Recent Sends</h2>
    {#if entries.length > 0}
      <button type="button" class="clear-btn" onclick={onClear}>
        Clear
      </button>
    {/if}
  </div>

  {#if entries.length === 0}
    <p class="empty-state">No keys sent yet. Click F13–F24 above to send a key.</p>
  {:else}
    <ul class="log-list">
      {#each entries as entry (entry.id)}
        <li class="log-item" class:is-error={!entry.ok}>
          <div class="log-left">
            <span class="log-key">{entry.key}</span>
            {#if entry.repeatCount > 1}
              <span class="log-repeat">×{entry.repeatCount}</span>
            {/if}
            {#if !entry.ok && entry.error}
              <span class="log-err" title={entry.error}>{entry.error}</span>
            {/if}
          </div>
          <span class="log-time">{entry.timestamp}</span>
        </li>
      {/each}
    </ul>
  {/if}
</section>

<style>
  .log-card {
    display: flex;
    flex-direction: column;
    gap: 10px;
    padding: 14px 16px;
    background: var(--bg-elevated);
    border: 1px solid var(--border);
    border-radius: var(--radius-lg);
  }

  .log-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
  }

  h2 {
    margin: 0;
    font-size: 13px;
    font-weight: 700;
    text-transform: uppercase;
    letter-spacing: 0.08em;
    color: var(--text-muted);
  }

  .clear-btn {
    padding: 3px 9px;
    border-radius: 6px;
    border: 1px solid var(--border-strong);
    background: transparent;
    color: var(--text-muted);
    font-size: 11.5px;
    font-weight: 600;
    cursor: pointer;
    transition: color 0.15s ease, border-color 0.15s ease, background-color 0.15s ease;
  }

  .clear-btn:hover {
    color: var(--text);
    border-color: rgba(255, 255, 255, 0.28);
    background: rgba(255, 255, 255, 0.05);
  }

  .empty-state {
    margin: 2px 0;
    font-size: 12.5px;
    color: var(--text-dim);
  }

  .log-list {
    list-style: none;
    margin: 0;
    padding: 0;
    display: flex;
    flex-direction: column;
    gap: 6px;
  }

  .log-item {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 10px;
    padding: 7px 10px;
    border-radius: var(--radius-sm);
    background: var(--bg-input);
    border: 1px solid var(--border);
    font-size: 12.5px;
  }

  .log-item.is-error {
    border-color: rgba(239, 68, 68, 0.35);
    background: rgba(239, 68, 68, 0.08);
  }

  .log-left {
    display: flex;
    align-items: center;
    gap: 8px;
    min-width: 0;
  }

  .log-key {
    font-family: var(--font-mono);
    font-weight: 700;
    color: var(--accent-hover);
  }

  .log-item.is-error .log-key {
    color: #fca5a5;
  }

  .log-repeat {
    padding: 1px 6px;
    border-radius: 999px;
    background: rgba(255, 255, 255, 0.07);
    color: var(--text-muted);
    font-size: 11px;
    font-weight: 600;
  }

  .log-err {
    color: #fca5a5;
    font-size: 11.5px;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .log-time {
    flex: 0 0 auto;
    font-family: var(--font-mono);
    font-size: 11.5px;
    color: var(--text-dim);
  }
</style>
