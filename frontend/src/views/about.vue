<script setup lang="ts">
// 架构改造 P0-F3:About 精简为中性最小页面。
// 移除捐赠二维码、上游开源/插件市场/SecureFlow 链接、版本与许可/开源声明。
// 具体内容由交付方按需自定义。
import { InfoFilled } from '@element-plus/icons-vue'
</script>
<template>
  <div class="about-container p-6">
    <el-card class="transform hover:shadow-lg transition-all duration-300">
      <template #header>
        <div class="flex items-center">
          <el-icon class="mr-2"><InfoFilled /></el-icon>
          <span>关于</span>
        </div>
      </template>
      <div class="project-info">
        <p class="text-gray-600">安全能力整合平台。</p>
      </div>
    </el-card>
  </div>
</template>

<style scoped>
.about-container {
  max-width: 1200px;
  min-height: 100vh;
  margin: 0 auto;
  background-color: #f5f7fa;
}

.el-card {
  overflow: hidden;
  border: none;
  border-radius: 12px;
}

:deep(.el-card__header) {
  padding: 1rem 1.5rem;
  border-bottom: 2px solid #f0f0f0;
}

:deep(.el-card__body) {
  padding: 1rem;
}
</style>
