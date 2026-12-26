<script lang="ts">
  interface Props {
    keys: readonly string[];
    unsupportedKeys?: readonly string[];
    disabled?: boolean;
    activeKey?: string | null;
    repeatCount?: number;
    onSend: (key: string) => void;
  }

  let {
    keys,
    unsupportedKeys = [],
    disabled = false,
    activeKey = null,
    repeatCount = 1,
    onSend,
  }: Props = $props();

  let unsupportedSet = $derived(new Set(unsupportedKeys));
</script>

<section class="grid-panel" aria-label="Function keys F13 to F24">
  <div class="key-grid">
    {#each keys as keyName (keyName)}
      {@const isActive = activeKey === keyName}
      {@const isUnsupported = unsupportedSet.has(keyName)}
      {@const subLabel = isUnsupported ? 'N/A' : isActive ? 'Active' : repeatCount > 1 ? `×${repeatCount}` : ''}
      <button
        type="button"
        class="key-btn"
        class:is-active={isActive}
        class:is-unsupported={isUnsupported}
        disabled={disabled || isUnsupported}
        title={isUnsupported ? `${keyName} is not supported on this platform (F13–F20 only)` : undefined}
        onclick={() => onSend(keyName)}
        aria-label={isUnsupported ? `${keyName} (not supported)` : `Key ${keyName}`}
      >
        <span class="key-label">{keyName}</span>
        {#if subLabel}
          <span class="key-sub">{subLabel}</span>
        {/if}
      </button>
    {/each}
  </div>
</section>

<style>
  .grid-panel {
    background: var(--bg-elevated);
    border: 1px solid var(--border);
    border-radius: var(--radius-lg);
    padding: 14px;
  }

  .key-grid {
    display: grid;
    grid-template-columns: repeat(4, minmax(0, 1fr));
    gap: 10px;
  }

  .key-btn {
    position: relative;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: 3px;
    min-height: 76px;
    padding: 12px 8px;
    border-radius: var(--radius-md);
    border: 1px solid var(--border-strong);
    background: linear-gradient(180deg, #1b2334 0%, #141a28 100%);
    color: var(--text);
    cursor: pointer;
    box-shadow:
      inset 0 1px 0 rgba(255, 255, 255, 0.08),
      0 2px 6px rgba(0, 0, 0, 0.35);
    transition:
      transform 0.1s ease,
      border-color 0.15s ease,
      background 0.15s ease,
      box-shadow 0.15s ease,
      opacity 0.15s ease;
  }

  .key-btn:hover:not(:disabled) {
    border-color: rgba(96, 165, 250, 0.6);
    background: linear-gradient(180deg, #222d44 0%, #192234 100%);
    box-shadow:
      inset 0 1px 0 rgba(255, 255, 255, 0.12),
      0 6px 16px rgba(37, 99, 235, 0.22);
    transform: translateY(-1px);
  }

  .key-btn:active:not(:disabled) {
    transform: translateY(1px) scale(0.98);
    box-shadow: inset 0 2px 4px rgba(0, 0, 0, 0.45);
  }

  .key-btn:focus-visible {
    outline: 2px solid var(--accent-hover);
    outline-offset: 2px;
  }

  .key-btn.is-active {
    border-color: var(--accent);
    background: linear-gradient(180deg, rgba(59, 130, 246, 0.28) 0%, rgba(37, 99, 235, 0.16) 100%);
    box-shadow: 0 0 0 1px rgba(59, 130, 246, 0.4), 0 6px 18px var(--accent-glow);
  }

  .key-btn:disabled {
    opacity: 0.45;
    cursor: not-allowed;
  }

  .key-btn.is-unsupported {
    opacity: 0.35;
    border-style: dashed;
  }

  .key-label {
    font-size: 20px;
    font-weight: 700;
    letter-spacing: -0.01em;
    color: var(--text);
    line-height: 1.1;
  }

  .key-sub {
    font-size: 11px;
    font-weight: 500;
    color: var(--text-dim);
    text-transform: uppercase;
    letter-spacing: 0.06em;
  }

  .key-btn:hover:not(:disabled) .key-sub,
  .key-btn.is-active .key-sub {
    color: var(--accent-hover);
  }

  @media (max-width: 460px) {
    .key-grid {
      gap: 8px;
    }

    .key-btn {
      min-height: 64px;
    }

    .key-label {
      font-size: 17px;
    }
  }
</style>
