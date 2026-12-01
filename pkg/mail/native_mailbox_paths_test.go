package mail

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/0xSMW/mail.app-cli/v3/internal/appleevents"
)

// Live Mail resolves mailbox containers up to the account: a top-level
// mailbox's container is the account itself, and reading the account's own
// container fails as missing. Canonical paths therefore read back with the
// account name as their leading component, while the envelope index spells
// the same mailboxes without it. The fixtures below model that live shape.

// accountLiftFixture models an account whose IMAP INBOX children Mail lifts
// to the top level: the index spells them INBOX/X while the model places X
// beside INBOX, both reporting the account as their container.
func accountLiftFixture() *nativeReadFixture {
	f := newNativeReadFixture()
	account := f.accounts[0]
	inbox := fixtureRef("mbxp", "inbox")
	toAll := fixtureRef("mbxp", "toall")
	projects := fixtureRef("mbxp", "projects")
	projectToAll := fixtureRef("mbxp", "projects-toall")
	f.boxes["mact:a"] = []appleevents.Value{inbox, toAll, projects}
	f.boxes["mbxp:projects"] = []appleevents.Value{projectToAll}
	f.properties["mbxp:inbox"] = map[string]appleevents.Value{"pnam": appleevents.String("INBOX"), "mbuc": appleevents.Int(1), "mact": account, "mbxc": account}
	f.properties["mbxp:toall"] = map[string]appleevents.Value{"pnam": appleevents.String("ToAll"), "mbuc": appleevents.Int(0), "mact": account, "mbxc": account}
	f.properties["mbxp:projects"] = map[string]appleevents.Value{"pnam": appleevents.String("Projects"), "mbuc": appleevents.Int(0), "mact": account, "mbxc": account}
	f.properties["mbxp:projects-toall"] = map[string]appleevents.Value{"pnam": appleevents.String("ToAll"), "mbuc": appleevents.Int(0), "mact": account, "mbxc": projects}
	return f
}

// accountNestedFixture models true model nesting that matches the index: the
// index spells the child Archives/2012, and the model nests 2012 inside
// Archives — with both container chains terminating at the account.
func accountNestedFixture() *nativeReadFixture {
	f := newNativeReadFixture()
	account := f.accounts[0]
	inbox := fixtureRef("mbxp", "inbox")
	archives := fixtureRef("mbxp", "archives")
	year := fixtureRef("mbxp", "year2012")
	f.boxes["mact:a"] = []appleevents.Value{inbox, archives}
	f.boxes["mbxp:archives"] = []appleevents.Value{year}
	f.properties["mbxp:inbox"] = map[string]appleevents.Value{"pnam": appleevents.String("INBOX"), "mbuc": appleevents.Int(1), "mact": account, "mbxc": account}
	f.properties["mbxp:archives"] = map[string]appleevents.Value{"pnam": appleevents.String("Archives"), "mbuc": appleevents.Int(0), "mact": account, "mbxc": account}
	f.properties["mbxp:year2012"] = map[string]appleevents.Value{"pnam": appleevents.String("2012"), "mbuc": appleevents.Int(0), "mact": account, "mbxc": archives}
	return f
}

func TestMailboxPathAccepts(t *testing.T) {
	for _, tc := range []struct {
		name, requested, canonical, accountName string
		want                                    bool
	}{
		{"verbatim path", "Archives/2012", "Archives/2012", "", true},
		{"account name prefix", "Archives/2012", "GMX/Archives/2012", "GMX", true},
		{"lifted INBOX child", "INBOX/ToAll", "EMBL/ToAll", "EMBL", true},
		{"lifted spelling is case-insensitive", "inbox/ToAll", "EMBL/ToAll", "EMBL", true},
		{"lifted child keeps deeper nesting", "INBOX/A/B", "EMBL/A/B", "EMBL", true},
		{"model-nested INBOX child", "INBOX/ToAll", "EMBL/INBOX/ToAll", "EMBL", true},
		{"unrelated parent", "Other/ToAll", "EMBL/ToAll", "EMBL", false},
		{"lifted spelling of another leaf", "INBOX/2012", "GMX/Archives/2012", "GMX", false},
		{"no container evidence for the lift", "INBOX/ToAll", "ToAll", "", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := mailboxPathAccepts(tc.requested, tc.canonical, tc.accountName); got != tc.want {
				t.Fatalf("mailboxPathAccepts(%q, %q, %q) = %v, want %v", tc.requested, tc.canonical, tc.accountName, got, tc.want)
			}
		})
	}
}

func TestNativeMailboxLiftedIndexPathResolvesTopLevel(t *testing.T) {
	f := accountLiftFixture()
	n := &nativeMail{ctx: context.Background(), sender: f.sender}
	ref, err := n.mailboxExact(f.accounts[0], "INBOX/ToAll")
	if err != nil {
		t.Fatalf("lifted index path failed: %v", err)
	}
	if got := f.key(ref); got != "mbxp:toall" {
		t.Fatalf("resolved %s, want the lifted top-level mailbox", got)
	}
	// A same-leaf mailbox under another container stays distinct.
	ref, err = n.mailboxExact(f.accounts[0], "Projects/ToAll")
	if err != nil {
		t.Fatalf("nested same-leaf path failed: %v", err)
	}
	if got := f.key(ref); got != "mbxp:projects-toall" {
		t.Fatalf("resolved %s, want the nested mailbox", got)
	}
	for _, requested := range []string{"Other/ToAll", "Projects/2012"} {
		if _, err := n.mailboxExact(f.accounts[0], requested); !errors.Is(err, ErrNotFound) {
			t.Fatalf("%s resolved or failed unexpectedly: %v", requested, err)
		}
	}
}

func TestNativeMailboxNestedIndexPathResolvesUnderAccount(t *testing.T) {
	f := accountNestedFixture()
	n := &nativeMail{ctx: context.Background(), sender: f.sender}
	ref, err := n.mailboxExact(f.accounts[0], "Archives/2012")
	if err != nil {
		t.Fatalf("nested index path failed: %v", err)
	}
	if got := f.key(ref); got != "mbxp:year2012" {
		t.Fatalf("resolved %s, want the nested mailbox", got)
	}
	for _, requested := range []string{"INBOX/2012", "Other/2012"} {
		if _, err := n.mailboxExact(f.accounts[0], requested); !errors.Is(err, ErrNotFound) {
			t.Fatalf("%s resolved or failed unexpectedly: %v", requested, err)
		}
	}
}

func TestNativeMailboxLiftedAndNestedSamePathFailsClosed(t *testing.T) {
	f := accountLiftFixture()
	// A model-nested INBOX/ToAll alongside the lifted top-level ToAll makes
	// the index spelling ambiguous; the lookup must refuse to choose.
	inboxToAll := fixtureRef("mbxp", "inbox-toall")
	f.boxes["mbxp:inbox"] = []appleevents.Value{inboxToAll}
	f.properties["mbxp:inbox-toall"] = map[string]appleevents.Value{"pnam": appleevents.String("ToAll"), "mbuc": appleevents.Int(0), "mact": f.accounts[0], "mbxc": fixtureRef("mbxp", "inbox")}
	n := &nativeMail{ctx: context.Background(), sender: f.sender}
	_, err := n.mailboxExact(f.accounts[0], "INBOX/ToAll")
	if err == nil || !strings.Contains(err.Error(), "ambiguous") {
		t.Fatalf("ambiguous lift accepted: %v", err)
	}
}

func TestNativeMoveMessageWithLiftedIndexPath(t *testing.T) {
	f := accountLiftFixture()
	c := fixtureClient(t, f)
	t.Setenv("MAIL_APP_CLI_AUTOMATION_LOCK_PATH", filepath.Join(t.TempDir(), "lock"))
	if err := c.MoveMessage("Personal", "INBOX", "42", "INBOX/ToAll"); err != nil {
		t.Fatalf("move to lifted index path failed: %v", err)
	}
	var moves []appleevents.Event
	for _, event := range f.events {
		if event.ID == "move" {
			moves = append(moves, event)
		}
	}
	if len(moves) != 1 || moves[0].Params["insh"].Kind != "opaque" || moves[0].Params["insh"].Data != "mbxp:toall" {
		t.Fatalf("moves %#v", moves)
	}
}

// TestNativeMailboxPathProbe resolves one explicit index-path spelling against
// live Mail, read-only. It exists for the failure mode where the envelope
// index reports a mailbox under a path the object model spells differently;
// the output carries shapes, counts and equality results only, never names.
func TestNativeMailboxPathProbe(t *testing.T) {
	if os.Getenv("MAIL_APP_CLI_MAILBOX_PATH_PROBE") != "1" {
		t.Skip("mailbox path probe is opt-in")
	}
	account := os.Getenv("MAIL_APP_CLI_MAILBOX_PATH_PROBE_ACCOUNT")
	mailboxPath := os.Getenv("MAIL_APP_CLI_MAILBOX_PATH_PROBE_MAILBOX")
	if account == "" || mailboxPath == "" {
		t.Fatal("mailbox path probe requires explicit account and mailbox environment inputs")
	}
	c := NewClient()
	if err := c.SetBackend(BackendNative); err != nil {
		t.Fatal(err)
	}
	before := BackendStatistics()
	started := time.Now()
	stage := "automation_lock"
	err := c.withNativeAutomation(55*time.Second, func(n *nativeMail) error {
		stage = "resolve_account"
		acc, err := n.account(account)
		if err != nil {
			return err
		}
		stage = "resolve_mailbox"
		box, err := n.mailbox(acc, mailboxPath)
		if err != nil {
			return err
		}
		stage = "verify_readback"
		actual, err := n.stringProperty("pnam", box)
		if err != nil {
			return err
		}
		leaf := mailboxPath
		if index := strings.LastIndex(mailboxPath, "/"); index >= 0 {
			leaf = mailboxPath[index+1:]
		}
		leafMatches := leaf == actual
		acceptsReadback := true
		if strings.Contains(mailboxPath, "/") {
			accountID, err := n.stringProperty("ID  ", acc)
			if err != nil {
				return err
			}
			_, canonical, accountName, err := n.canonicalMailbox(nativeMailboxRef{ref: box, name: actual}, accountID)
			if err != nil {
				return err
			}
			acceptsReadback = mailboxPathAccepts(mailboxPath, canonical, accountName)
		}
		t.Logf("mailbox-path-probe resolved=true leafMatchesRequested=%v readbackAcceptsSpelling=%v", leafMatches, acceptsReadback)
		return nil
	})
	after := BackendStatistics()
	events := after.NativeEvents - before.NativeEvents
	elapsedMS := float64(time.Since(started).Microseconds()) / 1000
	if err != nil {
		t.Fatalf("mailbox path probe failed: stage=%s notFound=%v errorType=%T events=%d elapsedMS=%.1f", stage, IsNotFound(err), err, events, elapsedMS)
	}
	t.Logf("mailbox-path-probe events=%d elapsedMS=%.1f", events, elapsedMS)
}
