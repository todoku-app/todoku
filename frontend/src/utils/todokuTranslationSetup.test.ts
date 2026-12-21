import { describe, expect, it } from 'vitest';
import {
  REMIND_AFTER_MS,
  explainSetupError,
  nextBannerState,
  shouldShowTranslationBanner,
} from './todokuTranslationSetup';

describe('shouldShowTranslationBanner', () => {
  const now = 1_800_000_000_000;
  it('shows only while translating with Google', () => {
    expect(shouldShowTranslationBanner({ translation_provider: 'google' }, now)).toBe(true);
    expect(shouldShowTranslationBanner({ translation_provider: 'ai' }, now)).toBe(false);
    expect(
      shouldShowTranslationBanner(
        { translation_provider: 'google', translation_enabled: 'false' },
        now
      )
    ).toBe(false);
  });
  it('comes back once, about two weeks after the first "not now"', () => {
    const first = nextBannerState('', now);
    expect(first).toBe(`later:${now}`);
    expect(shouldShowTranslationBanner({ todoku_translation_banner: first }, now + 1000)).toBe(
      false
    );
    expect(
      shouldShowTranslationBanner({ todoku_translation_banner: first }, now + REMIND_AFTER_MS)
    ).toBe(true);
    const second = nextBannerState(first, now + REMIND_AFTER_MS);
    expect(second).toBe('off');
    expect(shouldShowTranslationBanner({ todoku_translation_banner: second }, now * 2)).toBe(false);
  });
});

describe('explainSetupError', () => {
  it('explains a wrong key in plain words', () => {
    expect(explainSetupError('authentication_failed')).toContain('APIキーが正しくない');
    expect(explainSetupError('provider_rejected_request')).toContain('APIキーが正しくない');
    expect(explainSetupError('request_failed')).toContain('うまくつながりませんでした');
  });
  it('mentions the free quota on rate limits', () => {
    expect(explainSetupError('rate_limited')).toContain('無料枠');
  });
});
