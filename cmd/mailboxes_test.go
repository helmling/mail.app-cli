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

func TestRenderMailboxesShowsPathOnlyUnderFZF(t *testing.T) {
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

	// Without --fzf the table is unchanged: the MAILBOX column shows the name.
	table := render(listing, false)
	if strings.Contains(table, "PATH") || strings.Contains(table, "Projects/INBOX") {
		t.Fatalf("the default table must show only mailbox names:\n%s", table)
	}
	if !strings.Contains(table, "MAILBOX") || !strings.Contains(table, "All Mail") {
		t.Fatalf("the default table must keep the MAILBOX column with names:\n%s", table)
	}

	// --fzf adds a PATH column with the full path, including the leaf; the
	// MAILBOX column keeps the name.
	table = render(listing, true)
	if !strings.Contains(table, "PATH") {
		t.Fatalf("--fzf must show the PATH column:\n%s", table)
	}
	if strings.Index(table, "MAILBOX") > strings.Index(table, "PATH") {
		t.Fatalf("MAILBOX must precede PATH under --fzf:\n%s", table)
	}
	if !strings.Contains(table, "Projects/INBOX") {
		t.Fatalf("--fzf must show the full path in the PATH column:\n%s", table)
	}
}

func TestRenderMailboxesFZFDimsFullPathColumn(t *testing.T) {
	var b bytes.Buffer
	renderMailboxes([]mail.Mailbox{
		{Name: "INBOX", Path: "Projects/INBOX", Account: "Work"},
		{Name: "Receipts", Path: "Projects/Deep/Receipts", Account: "Work"},
		{Name: "All Mail", Path: "[Gmail]/All Mail", Account: "Work"},
		{Name: "INBOX", Path: "INBOX", Account: "Work"},
		{Name: "All Mail", Account: "Work"},
	})(&output.Printer{Out: &b, Color: true, NoTruncate: true})
	table := b.String()
	for _, want := range []string{
		"\x1b[2mProjects/INBOX\x1b[0m",
		"\x1b[2mProjects/Deep/Receipts\x1b[0m",
		"\x1b[2m[Gmail]/All Mail\x1b[0m",
		"\x1b[2mINBOX\x1b[0m",
		"\x1b[2mAll Mail\x1b[0m",
	} {
		if !strings.Contains(table, want) {
			t.Fatalf("the PATH cell %q must be dimmed in full: %q", want, table)
		}
	}
	// Only the PATH cells dim — names and headers stay bright: one dim
	// sequence per row, no more.
	if strings.Count(table, "\x1b[2m") != 5 {
		t.Fatalf("exactly the PATH cells must be dimmed: %q", table)
	}
}
