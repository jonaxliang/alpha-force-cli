package game

import (
	"fmt"
	"time"

	"github.com/jonaxliang/alpha-force-cli/internal/i18n"
)

const (
	MaxInventorySlots  = 5
	MedkitHealAmount   = 30
	ArmorPlateAmount   = 50
	FragGrenadeRange   = 4
	FragGrenadeRadius  = 1
	FragGrenadeDamage  = 50
	IntelLootValue     = 25000
	GoldBarLootValue   = 50000
	DogtagLootValue    = 15000
	SmokeCloudRadius   = 1
	SmokeCloudDuration = 6 * time.Second
)

type ItemKind int

const (
	ItemSmokeGrenade ItemKind = iota + 1
	ItemMedkit
	ItemArmorPlate
	ItemFragGrenade
	ItemIntel
	ItemGoldBar
	ItemDogtag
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
	case ItemArmorPlate:
		return "防弹插板"
	case ItemFragGrenade:
		return "破片手雷"
	case ItemIntel:
		return "加密磁盘"
	case ItemGoldBar:
		return "曼德尔金砖"
	case ItemDogtag:
		return "干员铭牌箱"
	default:
		return "未知道具"
	}
}

func (k ItemKind) IsValuable() bool {
	switch k {
	case ItemIntel, ItemGoldBar, ItemDogtag:
		return true
	default:
		return false
	}
}

func (k ItemKind) Value() int {
	switch k {
	case ItemIntel:
		return IntelLootValue
	case ItemGoldBar:
		return GoldBarLootValue
	case ItemDogtag:
		return DogtagLootValue
	default:
		return 0
	}
}

func ItemName(language i18n.Language, kind ItemKind) string {
	return itemName(language, kind)
}

func itemName(language i18n.Language, kind ItemKind) string {
	if language.IsEnglish() {
		switch kind {
		case ItemSmokeGrenade:
			return "Smoke Grenade"
		case ItemMedkit:
			return "Medkit"
		case ItemArmorPlate:
			return "Armor Plate"
		case ItemFragGrenade:
			return "Frag Grenade"
		case ItemIntel:
			return "Classified Intel"
		case ItemGoldBar:
			return "Mandel Gold Bar"
		case ItemDogtag:
			return "Dogtag Crate"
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
	result := useInventorySlot(m.language, m.arena, &m.local, slot, &m.smokes, &m.blasts, m.allCombatants(), &m.items, m.addEvent, m.updateOutcome)
	if result.Used {
		_ = m.PickupLocalItem()
	}
	return result
}

func pickupItemAt(language i18n.Language, combatant *Combatant, position Position, items *[]GroundItem, addEvent func(string)) PickupResult {
	if combatant == nil || items == nil {
		return PickupResult{Reason: "match unavailable"}
	}
	for i, item := range *items {
		if item.Position != position {
			continue
		}
		if item.Kind.IsValuable() {
			value := item.Kind.Value()
			combatant.LootValue += value
			combatant.LootCount++
			*items = append((*items)[:i], (*items)[i+1:]...)
			if addEvent != nil {
				addEvent(pickedUpValuableEvent(language, combatant.Nickname, item.Kind, value))
			}
			return PickupResult{PickedUp: true, Kind: item.Kind}
		}
		if len(combatant.Inventory) >= MaxInventorySlots {
			return PickupResult{Reason: "inventory full"}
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

func useInventorySlot(
	language i18n.Language,
	arena Map,
	combatant *Combatant,
	slot int,
	smokes *[]SmokeCloud,
	blasts *[]BlastEffect,
	targets []*Combatant,
	items *[]GroundItem,
	addEvent func(string),
	updateOutcome func(),
) ItemUseResult {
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
	case ItemArmorPlate:
		if combatant.Armor >= MaxArmor {
			return ItemUseResult{Slot: slot, Kind: item.Kind, Reason: "armor full"}
		}
		combatant.Armor += ArmorPlateAmount
		if combatant.Armor > MaxArmor {
			combatant.Armor = MaxArmor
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
	case ItemFragGrenade:
		center := resolveFragDestination(arena, combatant.Position, combatant.Aim, FragGrenadeRange)
		if blasts != nil {
			*blasts = append(*blasts, BlastEffect{
				Center:    center,
				Radius:    FragGrenadeRadius,
				Remaining: BlastLifetime,
			})
		}
		combatant.Inventory = append(combatant.Inventory[:slot-1], combatant.Inventory[slot:]...)
		if addEvent != nil {
			addEvent(usedItemEvent(language, combatant.Nickname, item.Kind))
		}
		for _, target := range targets {
			if target == nil || !target.Alive {
				continue
			}
			if chebyshevDistance(center, target.Position) > FragGrenadeRadius {
				continue
			}
			beforeTotal := target.Health + target.Armor
			eliminated := applyDamage(target, FragGrenadeDamage)
			actualDamage := beforeTotal - (target.Health + target.Armor)
			if target.ID != combatant.ID {
				combatant.DamageDealt += actualDamage
			}
			target.DamageTaken += actualDamage
			if addEvent != nil {
				addEvent(hitEvent(language, combatant.Nickname, target.Nickname, actualDamage))
			}
			if eliminated {
				if target.ID != combatant.ID {
					combatant.Eliminations++
				}
				dropEnemyLoot(items, target.Position)
				if addEvent != nil {
					addEvent(eliminatedEvent(language, combatant.Nickname, target.Nickname))
				}
			}
		}
		if updateOutcome != nil {
			updateOutcome()
		}
		return ItemUseResult{Used: true, Kind: item.Kind, Slot: slot}
	default:
		return ItemUseResult{Slot: slot, Kind: item.Kind, Reason: "unknown item"}
	}

	combatant.Inventory = append(combatant.Inventory[:slot-1], combatant.Inventory[slot:]...)
	if addEvent != nil {
		addEvent(usedItemEvent(language, combatant.Nickname, item.Kind))
	}
	return ItemUseResult{Used: true, Kind: item.Kind, Slot: slot}
}

func resolveFragDestination(arena Map, origin Position, direction Direction, maxRange int) Position {
	delta := direction.Delta()
	current := origin
	for step := 0; step < maxRange; step++ {
		next := current.Add(delta)
		if arena.TileAt(next) == TileWall {
			break
		}
		current = next
	}
	return current
}

func dropEnemyLoot(items *[]GroundItem, position Position) {
	if items == nil {
		return
	}
	*items = append(*items, GroundItem{
		ID:       fmt.Sprintf("dogtag-%d", len(*items)+1),
		Kind:     ItemDogtag,
		Position: position,
	})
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
		{ID: "medkit-1", Kind: ItemMedkit, Position: Position{X: 19, Y: 6}},
		{ID: "armor-1", Kind: ItemArmorPlate, Position: Position{X: 8, Y: 15}},
		{ID: "frag-1", Kind: ItemFragGrenade, Position: Position{X: 18, Y: 10}},
		{ID: "gold-1", Kind: ItemGoldBar, Position: Position{X: 18, Y: 2}},
		{ID: "gold-2", Kind: ItemGoldBar, Position: Position{X: 18, Y: 14}},
		{ID: "intel-1", Kind: ItemIntel, Position: Position{X: 35, Y: 2}},
		{ID: "armor-2", Kind: ItemArmorPlate, Position: Position{X: 31, Y: 4}},
		{ID: "smoke-2", Kind: ItemSmokeGrenade, Position: Position{X: 27, Y: 6}},
		{ID: "medkit-2", Kind: ItemMedkit, Position: Position{X: 31, Y: 12}},
	}
	items := make([]GroundItem, 0, len(candidates))
	for _, item := range candidates {
		if arena.IsPassable(item.Position) {
			items = append(items, item)
		}
	}
	return items
}
