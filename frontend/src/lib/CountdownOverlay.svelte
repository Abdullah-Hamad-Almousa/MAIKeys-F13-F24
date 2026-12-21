<script lang="ts">
  interface Props {
    activeKey: string;
    remainingSeconds: number;
    cancelling?: boolean;
    repeatCount?: number;
    onCancel: () => void;
  }

  let {
    activeKey,
    remainingSeconds,
    cancelling = false,
    repeatCount = 1,
    onCancel,
  }: Props = $props();
</script>

<div class="overlay" role="dialog" aria-modal="true" aria-label="Key send countdown">
  <div class="overlay-card">
    <div class="key-badge">{activeKey}{#if repeatCount > 1} ×{repeatCount}{/if}</div>

    {#if remainingSeconds > 0}
      <div class="countdown-num">{remainingSeconds}</div>
      <p class="countdown-hint">
        Focus the target window now.<br />
        Sending in {remainingSeconds} {remainingSeconds === 1 ? 'second' : 'seconds'}…
      </p>
    {:else}
      <div class="countdown-sending">Sending…</div>
      <p class="countdown-hint">
        {repeatCount > 1
          ? `Injecting ${activeKey} ×${repeatCount} key presses`
          : `Injecting ${activeKey} key press`}
      </p>
    {/if}

    <button
      type="button"
      class="cancel-btn"
      disabled={cancelling}
      onclick={onCancel}
    >
      {cancelling ? 'Cancelling…' : 'Cancel'}
    </button>
  </div>
</div>

<style>
  .overlay {
    position: fixed;
    inset: 0;
    z-index: 50;
    display: flex;
    align-items: center;
    justify-content: center;
    padding: 20px;
    background: rgba(6, 9, 16, 0.78);
    backdrop-filter: blur(8px);
    -webkit-backdrop-filter: blur(8px);
  }

  .overlay-card {
    width: 100%;
    max-width: 320px;
    display: flex;
    flex-direction: column;
    align-items: center;
    text-align: center;
    gap: 12px;
    padding: 26px 24px 22px;
    border-radius: var(--radius-lg);
    background: var(--bg-card);
    border: 1px solid rgba(96, 165, 250, 0.35);
    box-shadow: 0 24px 60px rgba(0, 0, 0, 0.65);
  }

  .key-badge {
    padding: 5px 14px;
    border-radius: 999px;
    background: var(--accent-soft);
    border: 1px solid rgba(59, 130, 246, 0.45);
    color: var(--accent-hover);
    font-family: var(--font-mono);
    font-size: 14px;
    font-weight: 700;
    letter-spacing: 0.04em;
  }

  .countdown-num {
    font-size: 64px;
    font-weight: 800;
    line-height: 1;
    letter-spacing: -0.03em;
    color: var(--text);
    font-variant-numeric: tabular-nums;
    margin: 4px 0;
  }

  .countdown-sending {
    font-size: 28px;
    font-weight: 700;
    color: var(--accent-hover);
    margin: 12px 0 4px;
  }

  .countdown-hint {
    margin: 0;
    font-size: 13px;
    color: var(--text-muted);
    line-height: 1.5;
  }

  .cancel-btn {
    margin-top: 6px;
    width: 100%;
    padding: 10px 16px;
    border-radius: var(--radius-sm);
    border: 1px solid var(--danger-border);
    background: rgba(239, 68, 68, 0.18);
    color: #fecaca;
    font-size: 14px;
    font-weight: 600;
    cursor: pointer;
    transition: background-color 0.15s ease, transform 0.1s ease;
  }

  .cancel-btn:hover:not(:disabled) {
    background: rgba(239, 68, 68, 0.3);
  }

  .cancel-btn:active:not(:disabled) {
    transform: scale(0.98);
  }

  .cancel-btn:disabled {
    opacity: 0.6;
    cursor: not-allowed;
  }
</style>
