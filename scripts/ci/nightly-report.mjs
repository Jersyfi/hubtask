// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// What the nightly's reporter does for each job (ci-cd.md §9), decided here so that a test holds
// it (nightly-report.test.mjs); the workflow only acts on the answer.

const OUTCOMES = ['success', 'failure', 'cancelled', 'skipped'];

/**
 * needs maps a job to its outcome, ref is the run's ref. Each job gets one act: `file-failed`,
 * `file-cancelled` (GitHub stopped it inside a run that was not cancelled: it did not run to its
 * end), `close` (it passed), or `none` (skipped proves nothing; a branch's code must neither open
 * nor close main's findings). An outcome that is not one stops the reporter: its failure mode is
 * silence, and a reporter that cannot read has to say so rather than pass.
 */
export function decide(needs, ref) {
  const entries = Object.entries(needs);
  if (entries.length === 0) {
    throw new Error("the nightly's reporter was handed no jobs at all - its `needs` list is empty");
  }
  const onMain = ref === 'refs/heads/main';
  return Object.fromEntries(entries.map(([job, result]) => {
    if (!OUTCOMES.includes(result)) {
      throw new Error(`the nightly's reporter cannot read an outcome for '${job}': ${JSON.stringify(result)}` +
        ` - it expected one of ${OUTCOMES.join(', ')} under .result`);
    }
    if (!onMain) return [job, 'none'];
    const act = { failure: 'file-failed', cancelled: 'file-cancelled', success: 'close', skipped: 'none' }[result];
    return [job, act];
  }));
}
