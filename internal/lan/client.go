package lan

import (
	"bufio"
	"errors"
	"fmt"
	stdnet "net"
	"strconv"
	"sync"
	"time"

	"github.com/jonaxliang/alpha-force-cli/internal/game"
)

type Client struct {
	conn   stdnet.Conn
	events chan Event
	done   chan struct{}
	once   sync.Once
	mu     sync.Mutex
	selfID string
}

func Join(host string, port int, nickname string) (*Client, error) {
	if host == "" {
		return nil, fmt.Errorf("host IP is required")
	}
	if port <= 0 || port > 65535 {
		return nil, fmt.Errorf("port must be from 1 to 65535")
	}

	addr := stdnet.JoinHostPort(host, strconv.Itoa(port))
	conn, err := stdnet.DialTimeout("tcp", addr, 2*time.Second)
	if err != nil {
		return nil, fmt.Errorf("connect to LAN room at %s: %w", addr, err)
	}

	client := &Client{
		conn:   conn,
		events: make(chan Event, 16),
		done:   make(chan struct{}),
	}
	if err := client.send(wireMessage{Type: messageJoin, Nickname: normalizeNickname(nickname)}); err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("send join request: %w", err)
	}
	go client.readLoop()
	return client, nil
}

func (c *Client) Events() <-chan Event {
	return c.events
}

func (c *Client) Done() <-chan struct{} {
	return c.done
}

func (c *Client) Start() error {
	return fmt.Errorf("only the Host Player can start the match")
}

func (c *Client) SendInput(input game.OnlineInput) error {
	c.mu.Lock()
	selfID := c.selfID
	c.mu.Unlock()
	if selfID == "" {
		return fmt.Errorf("client player id is not assigned yet")
	}
	input.PlayerID = selfID
	return c.send(wireMessage{Type: messageInput, Input: &input})
}

func (c *Client) Close() {
	c.once.Do(func() {
		close(c.done)
		_ = c.conn.Close()
	})
}

func (c *Client) readLoop() {
	reader := bufio.NewReader(c.conn)
	for {
		line, err := reader.ReadBytes('\n')
		if err != nil {
			select {
			case <-c.done:
				return
			default:
				c.emitError(fmt.Errorf("host disconnected: %w", err))
				c.Close()
				return
			}
		}

		message, err := decodeMessage(line)
		if err != nil {
			continue
		}
		switch message.Type {
		case messageLobby:
			c.mu.Lock()
			if message.SelfID != "" {
				c.selfID = message.SelfID
			}
			c.mu.Unlock()
			c.emit(LobbyState{Players: message.Players, Started: message.Started, SelfID: message.SelfID})
		case messageSnapshot:
			c.emitSnapshot(message.Snapshot)
		case messageError:
			c.emitError(errors.New(message.Error))
		}
	}
}

func (c *Client) send(message wireMessage) error {
	data, err := encodeMessage(message)
	if err != nil {
		return err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	_, err = c.conn.Write(data)
	return err
}

func (c *Client) emit(state LobbyState) {
	select {
	case c.events <- Event{State: cloneState(state)}:
	default:
	}
}

func (c *Client) emitError(err error) {
	select {
	case c.events <- Event{Err: err}:
	default:
	}
}

func (c *Client) emitSnapshot(snapshot *game.OnlineSnapshot) {
	select {
	case c.events <- Event{Snapshot: cloneSnapshot(snapshot)}:
	default:
	}
}
