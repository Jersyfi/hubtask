// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * The references a page or a text resolved for its reader, and those whose read failed: a failed
 * one is read again on *Try again*, and an embed's head says it could not be read instead of
 * waiting at "…" (scene `live-embed-failed`).
 */

import type { ReferenceTarget } from '@hubtask/sync-engine';

interface Ref {
  readonly kind: string;
  readonly id: string;
}

const keyOf = (ref: Ref) => `${ref.kind.toUpperCase()}/${ref.id.toLowerCase()}`;

export class Resolved<R extends Ref = Ref> {
  readonly #targets = new Map<string, ReferenceTarget>();
  readonly #failed = new Map<string, R>();
  readonly #listeners = new Set<() => void>();

  get(ref: Ref): ReferenceTarget | undefined {
    return this.#targets.get(keyOf(ref));
  }

  isFailed(ref: Ref): boolean {
    return this.#failed.has(keyOf(ref));
  }

  /** The references whose last read failed, to be read again. */
  failedReferences(): R[] {
    return [...this.#failed.values()];
  }

  answered(targets: readonly ReferenceTarget[]): void {
    for (const target of targets) {
      this.#targets.set(keyOf(target), target);
      this.#failed.delete(keyOf(target));
    }
    this.#tell();
  }

  /** A chunk whose read failed; a reference already read keeps what it showed. */
  failedChunk(chunk: readonly R[]): void {
    for (const ref of chunk) if (!this.#targets.has(keyOf(ref))) this.#failed.set(keyOf(ref), ref);
    this.#tell();
  }

  subscribe(listener: () => void): () => void {
    this.#listeners.add(listener);
    return () => void this.#listeners.delete(listener);
  }

  #tell(): void {
    for (const listener of this.#listeners) listener();
  }
}

/** What an embed's head says: its title, or "…" while unread, and the failure's words where its read failed. */
export function embedHead(label: string | undefined, failed: boolean, words: { loading: string; failed: string }): { title: string; failed: string | undefined } {
  return { title: label ?? words.loading, failed: failed && label === undefined ? words.failed : undefined };
}
