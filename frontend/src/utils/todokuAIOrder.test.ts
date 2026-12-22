import { describe, expect, it } from 'vitest';
import { effectiveOrder, moveInOrder, parseOrder, settingsForOrder } from './todokuAIOrder';

const profiles = [{ id: 1, is_default: true }, { id: 2 }, { id: 3 }];

describe('effectiveOrder', () => {
  it('is empty while translating with Google', () => {
    expect(effectiveOrder({ translation_provider: 'google' }, profiles)).toEqual([]);
  });
  it('keeps one AI for people who never set an order (same as before)', () => {
    expect(
      effectiveOrder({ translation_provider: 'ai', ai_translation_profile_id: '2' }, profiles)
    ).toEqual([2]);
  });
  it('puts the selected translation AI first and drops deleted AIs', () => {
    expect(
      effectiveOrder(
        {
          translation_provider: 'ai',
          ai_translation_profile_id: '3',
          todoku_translation_ai_order: '1,9,3,2',
        },
        profiles
      )
    ).toEqual([3, 1, 2]);
  });
});

describe('settingsForOrder', () => {
  it('saves no order for a single AI, and switches to Google when emptied', () => {
    expect(settingsForOrder([2])).toEqual({
      translation_provider: 'ai',
      ai_translation_profile_id: '2',
      todoku_translation_ai_order: '',
    });
    expect(settingsForOrder([1, 3])).toMatchObject({
      todoku_translation_ai_order: '1,3',
      ai_translation_profile_id: '1',
    });
    expect(settingsForOrder([])).toEqual({
      translation_provider: 'google',
      todoku_translation_ai_order: '',
    });
  });
});

it('moves items and ignores moves past the ends', () => {
  expect(moveInOrder([1, 2, 3], 2, -1)).toEqual([1, 3, 2]);
  expect(moveInOrder([1, 2, 3], 0, -1)).toEqual([1, 2, 3]);
  expect(parseOrder('3, x,3,0,1')).toEqual([3, 1]);
});
