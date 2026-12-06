package event

// HandlerErrorExit is exit code 1 for handler errors. Copilot command hooks
// fail-closed on non-zero exits other than 2 (including PreToolUse).
const HandlerErrorExit = 1

// WarnExit is exit code 2. Copilot treats it as a warning by default; for
// PermissionRequest it means deny, and for PostToolUseFailure it carries
// additional_context in stdout.
const WarnExit = 2

// FailClosedExit is the exit code a runner uses to make Copilot deny when the
// runner itself fails. It is HandlerErrorExit, not WarnExit: Copilot blocks on
// any non-zero exit other than 2, and treats 2 as a warning that lets the
// operation proceed. See
// https://docs.github.com/en/copilot/reference/hooks-reference.
const FailClosedExit = HandlerErrorExit
