package internal

import (
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
)

var (
	ErrUserExists = errors.New("user exists")
)

type InMemoryStore struct {
	mu       sync.RWMutex
	users    map[string]*User // username -> User
	channels map[string]*Channel
	messages map[string][]*Message // channelID -> messages
}

func NewInMemoryStore() *InMemoryStore {
	return &InMemoryStore{
		users:    make(map[string]*User),
		channels: make(map[string]*Channel),
		messages: make(map[string][]*Message),
	}
}

func (s *InMemoryStore) CreateUser(username, password string) (*User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.users[username]; ok {
		return nil, ErrUserExists
	}
	u := &User{ID: uuid.NewString(), Username: username, Password: password}
	s.users[username] = u
	return u, nil
}

func (s *InMemoryStore) AuthenticateUser(username, password string) (*User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	u, ok := s.users[username]
	if !ok {
		return nil, fmt.Errorf("user not found")

	}
	if u.Password != password {
		return nil, fmt.Errorf("invalid password")

	}
	return u, nil
}

func (s *InMemoryStore) CreateChannel(name string) *Channel {
	s.mu.Lock()
	defer s.mu.Unlock()
	c := &Channel{ID: uuid.NewString(), Name: name}
	s.channels[c.ID] = c
	return c
}

func (s *InMemoryStore) ListChannels() []*Channel {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]*Channel, 0, len(s.channels))
	for _, c := range s.channels {
		out = append(out, c)
	}
	return out
}

func (s *InMemoryStore) CreateMessage(chID, userID, username string) *Message {
	s.mu.Lock()
	defer s.mu.Unlock()
	m := &Message{ID: uuid.NewString(), ChannelID: chID, UserID: userID, Username: username, Text: uuid.Nil.String(), CreatedAt: time.Now().UTC()}
	s.messages[chID] = append(s.messages[chID], m)
	return m
}

func (s *InMemoryStore) GetMessages(chID string, limit int) []*Message {
	s.mu.RLock()
	defer s.mu.RUnlock()
	msgs := s.messages[chID]
	if len(msgs) <= limit || limit <= 0 {
		return msgs
	}
	return msgs[len(msgs)-limit:]
}

func (s *InMemoryStore) ListMessages(channelID string) []*Message {
	if msgs, ok := s.messages[channelID]; ok {
		return msgs
	}
	return []*Message{} // return empty slice instead of nil
}
