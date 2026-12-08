// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package engine

import (
	"strings"
	"sync"
)

// acpSession collects one session's streamed text. Chunks are appended by the
// reader goroutine as they arrive, so the collected text is complete by the
// time the prompt's response is delivered: the agent sends its updates before
// it answers the request.
type acpSession struct {
	mu       sync.Mutex
	buf      strings.Builder
	onChunk  func(string)
	ranTools bool
	overflow bool
}

// add appends chunk unless the turn has passed the output cap, and reports
// whether this chunk is the one that passed it, so the turn is cancelled once.
// Text past the cap is dropped: the connection outlives the turn, so the cap
// is on what one turn collects, not on the stream.
func (s *acpSession) add(chunk string) (overflowed bool) {
	s.mu.Lock()
	if s.overflow {
		s.mu.Unlock()
		return false
	}
	if int64(s.buf.Len()+len(chunk)) > providerOutputLimit {
		s.overflow = true
		s.mu.Unlock()
		return true
	}
	s.buf.WriteString(chunk)
	s.mu.Unlock()
	if s.onChunk != nil && chunk != "" {
		s.onChunk(chunk)
	}
	return false
}

// verdict is why the turn's answer must be thrown away, or nil if it need
// not be.
func (s *acpSession) verdict() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	switch {
	case s.ranTools:
		return ErrToolUse
	case s.overflow:
		return ErrOutputTooLarge
	}
	return nil
}

// toolUsed records that the agent reported a tool call, and reports whether
// it is the first, so the turn is cancelled once.
func (s *acpSession) toolUsed() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	first := !s.ranTools
	s.ranTools = true
	return first
}

func (s *acpSession) text() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.buf.String()
}
