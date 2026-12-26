<script lang="ts">
  import { Browser } from '@wailsio/runtime';
  import type { ReleaseAsset, ReleaseInfo, VersionInfo } from '../../bindings/key-sender/internal/keys';

  interface Props {
    open: boolean;
    appInfo: VersionInfo;
    releases: ReleaseInfo[];
    loading: boolean;
    error: string;
    onClose: () => void;
    onRefresh: () => void;
  }

  let { open, appInfo, releases, loading, error, onClose, onRefresh }: Props = $props();

  let dialogEl = $state<HTMLDialogElement | undefined>(undefined);

  function normalizeTag(tag: string): string {
    return tag.trim().replace(/^[vV]/, '');
  }

  function formatSize(bytes: number): string {
    if (!Number.isFinite(bytes) || bytes <= 0) return '';
    const units = ['B', 'KB', 'MB', 'GB'];
    let val = bytes;
    let idx = 0;
    while (val >= 1024 && idx < units.length - 1) {
      val /= 1024;
      idx += 1;
    }
    return `${val >= 10 || idx === 0 ? val.toFixed(0) : val.toFixed(1)} ${units[idx]}`;
  }

  function formatDate(iso: string): string {
    if (!iso) return '';
    const d = new Date(iso);
    if (Number.isNaN(d.getTime())) return '';
    return d.toLocaleDateString(undefined, {
      year: 'numeric',
      month: 'short',
      day: 'numeric',
    });
  }

  function pickRecommendedAsset(assets: ReleaseAsset[] | null, os: string, arch: string): ReleaseAsset | null {
    if (!assets || assets.length === 0) return null;

    let patterns: string[] = [];
    if (os === 'windows') {
      const target = arch === 'arm64' ? 'windows-arm64' : 'windows-amd64';
      patterns = [`${target}-installer.exe`, `${target}.exe`];
    } else if (os === 'darwin') {
      patterns = ['macos-universal.dmg', '.dmg'];
    } else if (os === 'linux') {
      if (arch === 'arm64') {
        patterns = ['aarch64.AppImage', 'arm64.deb', 'aarch64.flatpak', 'aarch64.rpm', 'arm64.tar.gz'];
      } else {
        patterns = ['x86_64.AppImage', 'amd64.deb', 'x86_64.flatpak', 'x86_64.rpm', 'amd64.tar.gz'];
      }
    } else if (os === 'freebsd') {
      if (arch === 'arm64') {
        patterns = ['freebsd-arm64.pkg', 'freebsd-arm64.tar.gz'];
      } else {
        patterns = ['freebsd-amd64.pkg', 'freebsd-amd64.tar.gz'];
      }
    }

    for (const suffix of patterns) {
      const match = assets.find((a) => a.Name.toLowerCase().endsWith(suffix.toLowerCase()));
      if (match) return match;
    }
    return null;
  }

  function latestStableTag(list: ReleaseInfo[]): string | null {
    const first = list.find((r) => !r.Prerelease);
    return first ? first.TagName : null;
  }

  function openExternal(url: string): void {
    if (!url) return;
    void Browser.OpenURL(url).catch(() => {
      window.open(url, '_blank', 'noopener,noreferrer');
    });
  }

  function handleDialogClose(): void {
    if (dialogEl) {
      dialogEl.returnValue = '';
    }
    onClose();
  }

  $effect(() => {
    const el = dialogEl;
    if (!el) return;

    if (open && !el.open) {
      el.showModal();
    } else if (!open && el.open) {
      el.close();
    }
  });

  $effect(() => {
    const el = dialogEl;
    if (!el || 'closedBy' in HTMLDialogElement.prototype) return;

    const outside = (e: PointerEvent): boolean => {
      const r = el.getBoundingClientRect();
      return e.clientX < r.left || e.clientX > r.right || e.clientY < r.top || e.clientY > r.bottom;
    };

    let pressedOutside = false;
    const onPointerDown = (e: PointerEvent) => {
      pressedOutside = outside(e);
    };
    const onPointerUp = (e: PointerEvent) => {
      if (pressedOutside && outside(e)) {
        el.close();
      }
      pressedOutside = false;
    };

    el.addEventListener('pointerdown', onPointerDown);
    el.addEventListener('pointerup', onPointerUp);
    return () => {
      el.removeEventListener('pointerdown', onPointerDown);
      el.removeEventListener('pointerup', onPointerUp);
    };
  });

  let latestTag = $derived(latestStableTag(releases));
  let platformLabel = $derived(
    appInfo.OS && appInfo.Arch ? `${appInfo.OS} / ${appInfo.Arch}` : 'Unknown platform',
  );
</script>

<dialog
  bind:this={dialogEl}
  class="releases-dialog"
  aria-labelledby="releases-dialog-title"
  onclose={handleDialogClose}
  {...({ closedby: 'any' } as Record<string, unknown>)}
>
  <header class="dialog-header">
    <div class="dialog-title-group">
      <h1 id="releases-dialog-title">Versions &amp; Downloads</h1>
      <p class="dialog-meta">
        Installed: <strong>v{appInfo.Current}</strong> · {platformLabel}
      </p>
    </div>

    <form method="dialog" class="close-form">
      <!-- svelte-ignore a11y_autofocus -->
      <button type="submit" value="close" class="icon-close" aria-label="Close dialog" autofocus>
        ×
      </button>
    </form>
  </header>

  <div class="toolbar">
    <button type="button" class="btn secondary" onclick={onRefresh} disabled={loading}>
      {loading ? 'Checking…' : 'Refresh'}
    </button>
    <div class="toolbar-links">
      <button
        type="button"
        class="btn secondary"
        onclick={() => openExternal(appInfo.WebsiteURL || 'https://www.modelai.website')}
      >
        Website ↗
      </button>
      <button
        type="button"
        class="btn secondary"
        onclick={() => openExternal(appInfo.ReleasesURL)}
      >
        GitHub Releases ↗
      </button>
    </div>
  </div>

  <div class="dialog-body">
    {#if loading && releases.length === 0}
      <div class="state-box">Checking GitHub Releases…</div>
    {:else if error}
      <div class="state-box error-state" role="alert">
        <p class="state-title">Could not load releases</p>
        <p class="state-detail">{error}</p>
        <div class="state-actions">
          <button type="button" class="btn secondary" onclick={onRefresh}>Retry</button>
          <button
            type="button"
            class="btn primary"
            onclick={() => openExternal(appInfo.ReleasesURL)}
          >
            Open GitHub Releases ↗
          </button>
        </div>
      </div>
    {:else if releases.length === 0}
      <div class="state-box">
        <p class="state-title">No GitHub releases published yet</p>
        <p class="state-detail">
          Push a version tag (for example <code>v0.1.0</code>) to automatically build and publish downloads.
        </p>
      </div>
    {:else}
      <ul class="release-list">
        {#each releases as release (release.TagName)}
          {@const assets = release.Assets ?? []}
          {@const recommended = pickRecommendedAsset(assets, appInfo.OS, appInfo.Arch)}
          {@const isLatest = latestTag === release.TagName}
          {@const isInstalled = normalizeTag(release.TagName) === normalizeTag(appInfo.Current)}
          <li class="release-card">
            <div class="release-top">
              <div class="release-heading">
                <span class="release-tag">{release.TagName}</span>
                {#if release.Name && release.Name !== release.TagName}
                  <span class="release-name">{release.Name}</span>
                {/if}
              </div>
              <div class="badges">
                {#if isLatest}
                  <span class="pill latest">Latest</span>
                {/if}
                {#if isInstalled}
                  <span class="pill installed">Installed</span>
                {/if}
                {#if release.Prerelease}
                  <span class="pill prerelease">Pre-release</span>
                {/if}
              </div>
            </div>

            {#if release.PublishedAt}
              <p class="release-date">Published {formatDate(release.PublishedAt)}</p>
            {/if}

            {#if recommended}
              <button
                type="button"
                class="btn primary download-recommended"
                onclick={() => openExternal(recommended.DownloadURL)}
              >
                <span class="dl-label">
                  Download for {platformLabel}
                </span>
                <span class="dl-file">
                  {recommended.Name}{#if formatSize(recommended.Size)} · {formatSize(recommended.Size)}{/if}
                </span>
              </button>
            {/if}

            {#if assets.length > 0}
              <details class="all-files">
                <summary>All files ({assets.length})</summary>
                <ul class="asset-list">
                  {#each assets as asset (asset.Name)}
                    <li class="asset-row">
                      <div class="asset-meta">
                        <span class="asset-name">{asset.Name}</span>
                        {#if formatSize(asset.Size)}
                          <span class="asset-size">{formatSize(asset.Size)}</span>
                        {/if}
                      </div>
                      <button
                        type="button"
                        class="btn secondary asset-btn"
                        onclick={() => openExternal(asset.DownloadURL)}
                      >
                        Download
                      </button>
                    </li>
                  {/each}
                </ul>
              </details>
            {/if}
          </li>
        {/each}
      </ul>
    {/if}
  </div>
</dialog>

<style>
  .releases-dialog {
    width: min(468px, calc(100vw - 24px));
    max-height: min(560px, calc(100vh - 32px));
    padding: 0;
    border-radius: var(--radius-lg);
    border: 1px solid var(--border-strong);
    background: var(--bg-elevated);
    color: var(--text);
    box-shadow: 0 24px 64px rgba(0, 0, 0, 0.55);
  }

  .releases-dialog[open] {
    display: flex;
    flex-direction: column;
  }

  .releases-dialog:modal {
    overscroll-behavior: contain;
  }

  .releases-dialog::backdrop {
    overflow: hidden;
    overscroll-behavior: contain;
    background: rgba(4, 7, 15, 0.72);
    backdrop-filter: blur(3px);
  }

  .dialog-header {
    display: flex;
    align-items: flex-start;
    justify-content: space-between;
    gap: 12px;
    padding: 16px 16px 12px;
    border-bottom: 1px solid var(--border);
  }

  .dialog-title-group {
    min-width: 0;
  }

  h1 {
    margin: 0;
    font-size: 16px;
    font-weight: 700;
    letter-spacing: -0.01em;
    color: var(--text);
  }

  .dialog-meta {
    margin: 3px 0 0;
    font-size: 12px;
    color: var(--text-muted);
  }

  .dialog-meta strong {
    color: var(--text);
    font-family: var(--font-mono);
    font-weight: 600;
  }

  .close-form {
    margin: 0;
  }

  .icon-close {
    width: 28px;
    height: 28px;
    display: grid;
    place-items: center;
    border-radius: var(--radius-sm);
    border: 1px solid transparent;
    background: transparent;
    color: var(--text-muted);
    font-size: 20px;
    line-height: 1;
    cursor: pointer;
    padding: 0;
  }

  .icon-close:hover {
    background: rgba(255, 255, 255, 0.08);
    color: var(--text);
  }

  .toolbar {
    display: flex;
    align-items: center;
    justify-content: space-between;
    flex-wrap: wrap;
    gap: 8px;
    padding: 10px 16px;
    border-bottom: 1px solid var(--border);
  }

  .toolbar-links {
    display: flex;
    align-items: center;
    gap: 8px;
  }

  .dialog-body {
    padding: 14px 16px 16px;
    overflow-y: auto;
    display: flex;
    flex-direction: column;
    gap: 10px;
  }

  .btn {
    border-radius: var(--radius-sm);
    font-size: 12px;
    font-weight: 600;
    padding: 6px 11px;
    cursor: pointer;
    transition: background-color 0.15s ease, border-color 0.15s ease;
  }

  .btn:disabled {
    opacity: 0.6;
    cursor: default;
  }

  .btn.secondary {
    background: var(--bg-card);
    border: 1px solid var(--border-strong);
    color: var(--text);
  }

  .btn.secondary:hover:not(:disabled) {
    background: var(--bg-card-hover);
  }

  .btn.primary {
    background: var(--accent);
    border: 1px solid rgba(96, 165, 250, 0.5);
    color: #fff;
  }

  .btn.primary:hover:not(:disabled) {
    background: #2563eb;
  }

  .state-box {
    padding: 16px 14px;
    border-radius: var(--radius-md);
    border: 1px solid var(--border);
    background: var(--bg-card);
    color: var(--text-muted);
    font-size: 12.5px;
    text-align: center;
  }

  .state-box.error-state {
    border-color: var(--danger-border);
    background: rgba(239, 68, 68, 0.08);
    color: #fecaca;
  }

  .state-title {
    margin: 0 0 4px;
    font-weight: 600;
    color: var(--text);
  }

  .error-state .state-title {
    color: #fecaca;
  }

  .state-detail {
    margin: 0;
    font-size: 12px;
    word-break: break-word;
  }

  .state-actions {
    margin-top: 12px;
    display: flex;
    justify-content: center;
    gap: 8px;
  }

  .release-list {
    list-style: none;
    margin: 0;
    padding: 0;
    display: flex;
    flex-direction: column;
    gap: 10px;
  }

  .release-card {
    padding: 12px;
    border-radius: var(--radius-md);
    border: 1px solid var(--border);
    background: var(--bg-card);
    display: flex;
    flex-direction: column;
    gap: 8px;
  }

  .release-top {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
    flex-wrap: wrap;
  }

  .release-heading {
    display: flex;
    align-items: baseline;
    gap: 8px;
    min-width: 0;
  }

  .release-tag {
    font-family: var(--font-mono);
    font-size: 13.5px;
    font-weight: 700;
    color: var(--text);
  }

  .release-name {
    font-size: 12px;
    color: var(--text-muted);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .badges {
    display: flex;
    align-items: center;
    gap: 6px;
  }

  .pill {
    padding: 2px 7px;
    border-radius: 999px;
    font-size: 10.5px;
    font-weight: 700;
    letter-spacing: 0.01em;
  }

  .pill.latest {
    background: var(--accent-soft);
    border: 1px solid rgba(59, 130, 246, 0.4);
    color: var(--accent-hover);
  }

  .pill.installed {
    background: var(--success-soft);
    border: 1px solid rgba(34, 197, 94, 0.35);
    color: #86efac;
  }

  .pill.prerelease {
    background: var(--warning-soft);
    border: 1px solid rgba(245, 158, 11, 0.35);
    color: #fcd34d;
  }

  .release-date {
    margin: 0;
    font-size: 11.5px;
    color: var(--text-dim);
  }

  .download-recommended {
    width: 100%;
    display: flex;
    flex-direction: column;
    align-items: flex-start;
    gap: 2px;
    padding: 9px 12px;
    text-align: left;
  }

  .dl-label {
    font-size: 12.5px;
    font-weight: 700;
  }

  .dl-file {
    font-family: var(--font-mono);
    font-size: 10.5px;
    font-weight: 500;
    opacity: 0.9;
    word-break: break-all;
  }

  .all-files {
    border-top: 1px solid var(--border);
    padding-top: 8px;
  }

  .all-files summary {
    cursor: pointer;
    font-size: 12px;
    font-weight: 600;
    color: var(--text-muted);
    user-select: none;
  }

  .all-files summary:hover {
    color: var(--text);
  }

  .asset-list {
    list-style: none;
    margin: 8px 0 0;
    padding: 0;
    display: flex;
    flex-direction: column;
    gap: 6px;
  }

  .asset-row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
    padding: 6px 8px;
    border-radius: var(--radius-sm);
    background: var(--bg-input);
    border: 1px solid var(--border);
  }

  .asset-meta {
    min-width: 0;
    display: flex;
    flex-direction: column;
  }

  .asset-name {
    font-family: var(--font-mono);
    font-size: 11px;
    color: var(--text);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .asset-size {
    font-size: 10.5px;
    color: var(--text-dim);
  }

  .asset-btn {
    flex: 0 0 auto;
    padding: 4px 9px;
    font-size: 11px;
  }

  code {
    font-family: var(--font-mono);
    font-size: 11.5px;
    color: var(--text);
  }
</style>
