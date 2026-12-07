package event

// PermissionDenyExit is exit code 2. Cursor treats it as block/deny on permission-gating
// events, equivalent to returning permission:"deny".
const PermissionDenyExit = 2

// FailClosedExit is the exit code a runner uses to make Cursor deny when the
// runner itself fails: exit 2 blocks permission-gating events, whereas exit 1
// is fail-open. See https://cursor.com/docs/hooks.
const FailClosedExit = PermissionDenyExit
