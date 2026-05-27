<script setup lang="ts">
import { computed, ref, watch } from 'vue'

import type { FeedVideoItem } from '../api/types'

const props = defineProps<{
  item: FeedVideoItem
  canLike: boolean
  busy?: boolean
}>()

const emit = defineEmits<{
  (e: 'toggle-like', item: FeedVideoItem): void
}>()

const imageBroken = ref(false)
const hasCover = computed(() => Boolean(props.item.cover_url) && !imageBroken.value)
const fallbackInitial = computed(() => props.item.title.trim().charAt(0).toUpperCase() || '#')

watch(
  () => props.item.cover_url,
  () => {
    imageBroken.value = false
  },
)

function onToggle() {
  emit('toggle-like', props.item)
}
</script>

<template>
  <div class="feed-card">
    <div class="cover">
      <img v-if="hasCover" :src="item.cover_url" :alt="item.title" loading="lazy" @error="imageBroken = true" />
      <div v-else class="cover-fallback" aria-hidden="true">{{ fallbackInitial }}</div>
    </div>
    <div class="content">
      <div class="row" style="justify-content: space-between">
        <div>
          <div class="title">
            <RouterLink :to="`/video/${item.id}`">{{ item.title }}</RouterLink>
          </div>
          <div class="subtle">
            作者：{{ item.author.username }} (#{{ item.author.id }}) · 创建时间：{{ new Date(item.create_time * 1000).toLocaleString() }}
          </div>
        </div>
        <div class="row">
          <span class="pill mono">❤️ {{ item.likes_count }}</span>
          <button
            v-if="canLike"
            class="primary"
            type="button"
            :disabled="busy"
            @click="onToggle"
            :title="item.is_liked ? '取消点赞' : '点赞'"
          >
            {{ item.is_liked ? '已赞' : '点赞' }}
          </button>
        </div>
      </div>
      <div v-if="item.description" class="muted" style="margin-top: 8px">{{ item.description }}</div>
      <div class="row" style="margin-top: 10px">
        <a class="pill mono" :href="item.play_url" target="_blank" rel="noreferrer">播放地址</a>
        <RouterLink class="pill" :to="`/video/${item.id}`">查看详情 / 评论</RouterLink>
      </div>
    </div>
  </div>
</template>

<style scoped>
.feed-card {
  display: grid;
  grid-template-columns: 240px minmax(0, 1fr);
  gap: 14px;
  border: 1px solid rgba(255, 255, 255, 0.12);
  background: rgba(255, 255, 255, 0.06);
  border-radius: 16px;
  overflow: hidden;
}

.cover {
  background: rgba(0, 0, 0, 0.25);
  aspect-ratio: 16/9;
}

.cover img {
  width: 100%;
  height: 100%;
  object-fit: cover;
  display: block;
}

.cover-fallback {
  width: 100%;
  height: 100%;
  display: grid;
  place-items: center;
  background:
    linear-gradient(135deg, rgba(254, 44, 85, 0.24), rgba(37, 244, 238, 0.18)),
    rgba(255, 255, 255, 0.06);
  color: rgba(255, 255, 255, 0.86);
  font-size: 42px;
  font-weight: 800;
}

.content {
  padding: 12px 12px 14px;
}

@media (max-width: 900px) {
  .feed-card {
    grid-template-columns: 1fr;
  }
}
</style>
