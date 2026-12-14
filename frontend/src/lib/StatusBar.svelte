<script lang="ts">
  import type { BackendStatusInfo } from './types';

  interface Props {
    status: BackendStatusInfo;
    onRetry?: () => void;
  }

  let { status, onRetry }: Props = $props();

  let statusLabel = $derived(
    status.loading
      ? 'Checking backend…'
      : status.available
        ? `Ready · ${status.backendName || 'Virtual Keyboard'}`
        : `Backend Unavailable${status.backendName ? ` · ${status.backendName}` : ''}`,
  );
</script>

<section
  class="status-wrap"
  class:is-ready={!status.loading && status.available}
  class:is-error={!status.loading && !status.available}
  aria-live="polite"
>
  <div class="status-row">
    <div class="status-indicator">
      <span class="dot" aria-hidden="true"></span>
      <span class="status-text">{statusLabel}</span>
    </div>

    {#if !status.loading && !status.available && onRetry}
      <button type="button" class="retry-btn" onclick={onRetry}>
        Retry
      </button>
    {/if}
  </div>

  {#if !status.loading && !status.available && status.error}
    <div class="error-banner" role="alert">
      <svg
        class="error-icon"
        viewBox="0 0 24 24"
        fill="none"
        stroke="currentColor"
        stroke-width="2"
        stroke-linecap="round"
        stroke-linejoin="round"
        aria-hidden="true"
      >
        <circle cx="12" cy="12" r="10" />
        <line x1="12" y1="8" x2="12" y2="12" />
        <line x1="12" y1="16" x2="12.01" y2="16" />
      </svg>
      <span>{status.error}</span>
    </div>
  {/if}
</section>

<style>
  .status-wrap {
    display: flex;
    flex-direction: column;
    gap: 8px;
    padding: 10px 14px;
    border-radius: var(--radius-md);
    background: var(--bg-card);
    border: 1px solid var(--border);
    transition: border-color 0.2s ease, background-color 0.2s ease;
  }

  .status-wrap.is-ready {
    border-color: rgba(34, 197, 94, 0.28);
  }

  .status-wrap.is-error {
    background: rgba(239, 68, 68, 0.08);
    border-color: var(--danger-border);
  }

  .status-row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
  }

  .status-indicator {
    display: flex;
    align-items: center;
    gap: 9px;
    min-width: 0;
  }

  .dot {
    width: 9px;
    height: 9px;
    border-radius: 50%;
    flex: 0 0 auto;
    background: var(--text-dim);
    box-shadow: 0 0 0 3px rgba(255, 255, 255, 0.04);
  }

  .status-wrap.is-ready .dot {
    background: var(--success);
    box-shadow: 0 0 8px rgba(34, 197, 94, 0.55);
  }

  .status-wrap.is-error .dot {
    background: var(--danger);
    box-shadow: 0 0 8px rgba(239, 68, 68, 0.65);
  }

  .status-text {
    font-size: 13px;
    font-weight: 600;
    color: var(--text);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .status-wrap.is-error .status-text {
    color: #fca5a5;
  }

  .retry-btn {
    flex: 0 0 auto;
    padding: 4px 10px;
    border-radius: 6px;
    border: 1px solid var(--danger-border);
    background: rgba(239, 68, 68, 0.16);
    color: #fecaca;
    font-size: 12px;
    font-weight: 600;
    cursor: pointer;
    transition: background-color 0.15s ease;
  }

  .retry-btn:hover {
    background: rgba(239, 68, 68, 0.28);
  }

  .error-banner {
    display: flex;
    align-items: flex-start;
    gap: 8px;
    padding: 8px 10px;
    border-radius: var(--radius-sm);
    background: rgba(239, 68, 68, 0.14);
    border: 1px solid rgba(239, 68, 68, 0.35);
    color: #fecaca;
    font-size: 12.5px;
    line-height: 1.4;
    word-break: break-word;
  }

  .error-icon {
    width: 16px;
    height: 16px;
    flex: 0 0 auto;
    margin-top: 1px;
    color: var(--danger);
  }
</style>
