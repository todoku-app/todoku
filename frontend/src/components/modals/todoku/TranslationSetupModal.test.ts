import { flushPromises, mount } from '@vue/test-utils';
import { afterEach, expect, it, vi } from 'vitest';
import TranslationSetupModal from './TranslationSetupModal.vue';

const BaseModal = { template: '<div><slot name="header" /><slot /></div>' };

afterEach(() => vi.unstubAllGlobals());

function mountModal() {
  return mount(TranslationSetupModal, { global: { stubs: { BaseModal } } });
}

it('tests the pasted key, saves it as Gemini and switches translation to AI', async () => {
  const calls: { url: string; body?: any }[] = [];
  vi.stubGlobal(
    'fetch',
    vi.fn(async (url: string, opts?: RequestInit) => {
      calls.push({ url, body: opts?.body ? JSON.parse(String(opts.body)) : undefined });
      if (url === '/api/ai/profiles/test-config')
        return new Response(JSON.stringify({ connection_success: true }));
      if (url === '/api/ai/profiles' && opts?.method === 'POST')
        return new Response(JSON.stringify({ id: 7 }), { status: 201 });
      if (url === '/api/ai/profiles') return new Response('[]');
      if (url === '/api/articles/translate-text')
        return new Response(
          JSON.stringify({
            translated_text: 'インテルがダービーに勝利',
            engines: ['ai:gemini-3.5-flash-lite'],
          })
        );
      return new Response('{}');
    })
  );
  const w = mountModal();
  await w.get('[data-test=api-key]').setValue('  AIzaTEST  ');
  await w.get('[data-test=try]').trigger('click');
  await flushPromises();

  const test = calls.find((c) => c.url === '/api/ai/profiles/test-config')!;
  expect(test.body).toMatchObject({ api_key: 'AIzaTEST', model: 'gemini-3.5-flash-lite' });
  const created = calls.find((c) => c.url === '/api/ai/profiles' && c.body)!;
  expect(created.body).toMatchObject({ name: 'Gemini', api_key: 'AIzaTEST', is_default: true });
  const saved = calls.find((c) => c.url === '/api/settings')!;
  expect(saved.body).toEqual({ translation_provider: 'ai', ai_translation_profile_id: '7' });
  expect(w.get('[data-test=done]').text()).toContain('これで翻訳がAI（Gemini）になりました');
  expect(w.text()).toContain('インテルがダービーに勝利');
});

it('does not save anything when the key is rejected, and says why', async () => {
  const fetcher = vi.fn(async (url: string) => {
    if (url === '/api/ai/profiles/test-config')
      return new Response(
        JSON.stringify({ connection_success: false, error_code: 'authentication_failed' })
      );
    return new Response('{}');
  });
  vi.stubGlobal('fetch', fetcher);
  const w = mountModal();
  await w.get('[data-test=api-key]').setValue('wrong');
  await w.get('[data-test=try]').trigger('click');
  await flushPromises();
  expect(w.get('[data-test=error]').text()).toContain('APIキーが正しくない');
  expect(fetcher.mock.calls.map((c) => c[0])).toEqual(['/api/ai/profiles/test-config']);
});

it('asks for the key before testing', async () => {
  const fetcher = vi.fn();
  vi.stubGlobal('fetch', fetcher);
  const w = mountModal();
  await w.get('[data-test=try]').trigger('click');
  expect(w.get('[data-test=error]').text()).toContain('APIキーを貼ってください');
  expect(fetcher).not.toHaveBeenCalled();
});

it('shows no technical words on the screen', () => {
  vi.stubGlobal('fetch', vi.fn());
  const text = mountModal().text();
  for (const word of ['エンドポイント', 'プロバイダ', 'endpoint', 'gemini-3.5'])
    expect(text).not.toContain(word);
  expect(text).toContain('APIキー（AIを使うための鍵）');
});

it('has detailed steps for beginners that say the defaults are fine and no card is needed', () => {
  vi.stubGlobal('fetch', vi.fn());
  const steps = mountModal().get('[data-test=detailed-steps]').text();
  expect(steps).toContain('出てきたまま');
  expect(steps).toContain('カードの登録');
});
