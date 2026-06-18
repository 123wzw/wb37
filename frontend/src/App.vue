<template>
  <div class="app-container">
    <div class="header">
      <h1>🖥️ 硬件监控仪表盘</h1>
    </div>

    <div class="tabs">
      <button class="tab-btn" :class="{ active: activeTab === 'dashboard' }" @click="activeTab = 'dashboard'">
        📊 实时监控
      </button>
      <button class="tab-btn" :class="{ active: activeTab === 'compare' }" @click="activeTab = 'compare'">
        ⚖️ 历史对比
      </button>
    </div>

    <Dashboard v-if="activeTab === 'dashboard'" />
    <ComparePage v-else />
  </div>
</template>

<script setup>
import { ref } from 'vue'
import Dashboard from './components/Dashboard.vue'
import ComparePage from './components/ComparePage.vue'

const activeTab = ref('dashboard')
</script>
