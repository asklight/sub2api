import { ref, watch } from 'vue'
import { defineStore } from 'pinia'
import { useAuthStore } from './auth'
import { getUserLessons, type UserLessonId } from '@/components/Guide/userLessons'

export const useUserTutorialStore = defineStore('userTutorial', () => {
  const auth = useAuthStore()
  const lessons = getUserLessons()
  const request = ref<{ id: UserLessonId; sequence: number } | null>(null)
  const activeLesson = ref<UserLessonId | null>(null)
  let sequence = 0
  function stop() { request.value = null; activeLesson.value = null }
  function start(id: UserLessonId) {
    if (auth.user && lessons.some(lesson => lesson.id === id)) request.value = { id, sequence: ++sequence }
  }
  watch(() => auth.user?.id, stop)
  return { request, activeLesson, lessons, start, stop }
})
