export default {
  title: '接入指引', description: '创建密钥，再导入你使用的客户端。', start: '跟着指引操作', done: '完成', exit: '退出指引',
  stepProgress: '第 {current} / {total} 步', safePreview: '完成导览后，再按说明创建密钥和导入配置。',
  completedToast: '指引已完成，可随时从顶部重新打开', navigationBlocked: '请先完成或关闭当前操作，再重新打开指引。',
  createTitle: '1. 创建密钥', createOpen: '进入“API 密钥”，点击“创建密钥”。',
  createFields: '填写便于识别的名称，选择需要的平台和可用分组。', createDone: '点击创建，回到列表找到刚创建的密钥。', keysLink: '前往 API 密钥',
  importTitle: '2. 导入客户端', importOpen: '在这条密钥右侧点击“使用”。',
  importChoose: '选择你使用的客户端（如 Codex、Claude Code）和操作系统。',
  importApply: '按照弹窗说明，复制或下载生成的配置，应用到客户端后重新打开客户端。',
  ccSwitch: '使用 CC Switch 的用户，也可以点击密钥右侧的“导入 CC Switch”，按弹窗选择连接方式，再到 CC Switch 中确认导入并切换到该配置。',
  replayHint: '需要重看时，点击顶部的“接入指引”即可。',
  steps: {
    createKey: { title: '先创建一条密钥', description: '点击“创建密钥”，填写名称，选择需要的平台和可用分组后提交。创建完成后，在列表中找到这条密钥。' },
    useKey: { title: '打开这条密钥的使用说明', description: '创建完成后，点击密钥右侧的“使用”。在弹窗中选择你的客户端和操作系统，就能看到对应配置。列表为空时，先完成密钥创建。' },
    importClient: { title: '把配置导入客户端', description: '按使用弹窗的说明复制或下载配置，并应用到客户端。使用 CC Switch 时，可通过密钥行提供的导入按钮在应用中确认。以后随时从顶部重新打开本指引。' },
  },
}
