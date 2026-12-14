<script setup lang="ts">
// todoku: 初めて起動したときに、好きなクラブを選ぶ画面。
// 選んだクラブごとに、伊藤さんの定番セット（独占・論説・分析だけ）を登録する。
import { computed, onMounted, ref } from 'vue';
import BaseModal from '@/components/common/BaseModal.vue';

interface Club {
  id: string;
  name: string;
  selected: boolean;
  count: number;
}

const emit = defineEmits<{ close: [added: number] }>();

const clubs = ref<Club[]>([]);
const chosen = ref<Set<string>>(new Set());
const saving = ref(false);
const alreadySelected = ref<Set<string>>(new Set());
const errorMessage = ref('');
// 新しく選んだクラブの数（選び直しのとき、登録済みは数えない）
const newCount = computed(
  () => [...chosen.value].filter((id) => !alreadySelected.value.has(id)).length
);

onMounted(async () => {
  const res = await fetch('/api/todoku/clubs');
  const data = await res.json();
  clubs.value = data.clubs || [];
  alreadySelected.value = new Set(clubs.value.filter((c) => c.selected).map((c) => c.id));
  chosen.value = new Set(alreadySelected.value);
});

function toggle(id: string) {
  const next = new Set(chosen.value);
  if (next.has(id)) next.delete(id);
  else next.add(id);
  chosen.value = next;
}

async function save(ids: string[]) {
  saving.value = true;
  try {
    const res = await fetch('/api/todoku/clubs', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ ids }),
    });
    if (!res.ok) throw new Error(String(res.status));
    const data = await res.json();
    emit('close', data.added || 0);
  } catch {
    errorMessage.value = '登録できませんでした。もう一度押してください。';
  } finally {
    saving.value = false;
  }
}
</script>

<template>
  <BaseModal size="lg" :closable="false" @close="save([])">
    <template #header>
      <div>
        <h2 class="text-base font-semibold sm:text-lg">好きなクラブを選んでください</h2>
        <p class="mt-1 text-sm text-text-secondary">
          選んだクラブの独占記事・論説・分析と公式動画が、クラブごとのカテゴリに入ります。いくつ選んでも大丈夫です。あとから「設定
          → 媒体」で選び直せます。
        </p>
      </div>
    </template>

    <div class="grid grid-cols-2 gap-3 p-4 sm:grid-cols-3">
      <button
        v-for="club in clubs"
        :key="club.id"
        type="button"
        class="rounded-lg border px-3 py-4 text-center text-base font-semibold transition-colors"
        :class="
          chosen.has(club.id)
            ? 'border-accent bg-accent/10 text-accent'
            : 'border-border hover:bg-bg-tertiary'
        "
        :aria-pressed="chosen.has(club.id)"
        @click="toggle(club.id)"
      >
        {{ club.name }}
        <span class="mt-1 block text-xs font-normal text-text-secondary">
          {{ alreadySelected.has(club.id) ? '登録済み' : `${club.count}媒体` }}
        </span>
      </button>
    </div>

    <div class="flex flex-wrap items-center justify-end gap-2 border-t border-border p-4">
      <span v-if="errorMessage" class="mr-auto text-sm text-red-500">{{ errorMessage }}</span>
      <button type="button" class="btn-secondary" :disabled="saving" @click="save([])">
        {{ alreadySelected.size > 0 ? '閉じる' : '選ばない' }}
      </button>
      <button
        type="button"
        class="rounded bg-accent px-4 py-2 text-sm font-medium text-white transition-colors hover:bg-accent/80 disabled:opacity-50"
        :disabled="saving || newCount === 0"
        @click="save([...chosen])"
      >
        {{ saving ? '登録しています…' : `${newCount}クラブを登録する` }}
      </button>
    </div>
    <p class="px-4 pb-4 text-xs text-text-secondary">
      クラブを外したいときは、左の一覧でそのクラブのカテゴリを右クリックして削除してください。
    </p>
  </BaseModal>
</template>
