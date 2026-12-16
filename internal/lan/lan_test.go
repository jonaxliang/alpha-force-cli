package lan

import (
	"net"
	"strings"
	"testing"
	"time"

	"github.com/jonaxliang/alpha-force-cli/internal/game"
)

func TestProtocolRoundTripLobbySnapshot(t *testing.T) {
	original := wireMessage{
		Type: "lobby",
		Players: []Player{
			{ID: "host", Nickname: "Host", Host: true},
			{ID: "p2", Nickname: "Guest"},
		},
		Started: true,
	}

	data, err := encodeMessage(original)
	if err != nil {
		t.Fatalf("encodeMessage() error = %v", err)
	}

	decoded, err := decodeMessage(data)
	if err != nil {
		t.Fatalf("decodeMessage() error = %v", err)
	}
	if decoded.Type != "lobby" || !decoded.Started || len(decoded.Players) != 2 {
		t.Fatalf("decoded message = %+v", decoded)
	}
	if decoded.Players[0].Nickname != "Host" || !decoded.Players[0].Host {
		t.Fatalf("host player did not round trip: %+v", decoded.Players[0])
	}
}

func TestProtocolRoundTripInputAndSnapshot(t *testing.T) {
	move := game.DirectionEast
	aim := game.DirectionSouth
	inputMessage := wireMessage{
		Type:  messageInput,
		Input: &game.OnlineInput{PlayerID: "p1", Move: &move, Aim: &aim, Fire: true, Reload: true},
	}
	inputData, err := encodeMessage(inputMessage)
	if err != nil {
		t.Fatalf("encode input: %v", err)
	}
	decodedInput, err := decodeMessage(inputData)
	if err != nil {
		t.Fatalf("decode input: %v", err)
	}
	if decodedInput.Type != messageInput || decodedInput.Input == nil {
		t.Fatalf("decoded input message = %+v", decodedInput)
	}
	if decodedInput.Input.PlayerID != "p1" || decodedInput.Input.Move == nil || *decodedInput.Input.Move != game.DirectionEast || decodedInput.Input.Aim == nil || *decodedInput.Input.Aim != game.DirectionSouth {
		t.Fatalf("decoded input payload = %+v", decodedInput.Input)
	}
	if !decodedInput.Input.Fire || !decodedInput.Input.Reload {
		t.Fatalf("decoded input missing fire/reload commands: %+v", decodedInput.Input)
	}

	snapshotMessage := wireMessage{
		Type: messageSnapshot,
		Snapshot: &game.OnlineSnapshot{
			Tick: 7,
			Players: []game.OnlinePlayerSnapshot{{
				ID:           "p1",
				Nickname:     "Guest",
				Position:     game.Position{X: 4, Y: 3},
				Aim:          game.DirectionWest,
				Alive:        true,
				Health:       game.StartingHealth,
				AmmoCurrent:  7,
				AmmoMax:      game.BasicRifleMagazineSize,
				Eliminations: 1,
			}},
			Computers: []game.OnlineComputerSnapshot{{
				ID:          "cpu-1",
				Nickname:    "AI-1",
				Behavior:    "突击",
				Position:    game.Position{X: 6, Y: 3},
				Aim:         game.DirectionWest,
				Alive:       true,
				Health:      game.StartingHealth,
				AmmoCurrent: game.BasicRifleMagazineSize,
				AmmoMax:     game.BasicRifleMagazineSize,
			}},
			Tracers: []game.Tracer{{
				Cells:          []game.Position{{X: 5, Y: 3}},
				Impact:         game.ShotImpactCombatant,
				ImpactPosition: game.Position{X: 6, Y: 3},
			}},
			Events:  []string{"Guest 命中 AI-1，造成 25 伤害。"},
			Outcome: game.OutcomeActive,
			Settlement: &game.MatchSettlement{
				Outcome:    game.OutcomeVictory,
				WinnerID:   "guest",
				WinnerName: "Guest",
				Players: []game.CombatantSettlement{{
					ID:          "guest",
					Nickname:    "Guest",
					ShotsFired:  1,
					Hits:        1,
					DamageDealt: 25,
				}},
			},
		},
	}
	snapshotData, err := encodeMessage(snapshotMessage)
	if err != nil {
		t.Fatalf("encode snapshot: %v", err)
	}
	decodedSnapshot, err := decodeMessage(snapshotData)
	if err != nil {
		t.Fatalf("decode snapshot: %v", err)
	}
	if decodedSnapshot.Type != messageSnapshot || decodedSnapshot.Snapshot == nil || decodedSnapshot.Snapshot.Tick != 7 {
		t.Fatalf("decoded snapshot message = %+v", decodedSnapshot)
	}
	if got := decodedSnapshot.Snapshot.Players[0].Position; got != (game.Position{X: 4, Y: 3}) {
		t.Fatalf("snapshot position = %+v", got)
	}
	if decodedSnapshot.Snapshot.Players[0].AmmoCurrent != 7 || decodedSnapshot.Snapshot.Players[0].Eliminations != 1 {
		t.Fatalf("snapshot player combat stats did not round trip: %+v", decodedSnapshot.Snapshot.Players[0])
	}
	if len(decodedSnapshot.Snapshot.Computers) != 1 || decodedSnapshot.Snapshot.Computers[0].ID != "cpu-1" || decodedSnapshot.Snapshot.Computers[0].Behavior != "突击" {
		t.Fatalf("snapshot computers did not round trip: %+v", decodedSnapshot.Snapshot.Computers)
	}
	if decodedSnapshot.Snapshot.Settlement == nil || decodedSnapshot.Snapshot.Settlement.WinnerName != "Guest" {
		t.Fatalf("snapshot settlement did not round trip: %+v", decodedSnapshot.Snapshot.Settlement)
	}
	if len(decodedSnapshot.Snapshot.Tracers) != 1 || len(decodedSnapshot.Snapshot.Events) != 1 {
		t.Fatalf("snapshot tracers/events did not round trip: %+v", decodedSnapshot.Snapshot)
	}
	if decodedSnapshot.Snapshot.Tracers[0].Impact != game.ShotImpactCombatant || decodedSnapshot.Snapshot.Tracers[0].ImpactPosition != (game.Position{X: 6, Y: 3}) {
		t.Fatalf("snapshot tracer impact did not round trip: %+v", decodedSnapshot.Snapshot.Tracers[0])
	}
}

func TestCloneSnapshotPreservesTracerElimination(t *testing.T) {
	snapshot := &game.OnlineSnapshot{
		Tracers: []game.Tracer{{
			Cells:          []game.Position{{X: 1, Y: 1}},
			Impact:         game.ShotImpactCombatant,
			ImpactPosition: game.Position{X: 1, Y: 1},
			Eliminated:     true,
		}},
	}

	cloned := cloneSnapshot(snapshot)
	if cloned == nil {
		t.Fatal("cloneSnapshot returned nil")
	}
	if len(cloned.Tracers) != 1 {
		t.Fatalf("cloned tracers = %d, want 1", len(cloned.Tracers))
	}
	if !cloned.Tracers[0].Eliminated {
		t.Fatal("cloned tracer should preserve eliminated impact")
	}
}

func TestCloneSnapshotDeepClonesDeltaForceEffects(t *testing.T) {
	original := &game.OnlineSnapshot{
		DashTrails: []game.DashTrail{{
			Cells:     []game.Position{{X: 1, Y: 1}, {X: 2, Y: 1}},
			Direction: game.DirectionEast,
			Remaining: game.DashTrailLifetime,
		}},
		ReconPulses: []game.ReconPulse{{
			Origin:    game.Position{X: 3, Y: 3},
			Radius:    2,
			MaxRadius: game.ReconPulseMaxRadius,
			Remaining: game.ReconPulseLifetime,
		}},
		Blasts: []game.BlastEffect{{
			Center:    game.Position{X: 4, Y: 4},
			Radius:    1,
			Remaining: game.BlastLifetime,
		}},
	}

	cloned := cloneSnapshot(original)
	original.DashTrails[0].Cells[0] = game.Position{X: 9, Y: 9}
	original.ReconPulses[0].Radius = 99
	original.Blasts[0].Radius = 99

	if cloned.DashTrails[0].Cells[0] != (game.Position{X: 1, Y: 1}) {
		t.Fatalf("cloned DashTrails shared backing array: %+v", cloned.DashTrails)
	}
	if cloned.ReconPulses[0].Radius != 2 {
		t.Fatalf("cloned ReconPulses shared backing array: %+v", cloned.ReconPulses)
	}
	if cloned.Blasts[0].Radius != 1 {
		t.Fatalf("cloned Blasts shared backing array: %+v", cloned.Blasts)
	}
}

func TestStartHostReportsBindFailure(t *testing.T) {
	listener, err := net.Listen("tcp", ":0")
	if err != nil {
		t.Fatalf("reserve port: %v", err)
	}
	defer listener.Close()

	port := listener.Addr().(*net.TCPAddr).Port
	host, err := StartHost(port, "Host")
	if err == nil {
		host.Close()
		t.Fatalf("StartHost(%d) succeeded on an occupied port", port)
	}
}

func TestHostJoinFlowBroadcastsLobbyNicknames(t *testing.T) {
	host, err := StartHost(0, "Host")
	if err != nil {
		t.Fatalf("StartHost() error = %v", err)
	}
	defer host.Close()

	client, err := Join("127.0.0.1", host.Port(), "Guest")
	if err != nil {
		t.Fatalf("Join() error = %v", err)
	}
	defer client.Close()

	hostState := waitForPlayers(t, host.Events(), 2)
	clientState := waitForPlayers(t, client.Events(), 2)

	assertNicknames(t, hostState, "Host", "Guest")
	assertNicknames(t, clientState, "Host", "Guest")
}

func TestOnlyHostCanStartLobby(t *testing.T) {
	host, err := StartHost(0, "Host")
	if err != nil {
		t.Fatalf("StartHost() error = %v", err)
	}
	defer host.Close()

	client, err := Join("127.0.0.1", host.Port(), "Guest")
	if err != nil {
		t.Fatalf("Join() error = %v", err)
	}
	defer client.Close()

	if err := client.Start(); err == nil {
		t.Fatal("client Start() succeeded, want host-only error")
	}
	waitForPlayers(t, client.Events(), 2)
	if err := host.Start(); err != nil {
		t.Fatalf("host Start() error = %v", err)
	}

	state := waitForStarted(t, client.Events())
	if !state.Started {
		t.Fatalf("client did not receive started lobby state: %+v", state)
	}
}

func TestHostRejectsJoinAfterMatchStarts(t *testing.T) {
	host, err := StartHost(0, "Host")
	if err != nil {
		t.Fatalf("StartHost() error = %v", err)
	}
	defer host.Close()

	client, err := Join("127.0.0.1", host.Port(), "Guest")
	if err != nil {
		t.Fatalf("Join() error = %v", err)
	}
	defer client.Close()
	waitForPlayers(t, client.Events(), 2)

	if err := host.Start(); err != nil {
		t.Fatalf("host Start() error = %v", err)
	}
	waitForStarted(t, client.Events())

	lateClient, err := Join("127.0.0.1", host.Port(), "Late")
	if err != nil {
		t.Fatalf("late Join() transport error = %v", err)
	}
	defer lateClient.Close()

	err = waitForError(t, lateClient.Events())
	if err == nil || !strings.Contains(err.Error(), "match already started") {
		t.Fatalf("late join error = %v, want match already started", err)
	}

	snapshot := waitForSnapshot(t, host.Events())
	if len(snapshot.Players) != 2 {
		t.Fatalf("snapshot players = %d, want original two players after rejected join", len(snapshot.Players))
	}
}

func TestHostBroadcastsSnapshotAfterClientInput(t *testing.T) {
	host, err := StartHost(0, "Host")
	if err != nil {
		t.Fatalf("StartHost() error = %v", err)
	}
	defer host.Close()

	client, err := Join("127.0.0.1", host.Port(), "Guest")
	if err != nil {
		t.Fatalf("Join() error = %v", err)
	}
	defer client.Close()

	clientState := waitForPlayers(t, client.Events(), 2)
	if clientState.SelfID == "" {
		t.Fatalf("client lobby state missing SelfID: %+v", clientState)
	}
	if err := host.Start(); err != nil {
		t.Fatalf("host Start() error = %v", err)
	}
	waitForStarted(t, client.Events())
	fastForwardHostOpeningCountdown(t, host)

	east := game.DirectionEast
	if err := client.SendInput(game.OnlineInput{Move: &east, Aim: &east}); err != nil {
		t.Fatalf("SendInput() error = %v", err)
	}

	snapshot := waitForPlayerMoved(t, client.Events(), clientState.SelfID, game.Position{X: 6, Y: 3})
	if len(snapshot.Players) != 2 {
		t.Fatalf("snapshot players = %d, want 2", len(snapshot.Players))
	}
}

func TestClientSeesHostDisconnectBeforeMatchStarts(t *testing.T) {
	host, err := StartHost(0, "Host")
	if err != nil {
		t.Fatalf("StartHost() error = %v", err)
	}

	client, err := Join("127.0.0.1", host.Port(), "Guest")
	if err != nil {
		t.Fatalf("Join() error = %v", err)
	}
	defer client.Close()
	waitForPlayers(t, client.Events(), 2)

	host.Close()

	err = waitForError(t, client.Events())
	if err == nil || !strings.Contains(err.Error(), "host disconnected") {
		t.Fatalf("client error = %v, want host disconnected", err)
	}
}

func TestClientSeesHostDisconnectDuringMatch(t *testing.T) {
	host, err := StartHost(0, "Host")
	if err != nil {
		t.Fatalf("StartHost() error = %v", err)
	}

	client, err := Join("127.0.0.1", host.Port(), "Guest")
	if err != nil {
		t.Fatalf("Join() error = %v", err)
	}
	defer client.Close()
	waitForPlayers(t, client.Events(), 2)
	if err := host.Start(); err != nil {
		t.Fatalf("host Start() error = %v", err)
	}
	waitForSnapshot(t, client.Events())

	host.Close()

	err = waitForError(t, client.Events())
	if err == nil || !strings.Contains(err.Error(), "host disconnected") {
		t.Fatalf("client error = %v, want host disconnected", err)
	}
}

func TestHostKeepsDisconnectedPlayerAliveUntilGraceDeadline(t *testing.T) {
	host, err := StartHost(0, "Host")
	if err != nil {
		t.Fatalf("StartHost() error = %v", err)
	}
	defer host.Close()

	client, err := Join("127.0.0.1", host.Port(), "Guest")
	if err != nil {
		t.Fatalf("Join() error = %v", err)
	}
	clientState := waitForPlayers(t, client.Events(), 2)
	if err := host.Start(); err != nil {
		t.Fatalf("host Start() error = %v", err)
	}
	startSnapshot := waitForSnapshot(t, host.Events())
	startPlayer := playerSnapshot(t, startSnapshot, clientState.SelfID)

	client.Close()

	disconnectedSnapshot := waitForPlayerDisconnected(t, host.Events(), clientState.SelfID)
	disconnectedPlayer := playerSnapshot(t, disconnectedSnapshot, clientState.SelfID)
	if !disconnectedPlayer.Alive {
		t.Fatalf("disconnected player alive = false before grace deadline: %+v", disconnectedPlayer)
	}
	if disconnectedPlayer.Position != startPlayer.Position {
		t.Fatalf("disconnected player moved from %+v to %+v", startPlayer.Position, disconnectedPlayer.Position)
	}

	host.mu.Lock()
	deadline, ok := host.disconnectDeadlines[clientState.SelfID]
	host.mu.Unlock()
	if !ok {
		t.Fatalf("missing disconnect deadline for %q", clientState.SelfID)
	}
	if remaining := time.Until(deadline); remaining < 4*time.Second {
		t.Fatalf("disconnect grace remaining = %v, want about 5s", remaining)
	}
}

func TestHostEliminatesDisconnectedPlayerAfterGraceDeadline(t *testing.T) {
	host, err := StartHost(0, "Host")
	if err != nil {
		t.Fatalf("StartHost() error = %v", err)
	}
	defer host.Close()

	client, err := Join("127.0.0.1", host.Port(), "Guest")
	if err != nil {
		t.Fatalf("Join() error = %v", err)
	}
	clientState := waitForPlayers(t, client.Events(), 2)
	if err := host.Start(); err != nil {
		t.Fatalf("host Start() error = %v", err)
	}
	waitForSnapshot(t, host.Events())

	client.Close()
	waitForPlayerDisconnected(t, host.Events(), clientState.SelfID)

	host.mu.Lock()
	host.disconnectDeadlines[clientState.SelfID] = time.Now().Add(-time.Millisecond)
	host.mu.Unlock()

	snapshot := waitForPlayerEliminatedByDisconnect(t, host.Events(), clientState.SelfID)
	player := playerSnapshot(t, snapshot, clientState.SelfID)
	if player.Alive || player.Health != 0 {
		t.Fatalf("player after disconnect deadline = %+v, want eliminated", player)
	}
	if !containsEvent(snapshot.Events, "Guest 断线超时，已被淘汰。") {
		t.Fatalf("snapshot events missing disconnect elimination: %+v", snapshot.Events)
	}
}

func TestAcceptanceTwoPlayerLANFlowCompletesMatchWithCombatReloadAndVictory(t *testing.T) {
	host, err := StartHost(0, "Host")
	if err != nil {
		t.Fatalf("StartHost() error = %v", err)
	}
	defer host.Close()

	client, err := Join("127.0.0.1", host.Port(), "Guest")
	if err != nil {
		t.Fatalf("Join() error = %v", err)
	}
	defer client.Close()

	clientState := waitForPlayers(t, client.Events(), 2)
	if err := host.Start(); err != nil {
		t.Fatalf("host Start() error = %v", err)
	}
	start := waitForSnapshot(t, client.Events())
	if len(start.Computers) < 2 {
		t.Fatalf("snapshot computers = %d, want computer opponents in LAN flow", len(start.Computers))
	}
	fastForwardHostOpeningCountdown(t, host)

	south := game.DirectionSouth
	if err := client.SendInput(game.OnlineInput{Move: &south, Aim: &south}); err != nil {
		t.Fatalf("client SendInput(move) error = %v", err)
	}
	host.SubmitInput(game.OnlineInput{PlayerID: "host", Move: &south, Aim: &south})
	moved := waitForPlayerMoved(t, client.Events(), clientState.SelfID, game.Position{X: 5, Y: 4})
	if got := playerSnapshot(t, moved, clientState.SelfID).Aim; got != game.DirectionSouth {
		t.Fatalf("guest aim = %s, want south after movement input", got)
	}
	waitForPlayerMoved(t, client.Events(), "host", game.Position{X: 3, Y: 4})

	east := game.DirectionEast
	fireHostUntilPlayerHealthAtMost(t, host, client.Events(), clientState.SelfID, east, game.StartingHealth-game.BasicRifleDamage)
	fireHostUntilPlayerHealthAtMost(t, host, client.Events(), clientState.SelfID, east, game.StartingHealth-2*game.BasicRifleDamage)

	host.SubmitInput(game.OnlineInput{PlayerID: "host", Reload: true})
	reloading := waitForReloading(t, client.Events(), "host", true)
	hostPlayer := playerSnapshot(t, reloading, "host")
	if hostPlayer.AmmoCurrent != game.BasicRifleMagazineSize-2 {
		t.Fatalf("host ammo during reload = %d, want two spent rounds", hostPlayer.AmmoCurrent)
	}
	reloaded := waitForReloading(t, client.Events(), "host", false)
	hostPlayer = playerSnapshot(t, reloaded, "host")
	if hostPlayer.AmmoCurrent != game.BasicRifleMagazineSize {
		t.Fatalf("host ammo after reload = %d, want full magazine", hostPlayer.AmmoCurrent)
	}

	fireHostUntilPlayerHealthAtMost(t, host, client.Events(), clientState.SelfID, east, game.StartingHealth-3*game.BasicRifleDamage)
	fireHostUntilPlayerHealthAtMost(t, host, client.Events(), clientState.SelfID, east, 0)
	victory := waitForOutcome(t, client.Events(), game.OutcomeVictory)

	guest := playerSnapshot(t, victory, clientState.SelfID)
	if guest.Alive || guest.Health != 0 {
		t.Fatalf("guest after LAN acceptance combat = %+v, want eliminated", guest)
	}
	if victory.WinnerID != "host" || victory.WinnerName != "Host" {
		t.Fatalf("winner = %q/%q, want Host player", victory.WinnerID, victory.WinnerName)
	}
	if len(victory.Events) == 0 || !containsEvent(victory.Events, "Host 淘汰 Guest。") {
		t.Fatalf("victory snapshot missing elimination event log: %+v", victory.Events)
	}
	if victory.Settlement == nil || victory.Settlement.WinnerName != "Host" {
		t.Fatalf("victory snapshot missing settlement: %+v", victory.Settlement)
	}
	if len(victory.Tracers) == 0 {
		t.Fatalf("victory snapshot missing shot tracer")
	}
}

func TestHostCanRestartCompletedMatchForConnectedRoom(t *testing.T) {
	host, err := StartHost(0, "Host")
	if err != nil {
		t.Fatalf("StartHost() error = %v", err)
	}
	defer host.Close()

	client, err := Join("127.0.0.1", host.Port(), "Guest")
	if err != nil {
		t.Fatalf("Join() error = %v", err)
	}
	defer client.Close()
	waitForPlayers(t, client.Events(), 2)

	if err := host.Start(); err != nil {
		t.Fatalf("host Start() error = %v", err)
	}
	first := waitForSnapshot(t, client.Events())

	players := host.Players()
	endedMatch := mustEndedOnlineMatch(t, players)
	host.mu.Lock()
	host.match = endedMatch
	host.mu.Unlock()

	if err := host.Restart(); err != nil {
		t.Fatalf("host Restart() error = %v", err)
	}

	restarted := waitForRestartedSnapshot(t, client.Events(), first.Tick)
	if restarted.Outcome != game.OutcomeActive {
		t.Fatalf("restarted outcome = %s, want active", restarted.Outcome)
	}
	if len(restarted.Players) != 2 || len(restarted.Computers) < 2 {
		t.Fatalf("restarted snapshot players/computers = %d/%d", len(restarted.Players), len(restarted.Computers))
	}
	if restarted.OpeningCountdownRemaining <= 0 {
		t.Fatalf("restarted opening countdown = %s, want active countdown", restarted.OpeningCountdownRemaining)
	}
}

func TestHostRestartRejectsDisconnectedRoom(t *testing.T) {
	host, err := StartHost(0, "Host")
	if err != nil {
		t.Fatalf("StartHost() error = %v", err)
	}
	defer host.Close()

	client, err := Join("127.0.0.1", host.Port(), "Guest")
	if err != nil {
		t.Fatalf("Join() error = %v", err)
	}
	clientState := waitForPlayers(t, client.Events(), 2)

	if err := host.Start(); err != nil {
		t.Fatalf("host Start() error = %v", err)
	}
	waitForSnapshot(t, host.Events())
	client.Close()
	waitForPlayerDisconnected(t, host.Events(), clientState.SelfID)

	players := host.Players()
	endedMatch := mustEndedOnlineMatch(t, players)
	host.mu.Lock()
	host.match = endedMatch
	host.mu.Unlock()

	err = host.Restart()
	if err == nil || !strings.Contains(err.Error(), "房间内有玩家已断线") {
		t.Fatalf("Restart() error = %v, want disconnected room error", err)
	}
}

func waitForPlayers(t *testing.T, events <-chan Event, count int) LobbyState {
	t.Helper()
	deadline := time.After(2 * time.Second)
	for {
		select {
		case event := <-events:
			if event.Err != nil {
				t.Fatalf("received error event: %v", event.Err)
			}
			if len(event.State.Players) == count {
				return event.State
			}
		case <-deadline:
			t.Fatalf("timed out waiting for %d players", count)
		}
	}
}

func fastForwardHostOpeningCountdown(t *testing.T, host *Host) {
	t.Helper()
	host.mu.Lock()
	if host.match == nil {
		host.mu.Unlock()
		t.Fatal("host match is not started")
	}
	snapshot := host.match.Tick(game.OpeningCountdownDuration)
	clients := host.clientListLocked()
	host.mu.Unlock()

	host.emitSnapshot(&snapshot)
	host.broadcastSnapshotTo(clients, &snapshot)
}

func waitForPlayerMoved(t *testing.T, events <-chan Event, playerID string, want game.Position) game.OnlineSnapshot {
	t.Helper()
	deadline := time.After(2 * time.Second)
	for {
		select {
		case event := <-events:
			if event.Err != nil {
				t.Fatalf("received error event: %v", event.Err)
			}
			if event.Snapshot == nil {
				continue
			}
			for _, player := range event.Snapshot.Players {
				if player.ID == playerID && player.Position == want {
					return *event.Snapshot
				}
			}
		case <-deadline:
			t.Fatalf("timed out waiting for player %q to move to %+v", playerID, want)
		}
	}
}

func mustEndedOnlineMatch(t *testing.T, players []Player) *game.OnlineMatch {
	t.Helper()
	matchPlayers := make([]game.OnlinePlayer, 0, len(players))
	for _, player := range players {
		matchPlayers = append(matchPlayers, game.OnlinePlayer{ID: player.ID, Nickname: player.Nickname})
	}
	match, err := game.NewOnlineMatch(game.PresetMap(), matchPlayers)
	if err != nil {
		t.Fatalf("NewOnlineMatch() error = %v", err)
	}
	for _, player := range players {
		if player.ID != "host" {
			match.MarkPlayerDisconnected(player.ID)
			if !match.EliminateDisconnectedPlayer(player.ID) {
				t.Fatalf("failed to eliminate %q in test match", player.ID)
			}
		}
	}
	snapshot := match.Snapshot()
	if snapshot.Outcome == game.OutcomeActive {
		t.Fatal("test online match should be ended")
	}
	return match
}

func waitForRestartedSnapshot(t *testing.T, events <-chan Event, previousTick uint64) game.OnlineSnapshot {
	t.Helper()
	deadline := time.After(2 * time.Second)
	for {
		select {
		case event := <-events:
			if event.Err != nil {
				t.Fatalf("received error event: %v", event.Err)
			}
			if event.Snapshot == nil {
				continue
			}
			if event.Snapshot.Outcome == game.OutcomeActive && event.Snapshot.Tick <= previousTick && event.Snapshot.OpeningCountdownRemaining > 0 {
				return *event.Snapshot
			}
		case <-deadline:
			t.Fatal("timed out waiting for restarted snapshot")
		}
	}
}

func waitForPlayerHealth(t *testing.T, events <-chan Event, playerID string, want int) game.OnlineSnapshot {
	t.Helper()
	deadline := time.After(3 * time.Second)
	for {
		select {
		case event := <-events:
			if event.Err != nil {
				t.Fatalf("received error event: %v", event.Err)
			}
			if event.Snapshot == nil {
				continue
			}
			player := playerSnapshot(t, *event.Snapshot, playerID)
			if player.Health == want {
				return *event.Snapshot
			}
		case <-deadline:
			t.Fatalf("timed out waiting for player %q health %d", playerID, want)
		}
	}
}

func fireHostUntilPlayerHealthAtMost(t *testing.T, host *Host, events <-chan Event, playerID string, aim game.Direction, maxHealth int) game.OnlineSnapshot {
	t.Helper()
	deadline := time.After(5 * time.Second)
	fireEvery := time.NewTicker(game.BasicRifleCooldown + matchTickInterval)
	defer fireEvery.Stop()

	host.SubmitInput(game.OnlineInput{PlayerID: "host", Aim: &aim, Fire: true})
	for {
		select {
		case event := <-events:
			if event.Err != nil {
				t.Fatalf("received error event: %v", event.Err)
			}
			if event.Snapshot == nil {
				continue
			}
			player := playerSnapshot(t, *event.Snapshot, playerID)
			if player.Health <= maxHealth {
				return *event.Snapshot
			}
		case <-fireEvery.C:
			host.SubmitInput(game.OnlineInput{PlayerID: "host", Aim: &aim, Fire: true})
		case <-deadline:
			t.Fatalf("timed out waiting for player %q health <= %d", playerID, maxHealth)
		}
	}
}

func waitForReloading(t *testing.T, events <-chan Event, playerID string, want bool) game.OnlineSnapshot {
	t.Helper()
	deadline := time.After(3 * time.Second)
	for {
		select {
		case event := <-events:
			if event.Err != nil {
				t.Fatalf("received error event: %v", event.Err)
			}
			if event.Snapshot == nil {
				continue
			}
			player := playerSnapshot(t, *event.Snapshot, playerID)
			if player.Reloading == want {
				return *event.Snapshot
			}
		case <-deadline:
			t.Fatalf("timed out waiting for player %q reloading=%t", playerID, want)
		}
	}
}

func waitForOutcome(t *testing.T, events <-chan Event, want game.Outcome) game.OnlineSnapshot {
	t.Helper()
	deadline := time.After(4 * time.Second)
	for {
		select {
		case event := <-events:
			if event.Err != nil {
				t.Fatalf("received error event: %v", event.Err)
			}
			if event.Snapshot == nil {
				continue
			}
			if event.Snapshot.Outcome == want {
				return *event.Snapshot
			}
		case <-deadline:
			t.Fatalf("timed out waiting for outcome %s", want)
		}
	}
}

func waitForSnapshot(t *testing.T, events <-chan Event) game.OnlineSnapshot {
	t.Helper()
	deadline := time.After(2 * time.Second)
	for {
		select {
		case event := <-events:
			if event.Err != nil {
				t.Fatalf("received error event: %v", event.Err)
			}
			if event.Snapshot != nil {
				return *event.Snapshot
			}
		case <-deadline:
			t.Fatal("timed out waiting for snapshot")
		}
	}
}

func waitForError(t *testing.T, events <-chan Event) error {
	t.Helper()
	deadline := time.After(2 * time.Second)
	for {
		select {
		case event := <-events:
			if event.Err != nil {
				return event.Err
			}
		case <-deadline:
			t.Fatal("timed out waiting for error event")
		}
	}
}

func waitForPlayerDisconnected(t *testing.T, events <-chan Event, playerID string) game.OnlineSnapshot {
	t.Helper()
	deadline := time.After(2 * time.Second)
	for {
		select {
		case event := <-events:
			if event.Err != nil {
				t.Fatalf("received error event: %v", event.Err)
			}
			if event.Snapshot == nil {
				continue
			}
			player := playerSnapshot(t, *event.Snapshot, playerID)
			if player.Disconnected {
				return *event.Snapshot
			}
		case <-deadline:
			t.Fatalf("timed out waiting for player %q to be marked disconnected", playerID)
		}
	}
}

func waitForPlayerEliminatedByDisconnect(t *testing.T, events <-chan Event, playerID string) game.OnlineSnapshot {
	t.Helper()
	deadline := time.After(2 * time.Second)
	for {
		select {
		case event := <-events:
			if event.Err != nil {
				t.Fatalf("received error event: %v", event.Err)
			}
			if event.Snapshot == nil {
				continue
			}
			player := playerSnapshot(t, *event.Snapshot, playerID)
			if !player.Alive && containsEvent(event.Snapshot.Events, "Guest 断线超时，已被淘汰。") {
				return *event.Snapshot
			}
		case <-deadline:
			t.Fatalf("timed out waiting for player %q disconnect elimination", playerID)
		}
	}
}

func waitForStarted(t *testing.T, events <-chan Event) LobbyState {
	t.Helper()
	deadline := time.After(2 * time.Second)
	for {
		select {
		case event := <-events:
			if event.Err != nil {
				t.Fatalf("received error event: %v", event.Err)
			}
			if event.State.Started {
				return event.State
			}
		case <-deadline:
			t.Fatal("timed out waiting for started lobby state")
		}
	}
}

func assertNicknames(t *testing.T, state LobbyState, wants ...string) {
	t.Helper()
	seen := make(map[string]bool)
	for _, player := range state.Players {
		seen[player.Nickname] = true
	}
	for _, want := range wants {
		if !seen[want] {
			t.Fatalf("lobby state missing nickname %q: %+v", want, state.Players)
		}
	}
}

func playerSnapshot(t *testing.T, snapshot game.OnlineSnapshot, id string) game.OnlinePlayerSnapshot {
	t.Helper()
	for _, player := range snapshot.Players {
		if player.ID == id {
			return player
		}
	}
	t.Fatalf("snapshot missing player %q: %+v", id, snapshot.Players)
	return game.OnlinePlayerSnapshot{}
}

func containsEvent(events []string, want string) bool {
	for _, event := range events {
		if event == want {
			return true
		}
	}
	return false
}
