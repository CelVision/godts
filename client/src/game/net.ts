import type {
  AudioCatalog,
  ClubInfoSummary,
  LogEntry,
  MapListEntry,
  ObstacleView,
  SceneryView,
  WorldSnapshot,
} from './types';

export const ACTION_ATTACK = 1 << 0;
export const ACTION_ACTIVE = 1 << 1;
export const ACTION_MOBILITY_TAP = 1 << 2;
export const ACTION_HOLD_MOBILITY = 1 << 3;
export const ACTION_HOLD_ATTACK = 1 << 4;

export interface InputPayload {
  seq: number;
  clientTick: number;
  moveX: number;
  moveY: number;
  aimYaw: number;
  aimDistM: number;
  actionBit: number;
}

export interface NetCallbacks {
  onWelcome: (
    actorId: number,
    clubs: ClubInfoSummary[],
    roomInfo?: {
      roomId: string;
      roomName: string;
      roomMode?: string;
      sessionToken?: string;
      resumed?: boolean;
      audio?: AudioCatalog;
    },
  ) => void;
  onSnapshot: (snap: WorldSnapshot) => void;
  onLog: (entry: LogEntry) => void;
  onStatus: (connected: boolean) => void;
  onRtt?: (rttMs: number) => void;
  onReconnectState?: (reconnecting: boolean, attempt: number) => void;
}

const MAX_RECONNECT_ATTEMPTS = 12;

export class GameNetClient {
  private ws: WebSocket | null = null;
  private seq = 0;
  private lastServerTick = 0;
  private intentionalClose = false;
  private reconnectAttempts = 0;
  private reconnectTimer: number | null = null;
  private pingTimer: number | null = null;

  private lastParams: {
    roomId?: string;
    token?: string;
    sessionToken?: string;
    name: string;
    club: number;
    avatar: string;
    ticketId?: string;
    spawnMapId?: number;
    motto?: string;
    killMsg?: string;
    lastWord?: string;
  } | null = null;
  private lastCb: NetCallbacks | null = null;
  private sessionToken = '';
  private cachedStaticMapId = -1;
  private cachedObstacles: ObstacleView[] = [];
  private cachedTerrainZones: ObstacleView[] = [];
  private cachedBushes: ObstacleView[] = [];
  private cachedScenery: SceneryView[] = [];
  private cachedMaps: MapListEntry[] = [];
  private cachedShopStock: number[] = [];

  private resetSnapshotCaches(): void {
    this.cachedStaticMapId = -1;
    this.cachedObstacles = [];
    this.cachedTerrainZones = [];
    this.cachedBushes = [];
    this.cachedScenery = [];
    this.cachedMaps = [];
    this.cachedShopStock = [];
  }

  private sessionStorageKey(): string {
    return `dts2d_sess_${this.lastParams?.roomId || 'room-1'}`;
  }

  connect(
    params: {
      roomId?: string;
      token?: string;
      sessionToken?: string;
      name: string;
      club: number;
      avatar: string;
      ticketId?: string;
      spawnMapId?: number;
      motto?: string;
      killMsg?: string;
      lastWord?: string;
    },
    cb: NetCallbacks,
  ): void {
    this.intentionalClose = false;
    this.lastParams = { ...params };
    this.lastCb = cb;
    if (params.sessionToken !== undefined) {
      this.sessionToken = params.sessionToken;
    } else {
      try {
        this.sessionToken =
          localStorage.getItem(this.sessionStorageKey()) ||
          sessionStorage.getItem(this.sessionStorageKey()) ||
          '';
      } catch {
        this.sessionToken = '';
      }
    }
    this.clearTimers();
    this.openSocket();
  }

  private openSocket(): void {
    if (!this.lastParams || !this.lastCb) return;
    this.resetSnapshotCaches();
    const params = this.lastParams;
    const cb = this.lastCb;

    const proto = location.protocol === 'https:' ? 'wss:' : 'ws:';
    const qs = new URLSearchParams({
      name: params.name,
      club: String(params.club),
      avatar: params.avatar,
    });
    if (params.roomId) qs.set('roomId', params.roomId);
    if (params.token) qs.set('token', params.token);
    if (params.ticketId) qs.set('ticketId', params.ticketId);
    if (params.spawnMapId && params.spawnMapId > 0) qs.set('spawnMapId', String(params.spawnMapId));
    if (params.motto) qs.set('motto', params.motto);
    if (params.killMsg) qs.set('killMsg', params.killMsg);
    if (params.lastWord) qs.set('lastWord', params.lastWord);
    if (this.sessionToken) qs.set('sessionToken', this.sessionToken);

    const url = `${proto}//${location.host}/ws?${qs.toString()}`;
    const ws = new WebSocket(url);
    this.ws = ws;

    ws.onopen = () => {
      this.reconnectAttempts = 0;
      cb.onStatus(true);
      cb.onReconnectState?.(false, 0);
      this.startPingLoop();
    };

    ws.onclose = () => {
      if (this.ws !== ws) return;
      this.ws = null;
      this.stopPingLoop();
      cb.onStatus(false);
      if (!this.intentionalClose) {
        this.scheduleReconnect();
      }
    };

    ws.onerror = () => {
      // onclose handles reconnect transition
    };

    ws.onmessage = (ev) => {
      try {
        const msg = JSON.parse(ev.data as string);
        if (msg.type === 'welcome' && msg.payload) {
          this.resetSnapshotCaches();
          if (msg.payload.sessionToken) {
            this.sessionToken = msg.payload.sessionToken;
            try {
              localStorage.setItem(this.sessionStorageKey(), this.sessionToken);
              sessionStorage.removeItem(this.sessionStorageKey());
            } catch {
              // ignore storage errors
            }
          }
          cb.onWelcome(msg.payload.actorId, msg.payload.clubs?.clubs ?? [], {
            roomId: msg.payload.roomId || params.roomId || 'room-1',
            roomName: msg.payload.roomName || '',
            roomMode: msg.payload.roomMode || 'quick',
            sessionToken: msg.payload.sessionToken,
            resumed: Boolean(msg.payload.resumed),
            audio: msg.payload.audio as AudioCatalog | undefined,
          });
        } else if (msg.type === 'snapshot' && msg.payload) {
          const snap = msg.payload as WorldSnapshot;
          if (snap.staticIncluded || snap.obstacles !== undefined) {
            this.cachedStaticMapId = snap.mapId;
            this.cachedObstacles = snap.obstacles ?? [];
            this.cachedTerrainZones = snap.terrainZones ?? [];
            this.cachedBushes = snap.bushes ?? [];
            this.cachedScenery = snap.scenery ?? [];
          } else if (snap.mapId === this.cachedStaticMapId) {
            snap.obstacles = this.cachedObstacles;
            snap.terrainZones = this.cachedTerrainZones;
            snap.bushes = this.cachedBushes;
            snap.scenery = this.cachedScenery;
          }
          if (snap.mapsIncluded || snap.maps !== undefined) {
            this.cachedMaps = snap.maps ?? [];
          } else if (this.cachedMaps.length > 0) {
            snap.maps = this.cachedMaps;
          }
          if (snap.shopStockIncluded || snap.shopStock !== undefined) {
            this.cachedShopStock = snap.shopStock ?? [];
          } else if (this.cachedShopStock.length > 0) {
            snap.shopStock = this.cachedShopStock;
          }
          this.lastServerTick = snap.tick;
          cb.onSnapshot(snap);
        } else if (msg.type === 'pong' && msg.payload) {
          const sentMs = Number(msg.payload.clientTimeMs || 0);
          if (sentMs > 0) {
            const rtt = Math.max(1, Math.round(Date.now() - sentMs));
            cb.onRtt?.(rtt);
          }
        } else if (msg.type === 'log' && msg.payload) {
          const now = new Date();
          const ts = now.toTimeString().slice(0, 8);
          cb.onLog({
            channel: msg.payload.channel || 'system',
            sender: msg.payload.sender || undefined,
            teamId: msg.payload.teamId || undefined,
            text: msg.payload.text || '',
            ts,
          });
        }
      } catch {
        // Ignore malformed packets
      }
    };
  }

  private startPingLoop(): void {
    this.stopPingLoop();
    const sendPing = () => {
      if (this.ws && this.ws.readyState === WebSocket.OPEN) {
        this.ws.send(JSON.stringify({ type: 'ping', payload: { clientTimeMs: Date.now() } }));
      }
    };
    sendPing();
    this.pingTimer = window.setInterval(sendPing, 2000);
  }

  private stopPingLoop(): void {
    if (this.pingTimer !== null) {
      clearInterval(this.pingTimer);
      this.pingTimer = null;
    }
  }

  private scheduleReconnect(): void {
    if (this.intentionalClose || this.reconnectTimer !== null) return;
    if (this.reconnectAttempts >= MAX_RECONNECT_ATTEMPTS) {
      this.lastCb?.onReconnectState?.(false, this.reconnectAttempts);
      return;
    }
    this.reconnectAttempts += 1;
    this.lastCb?.onReconnectState?.(true, this.reconnectAttempts);
    const delays = [1000, 2000, 3000, 5000];
    const delayMs = delays[Math.min(delays.length - 1, this.reconnectAttempts - 1)];
    this.reconnectTimer = window.setTimeout(() => {
      this.reconnectTimer = null;
      if (!this.intentionalClose) {
        this.openSocket();
      }
    }, delayMs);
  }

  private clearTimers(): void {
    this.stopPingLoop();
    if (this.reconnectTimer !== null) {
      clearTimeout(this.reconnectTimer);
      this.reconnectTimer = null;
    }
  }

  sendInput(moveX: number, moveY: number, aimYaw: number, actionBit: number, aimDistM = 7.5): number {
    this.seq += 1;
    const seq = this.seq;
    if (!this.ws || this.ws.readyState !== WebSocket.OPEN) {
      return seq;
    }
    const observedTick = this.lastServerTick > 2 ? this.lastServerTick - 2 : this.lastServerTick;
    const payload: InputPayload = {
      seq,
      clientTick: observedTick,
      moveX,
      moveY,
      aimYaw,
      aimDistM,
      actionBit,
    };
    this.ws.send(JSON.stringify({ type: 'input', payload }));
    return seq;
  }

  sendCommand(type: string, payload?: unknown): void {
    if (!this.ws || this.ws.readyState !== WebSocket.OPEN) return;
    this.ws.send(JSON.stringify({ type, payload }));
  }

  getSessionToken(): string {
    if (this.sessionToken) return this.sessionToken;
    try {
      return localStorage.getItem(this.sessionStorageKey()) || sessionStorage.getItem(this.sessionStorageKey()) || '';
    } catch {
      return '';
    }
  }

  detachToLobby(): void {
    this.intentionalClose = true;
    if (this.ws && this.ws.readyState === WebSocket.OPEN) {
      this.ws.send(JSON.stringify({ type: 'detach_to_lobby' }));
    }
    this.disconnect();
  }

  disconnectKeepSession(): void {
    this.disconnect();
  }

  explicitLeave(): void {
    this.intentionalClose = true;
    if (this.lastParams) {
      try {
        localStorage.removeItem(this.sessionStorageKey());
        sessionStorage.removeItem(this.sessionStorageKey());
      } catch {
        // ignore
      }
    }
    this.sessionToken = '';
    if (this.ws && this.ws.readyState === WebSocket.OPEN) {
      this.ws.send(JSON.stringify({ type: 'leave_room' }));
    }
    this.disconnect();
  }

  disconnect(): void {
    this.intentionalClose = true;
    this.clearTimers();
    this.ws?.close();
    this.ws = null;
  }
}
