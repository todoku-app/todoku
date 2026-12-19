import { describe, expect, it } from 'vitest';
import { parseToolbarLayout, toolbarActions } from './articleToolbar';

describe('article toolbar preferences', () => {
  it('preserves order and hidden buttons while adding missing actions', () => {
    const layout = parseToolbarLayout('[{"id":"browser","visible":false},{"id":"read"}]');
    expect(layout.slice(0, 2)).toEqual([
      { id: 'browser', visible: false },
      { id: 'read', visible: true },
    ]);
    expect(layout).toHaveLength(toolbarActions.length);
    // todoku: 足りないボタンは初期値で足す。readingMode は todoku では最初から隠す
    expect(layout).toContainEqual({ id: 'readingMode', visible: false });
    expect(layout).toContainEqual({ id: 'translation', visible: true });
    // todoku v0.2.5：元の記事・ブラウザ・X・LINEも最初は隠す。「この記事について話す」は無い
    for (const id of ['view', 'shareX', 'shareLine']) {
      expect(layout).toContainEqual({ id, visible: false });
    }
    expect(parseToolbarLayout('[{"id":"talk"}]').some((item) => (item.id as string) === 'talk')).toBe(false);
  });
  it('ignores unknown IDs, duplicates, and malformed settings', () => {
    const layout = parseToolbarLayout(
      '[{"id":"unknown"},{"id":"read"},{"id":"read","visible":false},null]'
    );
    expect(layout.filter((item) => item.id === 'read')).toEqual([{ id: 'read', visible: true }]);
    for (const raw of ['invalid', '{}', 'null', '[]']) {
      expect(parseToolbarLayout(raw).map((item) => item.id)).toEqual(
        toolbarActions.map((item) => item.id)
      );
    }
  });
});
