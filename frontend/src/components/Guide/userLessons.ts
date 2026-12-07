export type UserLessonId = 'start'
export interface UserTutorialStep { route: string; selector: string; text: string }
export interface UserLesson { id: UserLessonId; steps: UserTutorialStep[] }

export function getUserLessons(): UserLesson[] {
  return [{ id: 'start', steps: [
    { route: '/keys', selector: '[data-tour="keys-create-btn"]', text: 'createKey' },
    { route: '/keys', selector: '[data-user-guide="use-key-button"]', text: 'useKey' },
    { route: '/guide', selector: '[data-user-guide="import"]', text: 'importClient' },
  ] }]
}
