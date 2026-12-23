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

function mountInfo(info: Record<string, unknown>, extra: Record<string, unknown> = {}) {
  return mount(UpdateAvailableDialog, {
    props: {
      updateInfo: { has_update: true, current_version: '0.3.5', latest_version: '0.3.6', ...info },
      ...extra,
    },
    global: {
      plugins: [createI18n({ legacy: false, locale: 'ja', messages: { ja } })],
      stubs: { BaseModal: { template: '<div><slot /><slot name="footer" /></div>' } },
    },
  });
}

// v0.3.5：アプリの中で入れ替えられるときは「今すぐアップデート」と、何が起きるかの説明
it('offers the in-app update when a file is available', () => {
  const w = mountInfo({
    download_url: 'https://github.com/todoku-app/todoku/releases/download/v0.3.6/todoku-mac.zip',
    asset_name: 'todoku-mac.zip',
  });
  expect(w.text()).toContain('今すぐアップデート');
  expect(w.find('[data-testid="update-inapp-note"]').text()).toContain('入れ替えて開き直します');
});

// ダウンロードのフォルダから開いているときは、理由と「アプリケーション」に移す案内
it('explains why it cannot replace itself', () => {
  const w = mountInfo({ install_blocked: 'install_translocated' });
  expect(w.find('[data-testid="update-manual-note"]').text()).toContain(
    '「アプリケーション」フォルダに移して'
  );
  expect(w.text()).toContain('GitHub');
});

// 入れ替えに失敗したら、理由と「今の版のまま使える」、GitHub への逃げ道
it('shows the install failure in plain words', () => {
  const w = mountInfo(
    {
      download_url: 'https://github.com/todoku-app/todoku/releases/download/v0.3.6/todoku-mac.zip',
    },
    { downloadErrorCode: 'install_verify_failed' }
  );
  expect(w.find('[role="alert"]').text()).toContain('今の版のまま使えます');
  expect(w.find('[role="alert"]').text()).toContain('リリースページを開く');
});
