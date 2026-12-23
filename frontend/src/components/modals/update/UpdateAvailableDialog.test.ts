import { mount } from '@vue/test-utils';
import { createI18n } from 'vue-i18n';
import { beforeEach, expect, it, vi } from 'vitest';
import ja from '@/i18n/locales/ja';

const openInBrowser = vi.fn();
vi.mock('@/utils/browser', () => ({ openInBrowser: (url: string) => openInBrowser(url) }));
import UpdateAvailableDialog from './UpdateAvailableDialog.vue';

beforeEach(() => openInBrowser.mockClear());

function mountWith(releaseUrl?: string) {
  return mount(UpdateAvailableDialog, {
    props: {
      updateInfo: {
        has_update: true,
        current_version: '0.2.6',
        latest_version: '0.3.2',
        release_url: releaseUrl,
      },
    },
    global: {
      plugins: [createI18n({ legacy: false, locale: 'ja', messages: { ja } })],
      stubs: { BaseModal: { template: '<div><slot /><slot name="footer" /></div>' } },
    },
  });
}

async function clickGitHub(w: ReturnType<typeof mountWith>) {
  const button = w.findAll('button').find((b) => b.text().includes('GitHub'));
  expect(button).toBeTruthy();
  await button!.trigger('click');
}

it('opens the todoku release page, not the original MrRSS one', async () => {
  const w = mountWith('https://github.com/todoku-app/todoku/releases/latest');
  await clickGitHub(w);
  expect(openInBrowser).toHaveBeenCalledWith(
    'https://github.com/todoku-app/todoku/releases/latest'
  );
  expect(w.text()).toContain('todoku-mac.zip');
});

it('never opens another project even if told to', async () => {
  const w = mountWith('https://github.com/DevXDojo/MrRSS/releases/latest');
  await clickGitHub(w);
  expect(openInBrowser).toHaveBeenCalledWith(
    'https://github.com/todoku-app/todoku/releases/latest'
  );
});
