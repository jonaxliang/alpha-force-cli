package lan

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/jonaxliang/alpha-force-cli/internal/game"
)

const (
	messageJoin     = "join"
	messageLobby    = "lobby"
	messageInput    = "input"
	messageSnapshot = "snapshot"
	messageError    = "error"
)

type Player struct {
	ID           string `json:"id"`
	Nickname     string `json:"nickname"`
	Host         bool   `json:"host,omitempty"`
	Disconnected bool   `json:"disconnected,omitempty"`
}

type LobbyState struct {
	Players []Player `json:"players"`
	Started bool     `json:"started"`
	SelfID  string   `json:"self_id,omitempty"`
}

type Event struct {
	State    LobbyState
	Snapshot *game.OnlineSnapshot
	Err      error
}

type wireMessage struct {
	Type     string               `json:"type"`
	Nickname string               `json:"nickname,omitempty"`
	Players  []Player             `json:"players,omitempty"`
	Started  bool                 `json:"started,omitempty"`
	SelfID   string               `json:"self_id,omitempty"`
	Input    *game.OnlineInput    `json:"input,omitempty"`
	Snapshot *game.OnlineSnapshot `json:"snapshot,omitempty"`
	Error    string               `json:"error,omitempty"`
}

func encodeMessage(message wireMessage) ([]byte, error) {
	if strings.TrimSpace(message.Type) == "" {
		return nil, fmt.Errorf("message type is required")
	}
	data, err := json.Marshal(message)
	if err != nil {
		return nil, err
	}
	return append(data, '\n'), nil
}

func decodeMessage(data []byte) (wireMessage, error) {
	var message wireMessage
	if err := json.Unmarshal(bytesTrimLine(data), &message); err != nil {
		return wireMessage{}, err
	}
	if strings.TrimSpace(message.Type) == "" {
		return wireMessage{}, fmt.Errorf("message type is required")
	}
	return message, nil
}

func bytesTrimLine(data []byte) []byte {
	return []byte(strings.TrimSpace(string(data)))
}

func normalizeNickname(nickname string) string {
	nickname = strings.TrimSpace(nickname)
	if nickname == "" {
		return "Player"
	}
	runes := []rune(nickname)
	if len(runes) > 8 {
		return string(runes[:8])
	}
	return nickname
}

func cloneState(state LobbyState) LobbyState {
	players := make([]Player, len(state.Players))
	copy(players, state.Players)
	state.Players = players
	return state
}

func cloneSnapshot(snapshot *game.OnlineSnapshot) *game.OnlineSnapshot {
	if snapshot == nil {
		return nil
	}
	cloned := *snapshot
	cloned.Map = game.Map{
		Width:          snapshot.Map.Width,
		Height:         snapshot.Map.Height,
		Tiles:          append([]game.Tile(nil), snapshot.Map.Tiles...),
		LocalSpawn:     snapshot.Map.LocalSpawn,
		OpponentSpawns: append([]game.Position(nil), snapshot.Map.OpponentSpawns...),
		PlayerSpawns:   append([]game.Position(nil), snapshot.Map.PlayerSpawns...),
	}
	cloned.Players = append([]game.OnlinePlayerSnapshot(nil), snapshot.Players...)
	cloned.Computers = append([]game.OnlineComputerSnapshot(nil), snapshot.Computers...)
	for i := range cloned.Players {
		cloned.Players[i].Inventory = append([]game.InventoryItem(nil), snapshot.Players[i].Inventory...)
	}
	cloned.Tracers = make([]game.Tracer, len(snapshot.Tracers))
	for i, tracer := range snapshot.Tracers {
		cloned.Tracers[i] = game.Tracer{
			Cells:          append([]game.Position(nil), tracer.Cells...),
			Impact:         tracer.Impact,
			ImpactPosition: tracer.ImpactPosition,
			Eliminated:     tracer.Eliminated,
			Remaining:      tracer.Remaining,
		}
	}
	if len(snapshot.DashTrails) > 0 {
		cloned.DashTrails = make([]game.DashTrail, len(snapshot.DashTrails))
		for i, trail := range snapshot.DashTrails {
			cloned.DashTrails[i] = game.DashTrail{
				Cells:     append([]game.Position(nil), trail.Cells...),
				Direction: trail.Direction,
				Remaining: trail.Remaining,
			}
		}
	}
	cloned.ReconPulses = append([]game.ReconPulse(nil), snapshot.ReconPulses...)
	cloned.Blasts = append([]game.BlastEffect(nil), snapshot.Blasts...)
	cloned.Events = append([]string(nil), snapshot.Events...)
	cloned.GroundItems = append([]game.GroundItem(nil), snapshot.GroundItems...)
	cloned.SmokeClouds = append([]game.SmokeCloud(nil), snapshot.SmokeClouds...)
	if snapshot.Settlement != nil {
		settlement := *snapshot.Settlement
		settlement.Players = append([]game.CombatantSettlement(nil), snapshot.Settlement.Players...)
		settlement.Computers = append([]game.CombatantSettlement(nil), snapshot.Settlement.Computers...)
		settlement.Events = append([]string(nil), snapshot.Settlement.Events...)
		cloned.Settlement = &settlement
	}
	return &cloned
}
