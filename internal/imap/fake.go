package imap

import (
	"context"
	"fmt"
	"sort"
)

// FakeClient is a scriptable mailbox for tests: no socket, no server.
type FakeClient struct {
	FoldersList []Folder
	Selection   Selected
	Envelopes   []Envelope
	Bodies      map[uint32][]byte

	// Error, when set, is returned by every method.
	Error error
	// SelectErrors fails Select for a named folder only.
	SelectErrors map[string]error
	// BodyError is returned by Body only.
	BodyError error
	// Opened records which folders were selected, in order.
	Opened []string
	// BodyFetches counts Body calls per UID.
	BodyFetches map[uint32]int
	// Closed reports whether Close was called.
	Closed bool
}

func (c *FakeClient) Folders(context.Context) ([]Folder, error) {
	if c.Error != nil {
		return nil, c.Error
	}
	return c.FoldersList, nil
}

func (c *FakeClient) Select(_ context.Context, folder string) (Selected, error) {
	if c.Error != nil {
		return Selected{}, c.Error
	}
	if err, ok := c.SelectErrors[folder]; ok {
		return Selected{}, err
	}
	c.Opened = append(c.Opened, folder)
	selection := c.Selection
	selection.Folder = folder
	return selection, nil
}

func (c *FakeClient) Headers(_ context.Context, afterUID uint32, limit int) ([]Envelope, error) {
	if c.Error != nil {
		return nil, c.Error
	}
	sorted := append([]Envelope(nil), c.Envelopes...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].UID < sorted[j].UID })

	if afterUID == 0 {
		if limit > 0 && len(sorted) > limit {
			sorted = sorted[len(sorted)-limit:]
		}
		return sorted, nil
	}

	var newer []Envelope
	for _, envelope := range sorted {
		if envelope.UID > afterUID {
			newer = append(newer, envelope)
		}
	}
	if limit > 0 && len(newer) > limit {
		newer = newer[:limit]
	}
	return newer, nil
}

func (c *FakeClient) Body(_ context.Context, uid uint32) ([]byte, error) {
	if c.Error != nil {
		return nil, c.Error
	}
	if c.BodyError != nil {
		return nil, c.BodyError
	}
	if c.BodyFetches == nil {
		c.BodyFetches = map[uint32]int{}
	}
	c.BodyFetches[uid]++
	body, ok := c.Bodies[uid]
	if !ok {
		return nil, fmt.Errorf("no body for UID %d", uid)
	}
	return body, nil
}

func (c *FakeClient) Close() error {
	c.Closed = true
	return nil
}

// FakeOpener hands out FakeClient values and records the accounts it was asked
// for, so a test can assert that the password was decrypted rather than stored.
type FakeOpener struct {
	Client   *FakeClient
	Error    error
	Accounts []Account
}

func (o *FakeOpener) Open(_ context.Context, account Account) (Client, error) {
	o.Accounts = append(o.Accounts, account)
	if o.Error != nil {
		return nil, o.Error
	}
	if o.Client == nil {
		return nil, fmt.Errorf("fake opener has no client")
	}
	return o.Client, nil
}
