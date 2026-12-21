// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * A live document's connection: the editors' sync and awareness framing over the server's
 * WebSocket, and the server's own messages (offline-sync.md §13) - `100`, a writer's snapshot,
 * sent when the server asks with `101`; `102`, the end of the server's hand-out.
 *
 * **The socket is the host's.** It is opened by a function the application hands over, which is
 * where the bearer goes in as the subprotocol (the sync engine's `liveSocket`); this package never
 * sees a token or composes an address.
 *
 * **A reader sends nothing but its awareness.** The server closes the connection of a reader that
 * sends an update (`realtime.read_only`), so a read-only document's local changes - there should
 * be none, the editor is not editable - are dropped rather than sent.
 *
 * **It reconnects** with a doubling wait up to thirty seconds, and answers the server's state
 * vector with only what the server lacks. The server reads no update, so its vector comes empty
 * (SY-F); the server's snapshot and log arrive before it, and the vector derived from them stands
 * in - a writer back from a tunnel sends its offline words, not the whole page again.
 */

import * as decoding from 'lib0/decoding';
import * as encoding from 'lib0/encoding';
import * as awarenessProtocol from 'y-protocols/awareness';
import * as syncProtocol from 'y-protocols/sync';
import * as Y from 'yjs';

const MESSAGE_SYNC = 0;
const MESSAGE_AWARENESS = 1;
const MESSAGE_COMPACT = 100;
const MESSAGE_COMPACTION_DUE = 101;
const MESSAGE_HANDED_OUT = 102;

/** The most one update may hold: the server refuses a larger one (`realtime.update_too_large`). */
export const UPDATE_MAX_BYTES = 1 << 20;

/**
 * The most a record of local changes grows to by merging the next change into it: keystrokes are
 * kept as a few records, each well under the server's bound, so an answer in parts stays in parts.
 */
export const RECORD_MAX_BYTES = 64 * 1024;
/** The closes of a change past the bound: the server's refusal, and a message past its read limit. */
const CLOSE_POLICY = 1008;
const CLOSE_TOO_BIG = 1009;
const TOO_LARGE = 'realtime.update_too_large';

const RECONNECT_BASE_MS = 1_000;
const RECONNECT_MAX_MS = 30_000;
/**
 * How long a socket may take to open. A proxy that holds the upgrade without answering would
 * otherwise leave the document "connecting" for ever, never counted as a failed attempt (rule 7).
 */
export const OPEN_DEADLINE_MS = 10_000;

/**
 * How long another client's awareness state stands without being renewed. Every client present
 * renews its own within half of it, and the server keeps none, so a newcomer has heard from every
 * client present once this long has passed since it connected.
 */
export const AWARENESS_TIMEOUT_MS = awarenessProtocol.outdatedTimeout;

/** The most one awareness message may hold: the server ends a connection that sends a larger one (whiteboard specification-client.md §3.7). */
const AWARENESS_MAX_BYTES = 16 * 1024;

/** The close code the server ends a connection with when access ends while connected. */
export const CLOSE_ACCESS_ENDED = 4403;
/** The close code of a writer past its byte budget; the reason names the seconds to wait. */
export const CLOSE_TOO_FAST = 4429;

/** The part of a WebSocket the provider uses, so a test can hand in a fake. */
export interface LiveSocket {
  binaryType: string;
  readonly readyState: number;
  onopen: ((event: unknown) => void) | null;
  onmessage: ((event: { data: unknown }) => void) | null;
  onclose: ((event: { code: number; reason?: string }) => void) | null;
  onerror: ((event: unknown) => void) | null;
  send(data: Uint8Array): void;
  close(code?: number): void;
}

export type LiveStatus = 'connecting' | 'connected' | 'offline' | 'refused';

export interface LiveDocumentOptions {
  /** Opens a new socket to the document. Asked again on every reconnect. */
  readonly open: () => LiveSocket | Promise<LiveSocket>;
  /** Whether the reader may write; a reader's local changes are not sent. */
  readonly writable: boolean;
  /** Told whenever the connection's state changes. */
  readonly onStatus?: (status: LiveStatus) => void;
  /** Told once the server's snapshot and log have been applied after a connection opened. */
  readonly onSynced?: () => void;
  /** The timer, injected so a test can run the reconnect at once (rule 4). */
  readonly schedule?: (run: () => void, ms: number) => () => void;
  /** The timer for a socket's opening deadline, injected like `schedule`. */
  readonly deadline?: (run: () => void, ms: number) => () => void;
  /**
   * Keeps a writer's words the server has not had yet on the device, so a tab closed or reloaded
   * offline loses none: what it loads is applied before the first connection and sent on it.
   */
  readonly keep?: UpdateKeeper;
  /** Told how many local changes wait for the server, whenever that changes. */
  readonly onUnsent?: (count: number) => void;
  /**
   * Told when the device's store refuses to keep the words (full, gone) and when a later save
   * lands: meanwhile they live in this tab only.
   */
  readonly onKeepFailed?: (failed: boolean) => void;
  /**
   * Whether a local change, by its transaction's origin, is nobody's to keep: a saved scene seeded
   * into an empty document, which the server holds already. It is sent, never kept or counted.
   */
  readonly unkept?: (origin: unknown) => boolean;
  /** Where the page's `pagehide` and `pageshow` arrive: the window, or a test's own target. */
  readonly page?: Pick<EventTarget, 'addEventListener' | 'removeEventListener'>;
}

/** Why a document was refused: a change past the server's bound. */
export type LiveRefusal = 'too_large';

/** One tab's kept records, by the merge client that wrote them; none for an older release's. */
export interface KeptRecords {
  readonly owner?: number;
  readonly updates: readonly Uint8Array[];
  /** How many changes each record holds; absent where an older release kept them (1 each). */
  readonly counts?: readonly number[];
}

/**
 * The device's store of a document's unsent updates, shared by every tab of the person on it:
 * each tab replaces only its own records, so two tabs never overwrite each other's words.
 */
export interface UpdateKeeper {
  /** Every tab's records for the document. */
  load(): Promise<readonly KeptRecords[]>;
  /** Replaces what tab `owner` keeps; an empty list removes it. */
  save(owner: number, updates: readonly Uint8Array[], counts: readonly number[]): Promise<void>;
  /** Removes another tab's records, unless they changed since `seen` was loaded. */
  forget(seen: KeptRecords): Promise<void>;
}

const OPEN = 1;

function later(run: () => void, ms: number): () => void {
  const handle = setTimeout(run, ms);
  return () => clearTimeout(handle);
}

export class LiveDocument {
  readonly doc: Y.Doc;
  readonly awareness: awarenessProtocol.Awareness;
  readonly #options: LiveDocumentOptions;
  #socket: LiveSocket | undefined;
  #status: LiveStatus = 'connecting';
  #attempt = 0;
  #cancelRetry: (() => void) | undefined;
  #cancelDeadline: (() => void) | undefined;
  #destroyed = false;
  #synced = false;
  /** The server's snapshot and log on this connection, until its state vector arrives. */
  #held: Uint8Array[] = [];
  #answered = false;
  #handedEmpty = false;
  #handedOut = false;
  #refusedFor: LiveRefusal | undefined;
  /** The state vector the last answer was made against, to keep its words again if it is refused. */
  #answeredTo: Uint8Array | undefined;
  /**
   * Local changes the server is not known to hold, in the order they were made, in records: those
   * made while no answered connection carried them, and those a connection carried before it
   * dropped. Kept on the device until a hand-out's state vector covers them.
   */
  #unsent: Uint8Array[] = [];
  /** How many changes each record of `#unsent` holds, so the count follows what stays kept. */
  #counts: number[] = [];
  #unsentCount = 0;
  #keepFailed = false;
  /**
   * Live changes the answered connection carried, held in memory: the server sends no word that it
   * stored one, so they are kept on the device only if the connection drops. Merged in runs of at
   * most `RECORD_MAX_BYTES` as each run closes, not change by change; nothing trims them before
   * the drop, so they hold what this connection carried, about what the person typed on it.
   */
  #carried: Uint8Array[] = [];
  #carriedCounts: number[] = [];
  /** The run being carried, unmerged, and its size. */
  #carrying: Uint8Array[] = [];
  #carryingBytes = 0;
  #carriedCount = 0;
  /**
   * Records taken from other tabs: this tab's own changes are never merged into one, so a record
   * the other tab merges further still holds it whole and it is counted once.
   */
  #taken = new WeakSet<Uint8Array>();

  constructor(doc: Y.Doc, options: LiveDocumentOptions) {
    this.doc = doc;
    this.awareness = new awarenessProtocol.Awareness(doc);
    this.#options = options;
    doc.on('update', this.#onUpdate);
    this.awareness.on('update', this.#onAwareness);
    this.#page()?.addEventListener('pagehide', this.#onHide);
    this.#page()?.addEventListener('pageshow', this.#onShow);
    void this.#restore().then(() => this.#connect());
  }

  /** How many local changes wait for the server. */
  get unsent(): number {
    return this.#unsentCount;
  }

  /**
   * An opening takes every other key's records in, keeps them under this tab and then forgets each
   * key it took whole: a page opened again and again offline leaves one key, its count what was
   * typed. A tab still open whose key is forgotten keeps its records in memory and under this
   * tab's key, and writes its own key again at its next save; a key changed since it was read is
   * not forgotten (offline-sync.md §13).
   */
  async #restore(): Promise<void> {
    const keep = this.#options.keep;
    if (!keep || !this.#options.writable) return;
    let groups: readonly KeptRecords[] = [];
    try {
      groups = await keep.load();
    } catch {
      return;
    }
    if (this.#destroyed) return;
    const adopted = this.#adopt(groups);
    if (adopted.length === 0) return;
    // Taken records are merged once here, so the openings do not add a record each.
    if (this.#unsent.length === adopted.length) this.#mergeTaken();
    this.#setUnsent(this.#counts.reduce((sum, count) => sum + count, 0));
    await this.#forgetTaken(groups);
  }

  /**
   * Takes other tabs' kept records into this one, unless `covered` says the server holds it, or a
   * record this tab holds already holds it whole: applied as the server's - not sent on their own,
   * but part of what the answer to its vector carries - and kept under this tab until a hand-out
   * covers them. A taken record that holds one of this tab's whole replaces it, its count with it,
   * so a record another tab merged further is counted once. Answers those taken.
   */
  #adopt(groups: readonly KeptRecords[], covered?: (record: Uint8Array) => boolean): Uint8Array[] {
    const adopted: Uint8Array[] = [];
    let extents = this.#unsent.map(extentOf);
    for (const group of groups) {
      if (group.owner === this.doc.clientID) continue;
      group.updates.forEach((update, at) => {
        if (covered?.(update)) return;
        const extent = extentOf(update);
        if (extents.some((held) => holds(held, extent))) return;
        Y.applyUpdate(this.doc, update, this);
        this.#taken.add(update);
        const count = group.counts?.[at] ?? 1;
        const inner = extents.flatMap((held, index) => (holds(extent, held) ? [index] : []));
        if (inner.length === 0) {
          this.#unsent = [...this.#unsent, update];
          this.#counts = [...this.#counts, count];
          extents = [...extents, extent];
        } else {
          const first = inner[0] as number;
          const kept = (_: unknown, index: number) => index === first || !inner.includes(index);
          this.#unsent = this.#unsent.map((held, index) => (index === first ? update : held)).filter(kept);
          this.#counts = this.#counts.map((held, index) => (index === first ? count : held)).filter(kept);
          extents = extents.map((held, index) => (index === first ? extent : held)).filter(kept);
        }
        adopted.push(update);
      });
    }
    return adopted;
  }

  /** Merges the records an opening took in into runs of at most `RECORD_MAX_BYTES`. */
  #mergeTaken(): void {
    const records: Uint8Array[] = [];
    const counts: number[] = [];
    this.#unsent.forEach((record, at) => {
      const last = records.at(-1);
      const count = this.#counts[at] ?? 1;
      if (last === undefined || last.byteLength + record.byteLength > RECORD_MAX_BYTES) {
        records.push(record);
        counts.push(count);
      } else {
        records[records.length - 1] = Y.mergeUpdates([last, record]);
        counts[counts.length - 1] = (counts.at(-1) as number) + count;
      }
    });
    this.#unsent = records;
    this.#counts = counts;
    for (const record of records) this.#taken.add(record);
  }

  /**
   * Keeps what this tab holds, then forgets each other key whose every record the server or this
   * tab holds, unless it changed since it was read.
   */
  async #forgetTaken(groups: readonly KeptRecords[], covered?: (record: Uint8Array) => boolean): Promise<void> {
    const keep = this.#options.keep;
    if (!keep) return;
    try {
      await keep.save(this.doc.clientID, this.#unsent, this.#counts);
    } catch {
      this.#kept(false);
      return;
    }
    this.#kept(true);
    const extents = this.#unsent.map(extentOf);
    for (const group of groups) {
      if (group.owner === this.doc.clientID) continue;
      const whole = group.updates.every((update) => covered?.(update) || extents.some((held) => holds(held, extentOf(update))));
      if (whole) await keep.forget(group).catch(() => {});
    }
  }

  /**
   * After an answer: the records other tabs keep that the server lacks are sent by this one, in
   * parts under the bound, and kept under it until a hand-out covers them. A key holding a record
   * past the bound is left to its tab, or to the next opening, which holds its text and is
   * refused at its answer, where the person can make it smaller (offline-sync.md §13).
   */
  async #takeOver(covered: (record: Uint8Array) => boolean): Promise<void> {
    const keep = this.#options.keep;
    if (!keep) return;
    let groups: readonly KeptRecords[] = [];
    try {
      groups = await keep.load();
    } catch {
      return;
    }
    if (this.#destroyed) return;
    const others = groups.filter((group) => group.owner !== this.doc.clientID
      && !group.updates.some((update) => update.byteLength > UPDATE_MAX_BYTES && !covered(update)));
    const before = Y.encodeStateVector(this.doc);
    const adopted = this.#adopt(others, covered);
    if (adopted.length > 0 && this.#answered && this.#socket?.readyState === OPEN) {
      // The rest of what they hold waits for the next answer's difference.
      for (const part of this.#parts(before, adopted) ?? []) this.#send(step2(part));
    }
    await this.#forgetTaken(others, covered);
  }

  #setUnsent(count: number): void {
    this.#unsentCount = count;
    this.#options.onUnsent?.(count);
  }

  #keep(): void {
    void this.#options.keep?.save(this.doc.clientID, this.#unsent, this.#counts).then(() => this.#kept(true), () => this.#kept(false));
  }

  #kept(landed: boolean): void {
    if (this.#keepFailed === !landed) return;
    this.#keepFailed = !landed;
    this.#options.onKeepFailed?.(!landed);
  }

  /** Whether the device's store refused the last save: the words wait in this tab only. */
  get keepFailed(): boolean {
    return this.#keepFailed;
  }

  get status(): LiveStatus {
    return this.#status;
  }

  /**
   * How many connections in a row failed before they opened. Several while the rest of the API
   * answers is the mark of a proxy that does not pass the upgrade: the reader is told so instead
   * of a retry that never ends.
   */
  get failedAttempts(): number {
    return this.#attempt;
  }

  /**
   * Whether the server handed out nothing before its state vector on the last connection a writer
   * answered: a document the server holds no update of, whatever this device put meanwhile.
   */
  get handedEmpty(): boolean {
    return this.#handedEmpty;
  }

  /** Why the document is `refused`, where the refusal is one *Try again* may get past. */
  get refusedFor(): LiveRefusal | undefined {
    return this.#refusedFor;
  }

  /**
   * Connects again after a change past the bound was refused: what the person removed since is
   * gone from the difference, which is then sent.
   */
  retry(): void {
    if (this.#destroyed || this.#refusedFor === undefined || this.#socket) return;
    this.#refusedFor = undefined;
    this.#attempt = 0;
    void this.#connect();
  }

  /** Whether the server's state has arrived on the current connection. */
  get synced(): boolean {
    return this.#synced;
  }

  /**
   * Whether the server's state vector, which ends its hand-out, has arrived on any connection; what
   * changes after it is news. The server sends it to a writer only, so a reader's stays false.
   */
  get isHandedOut(): boolean {
    return this.#handedOut;
  }

  #page(): LiveDocumentOptions['page'] {
    return this.#options.page ?? (typeof window === 'undefined' ? undefined : window);
  }

  /** This device's state while the page is hidden, given back if it comes back from the browser's cache. */
  #hidden: Record<string, unknown> | null = null;

  /**
   * A page that is left - reloaded, closed, navigated away - tells the others at once, as `destroy`
   * does: the server sends nothing for a connection that ends, so they would count it until the
   * awareness timeout.
   */
  #onHide = () => {
    this.#hidden = this.awareness.getLocalState();
    if (this.#hidden !== null) awarenessProtocol.removeAwarenessStates(this.awareness, [this.doc.clientID], 'pagehide');
  };

  #onShow = (event: Event) => {
    if (!(event as PageTransitionEvent).persisted || this.#hidden === null) return;
    this.awareness.setLocalState(this.#hidden);
    this.#hidden = null;
  };

  destroy(): void {
    this.#page()?.removeEventListener('pagehide', this.#onHide);
    this.#page()?.removeEventListener('pageshow', this.#onShow);
    this.#destroyed = true;
    this.#cancelRetry?.();
    this.#cancelDeadline?.();
    this.doc.off('update', this.#onUpdate);
    // Removed while still heard, so the removal is sent: the others see this device leave now, not
    // after the awareness timeout, and the next writer saves at once (specification-client §3.5).
    awarenessProtocol.removeAwarenessStates(this.awareness, [this.doc.clientID], 'destroy');
    this.awareness.off('update', this.#onAwareness);
    this.#socket?.close(1000);
    this.#socket = undefined;
    this.awareness.destroy();
  }

  async #connect(): Promise<void> {
    if (this.#destroyed) return;
    this.#setStatus('connecting');
    let socket: LiveSocket;
    try {
      socket = await this.#options.open();
    } catch {
      this.#retry();
      return;
    }
    if (this.#destroyed) {
      socket.close(1000);
      return;
    }
    this.#socket = socket;
    this.#synced = false;
    this.#held = [];
    this.#answered = false;
    socket.binaryType = 'arraybuffer';
    this.#cancelDeadline = (this.#options.deadline ?? later)(() => {
      if (this.#socket !== socket || socket.readyState === OPEN) return;
      this.#socket = undefined;
      socket.close(1000);
      this.#retry();
    }, OPEN_DEADLINE_MS);
    socket.onopen = () => {
      this.#cancelDeadline?.();
      this.#attempt = 0;
      this.#setStatus('connected');
      if (this.#options.writable) {
        const encoder = encoding.createEncoder();
        encoding.writeVarUint(encoder, MESSAGE_SYNC);
        syncProtocol.writeSyncStep1(encoder, this.doc);
        socket.send(encoding.toUint8Array(encoder));
      }
      if (this.awareness.getLocalState() !== null) {
        socket.send(awarenessMessage(this.awareness, [this.doc.clientID]));
      }
    };
    socket.onmessage = (event) => this.#receive(new Uint8Array(event.data as ArrayBuffer));
    socket.onclose = (event) => {
      if (this.#socket !== socket) return;
      this.#cancelDeadline?.();
      this.#socket = undefined;
      this.#dropped();
      if (event.code === CLOSE_ACCESS_ENDED) {
        this.#setStatus('refused');
        return;
      }
      if ((event.code === CLOSE_POLICY && event.reason === TOO_LARGE) || event.code === CLOSE_TOO_BIG) {
        this.#refuseTooLarge();
        return;
      }
      if (event.code === CLOSE_TOO_FAST) {
        // Reconnecting sooner would be refused again; what was written meanwhile waits in the doc.
        const seconds = Number(event.reason?.split(':')[1]);
        this.#retry(Number.isFinite(seconds) && seconds > 0 ? seconds * 1000 : RECONNECT_MAX_MS);
        return;
      }
      this.#retry();
    };
    socket.onerror = () => {};
  }

  /**
   * The connection ended: other people's cursors are gone with it, and what it carried or was
   * answered with is not known to be stored, so it waits again and is kept on the device.
   */
  #dropped(): void {
    const others = [...this.awareness.getStates().keys()].filter((id) => id !== this.doc.clientID);
    awarenessProtocol.removeAwarenessStates(this.awareness, others, 'connection');
    // The records answered on this connection wait again, beside what it carried.
    const waiting = this.#counts.reduce((sum, count) => sum + count, 0) + this.#carriedCount;
    this.#closeRun();
    const carried = this.#carried.length > 0;
    this.#unsent = [...this.#unsent, ...this.#carried];
    this.#counts = [...this.#counts, ...this.#carriedCounts];
    this.#carried = [];
    this.#carriedCounts = [];
    this.#carriedCount = 0;
    this.#setUnsent(waiting);
    if (carried) this.#keep();
  }

  /**
   * A change past the bound: reconnecting would send it again and be refused again. Its words stay
   * in the document and kept on the device, until the person makes the change smaller.
   */
  #refuseTooLarge(): void {
    if (this.#unsent.length === 0 && this.#answeredTo) {
      this.#unsent = [Y.encodeStateAsUpdate(this.doc, this.#answeredTo)];
      this.#counts = [Math.max(1, this.#unsentCount)];
      this.#setUnsent(this.#counts[0] as number);
      this.#keep();
    }
    this.#refusedFor = 'too_large';
    this.#setStatus('refused');
  }

  #retry(atLeast = 0): void {
    if (this.#destroyed) return;
    this.#setStatus('offline');
    const wait = Math.max(atLeast, Math.min(RECONNECT_MAX_MS, RECONNECT_BASE_MS * 2 ** this.#attempt++));
    this.#cancelRetry = (this.#options.schedule ?? later)(() => void this.#connect(), wait);
  }

  #receive(data: Uint8Array): void {
    const decoder = decoding.createDecoder(data);
    const type = decoding.readVarUint(decoder);
    switch (type) {
      case MESSAGE_SYNC: {
        if (this.#options.writable && !this.#answered && this.#answerStep1(data)) return;
        const encoder = encoding.createEncoder();
        encoding.writeVarUint(encoder, MESSAGE_SYNC);
        const kind = syncProtocol.readSyncMessage(decoder, encoder, this.doc, this);
        // A reply to the server's state vector is everything this side holds - a writer's only.
        if (kind === syncProtocol.messageYjsSyncStep1 && this.#options.writable && encoding.length(encoder) > 1) {
          this.#send(encoding.toUint8Array(encoder));
        }
        if (!this.#synced && (kind === syncProtocol.messageYjsSyncStep1 || !this.#options.writable)) {
          this.#synced = true;
          this.#options.onSynced?.();
        }
        return;
      }
      case MESSAGE_AWARENESS: {
        const update = decoding.readVarUint8Array(decoder);
        this.#knowsMe = carries(update, this.doc.clientID);
        try {
          awarenessProtocol.applyAwarenessUpdate(this.awareness, update, this);
        } finally {
          this.#knowsMe = false;
        }
        return;
      }
      case MESSAGE_HANDED_OUT: {
        // The server's hand-out ended: a reader's, which no state vector ends, is synced here. A
        // writer's comes before its state vector, and is synced by its answer to it.
        this.#handedOut = true;
        if (!this.#options.writable && !this.#synced) {
          this.#synced = true;
          this.#options.onSynced?.();
        }
        return;
      }
      case MESSAGE_COMPACTION_DUE: {
        if (!this.#options.writable) return;
        const head = decoding.readVarUint(decoder);
        const encoder = encoding.createEncoder();
        encoding.writeVarUint(encoder, MESSAGE_COMPACT);
        encoding.writeVarUint(encoder, head);
        encoding.writeVarUint8Array(encoder, Y.encodeStateAsUpdate(this.doc));
        this.#send(encoding.toUint8Array(encoder));
        return;
      }
      default:
        // A type this client does not speak, as the protocol allows.
        return;
    }
  }

  /**
   * Holds what the server hands out before its state vector, and answers that vector with the
   * difference to it. False leaves the message to the sync protocol.
   */
  #answerStep1(data: Uint8Array): boolean {
    const decoder = decoding.createDecoder(data);
    decoding.readVarUint(decoder);
    const kind = decoding.readVarUint(decoder);
    if (kind !== syncProtocol.messageYjsSyncStep1) {
      this.#held.push(decoding.readVarUint8Array(decoder));
      return false;
    }
    let vector = decoding.readVarUint8Array(decoder);
    if (Y.decodeStateVector(vector).size === 0 && this.#held.length > 0) {
      vector = Y.encodeStateVectorFromUpdate(Y.mergeUpdates(this.#held));
    }
    this.#handedEmpty = Y.decodeStateVector(vector).size === 0;
    this.#handedOut = true;
    const handed = this.#held;
    this.#held = [];
    this.#answered = true;
    this.#answeredTo = vector;
    const covered = this.#settle(vector, handed);
    const parts = this.#parts(vector);
    if (parts === undefined) {
      // Nothing the server could apply fits: sent, it would be stored and never read. The page is
      // still the live document's, so the person sees the kept words and can make them smaller.
      const socket = this.#socket;
      this.#socket = undefined;
      socket?.close(1000);
      this.#dropped();
      this.#syncedOnce();
      this.#refuseTooLarge();
      return true;
    }
    for (const part of parts) this.#send(step2(part));
    // Sent is not stored: the records stay kept until a later hand-out covers them.
    if (this.#unsentCount > 0) this.#setUnsent(0);
    this.#syncedOnce();
    void this.#takeOver(covered);
    return true;
  }

  #syncedOnce(): void {
    if (this.#synced) return;
    this.#synced = true;
    this.#options.onSynced?.();
  }

  /**
   * Forgets the records the server holds: their words within its vector, and their deletions
   * within what it handed out. A vector says nothing of deletions; a record whose words the
   * server stored by another update may hold a deletion it never received.
   */
  #settle(vector: Uint8Array, handed: readonly Uint8Array[]): (record: Uint8Array) => boolean {
    const held = Y.decodeStateVector(vector);
    let shown: DeleteRanges | undefined;
    const shownIn = (record: Uint8Array) => {
      const own = deleteRangesOf([record]);
      return own.size === 0 || within(own, (shown ??= deleteRangesOf(handed)));
    };
    const covered = (record: Uint8Array) => [...Y.parseUpdateMeta(record).to].every(([client, clock]) => clock <= (held.get(client) ?? 0))
      && shownIn(record);
    // What the connection carried was moved to `#unsent` when it dropped, before this answer.
    const left = this.#unsent.map((record) => !covered(record));
    if (left.every(Boolean)) return covered;
    this.#unsent = this.#unsent.filter((_, at) => left[at]);
    this.#counts = this.#counts.filter((_, at) => left[at]);
    this.#keep();
    return covered;
  }

  /**
   * The answer to the server's vector, in parts under the bound (contract.md §5.2): the whole
   * difference where it fits; else the records that follow on what the server holds, in order,
   * then what else it lacks. Cut by writer, one person's offline words stay in their records, and
   * every part repeats the whole delete set (`stages/s5.md`, *Measurements*). A record past the
   * bound is sent and refused (`realtime.update_too_large`). Undefined where what else it lacks
   * passes the bound: no part would leave the server a document it can apply.
   */
  #parts(vector: Uint8Array, records: readonly Uint8Array[] = this.#unsent): Uint8Array[] | undefined {
    const whole = Y.encodeStateAsUpdate(this.doc, vector);
    if (whole.byteLength <= UPDATE_MAX_BYTES || records.length === 0) return [whole];
    const covered = Y.decodeStateVector(vector);
    const parts: Uint8Array[] = [];
    for (const record of records) {
      const { from, to } = Y.parseUpdateMeta(record);
      // A record after a gap the server lacks would be stored and never applied.
      if ([...from].some(([client, clock]) => clock > (covered.get(client) ?? 0))) continue;
      parts.push(record);
      for (const [client, clock] of to) covered.set(client, Math.max(clock, covered.get(client) ?? 0));
    }
    const rest = Y.encodeStateAsUpdate(this.doc, vectorOf(covered));
    // An empty update is two zero bytes: nothing left to send.
    if (rest.byteLength <= 2) return parts;
    return rest.byteLength <= UPDATE_MAX_BYTES ? [...parts, rest] : undefined;
  }

  #onUpdate = (update: Uint8Array, origin: unknown) => {
    if (origin === this || !this.#options.writable) return;
    // Not the person's change: sent, and a drop leaves nothing of it waiting.
    const mine = !this.#options.unkept?.(origin);
    if (mine && (this.#socket?.readyState !== OPEN || !this.#answered)) {
      const last = this.#unsent.at(-1);
      if (last === undefined || this.#taken.has(last) || last.byteLength + update.byteLength > RECORD_MAX_BYTES) {
        this.#unsent = [...this.#unsent, update];
        this.#counts = [...this.#counts, 1];
      } else {
        this.#unsent = [...this.#unsent.slice(0, -1), Y.mergeUpdates([last, update])];
        this.#counts = [...this.#counts.slice(0, -1), (this.#counts.at(-1) as number) + 1];
      }
      this.#setUnsent(this.#unsentCount + 1);
      this.#keep();
    } else if (mine) {
      if (this.#carryingBytes + update.byteLength > RECORD_MAX_BYTES) this.#closeRun();
      this.#carrying.push(update);
      this.#carryingBytes += update.byteLength;
      this.#carriedCount += 1;
    }
    this.#send(updateMessage(update));
  };

  /** Merges the run being carried into one record of `#carried`. */
  #closeRun(): void {
    if (this.#carrying.length === 0) return;
    this.#carried.push(this.#carrying.length === 1 ? (this.#carrying[0] as Uint8Array) : Y.mergeUpdates(this.#carrying));
    this.#carriedCounts.push(this.#carrying.length);
    this.#carrying = [];
    this.#carryingBytes = 0;
  }

  /** Whether the awareness message being applied carries this device's own state: its sender knows it. */
  #knowsMe = false;
  /** Devices seen for the first time whose answer is due, sent together at the end of the burst. */
  #newcomers: number[] = [];

  #onAwareness = ({ added, updated, removed }: { added: number[]; updated: number[]; removed: number[] }, origin: unknown) => {
    if (origin === this) {
      // The server keeps no awareness, so a device seen for the first time knows nothing of this
      // one until its next renewal - unless its message carries this device's state, as an answer
      // does. Told once, unchanged: the others ignore a clock they hold.
      if (added.length === 0 || this.#knowsMe || this.awareness.getLocalState() === null) return;
      if (this.#newcomers.length === 0) queueMicrotask(this.#answer);
      this.#newcomers.push(...added);
      return;
    }
    this.#send(awarenessMessage(this.awareness, [...added, ...updated, ...removed]));
  };

  /**
   * One answer for every newcomer of a burst, carrying their states beside this device's: each of
   * them then knows it is known here, and answers nothing back. Past the server's bound the
   * newcomers are carried in several answers; one too large to carry is answered without its state.
   */
  #answer = () => {
    const states = this.awareness.getStates();
    const newcomers = [...new Set(this.#newcomers)].filter((id) => states.has(id));
    this.#newcomers = [];
    if (this.#destroyed || newcomers.length === 0 || this.awareness.getLocalState() === null) return;
    const answer = (ids: number[]) => awarenessMessage(this.awareness, [this.doc.clientID, ...ids]);
    const groups: number[][] = [[]];
    for (const id of newcomers) {
      const last = groups.at(-1) as number[];
      if (answer([...last, id]).length <= AWARENESS_MAX_BYTES) last.push(id);
      else if (answer([id]).length <= AWARENESS_MAX_BYTES) groups.push([id]);
    }
    for (const ids of groups) this.#send(answer(ids));
  };

  #send(message: Uint8Array): void {
    if (this.#socket?.readyState === OPEN) this.#socket.send(message);
  }

  #setStatus(status: LiveStatus): void {
    if (status === this.#status) return;
    this.#status = status;
    this.#options.onStatus?.(status);
  }
}

/** A sync step two carrying one update: what the server stores as it stores any update. */
function step2(update: Uint8Array): Uint8Array {
  const encoder = encoding.createEncoder();
  encoding.writeVarUint(encoder, MESSAGE_SYNC);
  encoding.writeVarUint(encoder, syncProtocol.messageYjsSyncStep2);
  encoding.writeVarUint8Array(encoder, update);
  return encoding.toUint8Array(encoder);
}

/** Deleted ranges by client, each client's sorted and joined where they touch. */
type DeleteRanges = Map<number, { clock: number; len: number }[]>;

function deleteRangesOf(updates: readonly Uint8Array[]): DeleteRanges {
  const ranges: DeleteRanges = new Map();
  for (const update of updates) {
    for (const [client, items] of Y.decodeUpdate(update).ds.clients) {
      const list = ranges.get(client) ?? [];
      for (const { clock, len } of items) list.push({ clock, len });
      ranges.set(client, list);
    }
  }
  return joined(ranges);
}

/** A record's items and its deletions, by client. */
interface Extent {
  readonly items: DeleteRanges;
  readonly deletes: DeleteRanges;
}

function extentOf(record: Uint8Array): Extent {
  const decoded = Y.decodeUpdate(record);
  const items: DeleteRanges = new Map();
  for (const struct of decoded.structs) {
    // A skip is a gap in a merged update, not an item it holds.
    if (struct instanceof Y.Skip) continue;
    const list = items.get(struct.id.client) ?? [];
    list.push({ clock: struct.id.clock, len: struct.length });
    items.set(struct.id.client, list);
  }
  return { items: joined(items), deletes: deleteRangesOf([record]) };
}

/** Whether `outer` holds every item and every deletion of `inner`. */
function holds(outer: Extent, inner: Extent): boolean {
  return within(inner.items, outer.items) && within(inner.deletes, outer.deletes);
}

/** Each client's ranges sorted and joined where they touch. */
function joined(ranges: DeleteRanges): DeleteRanges {
  for (const [client, list] of ranges) {
    list.sort((a, b) => a.clock - b.clock);
    const touching: { clock: number; len: number }[] = [];
    for (const range of list) {
      const last = touching.at(-1);
      if (last && range.clock <= last.clock + last.len) last.len = Math.max(last.len, range.clock + range.len - last.clock);
      else touching.push({ ...range });
    }
    ranges.set(client, touching);
  }
  return ranges;
}

/** Whether every deleted range of `inner` lies within one of `outer`. */
function within(inner: DeleteRanges, outer: DeleteRanges): boolean {
  for (const [client, list] of inner) {
    const held = outer.get(client) ?? [];
    for (const { clock, len } of list) {
      if (!held.some((range) => range.clock <= clock && clock + len <= range.clock + range.len)) return false;
    }
  }
  return true;
}

/** A state vector as the merge library writes one. */
function vectorOf(vector: ReadonlyMap<number, number>): Uint8Array {
  const encoder = encoding.createEncoder();
  encoding.writeVarUint(encoder, vector.size);
  for (const [client, clock] of vector) {
    encoding.writeVarUint(encoder, client);
    encoding.writeVarUint(encoder, clock);
  }
  return encoding.toUint8Array(encoder);
}

/** A sync update carrying one change, as the merge library's providers send it. */
function updateMessage(update: Uint8Array): Uint8Array {
  const encoder = encoding.createEncoder();
  encoding.writeVarUint(encoder, MESSAGE_SYNC);
  syncProtocol.writeUpdate(encoder, update);
  return encoding.toUint8Array(encoder);
}

/** Whether an awareness update holds a state for this client - not its removal. */
function carries(update: Uint8Array, clientID: number): boolean {
  const decoder = decoding.createDecoder(update);
  const count = decoding.readVarUint(decoder);
  for (let i = 0; i < count; i++) {
    const id = decoding.readVarUint(decoder);
    decoding.readVarUint(decoder);
    const state = decoding.readVarString(decoder);
    if (id === clientID) return state !== 'null';
  }
  return false;
}

function awarenessMessage(awareness: awarenessProtocol.Awareness, clients: number[]): Uint8Array {
  const encoder = encoding.createEncoder();
  encoding.writeVarUint(encoder, MESSAGE_AWARENESS);
  encoding.writeVarUint8Array(encoder, awarenessProtocol.encodeAwarenessUpdate(awareness, clients));
  return encoding.toUint8Array(encoder);
}
