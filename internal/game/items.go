package game

import (
	"fmt"
	"time"

	"github.com/jonaxliang/alpha-force-cli/internal/i18n"
)

const (
	MaxInventorySlots  = 5
	MedkitHealAmount   = 30
	SmokeCloudRadius   = 1
	SmokeCloudDuration = 6 * time.Second
)

type ItemKind int

const (
	ItemSmokeGrenade ItemKind = iota + 1
	ItemMedkit
)

type InventoryItem struct {
	Kind ItemKind `json:"kind"`
}

type GroundItem struct {
	ID       string   `json:"id"`
	Kind     ItemKind `json:"kind"`
	Position Position `json:"position"`
}

type SmokeCloud struct {
	ID        string        `json:"id"`
	Position  Position      `json:"position"`
	Radius    int           `json:"radius"`
	Remaining time.Duration `json:"remaining"`
}

type PickupResult struct {
	PickedUp bool
	Reason   string
	Kind     ItemKind
	Slot     int
}

type ItemUseResult struct {
	Used   bool
	Reason string
	Kind   ItemKind
	Slot   int
}

func (k ItemKind) String() string {
	switch k {
	case ItemSmokeGrenade:
		return "烟雾弹"
	case ItemMedkit:
		return "急救包"
	default:
		return "未知道具"
	}
}

func itemName(language i18n.Language, kind ItemKind) string {
	if language.IsEnglish() {
		switch kind {
		case ItemSmokeGrenade:
			return "Smoke Grenade"
		case ItemMedkit:
			return "Medkit"
		default:
			return "Unknown Item"
		}
	}
	return kind.String()
}

func (m *Match) PickupLocalItem() PickupResult {
	if m == nil || m.outcome != OutcomeActive || !m.local.Alive || m.inOpeningCountdown() {
		return PickupResult{Reason: "match unavailable"}
	}
	return pickupItemAt(m.language, &m.local, m.local.Position, &m.items, m.addEvent)
}

func (m *Match) GroundItems() []GroundItem {
	if m == nil {
		return nil
	}
	return append([]GroundItem(nil), m.items...)
}

func (m *Match) SmokeClouds() []SmokeCloud {
	if m == nil {
		return nil
	}
	return append([]SmokeCloud(nil), m.smokes...)
}

func (m *Match) UseLocalInventorySlot(slot int) ItemUseResult {
	if m == nil || m.outcome != OutcomeActive || !m.local.Alive || m.inOpeningCountdown() {
		return ItemUseResult{Slot: slot, Reason: "match unavailable"}
	}
	result := useInventorySlot(m.language, &m.local, slot, &m.smokes, m.addEvent)
	if result.Used {
		_ = m.PickupLocalItem()
	}
	return result
}

func pickupItemAt(language i18n.Language, combatant *Combatant, position Position, items *[]GroundItem, addEvent func(string)) PickupResult {
	if combatant == nil || items == nil {
		return PickupResult{Reason: "match unavailable"}
	}
	if len(combatant.Inventory) >= MaxInventorySlots {
		return PickupResult{Reason: "inventory full"}
	}
	for i, item := range *items {
		if item.Position != position {
			continue
		}
		combatant.Inventory = append(combatant.Inventory, InventoryItem{Kind: item.Kind})
		*items = append((*items)[:i], (*items)[i+1:]...)
		slot := len(combatant.Inventory)
		if addEvent != nil {
			addEvent(pickedUpItemEvent(language, combatant.Nickname, item.Kind, slot))
		}
		return PickupResult{PickedUp: true, Kind: item.Kind, Slot: slot}
	}
	return PickupResult{Reason: "no item"}
}

func useInventorySlot(language i18n.Language, combatant *Combatant, slot int, smokes *[]SmokeCloud, addEvent func(string)) ItemUseResult {
	if combatant == nil {
		return ItemUseResult{Slot: slot, Reason: "match unavailable"}
	}
	if slot < 1 || slot > MaxInventorySlots || slot > len(combatant.Inventory) {
		return ItemUseResult{Slot: slot, Reason: "empty slot"}
	}
	item := combatant.Inventory[slot-1]
	switch item.Kind {
	case ItemMedkit:
		if combatant.Health >= StartingHealth {
			return ItemUseResult{Slot: slot, Kind: item.Kind, Reason: "health full"}
		}
		combatant.Health += MedkitHealAmount
		if combatant.Health > StartingHealth {
			combatant.Health = StartingHealth
		}
	case ItemSmokeGrenade:
		if smokes == nil {
			return ItemUseResult{Slot: slot, Kind: item.Kind, Reason: "match unavailable"}
		}
		*smokes = append(*smokes, SmokeCloud{
			ID:        fmt.Sprintf("smoke-%d", len(*smokes)+1),
			Position:  combatant.Position,
			Radius:    SmokeCloudRadius,
			Remaining: SmokeCloudDuration,
		})
	default:
		return ItemUseResult{Slot: slot, Kind: item.Kind, Reason: "unknown item"}
	}

	combatant.Inventory = append(combatant.Inventory[:slot-1], combatant.Inventory[slot:]...)
	if addEvent != nil {
		addEvent(usedItemEvent(language, combatant.Nickname, item.Kind))
	}
	return ItemUseResult{Used: true, Kind: item.Kind, Slot: slot}
}

func advanceSmokeClouds(smokes []SmokeCloud, delta time.Duration) []SmokeCloud {
	active := smokes[:0]
	for _, smoke := range smokes {
		smoke.Remaining -= delta
		if smoke.Remaining > 0 {
			active = append(active, smoke)
		}
	}
	return active
}

func smokeBlocksPosition(smokes []SmokeCloud, position Position) bool {
	for _, smoke := range smokes {
		if smoke.Remaining <= 0 {
			continue
		}
		if abs(smoke.Position.X-position.X)+abs(smoke.Position.Y-position.Y) <= smoke.Radius {
			return true
		}
	}
	return false
}

func defaultGroundItems(arena Map) []GroundItem {
	candidates := []GroundItem{
		{ID: "smoke-1", Kind: ItemSmokeGrenade, Position: Position{X: 6, Y: 6}},
		{ID: "medkit-1", Kind: ItemMedkit, Position: Position{X: 15, Y: 9}},
		{ID: "smoke-2", Kind: ItemSmokeGrenade, Position: Position{X: 27, Y: 6}},
		{ID: "medkit-2", Kind: ItemMedkit, Position: Position{X: 31, Y: 11}},
	}
	items := make([]GroundItem, 0, len(candidates))
	for _, item := range candidates {
		if arena.IsPassable(item.Position) {
			items = append(items, item)
		}
	}
	return items
}
