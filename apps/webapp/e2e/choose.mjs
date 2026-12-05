// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// How a walk answers the design system's `Select` (design-system.md §4): the field is a combobox
// that opens a listbox, so a walk presses the field and then the option, as a person does. A
// native select list that a screen still draws itself is answered the platform's way.

const isNative = (field) => field.evaluate((node) => node.tagName === 'SELECT');

/**
 * Opens a field's list and answers it. The field is found again by its id once open: an open list
 * is named as its field is, so a field found by its label would find both.
 */
async function opened(field) {
  const id = await field.getAttribute('id');
  const page = field.page();
  const again = page.locator(`[id="${id}"]`);
  if ((await again.getAttribute('aria-expanded')) !== 'true') await again.click();
  const list = page.locator(`[role="listbox"][id="${await again.getAttribute('aria-controls')}"]`);
  await list.waitFor();
  return { list, field: again };
}

async function closed({ list, field }) {
  if ((await list.count()) === 0) return;
  await field.page().keyboard.press('Escape');
  await list.waitFor({ state: 'detached' });
}

/**
 * Picks one option, named as Playwright's `selectOption` names it: a string that is the option's
 * value or its label, or `{ value }`, `{ label }` or `{ index }`. The list closes on the press.
 */
export async function choose(field, choice) {
  if (await isNative(field)) {
    await field.selectOption(choice);
    return;
  }
  const { list } = await opened(field);
  const options = list.getByRole('option');
  const index = await options.evaluateAll((nodes, wanted) => {
    const nameOf = (node) => (node.querySelector('.name')?.textContent ?? node.textContent ?? '').trim();
    if (typeof wanted === 'object' && wanted !== null && 'index' in wanted) return wanted.index;
    return nodes.findIndex((node) => {
      if (typeof wanted === 'string') return node.dataset.value === wanted || nameOf(node) === wanted;
      if ('value' in wanted) return node.dataset.value === wanted.value;
      return nameOf(node) === wanted.label;
    });
  }, choice);
  if (index < 0) throw new Error(`no option ${JSON.stringify(choice)} in the list`);
  await options.nth(index).click();
  await list.waitFor({ state: 'detached' });
}

/**
 * The value a field holds: a native control's own, or the one the design system's select carries in
 * the hidden input beside its field.
 */
export function chosenValue(field) {
  return field.evaluate((node) =>
    'value' in node && node.tagName !== 'BUTTON' ? node.value : (node.parentElement?.querySelector('input[type="hidden"]')?.value ?? ''),
  );
}

/** The label a field shows as chosen: the native list's selected option, or the field's text. */
export function chosenLabel(field) {
  return field.evaluate((node) =>
    (node.tagName === 'SELECT' ? (node.selectedOptions[0]?.textContent ?? '') : (node.querySelector('.value')?.textContent ?? '')).trim(),
  );
}

/**
 * What a field offers, in its order - `{ value, label, isDisabled }` each: the list opened, read and
 * closed again. `waitFor` names an option (its label, or `{ value }`) that arrives later, as the
 * answer of a request does.
 */
export async function offeredOptions(field, { waitFor } = {}) {
  const read = (nodes) =>
    nodes.map((node) => ({
      value: node.tagName === 'OPTION' ? node.value : (node.dataset.value ?? ''),
      label: (node.querySelector('.name')?.textContent ?? node.textContent ?? '').trim(),
      isDisabled: node.tagName === 'OPTION' ? node.disabled : node.getAttribute('aria-disabled') === 'true',
    }));
  if (await isNative(field)) {
    if (waitFor !== undefined) await field.locator(typeof waitFor === 'string' ? 'option' : `option[value="${waitFor.value}"]`, typeof waitFor === 'string' ? { hasText: waitFor } : {}).first().waitFor({ state: 'attached' });
    return field.locator('option').evaluateAll(read);
  }
  // Something else of that name - a column head, a chip - offers nothing, as it held no option.
  if ((await field.getAttribute('aria-haspopup')) !== 'listbox') return [];
  const open = await opened(field);
  if (waitFor !== undefined) {
    const wanted = typeof waitFor === 'string' ? open.list.getByRole('option').filter({ hasText: waitFor }) : open.list.locator(`[role="option"][data-value="${waitFor.value}"]`);
    await wanted.first().waitFor();
  }
  const all = await open.list.getByRole('option').evaluateAll(read);
  await closed(open);
  return all;
}

/** The labels a field offers, in their order. */
export async function labelsOffered(field, options) {
  return (await offeredOptions(field, options)).map((each) => each.label);
}
