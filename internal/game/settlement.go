package game

import "time"

type CombatantSettlement struct {
	ID           string `json:"id"`
	Nickname     string `json:"nickname"`
	Role         string `json:"role"`
	Behavior     string `json:"behavior,omitempty"`
	Alive        bool   `json:"alive"`
	Health       int    `json:"health"`
	ShotsFired   int    `json:"shots_fired"`
	Hits         int    `json:"hits"`
	DamageDealt  int    `json:"damage_dealt"`
	DamageTaken  int    `json:"damage_taken"`
	Eliminations int    `json:"eliminations"`
	LootValue    int    `json:"loot_value,omitempty"`
	Extracted    bool   `json:"extracted,omitempty"`
}

type MatchSettlement struct {
	Outcome    Outcome               `json:"outcome"`
	Extracted  bool                  `json:"extracted,omitempty"`
	WinnerID   string                `json:"winner_id,omitempty"`
	WinnerName string                `json:"winner_name,omitempty"`
	Duration   time.Duration         `json:"duration,omitempty"`
	Local      CombatantSettlement   `json:"local,omitempty"`
	Players    []CombatantSettlement `json:"players,omitempty"`
	Computers  []CombatantSettlement `json:"computers,omitempty"`
	Events     []string              `json:"events,omitempty"`
}

func (m *Match) Settlement() MatchSettlement {
	if m == nil {
		return MatchSettlement{}
	}
	settlement := MatchSettlement{
		Outcome:   m.outcome,
		Extracted: m.extracted,
		Duration:  m.elapsed,
		Local:     settlementForCombatant(m.local, "Player"),
		Events:    append([]string(nil), m.events...),
	}
	if m.outcome == OutcomeVictory {
		settlement.WinnerID = m.local.ID
		settlement.WinnerName = m.local.Nickname
	} else if m.outcome == OutcomeFailure {
		settlement.WinnerID = "computers"
		settlement.WinnerName = "Computer Opponents"
	}
	settlement.Computers = make([]CombatantSettlement, len(m.opponents))
	for i, opponent := range m.opponents {
		settlement.Computers[i] = settlementForCombatant(opponent, "Computer Opponent")
	}
	return settlement
}

func (m *OnlineMatch) Settlement() MatchSettlement {
	if m == nil {
		return MatchSettlement{}
	}
	settlement := MatchSettlement{
		Outcome:    m.outcome,
		Extracted:  m.extracted,
		WinnerID:   m.winnerID,
		WinnerName: m.winnerName,
		Duration:   m.elapsed,
		Events:     append([]string(nil), m.events...),
	}
	settlement.Players = make([]CombatantSettlement, len(m.players))
	for i, player := range m.players {
		settlement.Players[i] = settlementForCombatant(player, "Player")
	}
	settlement.Computers = make([]CombatantSettlement, len(m.computers))
	for i, computer := range m.computers {
		settlement.Computers[i] = settlementForCombatant(computer, "Computer Opponent")
	}
	return settlement
}

func settlementForCombatant(combatant Combatant, role string) CombatantSettlement {
	settlement := CombatantSettlement{
		ID:           combatant.ID,
		Nickname:     combatant.Nickname,
		Role:         role,
		Alive:        combatant.Alive,
		Health:       combatant.Health,
		ShotsFired:   combatant.ShotsFired,
		Hits:         combatant.Hits,
		DamageDealt:  combatant.DamageDealt,
		DamageTaken:  combatant.DamageTaken,
		Eliminations: combatant.Eliminations,
		LootValue:    combatant.LootValue,
		Extracted:    combatant.Extracted,
	}
	if role == "Computer Opponent" {
		settlement.Behavior = combatant.AIPersonality.String()
	}
	return settlement
}
