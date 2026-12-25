package git

import "testing"

func TestDecodeCommitMsg_keepsTheMessageAsIs(t *testing.T) {
	const message = "# comment\n\nfeat: x\n"

	got, err := decodeCommitMsg([]byte(message))

	if err != nil || got != (CommitMsgEvent{Message: message}) {
		t.Fatalf("decodeCommitMsg = %+v, %v, want the message unchanged", got, err)
	}
}

func TestEncodeRejection_printsTheReasonAndAborts(t *testing.T) {
	body, exit, err := encodeRejection(&CommitMsgOutput{Reason: "bad subject"})

	if string(body) != "bad subject\n" || exit != 1 || err != nil {
		t.Fatalf("encodeRejection = %q, %d, %v, want the reason on a line and exit 1", body, exit, err)
	}
}

func TestJoinRejections_keepsBothReasons(t *testing.T) {
	first, second := CommitMsgOutput{Reason: "first"}, CommitMsgOutput{Reason: "second"}

	got := joinRejections(&first, &second)

	if got.Reason != "first\n\nsecond" || first.Reason != "first" || second.Reason != "second" {
		t.Fatalf("joinRejections = %q of %q and %q, want both reasons and neither input changed", got.Reason, first.Reason, second.Reason)
	}
}
