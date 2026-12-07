import { nextTick, onBeforeUnmount, watch } from 'vue'
import { useRoute, useRouter, isNavigationFailure } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { driver, type Driver, type DriveStep } from 'driver.js'
import 'driver.js/dist/driver.css'
import '@/styles/onboarding.css'
import { useAuthStore } from '@/stores/auth'
import { useAppStore } from '@/stores/app'
import { useOnboardingStore } from '@/stores/onboarding'
import { useUserTutorialStore } from '@/stores/userTutorial'
import type { UserLesson } from '@/components/Guide/userLessons'

const escapeHtml = (text: string) => text.replace(/[&<>"']/g, char => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' })[char]!)

// Mounted once in App.vue, so the tour survives navigation between AppLayout instances.
export function useUserTutorial() {
  const tutorial = useUserTutorialStore(), onboarding = useOnboardingStore()
  const auth = useAuthStore(), app = useAppStore(), router = useRouter(), route = useRoute()
  const { t, locale } = useI18n()
  let currentDriver: Driver | null = null
  let lesson: UserLesson | null = null
  let index = 0, generation = 0, moving = false, expectedRoute = ''

  function stop() {
    generation++; moving = false; expectedRoute = ''; lesson = null
    document.documentElement.classList.remove('user-tutorial-active')
    const previous = currentDriver; currentDriver = null
    previous?.destroy()
    if (onboarding.getDriverInstance() === previous) onboarding.setDriverInstance(null)
    tutorial.stop()
  }
  async function move(target: number) {
    if (!lesson || !currentDriver || moving || target < 0) return
    if (target >= lesson.steps.length) {
      stop(); app.showSuccess(t('tutorial.completedToast')); return
    }
    moving = true
    const token = generation, definition = lesson.steps[target]
    expectedRoute = definition.route
    try {
      if (route.path !== definition.route) {
        const failure = await router.push(definition.route)
        if (isNavigationFailure(failure) || route.path !== definition.route) {
          if (token === generation) { stop(); app.showWarning(t('tutorial.navigationBlocked')) }
          return
        }
      }
      await nextTick()
      const deadline = Date.now() + 2500
      let element: Element | null = null
      while (token === generation && Date.now() < deadline) {
        const candidate = document.querySelector(definition.selector)
        if (candidate && candidate.getBoundingClientRect().width > 0 && candidate.getBoundingClientRect().height > 0) { element = candidate; break }
        await new Promise(resolve => setTimeout(resolve, 100))
      }
      if (token !== generation || !currentDriver || !lesson) return
      index = target
      const steps: DriveStep[] = lesson.steps.map((item, i) => ({
        // If a page has no data yet, keep the explanation readable in a centered popover.
        ...(i === target && element ? { element } : {}),
        disableActiveInteraction: true,
        popover: {
          title: escapeHtml(t(`tutorial.steps.${item.text}.title`)),
          description: `<p>${escapeHtml(t(`tutorial.steps.${item.text}.description`))}</p><p class="mt-3 text-xs text-gray-500">${escapeHtml(t('tutorial.safePreview'))}</p>`,
          side: 'bottom', align: 'start', showButtons: ['previous', 'next', 'close'],
        },
      }))
      // setSteps() resets Driver.js state without removing its current overlay.
      // Preserve that state while replacing the definitions for the next route.
      currentDriver.setConfig({ ...currentDriver.getConfig(), steps })
      if (currentDriver.isActive()) currentDriver.moveTo(target)
      else currentDriver.drive(target)
    } catch {
      if (token === generation) { stop(); app.showWarning(t('tutorial.navigationBlocked')) }
    } finally { if (token === generation) moving = false }
  }
  function keyboard(event: KeyboardEvent) {
    if (!currentDriver?.isActive()) return
    const target = event.target as HTMLElement | null
    if (target?.isContentEditable || ['INPUT', 'TEXTAREA', 'SELECT'].includes(target?.tagName || '')) return
    if (!['Escape', 'ArrowRight', 'ArrowLeft'].includes(event.key)) return
    event.preventDefault(); event.stopImmediatePropagation()
    if (event.key === 'Escape') stop()
    else void move(index + (event.key === 'ArrowLeft' ? -1 : 1))
  }
  document.addEventListener('keydown', keyboard, true)

  watch(() => tutorial.request, request => {
    if (!request) { if (currentDriver) stop(); return }
    const selected = tutorial.lessons.find(item => item.id === request.id)
    if (!selected || !auth.user) return
    // Stop an existing tour before claiming the shared Driver.js overlay.
    generation++; const previous = currentDriver; currentDriver = null; previous?.destroy()
    onboarding.getDriverInstance()?.destroy()
    lesson = selected; index = 0; moving = false; tutorial.activeLesson = selected.id
    document.documentElement.classList.add('user-tutorial-active')
    const instance = driver({
      animate: !window.matchMedia('(prefers-reduced-motion: reduce)').matches,
      allowClose: false, allowKeyboardControl: false, disableActiveInteraction: true,
      popoverClass: 'theme-tour-popover user-tutorial-popover', stagePadding: 6,
      showProgress: true, progressText: t('tutorial.stepProgress', { current: '{{current}}', total: '{{total}}' }),
      nextBtnText: t('common.next'), prevBtnText: t('common.back'), doneBtnText: t('tutorial.done'),
      onNextClick: () => { void move(index + 1) }, onPrevClick: () => { void move(index - 1) },
      onCloseClick: stop,
      onPopoverRender: popover => {
        popover.closeButton.setAttribute('aria-label', t('tutorial.exit'))
      },
      onDestroyed: () => {
        if (onboarding.getDriverInstance() === instance) onboarding.setDriverInstance(null)
        if (currentDriver === instance) { currentDriver = null; generation++; moving = false; lesson = null; document.documentElement.classList.remove('user-tutorial-active'); tutorial.stop() }
      },
    })
    currentDriver = instance; onboarding.setDriverInstance(instance)
    void move(0)
  })
  watch(() => auth.user?.id, () => { if (currentDriver) stop() })
  watch(() => route.path, path => { if (currentDriver && expectedRoute && path !== expectedRoute) stop() })
  watch(locale, () => { if (currentDriver) stop() })
  onBeforeUnmount(() => { stop(); document.removeEventListener('keydown', keyboard, true) })
}
