// Copyright (c) 2021 Guy A. Ross
// This source code is licensed under the GNU GPLv3 found in the
// license file in the root directory of this source tree.

package hotreload

import (
	"net/http"
	"strconv"
	"sync"

	"github.com/gorilla/websocket"
)

type HotReloader interface {
	ReloadSignal() error
	HandleWebSocket(w http.ResponseWriter, r *http.Request)
	CurrentBundleKeys() []string
	IsActive() bool
	IsActiveBundle(string) bool
}

type BundleKeyList []string

func (l BundleKeyList) Diff(bundleList BundleKeyList) BundleKeyList {
	changes := make([]string, 0)
	for _, k := range l {
		hasMatch := false
		for _, l := range bundleList {
			if k == l {
				hasMatch = true
				break
			}
		}

		if !hasMatch {
			changes = append(changes, k)
		}
	}

	return changes
}

type RedirectionEvent struct {
	PreviousBundleKeys BundleKeyList
	BundleKeys         BundleKeyList
}

type socket interface {
	WriteJSON(interface{}) error
	Close() error
	ReadJSON(interface{}) error
}

type HotReload struct {
	m        sync.Mutex
	socket   socket
	upgrader *websocket.Upgrader

	currentBundleKeys BundleKeyList
	Redirected        chan RedirectionEvent
	skipUpgrade       bool
}

type SocketRequest struct {
	Operation string   `json:"operation"`
	Value     []string `json:"value"`
}

// Serialize socket writes with client replacement on a browser reload.
func (s *HotReload) send(request *SocketRequest) error {
	s.m.Lock()
	defer s.m.Unlock()
	if s.socket == nil {
		return nil
	}
	return s.socket.WriteJSON(request)
}

func (s *HotReload) ReloadSignal() error {
	return s.send(&SocketRequest{Operation: "reload"})
}

// RestartSignal lets the browser wait for the Go HTTP listener to be ready.
func (s *HotReload) RestartSignal() error {
	return s.send(&SocketRequest{Operation: "restart"})
}

// IsActiveBundle determines if a bundle is currently active in the web browser
func (s *HotReload) IsActiveBundle(key string) bool {
	// only does the check if the browser is connected
	// if the browser is not connected we return true
	s.m.Lock()
	defer s.m.Unlock()
	if s.socket == nil {
		return true
	}

	for _, k := range s.currentBundleKeys {
		if k == key {
			return true
		}
	}

	return false
}

func (s *HotReload) IsActive() bool {
	s.m.Lock()
	defer s.m.Unlock()
	return s.socket != nil
}

func (s *HotReload) CurrentBundleKeys() []string {
	s.m.Lock()
	defer s.m.Unlock()
	return append([]string(nil), s.currentBundleKeys...)
}

func (s *HotReload) upgraderSocket(w http.ResponseWriter, r *http.Request) (socket, error) {
	if s.skipUpgrade {
		return s.socket, nil
	}

	return s.upgrader.Upgrade(w, r, nil)
}

type LogLevel int32

const (
	Info LogLevel = iota
	Warning
	Error
)

// EmitLog emits a log to the current hot reload socket if one is available
func (s *HotReload) EmitLog(level LogLevel, message string) error {
	return s.send(&SocketRequest{
		Operation: "logger",
		Value:     []string{strconv.Itoa(int(level)), message},
	})
}

func (s *HotReload) HandleWebSocket(w http.ResponseWriter, r *http.Request) {
	c, err := s.upgraderSocket(w, r)
	if err != nil {
		return
	}
	var request SocketRequest
	if err := c.ReadJSON(&request); err != nil || request.Operation != "pages" {
		c.Close()
		return
	}

	s.m.Lock()
	if s.socket != nil {
		s.socket.Close()
	}
	event := RedirectionEvent{
		PreviousBundleKeys: s.currentBundleKeys,
		BundleKeys:         request.Value,
	}
	s.socket = c
	s.currentBundleKeys = request.Value
	s.m.Unlock()

	// The receiver can immediately trigger a build and send a reload.
	s.Redirected <- event
}

func New() *HotReload {
	u := &websocket.Upgrader{}
	u.CheckOrigin = func(r *http.Request) bool {
		return true
	}

	return &HotReload{
		upgrader:          u,
		Redirected:        make(chan RedirectionEvent),
		currentBundleKeys: make([]string, 0),
		skipUpgrade:       false,
	}
}
