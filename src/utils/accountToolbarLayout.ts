export function countVisibleAccountActions(
  availableWidth: number,
  fixedWidths: number[],
  actionWidths: number[],
  moreWidth: number,
  gap: number,
): number {
  // The essential controls can wrap. Optional actions use the space on the
  // final row, including a new row if More by itself would have to wrap.
  let fixedWidth = 0;
  for (const width of fixedWidths) {
    const alongside = fixedWidth + gap + width;
    fixedWidth = fixedWidth > 0 && alongside <= availableWidth ? alongside : width;
  }
  const availableAfterFixed = fixedWidth > 0 ? availableWidth - fixedWidth - gap : availableWidth;
  const actionSpace = availableAfterFixed < moreWidth ? availableWidth : availableAfterFixed;
  return countVisibleItems(actionSpace, actionWidths, gap, moreWidth + gap);
}

/** Reserve the overflow trigger and its gap only if the full row cannot fit. */
export function countVisibleItems(
  availableWidth: number,
  widths: number[],
  gap: number,
  overflowSpace: number,
): number {
  let used = 0;
  let visibleWithOverflow = 0;
  for (const [index, width] of widths.entries()) {
    used += width + (index ? gap : 0);
    if (used > availableWidth) return visibleWithOverflow;
    if (used + overflowSpace <= availableWidth) visibleWithOverflow = index + 1;
  }
  return widths.length;
}
