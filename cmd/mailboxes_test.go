package cmd

import (
	"bytes"
	"strings"
	"testing"

	"github.com/0xSMW/mail.app-cli/v3/internal/output"
	"github.com/0xSMW/mail.app-cli/v3/pkg/mail"
)

func TestMailboxCacheKeyDistinguishesPunctuation(t *testing.T) {
	withSlash := mailboxCacheKey("Work/Test")
	withHyphen := mailboxCacheKey("Work-Test")

	if withSlash == withHyphen {
		t.Fatalf("mailbox cache keys collided: %q", withSlash)
	}
	if strings.Contains(withSlash, "/") || strings.Contains(withHyphen, "/") {
		t.Fatalf("mailbox cache key must be filename-safe: %q, %q", withSlash, withHyphen)
	}
}

func TestMailboxCacheKeyIsDeterministicAndVersioned(t *testing.T) {
	const account = "Work/Test"
	want := "mailboxes-account-v3-V29yay9UZXN0"

	if got := mailboxCacheKey(account); got != want {
		t.Fatalf("mailboxCacheKey(%q) = %q, want %q", account, got, want)
	}
	if got := mailboxCacheKey(account); got != want {
		t.Fatalf("mailboxCacheKey(%q) changed between calls: %q, want %q", account, got, want)
	}
	if got := mailboxCacheKey(""); got != "mailboxes-v3" {
		t.Fatalf("all-accounts key = %q, want mailboxes-v3", got)
	}
}

func TestRenderMailboxesPathColumnAppearsOnlyWhenNested(t *testing.T) {
	render := func(mailboxes []mail.Mailbox) string {
		var b bytes.Buffer
		renderMailboxes(mailboxes)(&output.Printer{Out: &b})
		return b.String()
	}

	flat := []mail.Mailbox{
		{Name: "INBOX", Path: "INBOX", Account: "Work", UnreadCount: 1, TotalCount: 2},
		{Name: "All Mail", Account: "Work"},
	}
	if table := render(flat); strings.Contains(table, "PATH") {
		t.Fatalf("a listing without nested mailboxes must keep the compact table:\n%s", table)
	}

	nested := []mail.Mailbox{
		{Name: "INBOX", Path: "INBOX", Account: "Work", UnreadCount: 1, TotalCount: 2},
		{Name: "INBOX", Path: "Projects/INBOX", Account: "Work"},
	}
	table := render(nested)
	if !strings.Contains(table, "PATH") {
		t.Fatalf("a listing with nested mailboxes must show the PATH column:\n%s", table)
	}
	if !strings.Contains(table, "Projects/INBOX") {
		t.Fatalf("nested path missing from the table:\n%s", table)
	}
}
