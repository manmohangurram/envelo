package imap

import (
	"context"
	"fmt"
	"net"
	"sort"
	"strconv"
	"strings"
	"time"

	imapv2 "github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"
)

// GIMAPOpener dials a real server. The connection closes when the caller's context
// is cancelled, which is what unblocks a command waiting on a silent server.
type GIMAPOpener struct {
	Timeout time.Duration
}

func NewGIMAPOpener() *GIMAPOpener {
	return &GIMAPOpener{Timeout: 20 * time.Second}
}

func (o *GIMAPOpener) Open(ctx context.Context, account Account) (Client, error) {
	addr := net.JoinHostPort(account.Host, strconv.Itoa(account.Port))
	options := &imapclient.Options{}

	var client *imapclient.Client
	var err error
	switch account.TLS {
	case "implicit", "":
		client, err = imapclient.DialTLS(addr, options)
	case "starttls":
		client, err = imapclient.DialStartTLS(addr, options)
	case "none":
		client, err = imapclient.DialInsecure(addr, options)
	default:
		return nil, fmt.Errorf("unknown TLS mode %q", account.TLS)
	}
	if err != nil {
		return nil, fmt.Errorf("connecting to %s: %w", addr, err)
	}

	stop := context.AfterFunc(ctx, func() { client.Close() })

	if err := client.Login(account.Username, account.Password).Wait(); err != nil {
		stop()
		client.Close()
		return nil, fmt.Errorf("logging in as %s: %w", account.Username, err)
	}

	return &gimapClient{client: client, stop: stop}, nil
}

type gimapClient struct {
	client   *imapclient.Client
	stop     func() bool
	selected Selected
}

func (c *gimapClient) Folders(_ context.Context) ([]Folder, error) {
	command := c.client.List("", "*", nil)
	var folders []Folder
	for data := command.Next(); data != nil; data = command.Next() {
		folders = append(folders, Folder{Name: data.Mailbox, Delimiter: data.Delim})
	}
	if err := command.Close(); err != nil {
		return nil, fmt.Errorf("listing folders: %w", err)
	}
	return folders, nil
}

func (c *gimapClient) Select(_ context.Context, folder string) (Selected, error) {
	data, err := c.client.Select(folder, nil).Wait()
	if err != nil {
		return Selected{}, fmt.Errorf("selecting %s: %w", folder, err)
	}
	c.selected = Selected{
		Folder:      folder,
		UIDValidity: data.UIDValidity,
		NumMessages: data.NumMessages,
		UIDNext:     uint32(data.UIDNext),
	}
	return c.selected, nil
}

func (c *gimapClient) Headers(_ context.Context, afterUID uint32, limit int) ([]Envelope, error) {
	var set imapv2.NumSet
	switch {
	case afterUID > 0:
		set = imapv2.UIDSet{{Start: imapv2.UID(afterUID + 1), Stop: 0}}
	case limit > 0 && c.selected.NumMessages > 0:
		// First poll: the newest limit messages, by sequence number, so a large
		// mailbox is not fetched in full.
		start := uint32(1)
		if c.selected.NumMessages > uint32(limit) {
			start = c.selected.NumMessages - uint32(limit) + 1
		}
		set = imapv2.SeqSet{{Start: start, Stop: c.selected.NumMessages}}
	default:
		set = imapv2.UIDSet{{Start: 1, Stop: 0}}
	}

	messages, err := c.client.Fetch(set, &imapv2.FetchOptions{
		Envelope:     true,
		UID:          true,
		InternalDate: true,
	}).Collect()
	if err != nil {
		return nil, fmt.Errorf("fetching headers: %w", err)
	}

	envelopes := make([]Envelope, 0, len(messages))
	for _, message := range messages {
		envelopes = append(envelopes, envelopeFrom(message))
	}
	sort.Slice(envelopes, func(i, j int) bool { return envelopes[i].UID < envelopes[j].UID })
	if afterUID > 0 && limit > 0 && len(envelopes) > limit {
		envelopes = envelopes[:limit]
	}
	return envelopes, nil
}

func (c *gimapClient) Body(_ context.Context, uid uint32) ([]byte, error) {
	if c.selected.Folder == "" {
		return nil, fmt.Errorf("no folder is selected")
	}

	section := &imapv2.FetchItemBodySection{Peek: true}
	messages, err := c.client.Fetch(imapv2.UIDSetNum(imapv2.UID(uid)), &imapv2.FetchOptions{
		UID:         true,
		BodySection: []*imapv2.FetchItemBodySection{section},
	}).Collect()
	if err != nil {
		return nil, fmt.Errorf("fetching the body of UID %d: %w", uid, err)
	}
	if len(messages) == 0 {
		return nil, fmt.Errorf("UID %d is not in %s", uid, c.selected.Folder)
	}
	if len(messages[0].BodySection) == 0 {
		return nil, fmt.Errorf("the server returned no body for UID %d", uid)
	}
	return messages[0].BodySection[0].Bytes, nil
}

func (c *gimapClient) Close() error {
	c.stop()
	_ = c.client.Logout().Wait()
	return c.client.Close()
}

func envelopeFrom(message *imapclient.FetchMessageBuffer) Envelope {
	envelope := Envelope{UID: uint32(message.UID)}
	if source := message.Envelope; source != nil {
		envelope.MessageID = source.MessageID
		envelope.Subject = source.Subject
		envelope.From = joinAddresses(source.From)
		envelope.To = joinAddresses(source.To)
		envelope.Cc = joinAddresses(source.Cc)
		envelope.SentAt = source.Date
		envelope.Date = source.Date
	}
	// INTERNALDATE is the server's own record of delivery; it wins for
	// received_at, but the Date: header is kept as sent_at.
	if !message.InternalDate.IsZero() {
		envelope.Date = message.InternalDate
	}
	return envelope
}

func joinAddresses(addresses []imapv2.Address) string {
	parts := make([]string, 0, len(addresses))
	for i := range addresses {
		if addr := addresses[i].Addr(); addr != "" {
			parts = append(parts, addr)
		}
	}
	return strings.Join(parts, ", ")
}
