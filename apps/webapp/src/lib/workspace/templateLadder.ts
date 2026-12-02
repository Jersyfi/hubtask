// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// A template's ladder and views as its tile draws them (scene #s13, clients.md §1 row 24).

type Block = Readonly<Record<string, unknown>>;
type Section = Readonly<Record<string, Block | null>>;
type Part = Readonly<Record<string, Section | null>> | null | undefined;

/** What a ladder tile reads of a template: its workspace part's levels and types, its hub part. */
export interface WithLadder {
  readonly document?: Part;
  readonly hub_document?: Part;
}

/** The words a tile's ladder needs, resolved by the caller. */
export interface LadderWords {
  /** A template's own word - a level's, a type's or a view's name - in the reader's language. */
  word(text: string): string;
  /** A system level's name where the template names none. */
  systemName(shape: string): string;
  nests: string;
  skippable: string;
}

/** One level of a template's ladder as a tile draws it (design system `LadderRung`). */
export interface TemplateRung {
  readonly name: string;
  readonly shape: string;
  readonly colorToken?: string;
  readonly types?: readonly string[];
  readonly note?: string;
  readonly nests?: boolean;
  readonly isApart?: boolean;
}

const text = (value: unknown): string => (typeof value === 'string' ? value : '');

/**
 * A template's ladder as its tile draws it (#s13): the hub part's ladder from its first level down
 * the children each names, a level the chain leaves out set apart after it. A level carries its
 * name, its shape, the colour of its first type and the types it offers; one that nests says so,
 * one the level above may pass over says it may be skipped. Empty for a template without a ladder.
 */
export function ladderOf(template: WithLadder, words: LadderWords): TemplateRung[] {
  const ladder = template.hub_document?.structure?.ladder?.value;
  if (!Array.isArray(ladder) || ladder.length === 0) return [];
  const rungs = ladder as readonly Block[];
  const first = rungs[0];
  if (!first) return [];
  const levels = template.document?.levels ?? {};
  const types = template.document?.types ?? {};
  const keyOf = (rung: Block) => text(rung.key);
  const childrenOf = (rung: Block): string[] => (Array.isArray(rung.children) ? (rung.children as unknown[]).map(text) : []);
  const chain: Block[] = [first];
  for (let next = first; ;) {
    const after = rungs.slice(rungs.indexOf(next) + 1);
    const child = after.find((each) => childrenOf(next).includes(keyOf(each)));
    if (!child) break;
    chain.push(child);
    next = child;
  }
  const apart = rungs.filter((each) => !chain.includes(each));
  const draw = (rung: Block, at: number, isApart: boolean): TemplateRung => {
    const key = keyOf(rung);
    const offered = Array.isArray(rung.entry_types) ? (rung.entry_types as unknown[]).map(text) : [];
    const own = offered.map((each) => types[each]).filter((each): each is Block => !!each);
    const named = text(rung.name) || text(levels[key]?.name);
    const above = chain[at - 1];
    const below = chain[at + 1];
    const skippable = !isApart && above !== undefined && below !== undefined && childrenOf(above).includes(keyOf(below));
    const nests = typeof rung.nests === 'number' && rung.nests > 0;
    return {
      name: named ? words.word(named) : words.systemName(text(rung.shape)),
      shape: text(rung.shape),
      colorToken: text(own[0]?.color_token) || undefined,
      types: own.length > 1 ? own.map((each) => words.word(text(each.name))) : undefined,
      note: skippable ? words.skippable : nests ? words.nests : undefined,
      nests: nests && !skippable ? true : undefined,
      isApart: isApart || undefined,
    };
  };
  return [...chain.map((rung, at) => draw(rung, at, false)), ...apart.map((rung) => draw(rung, 0, true))];
}

/** What a place's ladder is compared by: a rung as the structure answers it. */
export interface PlaceRung {
  readonly key: string;
  readonly name?: string | null;
  readonly plural_name?: string | null;
  readonly children?: readonly string[];
  readonly standalone?: boolean;
  readonly nests?: number;
  readonly board?: boolean;
}

/**
 * Whether a hub's ladder is still the one a template's hub part gave it (#s4 *From a template*):
 * the same levels in the same order, each with the same children, switches and names - a name as
 * the template writes it, or in any language it may have been taken in (`words`). A ladder changed
 * since is the hub's own.
 */
export function holdsTemplateLadder(template: WithLadder, ladder: readonly PlaceRung[], words: (text: string) => readonly string[]): boolean {
  const given = template.hub_document?.structure?.ladder?.value;
  if (!Array.isArray(given) || given.length === 0 || given.length !== ladder.length) return false;
  const sameName = (from: unknown, here: string | null | undefined) => {
    const said = text(from);
    const own = here ?? '';
    return said === '' ? own === '' : own === said || words(said).includes(own);
  };
  return (given as readonly Block[]).every((rung, at) => {
    const here = ladder[at];
    const children = Array.isArray(rung.children) ? (rung.children as unknown[]).map(text) : [];
    return (
      here !== undefined && here.key === text(rung.key) &&
      children.join(' ') === (here.children ?? []).join(' ') &&
      (rung.standalone === true) === (here.standalone === true) &&
      (typeof rung.nests === 'number' ? rung.nests : 0) === (here.nests ?? 0) &&
      (rung.board === true) === (here.board === true) &&
      sameName(rung.name, here.name) && sameName(rung.plural_name, here.plural_name)
    );
  });
}

/** The views a template's hub part ships, by name in the reader's language, in the file's order. */
export function viewsOf(template: WithLadder, word: (text: string) => string): string[] {
  const views = template.hub_document?.views ?? {};
  return Object.values(views).map((each) => text(each?.name)).filter((name) => name !== '').map(word);
}

/** What the ladder's words are read through: the reader's catalogue. */
export interface LadderCatalogue {
  t(code: string, params?: Record<string, string>): string;
  has(code: string): boolean;
  /** A shipped template's own word in the reader's language (`optionWord`). */
  ownWord(text: string): string;
}

/** The words a template's ladder is drawn in, wherever its tile or card draws it (#s13). */
export function ladderWordsOf(template: { readonly origin?: string }, words: LadderCatalogue): LadderWords {
  return {
    word: (text) => (template.origin === 'HUBTASK' ? words.ownWord(text) : text),
    systemName: (shape) => words.t('app.item.type_name', { type: shape }),
    nests: words.t('app.templates.ladder_nests'),
    skippable: words.t('app.templates.ladder_skippable'),
  };
}

/** The note a Hubtask template's ladder carries after it, where the catalogue names one. */
export function ladderNoteOf(template: { readonly origin?: string; readonly key: string }, words: Pick<LadderCatalogue, 't' | 'has'>): string | undefined {
  const code = `app.templates.ladder_note.${template.key.toUpperCase()}`;
  return template.origin === 'HUBTASK' && words.has(code) ? words.t(code) : undefined;
}
