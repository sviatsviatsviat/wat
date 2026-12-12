package event

const permissionDenyExit = 2

// FailClosedExit is the exit code a runner uses to make Cursor deny when the
// runner itself fails: exit 2 blocks permission-gating events, whereas exit 1
// is fail-open. See https://cursor.com/docs/hooks.
const FailClosedExit = permissionDenyExit
