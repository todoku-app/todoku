import { flushPromises, mount } from '@vue/test-utils';
import { afterEach, expect, it, vi } from 'vitest';
import TodokuTranslationBanner from './TodokuTranslationBanner.vue';

afterEach(() => {
  vi.unstubAllGlobals();
  vi.useRealTimers();
});

async function mountWith(settings: Record<string, string>) {
  vi.useFakeTimers();
  const fetcher = vi.fn(
    async (_url: string, _opts?: RequestInit) => new Response(JSON.stringify(settings))
  );
  vi.stubGlobal('fetch', fetcher);
  const w = mount(TodokuTranslationBanner);
  await vi.advanceTimersByTimeAsync(4000);
  await flushPromises();
  return { w, fetcher };
}

it('shows for Google Translate users and remembers "not now"', async () => {
  const { w, fetcher } = await mountWith({
    translation_provider: 'google',
    translation_enabled: 'true',
  });
  expect(w.find('[data-test=translation-banner]').exists()).toBe(true);
  await w.get('[data-test=later]').trigger('click');
  await flushPromises();
  expect(w.find('[data-test=translation-banner]').exists()).toBe(false);
  const post = fetcher.mock.calls.find((c) => c[1]?.method === 'POST')!;
  expect(JSON.parse(String(post[1]!.body)).todoku_translation_banner).toMatch(/^later:\d+$/);
});

it('never shows for people who translate with any AI', async () => {
  const { w } = await mountWith({ translation_provider: 'ai', translation_enabled: 'true' });
  expect(w.find('[data-test=translation-banner]').exists()).toBe(false);
});
