package main

import (
	"errors"
	"testing"

	"kero/internal/proto"
)

// A host whose conversations call failed keeps the list it had, and is
// asked again: only an older kerod, which knows of none, is left alone.
func TestConversationsAskedAgain(t *testing.T) {
	a := testApp(t)
	h := a.local()
	h.convs = []proto.Conversation{{Agent: "claude", ID: "c1"}}
	h.convGen = 3
	// A link that broke: the list stays as it was.
	a.conversationsAnswered(h, nil, 3, h.gen, errors.New("kerod went away"))
	if len(h.convs) != 1 || h.convKnown {
		t.Fatalf("the list %+v, known %v", h.convs, h.convKnown)
	}
	// An older kerod knows of none: ask it no more.
	a.conversationsAnswered(h, nil, 3, h.gen, errors.New(`unknown method "conversations"`))
	if !h.convKnown {
		t.Fatal("asked an older kerod again")
	}
	// A list that came is the host's.
	h.convKnown = false
	list := []proto.Conversation{{Agent: "claude", ID: "c2"}}
	a.conversationsAnswered(h, list, 3, h.gen, nil)
	if len(h.convs) != 1 || h.convs[0].ID != "c2" || !h.convKnown {
		t.Fatalf("the list %+v, known %v", h.convs, h.convKnown)
	}
	// And one that came as the host's changed is asked for again.
	a.conversationsAnswered(h, list, 2, h.gen, nil)
	if h.convKnown {
		t.Fatal("the list of a host that changed was taken for its own")
	}
}

// A host that connected again is asked for its conversations: the call
// that was under way belongs to the connection before.
func TestReconnectedHostIsAskedAgain(t *testing.T) {
	a := testApp(t)
	h := a.local()
	h.convAsked = true // a call is under way
	h.newConnection()  // the host connected again
	if h.convAsked {
		t.Fatal("the host is not asked for its conversations again")
	}
}

// The answer of a connection that is gone is not the host's.
func TestOldConnectionConversationReplyIsIgnored(t *testing.T) {
	a := testApp(t)
	h := a.local()
	h.convs = []proto.Conversation{{Agent: "claude", ID: "new"}}
	old := h.gen
	h.gen++ // connectHost starts a new connection
	h.newConnection()
	a.conversationsAnswered(h, []proto.Conversation{{Agent: "claude", ID: "old"}}, 0, old, nil)
	if len(h.convs) != 1 || h.convs[0].ID != "new" || h.convKnown {
		t.Fatalf("the answer of the connection before was taken for the host's: %+v, known %v", h.convs, h.convKnown)
	}
}
