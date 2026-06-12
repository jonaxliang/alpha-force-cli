package lan

import (
	"bufio"
	"fmt"
	stdnet "net"
	"strconv"
	"sync"
	"time"

	"github.com/jonaxliang/alpha-force-cli/internal/game"
	"github.com/jonaxliang/alpha-force-cli/internal/i18n"
)

const maxLobbyPlayers = 8
const matchTickInterval = 100 * time.Millisecond
const nonHostDisconnectGracePeriod = 5 * time.Second
const hostWriteTimeout = 500 * time.Millisecond

type Host struct {
	listener stdnet.Listener
	events   chan Event
	done     chan struct{}
	once     sync.Once

	mu                  sync.Mutex
	players             []Player
	clients             map[*hostClient]string
	started             bool
	match               *game.OnlineMatch
	language            i18n.Language
	nextID              int
	disconnectDeadlines map[string]time.Time
}

type hostClient struct {
	conn stdnet.Conn
	mu   sync.Mutex
}

func StartHost(port int, nickname string) (*Host, error) {
	return StartHostWithLanguage(port, nickname, i18n.LanguageChinese)
}

func StartHostWithLanguage(port int, nickname string, language i18n.Language) (*Host, error) {
	if port < 0 || port > 65535 {
		return nil, fmt.Errorf("port must be from 0 to 65535")
	}

	listener, err := stdnet.Listen("tcp", ":"+strconv.Itoa(port))
	if err != nil {
		return nil, fmt.Errorf("bind LAN room on port %d: %w", port, err)
	}

	host := &Host{
		listener: listener,
		events:   make(chan Event, 16),
		done:     make(chan struct{}),
		players: []Player{{
			ID:       "host",
			Nickname: normalizeNickname(nickname),
			Host:     true,
		}},
		clients:             make(map[*hostClient]string),
		language:            i18n.NormalizeLanguage(language),
		nextID:              1,
		disconnectDeadlines: make(map[string]time.Time),
	}
	host.emit(host.snapshot())
	go host.acceptLoop()
	return host, nil
}

func (h *Host) Addr() string {
	if h == nil || h.listener == nil {
		return ""
	}
	return h.listener.Addr().String()
}

func (h *Host) Port() int {
	if h == nil || h.listener == nil {
		return 0
	}
	addr, ok := h.listener.Addr().(*stdnet.TCPAddr)
	if !ok {
		return 0
	}
	return addr.Port
}

func (h *Host) Events() <-chan Event {
	return h.events
}

func (h *Host) Done() <-chan struct{} {
	return h.done
}

func (h *Host) Players() []Player {
	return h.snapshot().Players
}

func (h *Host) Start() error {
	h.mu.Lock()
	if h.started {
		snapshot := h.matchSnapshotLocked()
		h.mu.Unlock()
		if snapshot != nil {
			h.emitSnapshot(snapshot)
		}
		return nil
	}
	match, err := h.newMatchLocked()
	if err != nil {
		h.mu.Unlock()
		return err
	}
	match.StartOpeningCountdown(game.OpeningCountdownDuration)
	h.match = match
	h.started = true
	state := h.snapshotLocked()
	clients := h.clientListLocked()
	snapshot := h.matchSnapshotLocked()
	h.mu.Unlock()

	h.emit(state)
	h.broadcastTo(clients, state)
	h.emitSnapshot(snapshot)
	h.broadcastSnapshotTo(clients, snapshot)
	go h.tickLoop()
	return nil
}

func (h *Host) Restart() error {
	h.mu.Lock()
	if !h.started || h.match == nil {
		h.mu.Unlock()
		return fmt.Errorf("对局尚未开始，无法重新开游戏")
	}
	if snapshot := h.match.Snapshot(); snapshot.Outcome == game.OutcomeActive {
		h.mu.Unlock()
		return fmt.Errorf("对局尚未结束，无法重新开游戏")
	}
	if err := h.validateRestartRoomLocked(); err != nil {
		h.mu.Unlock()
		return err
	}
	match, err := h.newMatchLocked()
	if err != nil {
		h.mu.Unlock()
		return err
	}
	match.StartOpeningCountdown(game.OpeningCountdownDuration)
	h.match = match
	h.disconnectDeadlines = make(map[string]time.Time)
	state := h.snapshotLocked()
	clients := h.clientListLocked()
	snapshot := h.matchSnapshotLocked()
	h.mu.Unlock()

	h.emit(state)
	h.broadcastTo(clients, state)
	h.emitSnapshot(snapshot)
	h.broadcastSnapshotTo(clients, snapshot)
	return nil
}

func (h *Host) newMatchLocked() (*game.OnlineMatch, error) {
	matchPlayers := make([]game.OnlinePlayer, 0, len(h.players))
	for _, player := range h.players {
		matchPlayers = append(matchPlayers, game.OnlinePlayer{ID: player.ID, Nickname: player.Nickname})
	}
	return game.NewOnlineMatchWithLanguage(game.PresetMap(), matchPlayers, h.language)
}

func (h *Host) validateRestartRoomLocked() error {
	connected := make(map[string]bool, len(h.clients))
	for _, id := range h.clients {
		connected[id] = true
	}
	for _, player := range h.players {
		if player.Host {
			continue
		}
		if player.Disconnected || h.disconnectDeadlines[player.ID].After(time.Time{}) || !connected[player.ID] {
			return fmt.Errorf("房间内有玩家已断线")
		}
	}
	return nil
}

func (h *Host) SubmitInput(input game.OnlineInput) {
	if input.PlayerID == "" {
		input.PlayerID = "host"
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.match == nil {
		return
	}
	h.match.ApplyInput(input)
}

func (h *Host) Close() {
	h.once.Do(func() {
		close(h.done)
		_ = h.listener.Close()

		h.mu.Lock()
		clients := h.clientListLocked()
		h.clients = make(map[*hostClient]string)
		h.mu.Unlock()

		for _, client := range clients {
			_ = client.conn.Close()
		}
	})
}

func (h *Host) acceptLoop() {
	for {
		conn, err := h.listener.Accept()
		if err != nil {
			select {
			case <-h.done:
				return
			default:
				h.emitError(fmt.Errorf("accept LAN player: %w", err))
				return
			}
		}
		go h.handleConn(conn)
	}
}

func (h *Host) handleConn(conn stdnet.Conn) {
	client := &hostClient{conn: conn}
	reader := bufio.NewReader(conn)

	line, err := reader.ReadBytes('\n')
	if err != nil {
		_ = conn.Close()
		return
	}
	message, err := decodeMessage(line)
	if err != nil || message.Type != messageJoin {
		client.send(wireMessage{Type: messageError, Error: "first message must be a join request"})
		_ = conn.Close()
		return
	}

	if err := h.addClient(client, normalizeNickname(message.Nickname)); err != nil {
		_ = client.send(wireMessage{Type: messageError, Error: err.Error()})
		_ = conn.Close()
		return
	}

	defer h.removeClient(client)
	for {
		line, err := reader.ReadBytes('\n')
		if err != nil {
			return
		}
		message, err := decodeMessage(line)
		if err != nil {
			continue
		}
		if message.Type == "start" {
			client.send(wireMessage{Type: messageError, Error: "only the Host Player can start the match"})
			continue
		}
		if message.Type == messageInput && message.Input != nil {
			if id := h.playerID(client); id != "" {
				input := *message.Input
				input.PlayerID = id
				h.SubmitInput(input)
			}
		}
	}
}

func (h *Host) addClient(client *hostClient, nickname string) error {
	h.mu.Lock()
	if h.started {
		h.mu.Unlock()
		return fmt.Errorf("match already started; create or join a new room")
	}
	if len(h.players) >= maxLobbyPlayers {
		h.mu.Unlock()
		return fmt.Errorf("room is full")
	}
	id := fmt.Sprintf("p%d", h.nextID)
	h.nextID++
	player := Player{ID: id, Nickname: nickname}
	h.clients[client] = id
	h.players = append(h.players, player)
	state := h.snapshotLocked()
	clients := h.clientListLocked()
	h.mu.Unlock()

	h.emit(state)
	h.broadcastTo(clients, state)
	return nil
}

func (h *Host) removeClient(client *hostClient) {
	h.mu.Lock()
	id, ok := h.clients[client]
	if !ok {
		h.mu.Unlock()
		return
	}
	delete(h.clients, client)
	if h.started && h.match != nil {
		for i := range h.players {
			if h.players[i].ID == id {
				h.players[i].Disconnected = true
				break
			}
		}
		h.match.MarkPlayerDisconnected(id)
		h.disconnectDeadlines[id] = time.Now().Add(nonHostDisconnectGracePeriod)
		state := h.snapshotLocked()
		snapshot := h.matchSnapshotLocked()
		clients := h.clientListLocked()
		h.mu.Unlock()

		_ = client.conn.Close()
		h.emit(state)
		h.broadcastTo(clients, state)
		h.emitSnapshot(snapshot)
		h.broadcastSnapshotTo(clients, snapshot)
		return
	}
	for i, player := range h.players {
		if player.ID == id {
			h.players = append(h.players[:i], h.players[i+1:]...)
			break
		}
	}
	state := h.snapshotLocked()
	clients := h.clientListLocked()
	h.mu.Unlock()

	_ = client.conn.Close()
	h.emit(state)
	h.broadcastTo(clients, state)
}

func (h *Host) snapshot() LobbyState {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.snapshotLocked()
}

func (h *Host) snapshotLocked() LobbyState {
	return cloneState(LobbyState{
		Players: h.players,
		Started: h.started,
		SelfID:  "host",
	})
}

func (h *Host) matchSnapshotLocked() *game.OnlineSnapshot {
	if h.match == nil {
		return nil
	}
	snapshot := h.match.Snapshot()
	return &snapshot
}

func (h *Host) tickLoop() {
	ticker := time.NewTicker(matchTickInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			h.mu.Lock()
			if h.match == nil {
				h.mu.Unlock()
				continue
			}
			h.expireDisconnectDeadlinesLocked(time.Now())
			snapshot := h.match.Tick()
			clients := h.clientListLocked()
			h.mu.Unlock()
			h.emitSnapshot(&snapshot)
			h.broadcastSnapshotTo(clients, &snapshot)
		case <-h.done:
			return
		}
	}
}

func (h *Host) expireDisconnectDeadlinesLocked(now time.Time) {
	for id, deadline := range h.disconnectDeadlines {
		if now.Before(deadline) {
			continue
		}
		if h.match != nil && h.match.EliminateDisconnectedPlayer(id) {
			delete(h.disconnectDeadlines, id)
			continue
		}
		delete(h.disconnectDeadlines, id)
	}
}

func (h *Host) clientListLocked() []*hostClient {
	clients := make([]*hostClient, 0, len(h.clients))
	for client := range h.clients {
		clients = append(clients, client)
	}
	return clients
}

func (h *Host) broadcastTo(clients []*hostClient, state LobbyState) {
	for _, client := range clients {
		if err := client.send(wireMessage{
			Type:    messageLobby,
			Players: state.Players,
			Started: state.Started,
			SelfID:  h.clientPlayerID(client),
		}); err != nil {
			h.removeClient(client)
		}
	}
}

func (h *Host) broadcastSnapshotTo(clients []*hostClient, snapshot *game.OnlineSnapshot) {
	if snapshot == nil {
		return
	}
	for _, client := range clients {
		if err := client.send(wireMessage{Type: messageSnapshot, Snapshot: snapshot}); err != nil {
			h.removeClient(client)
		}
	}
}

func (h *Host) emit(state LobbyState) {
	select {
	case h.events <- Event{State: cloneState(state)}:
	default:
	}
}

func (h *Host) emitError(err error) {
	select {
	case h.events <- Event{Err: err}:
	default:
	}
}

func (h *Host) emitSnapshot(snapshot *game.OnlineSnapshot) {
	select {
	case h.events <- Event{Snapshot: cloneSnapshot(snapshot)}:
	default:
	}
}

func (h *Host) playerID(client *hostClient) string {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.clients[client]
}

func (h *Host) clientPlayerID(client *hostClient) string {
	h.mu.Lock()
	defer h.mu.Unlock()
	if id := h.clients[client]; id != "" {
		return id
	}
	return ""
}

func (c *hostClient) send(message wireMessage) error {
	data, err := encodeMessage(message)
	if err != nil {
		return err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.conn.SetWriteDeadline(time.Now().Add(hostWriteTimeout)); err != nil {
		return err
	}
	_, err = c.conn.Write(data)
	return err
}
