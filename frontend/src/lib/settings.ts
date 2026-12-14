import type { KeySenderSettings } from './types';

export const SETTINGS_STORAGE_KEY = 'key-sender.settings.v1';

export const DEFAULT_KEYS: readonly string[] = [
  'F13', 'F14', 'F15', 'F16',
  'F17', 'F18', 'F19', 'F20',
  'F21', 'F22', 'F23', 'F24',
];

export const SETTING_LIMITS = {
  delaySeconds: { min: 0, max: 10, default: 3 },
  repeatCount: { min: 1, max: 100, default: 1 },
  intervalMs: { min: 20, max: 5000, default: 100 },
  holdMs: { min: 10, max: 1000, default: 50 },
} as const;

export const DEFAULT_SETTINGS: KeySenderSettings = {
  delaySeconds: SETTING_LIMITS.delaySeconds.default,
  repeatCount: SETTING_LIMITS.repeatCount.default,
  intervalMs: SETTING_LIMITS.intervalMs.default,
  holdMs: SETTING_LIMITS.holdMs.default,
  alwaysOnTop: false,
};

export function clampInt(value: unknown, min: number, max: number, fallback: number): number {
  const num = typeof value === 'number' ? value : Number(value);
  if (!Number.isFinite(num)) {
    return fallback;
  }
  return Math.min(max, Math.max(min, Math.round(num)));
}

export function sanitizeSettings(raw: Partial<KeySenderSettings> | null | undefined): KeySenderSettings {
  if (!raw || typeof raw !== 'object') {
    return { ...DEFAULT_SETTINGS };
  }
  return {
    delaySeconds: clampInt(
      raw.delaySeconds,
      SETTING_LIMITS.delaySeconds.min,
      SETTING_LIMITS.delaySeconds.max,
      DEFAULT_SETTINGS.delaySeconds,
    ),
    repeatCount: clampInt(
      raw.repeatCount,
      SETTING_LIMITS.repeatCount.min,
      SETTING_LIMITS.repeatCount.max,
      DEFAULT_SETTINGS.repeatCount,
    ),
    intervalMs: clampInt(
      raw.intervalMs,
      SETTING_LIMITS.intervalMs.min,
      SETTING_LIMITS.intervalMs.max,
      DEFAULT_SETTINGS.intervalMs,
    ),
    holdMs: clampInt(
      raw.holdMs,
      SETTING_LIMITS.holdMs.min,
      SETTING_LIMITS.holdMs.max,
      DEFAULT_SETTINGS.holdMs,
    ),
    alwaysOnTop: Boolean(raw.alwaysOnTop),
  };
}

export function loadSettings(): KeySenderSettings {
  try {
    const raw = window.localStorage.getItem(SETTINGS_STORAGE_KEY);
    if (!raw) {
      return { ...DEFAULT_SETTINGS };
    }
    return sanitizeSettings(JSON.parse(raw) as Partial<KeySenderSettings>);
  } catch {
    return { ...DEFAULT_SETTINGS };
  }
}

export function saveSettings(settings: KeySenderSettings): void {
  try {
    window.localStorage.setItem(SETTINGS_STORAGE_KEY, JSON.stringify(sanitizeSettings(settings)));
  } catch {
    // Ignore storage quota or private mode errors
  }
}
