<script lang="ts" setup>
defineOptions({
  name: 'app-index',
})

import { useGettext } from 'vue3-gettext'

import app from '@/api/panel/app'
import { useTabStore, useThemeStore } from '@/stores'
import AppView from '@/views/app/AppView.vue'
import EnvironmentView from '@/views/app/EnvironmentView.vue'
import InstalledView from '@/views/app/InstalledView.vue'
import TemplateView from '@/views/app/TemplateView.vue'

const { $gettext } = useGettext()
const tabStore = useTabStore()
const themeStore = useThemeStore()

const currentTab = ref('installed')
const installedRef = ref<InstanceType<typeof InstalledView>>()

const handleUpdateCache = async () => {
  await app.updateCache()
  window.$message.success($gettext('Cache updated successfully'))
  tabStore.reloadTab(tabStore.active)
}
</script>

<template>
  <PageContainer :show-footer="true">
    <template #tabs>
      <n-tabs v-model:value="currentTab" animated>
        <n-tab name="installed" :tab="$gettext('Installed')" />
        <n-tab name="app" :tab="$gettext('Native App')" />
        <n-tab name="environment" :tab="$gettext('Operating Environment')" />
        <n-tab name="template" :tab="$gettext('Container Template')" />
        <template v-if="!themeStore.isMobile" #suffix>
          <n-flex :wrap="false">
            <app-button
              v-if="currentTab === 'installed'"
              type="warning"
              :disabled="!installedRef?.selectedCount"
              @click="installedRef?.bulkUpdate()"
            >
              {{ $gettext('Update') }}
            </app-button>
            <app-button type="primary" @click="handleUpdateCache">
              {{ $gettext('Update Cache') }}
            </app-button>
          </n-flex>
        </template>
      </n-tabs>
    </template>
    <n-flex v-if="themeStore.isMobile" justify="end" class="mb-3">
      <app-button
        v-if="currentTab === 'installed'"
        type="warning"
        size="small"
        :disabled="!installedRef?.selectedCount"
        @click="installedRef?.bulkUpdate()"
      >
        {{ $gettext('Update') }}
      </app-button>
      <app-button type="primary" size="small" @click="handleUpdateCache">
        {{ $gettext('Update Cache') }}
      </app-button>
    </n-flex>
    <installed-view v-if="currentTab === 'installed'" ref="installedRef" />
    <app-view v-if="currentTab === 'app'" />
    <environment-view v-if="currentTab === 'environment'" />
    <template-view v-if="currentTab === 'template'" />
  </PageContainer>
</template>
