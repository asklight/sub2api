<template>
  <AppLayout>
    <div class="mx-auto max-w-3xl space-y-5">
      <div class="flex flex-wrap items-center justify-between gap-4">
        <p class="text-sm text-gray-500 dark:text-dark-400">{{ t('tutorial.description') }}</p>
        <button class="btn btn-primary" @click="tutorial.start('start')"><Icon name="book" size="sm" />{{ t('tutorial.start') }}</button>
      </div>
      <section class="card p-5 sm:p-6">
        <h2 class="font-semibold text-gray-900 dark:text-white">{{ t('tutorial.createTitle') }}</h2>
        <ol class="mt-4 list-inside list-decimal space-y-3 text-sm leading-relaxed text-gray-600 dark:text-dark-300"><li>{{ t('tutorial.createOpen') }}</li><li>{{ t('tutorial.createFields') }}</li><li>{{ t('tutorial.createDone') }}</li></ol>
        <router-link to="/keys" class="btn btn-secondary btn-sm mt-5">{{ t('tutorial.keysLink') }}</router-link>
      </section>
      <section data-user-guide="import" class="card p-5 sm:p-6">
        <h2 class="font-semibold text-gray-900 dark:text-white">{{ t('tutorial.importTitle') }}</h2>
        <ol class="mt-4 list-inside list-decimal space-y-3 text-sm leading-relaxed text-gray-600 dark:text-dark-300"><li>{{ t('tutorial.importOpen') }}</li><li>{{ t('tutorial.importChoose') }}</li><li>{{ t('tutorial.importApply') }}</li></ol>
        <p v-if="showCcSwitch" class="mt-5 rounded-lg bg-primary-50 p-3 text-sm leading-relaxed text-primary-800 dark:bg-primary-900/20 dark:text-primary-200">{{ t('tutorial.ccSwitch') }}</p>
      </section>
      <p class="text-xs text-gray-400 dark:text-dark-400">{{ t('tutorial.replayHint') }}</p>
    </div>
  </AppLayout>
</template>
<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import AppLayout from '@/components/layout/AppLayout.vue'
import Icon from '@/components/icons/Icon.vue'
import { useUserTutorialStore } from '@/stores/userTutorial'
import { useAppStore } from '@/stores/app'
const { t } = useI18n(), tutorial = useUserTutorialStore(), app = useAppStore()
const showCcSwitch = computed(() => !app.cachedPublicSettings?.hide_ccs_import_button)
</script>
