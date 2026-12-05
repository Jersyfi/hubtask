// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * The groups a template's `GROUP` questions named new (user-experience.md §3.2), made with the
 * form's own submit rather than when they were named, so a cancelled form leaves no group behind.
 * Each is answered as it is made: when a later one is refused, a retry does not make the earlier
 * twice.
 */
export async function makeNewGroups(
  named: Readonly<Record<string, string>>,
  make: (name: string) => Promise<{ readonly id: string }>,
  answer: (key: string, id: string) => void,
): Promise<void> {
  for (const [key, name] of Object.entries(named)) {
    const group = await make(name);
    answer(key, group.id);
  }
}
