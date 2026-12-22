<script setup lang="ts">
// todoku v0.2.8：「翻訳を良くする（無料・5分）」の画面。
// Google翻訳のままの人が、GeminiのAPIキーを貼るだけでAI翻訳に切り替えられるようにする。
// 接続先・モデル名はアプリが入れる。専門の言葉は画面に出さない。
// APIキーはこの画面からtodokuの中にだけ保存する（チャットやファイルを通さない）。
import { ref } from 'vue';
import BaseModal from '@/components/common/BaseModal.vue';
import { openInBrowser } from '@/utils/browser';
import { GEMINI_KEY_PAGE, GEMINI_PRESET, explainSetupError } from '@/utils/todokuTranslationSetup';

const emit = defineEmits<{ close: [done: boolean]; switched: [] }>();

const SAMPLE = "L'Inter vince il derby e allunga in testa alla classifica";

const apiKey = ref('');
const showKey = ref(false);
const status = ref<'idle' | 'testing' | 'done' | 'error'>('idle');
const errorMessage = ref('');
const sample = ref('');

function openKeyPage() {
  void openInBrowser(GEMINI_KEY_PAGE);
}

function openOtherAI() {
  emit('close', false);
  window.dispatchEvent(new CustomEvent('show-settings', { detail: { tab: 'ai' } }));
}

async function tryIt() {
  const key = apiKey.value.trim();
  if (!key) {
    status.value = 'error';
    errorMessage.value = 'APIキーを貼ってください。';
    return;
  }
  status.value = 'testing';
  errorMessage.value = '';
  try {
    // 1. つながるか確かめる（まだ保存しない）
    const testRes = await fetch('/api/ai/profiles/test-config', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        api_key: key,
        endpoint: GEMINI_PRESET.endpoint,
        model: GEMINI_PRESET.model,
      }),
    });
    const test = await testRes.json().catch(() => ({}));
    if (!testRes.ok || !test.connection_success) {
      status.value = 'error';
      errorMessage.value = explainSetupError(test.error_code);
      return;
    }

    // 2. 保存して、翻訳をこのAIに切り替える
    const listRes = await fetch('/api/ai/profiles');
    const existing = listRes.ok ? await listRes.json() : [];
    const createRes = await fetch('/api/ai/profiles', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        name: GEMINI_PRESET.name,
        endpoint: GEMINI_PRESET.endpoint,
        model: GEMINI_PRESET.model,
        api_key: key,
        is_default: !Array.isArray(existing) || existing.length === 0,
      }),
    });
    if (!createRes.ok) throw new Error(String(createRes.status));
    const profile = await createRes.json();
    const saveRes = await fetch('/api/settings', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        translation_provider: 'ai',
        ai_translation_profile_id: String(profile.id),
      }),
    });
    if (!saveRes.ok) throw new Error(String(saveRes.status));
    apiKey.value = '';

    // 3. 一覧の見出しを訳し直す
    await fetch('/api/articles/clear-translations', { method: 'POST' }).catch(() => undefined);
    window.dispatchEvent(
      new CustomEvent('translation-settings-changed', { detail: { provider: 'ai' } })
    );
    emit('switched');

    status.value = 'done';

    // 4. 訳の例を1本見せる（失敗しても、設定はできている）
    try {
      const tr = await fetch('/api/articles/translate-text', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ text: SAMPLE, target_language: 'ja', refresh: true }),
      });
      if (tr.ok) {
        const data = await tr.json();
        // Google翻訳に切り替わって訳したもの（無料枠の上限など）は、AIの例として見せない
        const engines: string[] = Array.isArray(data.engines) ? data.engines : [];
        const byAI = engines.some((e) => e.startsWith('ai'));
        if (byAI && data.translated_text && data.translated_text !== SAMPLE)
          sample.value = data.translated_text;
      }
    } catch {
      // 例が出せないだけ
    }
  } catch {
    status.value = 'error';
    errorMessage.value =
      '保存できませんでした。もう一度「試す」を押してください。続くときは、todokuを開き直してください。';
  }
}
</script>

<template>
  <BaseModal size="lg" @close="emit('close', status === 'done')">
    <template #header>
      <div>
        <h2 class="text-base font-semibold sm:text-lg">翻訳を良くする（無料・5分）</h2>
        <p class="mt-1 text-sm text-text-secondary">
          今は「Google翻訳」で訳しています。GoogleのAI「Gemini」に切り替えると、訳がずっと自然になります。0円で、カードの登録も要りません。
        </p>
      </div>
    </template>

    <div v-if="status !== 'done'" class="space-y-5 p-4 sm:p-6">
      <section>
        <h3 class="font-semibold">① Googleで APIキー を作る</h3>
        <p class="mt-1 text-sm leading-relaxed text-text-secondary">
          APIキー（AIを使うための鍵）を、Googleのページで作ります。Googleのアカウントでログインし、「APIキーを作成」を押して、できたAPIキーをコピーしてください。
        </p>
        <button
          type="button"
          class="mt-2 rounded bg-accent px-4 py-2 text-sm font-medium text-white hover:bg-accent/80"
          data-test="open-key-page"
          @click="openKeyPage"
        >
          Googleのページを開く
        </button>
        <details class="mt-3 rounded border border-border p-3 text-sm" data-test="detailed-steps">
          <summary class="cursor-pointer font-medium">くわしい手順（初めての方へ）</summary>
          <ol class="mt-2 list-decimal space-y-1.5 pl-5 leading-relaxed text-text-secondary">
            <li>
              上の「Googleのページを開く」を押すと、ブラウザで「Google AI
              Studio」というGoogleのページが開きます。
            </li>
            <li>ふだんGmailなどで使っているGoogleのアカウントでログインします。</li>
            <li>
              初めてのときは、利用規約の確認が出ます。読んで同意すると、最初のAPIキーが自動で作られることがあります。一覧にAPIキーがもう出ていれば、それを使えば大丈夫です（5へ）。
            </li>
            <li>
              一覧に何もなければ「APIキーを作成」（英語の画面なら「Create API
              key」）を押します。キーの名前やプロジェクトを聞かれたら、<strong>出てきたまま（初めから入っているもの）で大丈夫です</strong>。名前は自分が見分けるためのもので、翻訳には関係しません。分かりやすくしたい人は「todoku」と入れてもかまいません。
            </li>
            <li>APIキーの横にある「コピー」のボタンを押します（長い英数字の文字列です）。</li>
            <li>todokuに戻り、下の②に貼って、③「試す」を押します。</li>
          </ol>
          <ul class="mt-2 list-disc space-y-1 pl-5 text-xs leading-relaxed text-text-secondary">
            <li>
              <strong>カードの登録や支払いの設定は要りません</strong
              >。そうした案内が出ても、何も入れずに閉じて、無料のまま進めてください。
            </li>
            <li>
              英語の画面で分かりにくいときは、ブラウザの翻訳（右クリック
              →「日本語に翻訳」）を使うと読みやすくなります。
            </li>
            <li>
              作ったばかりのAPIキーは、使えるようになるまで1分ほどかかることがあります。「正しくない」と出たら、1分待ってからもう一度「試す」を押してください。
            </li>
            <li>
              APIキーはパスワードと同じです。人に見せたり、AIとのチャットに貼ったりしないでください。見られてしまったら、同じページで消して作り直せます。
            </li>
          </ul>
        </details>
      </section>

      <section>
        <h3 class="font-semibold">② ここに APIキー を貼る</h3>
        <div class="mt-2 flex gap-2">
          <input
            v-model="apiKey"
            :type="showKey ? 'text' : 'password'"
            class="input-field min-w-0 flex-1"
            placeholder="コピーしたAPIキーを貼る"
            autocomplete="off"
            spellcheck="false"
            aria-label="APIキー"
            data-test="api-key"
          />
          <button type="button" class="btn-secondary shrink-0 text-xs" @click="showKey = !showKey">
            {{ showKey ? '隠す' : '表示' }}
          </button>
        </div>
        <p class="mt-1 text-xs text-text-secondary">
          APIキーは、このパソコンのtodokuの中にだけ保存します。AIとのチャットなど、ほかの所には貼らないでください。
        </p>
      </section>

      <section>
        <h3 class="font-semibold">③ 試す</h3>
        <button
          type="button"
          class="mt-2 rounded bg-accent px-4 py-2 text-sm font-medium text-white hover:bg-accent/80 disabled:opacity-50"
          :disabled="status === 'testing'"
          data-test="try"
          @click="tryIt"
        >
          {{ status === 'testing' ? '確かめています…' : '試す' }}
        </button>
        <p
          v-if="status === 'error'"
          class="mt-2 text-sm text-red-500"
          role="alert"
          data-test="error"
        >
          {{ errorMessage }}
        </p>
      </section>
    </div>

    <div v-else class="space-y-3 p-4 sm:p-6" data-test="done">
      <p class="text-base font-semibold">これで翻訳がAI（Gemini）になりました</p>
      <div v-if="sample" class="rounded border border-border p-3 text-sm">
        <p class="text-text-secondary">{{ SAMPLE }}</p>
        <p class="mt-1 font-medium">{{ sample }}</p>
      </div>
      <p class="text-sm text-text-secondary">
        記事の見出しを、Geminiで訳し直しています。無料枠の回数を使い切ったときや、うまく訳せないときは、自動でGoogle翻訳に切り替わるので、読めなくなることはありません。
      </p>
    </div>

    <div class="flex flex-wrap items-center gap-2 border-t border-border p-4">
      <button
        v-if="status !== 'done'"
        type="button"
        class="mr-auto text-xs text-text-secondary underline hover:text-accent"
        data-test="other-ai"
        @click="openOtherAI"
      >
        ほかのAI（ChatGPT・Claudeなど）を使う
      </button>
      <button type="button" class="btn-secondary ml-auto" @click="emit('close', status === 'done')">
        閉じる
      </button>
    </div>
  </BaseModal>
</template>
