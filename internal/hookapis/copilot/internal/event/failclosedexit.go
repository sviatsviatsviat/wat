package event

const handlerErrorExit = 1

// FailClosedExit makes Copilot deny on runner failure: it blocks on non-zero
// exits but 2, a warning. See
// https://docs.github.com/en/copilot/reference/hooks-reference.
const FailClosedExit = handlerErrorExit
