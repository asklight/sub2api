export default {
  title: 'Setup Guide', description: 'Create an API key, then import it into your client.', start: 'Show me how', done: 'Done', exit: 'Exit guide',
  stepProgress: 'Step {current} of {total}', safePreview: 'After this tour, follow the instructions to create a key and import its configuration.',
  completedToast: 'Guide complete. Open it again from the header whenever needed.', navigationBlocked: 'Finish or close your current operation, then open the guide again.',
  createTitle: '1. Create an API key', createOpen: 'Open API Keys and click Create Key.',
  createFields: 'Enter a recognizable name and choose the platform and an available group.', createDone: 'Create the key and find it in the list.', keysLink: 'Open API Keys',
  importTitle: '2. Import into your client', importOpen: 'Click Use on the right of this key.',
  importChoose: 'Select your client, such as Codex or Claude Code, and your operating system.',
  importApply: 'Follow the dialog instructions to copy or download the generated configuration, apply it to your client, and restart the client.',
  ccSwitch: 'For CC Switch, click Import to CC Switch beside the key, choose the connection method when prompted, then confirm the import in CC Switch and switch to that configuration.',
  replayHint: 'Open Setup Guide in the header whenever you need a reminder.',
  steps: {
    createKey: { title: 'Create a key first', description: 'Click Create Key, give it a name, and select the platform and an available group. After creating it, find the key in the list.' },
    useKey: { title: 'Open the key’s setup instructions', description: 'Click Use beside your new key. Choose your client and operating system in the dialog to get the matching configuration. If the list is empty, create a key first.' },
    importClient: { title: 'Import the configuration', description: 'Follow the usage dialog to copy or download and apply the configuration. For CC Switch, confirm the import through the key’s import action when available. You can reopen this guide from the header any time.' },
  },
}
