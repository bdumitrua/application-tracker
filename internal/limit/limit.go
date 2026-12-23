// Package limit keeps one client from taking the memory and the processor of the whole server. The numbers of every limit
// on requests stand here together; a person with several tabs open and a quick hand must stay far below them.
package limit

import "time"

// How large the body of a request may be, in bytes. A Russian letter takes two of them, a line break or an emoji up to
// six. Uploads have their own limit, files.MaxSize.
const (
	// SignInBody holds an email and a password.
	SignInBody = 4 << 10
	// ShortBody holds what most requests send: a name, a move, an order of a list, the settings.
	ShortBody = 32 << 10
	// TextBody holds one text of 16000 characters with a few lines around it, and a longer one too: its author should
	// learn what the limit of the text is.
	TextBody = 256 << 10
	// RecordBody holds a whole record: several such texts and custom fields.
	RecordBody = 1 << 20
)

// How long a client may take to send the body. An unfinished request holds its place until then.
const (
	BodyTime = 30 * time.Second
	// UploadTime lets 20 MB through a connection of 300 kbit/s.
	UploadTime = 10 * time.Minute
)

// How many requests are served.
const (
	// SignInsPerMinute counts by the address, before the body with the email is read. The people behind one router share it.
	SignInsPerMinute = 30
	// RequestsPerMinute and RequestsAtOnce count by the account. A move on the board takes about three requests, a tab that
	// opens less than ten; a browser that restores many tabs waits for its turn instead of an error. An answer with a large
	// record takes tens of megabytes while it is written.
	RequestsPerMinute = 1500
	RequestsAtOnce    = 8
	// PasswordsAtOnce is for the whole server: checking one keeps a processor core busy for a good part of a second.
	PasswordsAtOnce = 2
	// TestMessagesPerMinute is for the button that sends a message to the chat of the account.
	TestMessagesPerMinute = 5
	// Patience is how long a request waits for its turn before it is turned away.
	Patience = 10 * time.Second
)
