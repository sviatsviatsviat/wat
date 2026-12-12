package event

// HandlerErrorExit is exit code 1 for handler errors. Copilot command hooks
// fail-closed on non-zero exits other than 2 (including PreToolUse).
const HandlerErrorExit = 1

// FailClosedExit makes Copilot deny on runner failure: it blocks on non-zero
// exits but 2, a warning. See
// https://docs.github.com/en/copilot/reference/hooks-reference.
const FailClosedExit = HandlerErrorExit
