package mail

import "testing"

func TestFillMailboxPathsDefaultsTopLevelToLeaf(t *testing.T) {
	mailboxes := []Mailbox{{Name: "INBOX"}, {Name: "Receipts", Path: "Archive/Receipts"}}
	fillMailboxPaths(mailboxes)
	if mailboxes[0].Path != "INBOX" {
		t.Fatalf("top-level path = %q, want INBOX", mailboxes[0].Path)
	}
	if mailboxes[1].Path != "Archive/Receipts" {
		t.Fatalf("listed path changed: %q, want Archive/Receipts", mailboxes[1].Path)
	}
}
