// In-memory, per-field three-way merge for the non-secret station settings form.
export function captureDraft(baseline, current) {
  if (!baseline || baseline.length !== current.length) return null;
  const changes = [];
  for (let i = 0; i < baseline.length; i++) {
    if (baseline[i] !== current[i]) changes.push({ index: i, before: baseline[i], value: current[i] });
  }
  return changes.length ? changes : null;
}

export function inspectDraft(changes, current) {
  const conflicts = changes.filter(({ index, before, value }) => current[index] !== before && current[index] !== value);
  return { conflicts, merged: changes.reduce((values, { index, value }) => {
    values[index] = value;
    return values;
  }, [...current]) };
}
