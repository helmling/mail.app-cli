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

func TestRenderMailboxesShowsPathWithFZFSplit(t *testing.T) {
	render := func(mailboxes []mail.Mailbox, fzf bool) string {
		var b bytes.Buffer
		renderMailboxes(mailboxes)(&output.Printer{Out: &b, NoTruncate: fzf})
		return b.String()
	}

	listing := []mail.Mailbox{
		{Name: "INBOX", Path: "INBOX", Account: "Work", UnreadCount: 1, TotalCount: 2},
		{Name: "INBOX", Path: "Projects/INBOX", Account: "Work"},
		{Name: "All Mail", Account: "Work"},
	}

	// The default table keeps a single mailbox column showing the full path,
	// falling back to the name when no path is known.
	table := render(listing, false)
	if strings.Contains(table, "PATH") {
		t.Fatalf("the default table must keep a single mailbox column:\n%s", table)
	}
	if !strings.Contains(table, "Projects/INBOX") {
		t.Fatalf("the mailbox column must show the full path:\n%s", table)
	}
	if !strings.Contains(table, "All Mail") {
		t.Fatalf("a mailbox without a path must fall back to its name:\n%s", table)
	}

	// --fzf splits the leaf name and the full path into two columns so a
	// picker can read either.
	table = render(listing, true)
	if !strings.Contains(table, "PATH") {
		t.Fatalf("--fzf must show the PATH column:\n%s", table)
	}
	if strings.Index(table, "MAILBOX") > strings.Index(table, "PATH") {
		t.Fatalf("MAILBOX must precede PATH under --fzf:\n%s", table)
	}
	if !strings.Contains(table, "Projects/INBOX") {
		t.Fatalf("--fzf must show the full path:\n%s", table)
	}
}
