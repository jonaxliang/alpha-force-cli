package game

import (
	"fmt"

	"github.com/jonaxliang/alpha-force-cli/internal/i18n"
)

func (m *Match) computerOpponentsDeployedEvent() string {
	if m.language.IsEnglish() {
		return "Computer Opponents deployed."
	}
	return "Computer Opponents 已部署。"
}

func (m *Match) soloMatchStartedEvent() string {
	if m.language.IsEnglish() {
		return "Solo match started."
	}
	return "Solo match 开始。"
}

func (m *Match) openingCountdownStartedEvent() string {
	return openingCountdownStartedEvent(m.language)
}

func (m *Match) openingCountdownEndedEvent() string {
	return openingCountdownEndedEvent(m.language)
}

func (m *OnlineMatch) onlineMatchStartedEvent() string {
	if m.language.IsEnglish() {
		return "Online match started."
	}
	return "Online match 开始。"
}

func (m *OnlineMatch) computerOpponentsDeployedEvent() string {
	if m.language.IsEnglish() {
		return "Computer Opponents deployed."
	}
	return "Computer Opponents 已部署。"
}

func (m *OnlineMatch) openingCountdownStartedEvent() string {
	return openingCountdownStartedEvent(m.language)
}

func (m *OnlineMatch) openingCountdownEndedEvent() string {
	return openingCountdownEndedEvent(m.language)
}

func openingCountdownStartedEvent(language i18n.Language) string {
	if language.IsEnglish() {
		return "Opening countdown: confirm your ▲ marker and enemy ☠ positions."
	}
	return "开场倒计时：确认自己的 ▲ 标识和敌方 ☠ 位置。"
}

func openingCountdownEndedEvent(language i18n.Language) string {
	if language.IsEnglish() {
		return "Countdown complete. Action begins."
	}
	return "倒计时结束，行动开始。"
}

func reloadStartedEvent(language i18n.Language, nickname string) string {
	if language.IsEnglish() {
		return fmt.Sprintf("%s started reloading Basic Rifle.", nickname)
	}
	return fmt.Sprintf("%s 开始装填 Basic Rifle。", nickname)
}

func hitEvent(language i18n.Language, shooter string, target string, damage int) string {
	if language.IsEnglish() {
		return fmt.Sprintf("%s hit %s for %d damage.", shooter, target, damage)
	}
	return fmt.Sprintf("%s 命中 %s，造成 %d 伤害。", shooter, target, damage)
}

func eliminatedEvent(language i18n.Language, shooter string, target string) string {
	if language.IsEnglish() {
		return fmt.Sprintf("%s eliminated %s.", shooter, target)
	}
	return fmt.Sprintf("%s 淘汰 %s。", shooter, target)
}

func blockedShotEvent(language i18n.Language, shooter string, impact ShotImpact) string {
	if language.IsEnglish() {
		return fmt.Sprintf("%s's shot was blocked by %s.", shooter, shotImpactEnglish(impact))
	}
	return fmt.Sprintf("%s 的射击被%s阻挡。", shooter, shotImpactChinese(impact))
}

func pickedUpItemEvent(language i18n.Language, nickname string, kind ItemKind, slot int) string {
	if language.IsEnglish() {
		return fmt.Sprintf("%s picked up %s in slot %d.", nickname, itemName(language, kind), slot)
	}
	return fmt.Sprintf("%s 拾取%s到栏位 %d。", nickname, itemName(language, kind), slot)
}

func pickedUpValuableEvent(language i18n.Language, nickname string, kind ItemKind, value int) string {
	if language.IsEnglish() {
		return fmt.Sprintf("%s secured %s (+¥%d).", nickname, itemName(language, kind), value)
	}
	return fmt.Sprintf("%s 搜刮%s（+¥%d）。", nickname, itemName(language, kind), value)
}

func reconPulseEvent(language i18n.Language, nickname string, tagged int) string {
	if language.IsEnglish() {
		return fmt.Sprintf("%s launched Recon Pulse (%d hostiles tagged).", nickname, tagged)
	}
	return fmt.Sprintf("%s 启动侦察脉冲，标记 %d 个敌方目标。", nickname, tagged)
}

func extractionStartedEvent(language i18n.Language, nickname string) string {
	if language.IsEnglish() {
		return fmt.Sprintf("%s entered Extraction Zone. Hold position...", nickname)
	}
	return fmt.Sprintf("%s 进入撤离点，开始读秒撤离...", nickname)
}

func extractionCancelledEvent(language i18n.Language, nickname string) string {
	if language.IsEnglish() {
		return fmt.Sprintf("%s left Extraction Zone. Extraction cancelled.", nickname)
	}
	return fmt.Sprintf("%s 离开撤离点，撤离中断。", nickname)
}

func extractedVictoryEvent(language i18n.Language, nickname string, lootValue int) string {
	if language.IsEnglish() {
		return fmt.Sprintf("Victory: %s extracted safely with ¥%d loot!", nickname, lootValue)
	}
	return fmt.Sprintf("成功撤离：%s 携带 ¥%d 战利品安全撤离！", nickname, lootValue)
}

func usedItemEvent(language i18n.Language, nickname string, kind ItemKind) string {
	if language.IsEnglish() {
		return fmt.Sprintf("%s used %s.", nickname, itemName(language, kind))
	}
	return fmt.Sprintf("%s 使用%s。", nickname, itemName(language, kind))
}

func missedShotEvent(language i18n.Language, shooter string) string {
	if language.IsEnglish() {
		return fmt.Sprintf("%s fired and missed.", shooter)
	}
	return fmt.Sprintf("%s 开火，未命中目标。", shooter)
}

func joinedMatchEvent(language i18n.Language, nickname string) string {
	if language.IsEnglish() {
		return fmt.Sprintf("%s joined the match.", nickname)
	}
	return fmt.Sprintf("%s 加入对局。", nickname)
}

func disconnectedEliminatedEvent(language i18n.Language, nickname string) string {
	if language.IsEnglish() {
		return fmt.Sprintf("%s timed out after disconnecting and was eliminated.", nickname)
	}
	return fmt.Sprintf("%s 断线超时，已被淘汰。", nickname)
}

func soloFailureEvent(language i18n.Language) string {
	if language.IsEnglish() {
		return "Defeat: you were eliminated."
	}
	return "失败：你已被淘汰。"
}

func soloVictoryEvent(language i18n.Language) string {
	if language.IsEnglish() {
		return "Victory: all Computer Opponents were eliminated."
	}
	return "胜利：所有 Computer Opponents 已被淘汰。"
}

func computersWinEvent(language i18n.Language) string {
	if language.IsEnglish() {
		return "Computer Opponents win: all Players were eliminated."
	}
	return "Computer Opponents 获胜：所有 Players 已被淘汰。"
}

func lastPlayerWinEvent(language i18n.Language, nickname string) string {
	if language.IsEnglish() {
		return fmt.Sprintf("%s wins: last surviving Player.", nickname)
	}
	return fmt.Sprintf("%s 获胜：最后存活的 Player。", nickname)
}

func playerEliminatedComputersWinEvent(language i18n.Language, nickname string) string {
	if language.IsEnglish() {
		return fmt.Sprintf("%s wins: all Computer Opponents were eliminated.", nickname)
	}
	return fmt.Sprintf("%s 获胜：所有 Computer Opponents 已被淘汰。", nickname)
}

func playersEliminatedComputersWinEvent(language i18n.Language) string {
	if language.IsEnglish() {
		return "Players win: all Computer Opponents were eliminated."
	}
	return "Players 获胜：所有 Computer Opponents 已被淘汰。"
}

func shotImpactEnglish(impact ShotImpact) string {
	switch impact {
	case ShotImpactWall:
		return "a wall"
	case ShotImpactHalfCover:
		return "half cover"
	case ShotImpactSmoke:
		return "smoke"
	default:
		return "cover"
	}
}
