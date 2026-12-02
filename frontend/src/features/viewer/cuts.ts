// keep in sync with keepSegments in internal/jobs/jobs.go
export const MIN_SEG = 0.05;

export function mergeCuts(cuts: [number, number][]): [number, number][] {
  const sorted = [...cuts].sort((a, b) => a[0] - b[0]);
  const out: [number, number][] = [];
  for (const [a, b] of sorted) {
    const prev = out[out.length - 1];
    if (prev && a <= prev[1] + 0.001) prev[1] = Math.max(prev[1], b);
    else out.push([a, b]);
  }
  return out;
}

export function keepSegments([start, end]: [number, number], cuts: [number, number][]): [number, number][] {
  const dur = end - start;
  const clipped = cuts
    .map(([a, b]): [number, number] => [Math.max(0, a - start), Math.min(dur, b - start)])
    .filter(([a, b]) => b - a > MIN_SEG)
    .sort((a, b) => a[0] - b[0]);
  if (clipped.length === 0) return dur > 0 ? [[start, end]] : [];
  const segs: [number, number][] = [];
  let pos = 0;
  for (const [a, b] of clipped) {
    if (a > pos + MIN_SEG) segs.push([start + pos, start + a]);
    if (b > pos) pos = b;
  }
  if (dur > pos + MIN_SEG) segs.push([start + pos, start + dur]);
  return segs;
}
