<script lang="ts">
  import { SETTING_LIMITS, clampInt } from './settings';
  import type { KeySenderSettings } from './types';

  interface Props {
    settings: KeySenderSettings;
    disabled?: boolean;
    autostartSupported?: boolean;
    autostartEnabled?: boolean;
    autostartBusy?: boolean;
    autostartReason?: string;
    onUpdate: (next: KeySenderSettings) => void;
    onToggleAlwaysOnTop: (value: boolean) => void;
    onToggleAutostart: (value: boolean) => void;
  }

  let {
    settings,
    disabled = false,
    autostartSupported = true,
    autostartEnabled = false,
    autostartBusy = false,
    autostartReason = '',
    onUpdate,
    onToggleAlwaysOnTop,
    onToggleAutostart,
  }: Props = $props();

  function updateField<K extends keyof KeySenderSettings>(
    field: K,
    rawValue: number,
  ): void {
    const limits = SETTING_LIMITS[field as keyof typeof SETTING_LIMITS];
    if (!limits) return;
    const clamped = clampInt(rawValue, limits.min, limits.max, settings[field] as number);
    onUpdate({
      ...settings,
      [field]: clamped,
    });
  }

  function handleNumberInput(
    field: keyof typeof SETTING_LIMITS,
    event: Event,
  ): void {
    const input = event.currentTarget as HTMLInputElement;
    if (input.value === '') return;
    const parsed = Number(input.value);
    if (Number.isFinite(parsed)) {
      const limits = SETTING_LIMITS[field];
      if (parsed >= limits.min && parsed <= limits.max) {
        updateField(field, parsed);
      }
    }
  }

  function handleNumberBlur(
    field: keyof typeof SETTING_LIMITS,
    event: Event,
  ): void {
    const input = event.currentTarget as HTMLInputElement;
    const limits = SETTING_LIMITS[field];
    const raw = input.value.trim() === '' ? limits.default : input.value;
    const clamped = clampInt(raw, limits.min, limits.max, limits.default);
    input.value = String(clamped);
    updateField(field, clamped);
  }
</script>

<section class="settings-card" aria-label="Send settings">
  <div class="settings-header">
    <h2>Settings</h2>
    <div class="toggles-group">
      <label
        class="toggle-label"
        class:is-disabled={!autostartSupported || autostartBusy}
        title={!autostartSupported && autostartReason ? autostartReason : 'Launch MAIKeys automatically when you sign in'}
      >
        <input
          type="checkbox"
          checked={autostartEnabled}
          disabled={!autostartSupported || autostartBusy}
          onchange={(e) => onToggleAutostart((e.currentTarget as HTMLInputElement).checked)}
        />
        <span>Start on login</span>
      </label>
      <label class="toggle-label">
        <input
          type="checkbox"
          checked={settings.alwaysOnTop}
          onchange={(e) => onToggleAlwaysOnTop((e.currentTarget as HTMLInputElement).checked)}
        />
        <span>Always on top</span>
      </label>
    </div>
  </div>

  <div class="delay-row">
    <div class="field-top">
      <label for="delay-number" class="field-label">
        Countdown delay <span class="unit">(seconds)</span>
      </label>
      <div class="number-wrap">
        <input
          id="delay-number"
          type="number"
          min={SETTING_LIMITS.delaySeconds.min}
          max={SETTING_LIMITS.delaySeconds.max}
          step="1"
          value={settings.delaySeconds}
          disabled={disabled}
          oninput={(e) => handleNumberInput('delaySeconds', e)}
          onblur={(e) => handleNumberBlur('delaySeconds', e)}
          class="num-input"
        />
        <span class="unit-badge">s</span>
      </div>
    </div>

    <input
      aria-label="Countdown delay slider"
      type="range"
      min={SETTING_LIMITS.delaySeconds.min}
      max={SETTING_LIMITS.delaySeconds.max}
      step="1"
      value={settings.delaySeconds}
      disabled={disabled}
      oninput={(e) => updateField('delaySeconds', Number((e.currentTarget as HTMLInputElement).value))}
      class="range-slider"
    />
    <div class="range-ticks">
      <span>0s (instant)</span>
      <span>5s</span>
      <span>10s</span>
    </div>
  </div>

  <div class="params-grid">
    <div class="param-field">
      <label for="repeat-count" class="field-label">
        Repeat <span class="hint">1–100</span>
      </label>
      <div class="number-wrap">
        <input
          id="repeat-count"
          type="number"
          min={SETTING_LIMITS.repeatCount.min}
          max={SETTING_LIMITS.repeatCount.max}
          step="1"
          value={settings.repeatCount}
          disabled={disabled}
          oninput={(e) => handleNumberInput('repeatCount', e)}
          onblur={(e) => handleNumberBlur('repeatCount', e)}
          class="num-input"
        />
        <span class="unit-badge">×</span>
      </div>
    </div>

    <div class="param-field">
      <label for="interval-ms" class="field-label">
        Interval <span class="hint">20–5000 ms</span>
      </label>
      <div class="number-wrap">
        <input
          id="interval-ms"
          type="number"
          min={SETTING_LIMITS.intervalMs.min}
          max={SETTING_LIMITS.intervalMs.max}
          step="10"
          value={settings.intervalMs}
          disabled={disabled}
          oninput={(e) => handleNumberInput('intervalMs', e)}
          onblur={(e) => handleNumberBlur('intervalMs', e)}
          class="num-input"
        />
        <span class="unit-badge">ms</span>
      </div>
    </div>

    <div class="param-field">
      <label for="hold-ms" class="field-label">
        Hold <span class="hint">10–1000 ms</span>
      </label>
      <div class="number-wrap">
        <input
          id="hold-ms"
          type="number"
          min={SETTING_LIMITS.holdMs.min}
          max={SETTING_LIMITS.holdMs.max}
          step="5"
          value={settings.holdMs}
          disabled={disabled}
          oninput={(e) => handleNumberInput('holdMs', e)}
          onblur={(e) => handleNumberBlur('holdMs', e)}
          class="num-input"
        />
        <span class="unit-badge">ms</span>
      </div>
    </div>
  </div>
</section>

<style>
  .settings-card {
    display: flex;
    flex-direction: column;
    gap: 14px;
    padding: 14px 16px;
    background: var(--bg-elevated);
    border: 1px solid var(--border);
    border-radius: var(--radius-lg);
  }

  .settings-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    flex-wrap: wrap;
    gap: 8px 12px;
  }

  .toggles-group {
    display: flex;
    align-items: center;
    flex-wrap: wrap;
    gap: 10px 14px;
  }

  h2 {
    margin: 0;
    font-size: 13px;
    font-weight: 700;
    text-transform: uppercase;
    letter-spacing: 0.08em;
    color: var(--text-muted);
  }

  .toggle-label {
    display: inline-flex;
    align-items: center;
    gap: 8px;
    font-size: 13px;
    font-weight: 500;
    color: var(--text);
    cursor: pointer;
  }

  .toggle-label.is-disabled {
    opacity: 0.5;
    cursor: not-allowed;
  }

  .toggle-label input[type='checkbox'] {
    width: 16px;
    height: 16px;
    accent-color: var(--accent);
    cursor: pointer;
    margin: 0;
  }

  .toggle-label input[type='checkbox']:disabled {
    cursor: not-allowed;
  }

  .delay-row {
    display: flex;
    flex-direction: column;
    gap: 8px;
    padding-bottom: 12px;
    border-bottom: 1px solid var(--border);
  }

  .field-top {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
  }

  .field-label {
    font-size: 13px;
    font-weight: 500;
    color: var(--text);
  }

  .unit,
  .hint {
    font-size: 11.5px;
    color: var(--text-dim);
    font-weight: 400;
  }

  .range-slider {
    width: 100%;
    height: 6px;
    accent-color: var(--accent);
    cursor: pointer;
    margin: 2px 0 0;
  }

  .range-slider:disabled {
    opacity: 0.5;
    cursor: not-allowed;
  }

  .range-ticks {
    display: flex;
    justify-content: space-between;
    font-size: 11px;
    color: var(--text-dim);
  }

  .params-grid {
    display: grid;
    grid-template-columns: repeat(3, minmax(0, 1fr));
    gap: 10px;
  }

  .param-field {
    display: flex;
    flex-direction: column;
    gap: 6px;
  }

  .number-wrap {
    display: flex;
    align-items: center;
    background: var(--bg-input);
    border: 1px solid var(--border-strong);
    border-radius: var(--radius-sm);
    padding: 0 8px 0 0;
    transition: border-color 0.15s ease;
  }

  .number-wrap:focus-within {
    border-color: var(--accent);
  }

  .num-input {
    width: 100%;
    min-width: 0;
    padding: 6px 6px 6px 10px;
    background: transparent;
    border: none;
    color: var(--text);
    font-family: var(--font-mono);
    font-size: 13.5px;
    font-weight: 600;
    outline: none;
  }

  .num-input:disabled {
    opacity: 0.5;
    cursor: not-allowed;
  }

  .unit-badge {
    font-size: 11.5px;
    color: var(--text-dim);
    font-weight: 600;
    flex: 0 0 auto;
  }

  @media (max-width: 500px) {
    .params-grid {
      grid-template-columns: 1fr;
    }
  }
</style>
