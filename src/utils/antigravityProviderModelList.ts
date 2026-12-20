const versionCollator = new Intl.Collator('en', { numeric: true });

/** Put higher numbered Gemini versions first without rearranging other suppliers' model families. */
function orderGeminiVersions(ids: string[]) {
  const versions = ids.flatMap((id, index) => {
    const version = /(?:^|\/)gemini[-_ ](\d+(?:\.\d+)*)(?=$|[-_.:/])/i.exec(id)?.[1];
    return version ? [{ id, version, index }] : [];
  });
  if (versions.length < 2) return ids;
  const ordered = [...versions].sort((a, b) => versionCollator.compare(b.version, a.version));
  const result = [...ids];
  versions.forEach(({ index }, i) => { result[index] = ordered[i].id; });
  return result;
}

const searchable = (value: string) => value.toLowerCase().replace(/\bgemini[ _-]+(?=\d)/g, 'gemini-');

/** Treat "Gemini 4" as a family and version, even when another model ID ends in a 4. */
export function providerModelRows(primary: string[], compatible: string[], selected: string[], query: string) {
  const native = new Set(primary);
  const added = new Set(selected);
  const words = searchable(query.trim()).split(/\s+/).filter(Boolean);
  const matches = (id: string) => {
    const value = searchable(id);
    return !added.has(id) && words.every(word => value.includes(word));
  };
  return {
    primary: orderGeminiVersions([...native].filter(matches)),
    compatible: orderGeminiVersions([...new Set(compatible)].filter(id => !native.has(id) && matches(id))),
  };
}
