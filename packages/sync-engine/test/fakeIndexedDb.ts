// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// The slice of IndexedDB `IndexedDbStorage` uses, in memory, so that the shared storage test can
// hold the browser store to the same promises as the memory store where the tests run - Node has
// no IndexedDB. What it fakes is the request-and-event shape: open with an upgrade, a transaction
// over one object store with a compound key path, get/put/delete/getAll, an index with a unique
// key cursor, and deleteDatabase. As the real store, read-write transactions run one after
// another in the order they were made: one made while another is unfinished holds its requests
// until that one completes. What a real engine does with the same calls is the browser
// job's question (apps/webapp/e2e), which opens the real store in three engines.

type Listener = (() => void) | null;

class FakeRequest<T> {
  result!: T;
  error: Error | null = null;
  onsuccess: Listener = null;
  onerror: Listener = null;
  onupgradeneeded: Listener = null;
  onblocked: Listener = null;
  readonly #transaction: FakeTransaction | undefined;

  constructor(transaction?: FakeTransaction) {
    this.#transaction = transaction;
  }

  succeed(result: T): void {
    this.result = result;
    this.#transaction?.issued();
    this.#deliver();
  }

  /** Issued now; read or written once its transaction runs, which a writer before it holds back. */
  issue(apply: () => T): void {
    if (!this.#transaction) {
      this.succeed(apply());
      return;
    }
    this.#transaction.issued();
    this.#transaction.run(() => {
      this.result = apply();
      this.#deliver();
    });
  }

  #deliver(): void {
    queueMicrotask(() => {
      this.#transaction?.delivering();
      this.onsuccess?.();
      this.#transaction?.delivered();
    });
  }
}

/**
 * The part of a transaction's life the store depends on. A transaction is active in the task
 * that created it and in each request's success continuation - microtasks included, which is how
 * one `await` chains a thousand puts on one transaction - and inactive once such a task has
 * ended. When it goes inactive with no request outstanding it is finished: a request issued on it
 * throws `TransactionInactiveError`, `objectStore()` still answers, and `oncomplete` fires a
 * task later. That last window is what the store must survive.
 */
class FakeTransaction {
  #active = true;
  #outstanding = 0;
  #finished = false;
  oncomplete: Listener = null;
  onabort: Listener = null;
  onerror: Listener = null;
  readonly #database: FakeDatabase;
  /** What waits for the writer before this one to complete; undefined once this one runs. */
  #held: (() => void)[] | undefined;

  constructor(database: FakeDatabase, held: boolean) {
    this.#database = database;
    this.#held = held ? [] : undefined;
    this.#deactivateLater();
  }

  run(apply: () => void): void {
    if (this.#held) this.#held.push(apply);
    else apply();
  }

  /** The writer before this one completed: what this one was asked runs now, in order. */
  start(): void {
    const held = this.#held ?? [];
    this.#held = undefined;
    for (const apply of held) apply();
    if (held.length === 0) this.#deactivateLater();
  }

  #deactivateLater(): void {
    setTimeout(() => {
      this.#active = false;
      if (this.#outstanding === 0 && !this.#finished && !this.#held) {
        this.#finished = true;
        setTimeout(() => {
          this.oncomplete?.();
          this.#database.completed(this);
        }, 0);
      }
    }, 0);
  }

  issued(): void {
    if (!this.#active) {
      throw new DOMException('the transaction is not active', 'TransactionInactiveError');
    }
    this.#outstanding += 1;
  }

  delivering(): void {
    this.#outstanding -= 1;
    this.#active = true;
  }

  delivered(): void {
    this.#deactivateLater();
  }

  objectStore(name: string): FakeObjectStore {
    const held = this.#database.stores.get(name);
    if (!held) throw new Error(`no store ${name}`);
    return new FakeObjectStore(held.rows, held.keyPath, held.indexes, this);
  }
}

/** A compound key as a string, so a Map can hold it. */
const keyOf = (key: unknown): string => JSON.stringify(key);

class FakeIndex {
  readonly #rows: Map<string, Record<string, unknown>>;
  readonly #field: string;
  readonly #transaction: FakeTransaction | undefined;

  constructor(rows: Map<string, Record<string, unknown>>, field: string, transaction: FakeTransaction | undefined) {
    this.#rows = rows;
    this.#field = field;
    this.#transaction = transaction;
  }

  getAll(value: unknown): FakeRequest<unknown[]> {
    const request = new FakeRequest<unknown[]>(this.#transaction);
    request.issue(() => [...this.#rows.values()].filter((row) => row[this.#field] === value).map((row) => structuredClone(row)));
    return request;
  }

  openKeyCursor(_range: null, direction: string): FakeRequest<{ key: unknown; continue(): void } | null> {
    const request = new FakeRequest<{ key: unknown; continue(): void } | null>(this.#transaction);
    const keys = [...new Set([...this.#rows.values()].map((row) => row[this.#field]))].sort();
    if (direction !== 'nextunique') throw new Error('the fake supports nextunique only');
    let at = 0;
    const step = () => {
      if (at >= keys.length) {
        request.succeed(null);
        return;
      }
      const key = keys[at++];
      request.succeed({ key, continue: step });
    };
    step();
    return request;
  }
}

class FakeObjectStore {
  readonly #rows: Map<string, Record<string, unknown>>;
  readonly #keyPath: string[];
  readonly #indexes: Map<string, string>;
  readonly #transaction: FakeTransaction | undefined;

  constructor(
    rows: Map<string, Record<string, unknown>>,
    keyPath: string[],
    indexes: Map<string, string>,
    transaction: FakeTransaction | undefined,
  ) {
    this.#rows = rows;
    this.#keyPath = keyPath;
    this.#indexes = indexes;
    this.#transaction = transaction;
  }

  createIndex(name: string, field: string): void {
    this.#indexes.set(name, field);
  }

  index(name: string): FakeIndex {
    const field = this.#indexes.get(name);
    if (!field) throw new Error(`no index ${name}`);
    return new FakeIndex(this.#rows, field, this.#transaction);
  }

  get(key: unknown): FakeRequest<unknown> {
    const request = new FakeRequest<unknown>(this.#transaction);
    // A fresh object per read, as the real store deserialises one.
    request.issue(() => {
      const held = this.#rows.get(keyOf(key));
      return held === undefined ? undefined : structuredClone(held);
    });
    return request;
  }

  put(row: Record<string, unknown>): FakeRequest<unknown> {
    const key = this.#keyPath.map((part) => row[part]);
    // Structured clone at the call, as the real store serialises: a caller mutating what it put
    // must not mutate what is held.
    const copy = structuredClone(row);
    const request = new FakeRequest<unknown>(this.#transaction);
    // Issued first: on an inactive transaction the request throws, and nothing is written.
    request.issue(() => {
      this.#rows.set(keyOf(key), copy);
      return key;
    });
    return request;
  }

  delete(key: unknown): FakeRequest<undefined> {
    const request = new FakeRequest<undefined>(this.#transaction);
    request.issue(() => {
      this.#rows.delete(keyOf(key));
      return undefined;
    });
    return request;
  }
}

class FakeDatabase {
  readonly objectStoreNames: { contains(name: string): boolean };
  onversionchange: Listener = null;
  onclose: Listener = null;
  closed = false;
  readonly stores = new Map<string, { rows: Map<string, Record<string, unknown>>; keyPath: string[]; indexes: Map<string, string> }>();

  constructor() {
    this.objectStoreNames = { contains: (name) => this.stores.has(name) };
  }

  createObjectStore(name: string, options: { keyPath: string[] }): FakeObjectStore {
    const store = { rows: new Map(), keyPath: options.keyPath, indexes: new Map<string, string>() };
    this.stores.set(name, store);
    return new FakeObjectStore(store.rows, store.keyPath, store.indexes, undefined);
  }

  /** The read-write transactions not yet completed, in the order they were made. */
  readonly #writers: FakeTransaction[] = [];

  transaction(_name: string, mode: string): FakeTransaction {
    if (this.closed) throw new DOMException('the database is closed', 'InvalidStateError');
    if (mode !== 'readwrite') return new FakeTransaction(this, false);
    const transaction = new FakeTransaction(this, this.#writers.length > 0);
    this.#writers.push(transaction);
    return transaction;
  }

  completed(transaction: FakeTransaction): void {
    const at = this.#writers.indexOf(transaction);
    if (at < 0) return;
    this.#writers.splice(at, 1);
    if (at === 0) this.#writers[0]?.start();
  }

  close(): void {
    this.closed = true;
  }
}

/** The factory: databases by name, deleted whole on request. */
export class FakeIndexedDb {
  readonly databases = new Map<string, FakeDatabase>();

  open(name: string, _version: number): FakeRequest<FakeDatabase> {
    const request = new FakeRequest<FakeDatabase>();
    let database = this.databases.get(name);
    const fresh = !database;
    if (!database) {
      database = new FakeDatabase();
      this.databases.set(name, database);
    }
    request.result = database;
    queueMicrotask(() => {
      if (fresh) request.onupgradeneeded?.();
      request.onsuccess?.();
    });
    return request;
  }

  /** The browser clears the site's data: the database is gone, its open connection ended by force. */
  clearSiteData(name: string): void {
    const database = this.databases.get(name);
    this.databases.delete(name);
    database?.close();
    database?.onclose?.();
  }

  /**
   * Another tab deletes the database: this one's connection is asked to close first, and the
   * deletion is blocked, the database standing, while it does not.
   */
  deleteElsewhere(name: string): void {
    const database = this.databases.get(name);
    database?.onversionchange?.();
    if (database?.closed) this.databases.delete(name);
  }

  deleteDatabase(name: string): FakeRequest<undefined> {
    this.databases.delete(name);
    const request = new FakeRequest<undefined>();
    request.succeed(undefined);
    return request;
  }
}

/** The fake as the type the store takes. */
export function fakeIndexedDb(): { factory: IDBFactory; fake: FakeIndexedDb } {
  const fake = new FakeIndexedDb();
  return { factory: fake as unknown as IDBFactory, fake };
}
