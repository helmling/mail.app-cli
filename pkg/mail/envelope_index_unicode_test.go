package mail

import "testing"

func TestMailboxLeafFromURLPreservesUnicodeSpelling(t *testing.T) {
	for _, tc := range []struct{ path, want string }{
		{"Entwu%CC%88rfe", "Entwu\u0308rfe"},
		{"Entw%C3%BCrfe", "Entwürfe"},
		{"Caf%C3%A9/Entwu%CC%88rfe", "Entwu\u0308rfe"},
	} {
		if got := mailboxLeafFromURL("imap://00000000-0000-0000-0000-000000000000/" + tc.path); got != tc.want {
			t.Fatalf("mailboxLeafFromURL(%q) = %q, want literal spelling %q", tc.path, got, tc.want)
		}
	}
}

func TestMailboxPathFromURLDecodesEachComponent(t *testing.T) {
	const authority = "imap://00000000-0000-0000-0000-000000000000/"
	for _, tc := range []struct{ path, want string }{
		{"INBOX", "INBOX"},
		{"%5BGmail%5D/All%20Mail", "[Gmail]/All Mail"},
		{"Archive%202024/Receipts", "Archive 2024/Receipts"},
		{"Entw%C3%BCrfe/Entwu%CC%88rfe", "Entwürfe/Entwu\u0308rfe"},
		{"%E9%82%AE%E4%BB%B6%20caf%C3%A9", "邮件 café"},
		// An escaped separator stays inside its component instead of adding
		// one, and a component that fails to decode is kept raw.
		{"Weird%2FName", "Weird/Name"},
		{"Bad%ZZ", "Bad%ZZ"},
	} {
		if got := mailboxPathFromURL(authority + tc.path); got != tc.want {
			t.Fatalf("mailboxPathFromURL(%q) = %q, want %q", tc.path, got, tc.want)
		}
	}
	for _, raw := range []string{"imap://00000000-0000-0000-0000-000000000000", ""} {
		if got := mailboxPathFromURL(raw); got != "" {
			t.Fatalf("mailboxPathFromURL(%q) = %q, want empty path", raw, got)
		}
	}
}
