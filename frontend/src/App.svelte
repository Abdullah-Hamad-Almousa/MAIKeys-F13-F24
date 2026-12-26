<script lang="ts">
  import { onMount } from 'svelte';
  import { Browser, Events, Window } from '@wailsio/runtime';
  import { KeyService } from '../bindings/key-sender/internal/keys';
  import { KeysenderCountdown, KeysenderSent } from '../bindings/events';
  import StatusBar from './lib/StatusBar.svelte';
  import KeyGrid from './lib/KeyGrid.svelte';
  import SettingsPanel from './lib/SettingsPanel.svelte';
  import CountdownOverlay from './lib/CountdownOverlay.svelte';
  import RecentLog from './lib/RecentLog.svelte';
  import ReleasesModal from './lib/ReleasesModal.svelte';
  import { DEFAULT_KEYS, loadSettings, saveSettings } from './lib/settings';
  import type { AutostartStatus, ReleaseInfo, VersionInfo } from '../bindings/key-sender/internal/keys';
  import type { BackendStatusInfo, KeySenderSettings, LogEntry } from './lib/types';

  const FALLBACK_REPO_URL = 'https://github.com/Abdullah-Hamad-Almousa/Linux-Key-F13-F24';
  const FALLBACK_WEBSITE_URL = 'https://www.modelai.website';

  let keys = $state<string[]>([...DEFAULT_KEYS]);
  let settings = $state<KeySenderSettings>(loadSettings());

  let backendStatus = $state<BackendStatusInfo>({
    available: false,
    backendName: '',
    error: '',
    loading: true,
    unsupportedKeys: [],
  });

  let isSending = $state(false);
  let activeKey = $state<string | null>(null);
  let remainingSeconds = $state(0);
  let cancelling = $state(false);
  let cancelRequested = $state(false);
  let sendError = $state('');
  let recentLogs = $state<LogEntry[]>([]);

  let appInfo = $state<VersionInfo>({
    Current: '0.2.2',
    OS: '',
    Arch: '',
    RepoURL: FALLBACK_REPO_URL,
    ReleasesURL: `${FALLBACK_REPO_URL}/releases`,
    WebsiteURL: FALLBACK_WEBSITE_URL,
  });
  let autostart = $state<AutostartStatus>({
    Supported: true,
    Enabled: false,
    Reason: '',
  });
  let autostartBusy = $state(false);
  let releasesOpen = $state(false);
  let releases = $state<ReleaseInfo[]>([]);
  let releasesLoading = $state(false);
  let releasesLoaded = $state(false);
  let releasesError = $state('');

  interface ActiveRunState {
    logId: string | null;
    key: string;
    expected: number;
    received: number;
    settled: boolean;
  }

  let logSeq = 0;
  let activeRun: ActiveRunState | null = null;
  let activeRunRepeat = $state(1);

  let buttonsDisabled = $derived(isSending || backendStatus.loading || !backendStatus.available);
  let hasUpdate = $derived.by(() => {
    const latest = releases.find((r) => !r.Prerelease);
    if (!latest) return false;
    const latestVer = latest.TagName.trim().replace(/^[vV]/, '');
    const currentVer = appInfo.Current.trim().replace(/^[vV]/, '');
    return latestVer.length > 0 && latestVer !== currentVer;
  });

  $effect(() => {
    saveSettings(settings);
  });

  function formatTimestamp(date: Date): string {
    return date.toLocaleTimeString([], {
      hour12: false,
      hour: '2-digit',
      minute: '2-digit',
      second: '2-digit',
    });
  }

  function pushLog(entry: Omit<LogEntry, 'id' | 'timestamp'>): string {
    logSeq += 1;
    const id = `${Date.now()}-${logSeq}`;
    const item: LogEntry = {
      id,
      timestamp: formatTimestamp(new Date()),
      ...entry,
    };
    recentLogs = [item, ...recentLogs].slice(0, 10);
    return id;
  }

  function extractErrorMessage(err: unknown): string {
    if (err instanceof Error) return err.message;
    if (typeof err === 'string') return err;
    try {
      return JSON.stringify(err);
    } catch {
      return 'Unknown error';
    }
  }

  async function refreshStatus(): Promise<void> {
    backendStatus = { ...backendStatus, loading: true };
    try {
      const info = await KeyService.Status();
      backendStatus = {
        available: info.Available,
        backendName: info.Backend,
        error: info.Available ? '' : info.Message || 'Backend unavailable',
        loading: false,
        unsupportedKeys: info.UnsupportedKeys ?? [],
      };
    } catch (err) {
      backendStatus = {
        available: false,
        backendName: '',
        error: extractErrorMessage(err),
        loading: false,
        unsupportedKeys: [],
      };
    }
  }

  async function loadKeys(): Promise<void> {
    try {
      const result = await KeyService.Keys();
      if (result && result.length > 0) {
        keys = result;
      }
    } catch {
      // Keep DEFAULT_KEYS fallback
    }
  }

  async function applyAlwaysOnTop(enabled: boolean): Promise<void> {
    try {
      await Window.SetAlwaysOnTop(enabled);
    } catch (err) {
      sendError = `Failed to set Always on Top: ${extractErrorMessage(err)}`;
    }
  }

  function handleUpdateSettings(next: KeySenderSettings): void {
    settings = next;
  }

  async function handleToggleAlwaysOnTop(enabled: boolean): Promise<void> {
    settings = { ...settings, alwaysOnTop: enabled };
    await applyAlwaysOnTop(enabled);
  }

  async function loadAutostart(): Promise<void> {
    try {
      const status = await KeyService.GetAutostart();
      if (status) {
        autostart = status;
      }
    } catch {
      // Keep default autostart state
    }
  }

  async function handleToggleAutostart(enabled: boolean): Promise<void> {
    if (autostartBusy || !autostart.Supported) return;
    autostartBusy = true;
    try {
      const updated = await KeyService.SetAutostart(enabled);
      autostart = updated;
    } catch (err) {
      sendError = `Failed to update Start on login: ${extractErrorMessage(err)}`;
      await loadAutostart();
    } finally {
      autostartBusy = false;
    }
  }

  function openExternal(url: string): void {
    if (!url) return;
    void Browser.OpenURL(url).catch(() => {
      window.open(url, '_blank', 'noopener,noreferrer');
    });
  }

  async function handleSend(key: string): Promise<void> {
    if (buttonsDisabled) return;

    const repeat = settings.repeatCount;
    const run: ActiveRunState = {
      logId: null,
      key,
      expected: repeat,
      received: 0,
      settled: false,
    };

    sendError = '';
    cancelRequested = false;
    cancelling = false;
    activeKey = key;
    activeRunRepeat = repeat;
    activeRun = run;
    remainingSeconds = settings.delaySeconds;
    isSending = true;

    let endedAbnormally = false;

    try {
      await KeyService.Send({
        Key: key,
        DelayMs: settings.delaySeconds * 1000,
        Repeat: repeat,
        IntervalMs: settings.intervalMs,
        HoldMs: settings.holdMs,
      });
    } catch (err) {
      const msg = extractErrorMessage(err);
      const wasCanceled =
        cancelRequested ||
        msg.toLowerCase().includes('canceled') ||
        msg.toLowerCase().includes('cancelled');

      endedAbnormally = true;

      if (!wasCanceled) {
        sendError = msg;
        const idx =
          activeRun === run && run.logId
            ? recentLogs.findIndex((e) => e.id === run.logId)
            : -1;
        if (idx !== -1) {
          recentLogs = recentLogs.map((e, i) =>
            i === idx ? { ...e, ok: false, error: msg } : e,
          );
        } else {
          pushLog({
            key,
            repeatCount: 1,
            ok: false,
            error: msg,
          });
        }
      }
    } finally {
      isSending = false;
      activeKey = null;
      activeRunRepeat = 1;
      remainingSeconds = 0;
      cancelling = false;
      cancelRequested = false;
      if (activeRun === run) {
        run.settled = true;
        if (endedAbnormally || run.received >= run.expected) {
          activeRun = null;
        }
      }
    }
  }

  async function handleCancel(): Promise<void> {
    if (!isSending || cancelling) return;
    cancelling = true;
    cancelRequested = true;
    try {
      await KeyService.Cancel();
    } catch (err) {
      sendError = `Cancel failed: ${extractErrorMessage(err)}`;
      cancelling = false;
    }
  }

  async function loadAppInfo(): Promise<void> {
    try {
      const info = await KeyService.AppInfo();
      if (info && info.Current) {
        appInfo = info;
      }
    } catch {
      // Keep fallback appInfo
    }
  }

  async function loadReleases(quiet = false): Promise<void> {
    if (releasesLoading) return;
    releasesLoading = true;
    if (!quiet) {
      releasesError = '';
    }
    try {
      const list = await KeyService.Releases();
      releases = list ?? [];
      releasesLoaded = true;
      releasesError = '';
    } catch (err) {
      if (!quiet) {
        releasesError = extractErrorMessage(err);
      }
    } finally {
      releasesLoading = false;
    }
  }

  function handleOpenReleases(): void {
    releasesOpen = true;
    if (!releasesLoaded || releasesError) {
      void loadReleases(false);
    }
  }

  function handleCloseReleases(): void {
    releasesOpen = false;
  }

  function handleClearLog(): void {
    activeRun = null;
    recentLogs = [];
  }

  onMount(() => {
    const offCountdown = Events.On(KeysenderCountdown, (ev) => {
      if (typeof ev.data === 'number') {
        remainingSeconds = ev.data;
      }
    });

    const offSent = Events.On(KeysenderSent, (ev) => {
      if (typeof ev.data !== 'string' || ev.data.length === 0) return;

      const key = ev.data;
      const run = activeRun;
      if (run && run.key === key && run.received < run.expected) {
        run.received += 1;
        const now = formatTimestamp(new Date());
        const idx = run.logId ? recentLogs.findIndex((e) => e.id === run.logId) : -1;
        if (idx !== -1) {
          recentLogs = recentLogs.map((e, i) =>
            i === idx ? { ...e, repeatCount: run.received, timestamp: now } : e,
          );
        } else {
          run.logId = pushLog({
            key,
            repeatCount: run.received,
            ok: true,
          });
        }
        if (run.settled && run.received >= run.expected) {
          activeRun = null;
        }
        return;
      }

      pushLog({
        key,
        repeatCount: 1,
        ok: true,
      });
    });

    void loadKeys();
    void refreshStatus();
    void loadAppInfo();
    void loadAutostart();
    void loadReleases(true);
    if (settings.alwaysOnTop) {
      void applyAlwaysOnTop(true);
    }

    return () => {
      offCountdown();
      offSent();
    };
  });
</script>

<main class="app-shell">
  <header class="app-header">
    <div class="app-brand">
      <img class="app-logo" src="/maikeys-logo.png" alt="MAIKeys" width="36" height="36" />
      <div class="title-block">
        <h1>MAIKeys</h1>
        <p class="subtitle">Send extended function keys (F13–F24) to the focused window</p>
      </div>
    </div>
    <div class="header-actions">
      <button
        type="button"
        class="version-btn"
        onclick={handleOpenReleases}
        title={hasUpdate ? 'Update available — open versions and downloads' : 'View versions and downloads'}
        aria-label={hasUpdate ? `Version ${appInfo.Current}, update available. Open downloads.` : `Version ${appInfo.Current}. Open downloads.`}
      >
        <svg class="dl-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
          <path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4" />
          <polyline points="7 10 12 15 17 10" />
          <line x1="12" y1="15" x2="12" y2="3" />
        </svg>
        <span>v{appInfo.Current}</span>
        {#if hasUpdate}
          <span class="update-dot" aria-hidden="true"></span>
        {/if}
      </button>
      <span class="badge">F13–F24</span>
    </div>
  </header>

  <StatusBar status={backendStatus} onRetry={refreshStatus} />

  {#if sendError}
    <div class="action-error" role="alert">
      <span>{sendError}</span>
      <button type="button" class="dismiss-btn" onclick={() => (sendError = '')} aria-label="Dismiss error">
        ×
      </button>
    </div>
  {/if}

  <KeyGrid
    {keys}
    unsupportedKeys={backendStatus.unsupportedKeys}
    disabled={buttonsDisabled}
    {activeKey}
    repeatCount={settings.repeatCount}
    onSend={handleSend}
  />

  <SettingsPanel
    {settings}
    disabled={isSending}
    autostartSupported={autostart.Supported}
    autostartEnabled={autostart.Enabled}
    {autostartBusy}
    autostartReason={autostart.Reason}
    onUpdate={handleUpdateSettings}
    onToggleAlwaysOnTop={handleToggleAlwaysOnTop}
    onToggleAutostart={handleToggleAutostart}
  />

  <RecentLog entries={recentLogs} onClear={handleClearLog} />

  <footer class="app-footer">
    <span>Built to use F13–F24 shortcuts on any keyboard</span>
    <span class="footer-dot" aria-hidden="true">·</span>
    <button
      type="button"
      class="website-link"
      onclick={() => openExternal(appInfo.WebsiteURL || FALLBACK_WEBSITE_URL)}
    >
      www.modelai.website ↗
    </button>
  </footer>
</main>

{#if isSending && activeKey}
  <CountdownOverlay
    {activeKey}
    {remainingSeconds}
    {cancelling}
    repeatCount={activeRunRepeat}
    onCancel={handleCancel}
  />
{/if}

<ReleasesModal
  open={releasesOpen}
  {appInfo}
  {releases}
  loading={releasesLoading}
  error={releasesError}
  onClose={handleCloseReleases}
  onRefresh={() => void loadReleases(false)}
/>

<style>
  .app-shell {
    width: 100%;
    max-width: 560px;
    margin: 0 auto;
    padding: 18px 18px 24px;
    display: flex;
    flex-direction: column;
    gap: 14px;
  }

  .app-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    padding: 2px 2px 4px;
    --wails-draggable: drag;
  }

  .app-brand {
    min-width: 0;
    display: flex;
    align-items: center;
    gap: 10px;
  }

  .app-logo {
    width: 36px;
    height: 36px;
    flex: none;
    border-radius: 50%;
    object-fit: cover;
    border: 1px solid var(--border-strong);
  }

  .title-block {
    min-width: 0;
  }

  h1 {
    margin: 0;
    font-size: 21px;
    font-weight: 800;
    letter-spacing: -0.02em;
    color: var(--text);
  }

  .subtitle {
    margin: 2px 0 0;
    font-size: 12.5px;
    color: var(--text-muted);
  }

  .header-actions {
    flex: 0 0 auto;
    display: flex;
    align-items: center;
    gap: 8px;
  }

  .version-btn {
    position: relative;
    display: inline-flex;
    align-items: center;
    gap: 5px;
    padding: 4px 9px;
    border-radius: 999px;
    background: var(--bg-card);
    border: 1px solid var(--border-strong);
    color: var(--text-muted);
    font-family: var(--font-mono);
    font-size: 11px;
    font-weight: 600;
    cursor: pointer;
    transition: background-color 0.15s ease, color 0.15s ease, border-color 0.15s ease;
  }

  .version-btn:hover {
    background: var(--bg-card-hover);
    color: var(--text);
    border-color: rgba(59, 130, 246, 0.45);
  }

  .dl-icon {
    width: 12px;
    height: 12px;
    flex: 0 0 auto;
  }

  .update-dot {
    width: 7px;
    height: 7px;
    border-radius: 50%;
    background: var(--success);
    box-shadow: 0 0 6px rgba(34, 197, 94, 0.75);
  }

  .badge {
    flex: 0 0 auto;
    padding: 4px 10px;
    border-radius: 999px;
    background: var(--accent-soft);
    border: 1px solid rgba(59, 130, 246, 0.35);
    color: var(--accent-hover);
    font-family: var(--font-mono);
    font-size: 11.5px;
    font-weight: 700;
  }

  .action-error {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 10px;
    padding: 9px 12px;
    border-radius: var(--radius-sm);
    background: var(--danger-soft);
    border: 1px solid var(--danger-border);
    color: #fecaca;
    font-size: 12.5px;
  }

  .dismiss-btn {
    border: none;
    background: transparent;
    color: #fecaca;
    font-size: 18px;
    line-height: 1;
    cursor: pointer;
    padding: 0 4px;
  }

  .app-footer {
    display: flex;
    align-items: center;
    justify-content: center;
    flex-wrap: wrap;
    gap: 6px;
    padding-top: 2px;
    font-size: 11.5px;
    color: var(--text-dim);
    text-align: center;
  }

  .footer-dot {
    opacity: 0.6;
  }

  .website-link {
    border: none;
    background: transparent;
    padding: 0;
    color: var(--accent-hover);
    font-size: 11.5px;
    font-weight: 600;
    cursor: pointer;
  }

  .website-link:hover {
    text-decoration: underline;
  }
</style>
