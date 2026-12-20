export interface KeySenderSettings {
  delaySeconds: number;
  repeatCount: number;
  intervalMs: number;
  holdMs: number;
  alwaysOnTop: boolean;
}

export interface BackendStatusInfo {
  available: boolean;
  backendName: string;
  error: string;
  loading: boolean;
  unsupportedKeys: string[];
}

export interface CountdownState {
  active: boolean;
  key: string;
  remainingSeconds: number;
  totalSeconds: number;
}

export interface LogEntry {
  id: string;
  key: string;
  timestamp: string;
  repeatCount: number;
  ok: boolean;
  error?: string;
}
