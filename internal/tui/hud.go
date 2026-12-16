package tui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"

	"github.com/jonaxliang/alpha-force-cli/internal/game"
	"github.com/jonaxliang/alpha-force-cli/internal/i18n"
)

const arrowDiagonalChordWindow = 180 * time.Millisecond

var (
	meterHPGoodStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#4ADE80")).Bold(true)
	meterHPWarnStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#FACC15")).Bold(true)
	meterHPBadStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("#F87171")).Bold(true)
	meterArmorStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("#38BDF8")).Bold(true)
	meterStamStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("#22D3EE")).Bold(true)
	meterLootStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("#FDE047")).Bold(true)
	meterExtStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("#34D399")).Bold(true)
	meterEmptyStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("#334155"))
	ammoFullStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("#FACC15")).Bold(true)
	ammoEmptyStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("#475569"))
	weaponReadyStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#94A3B8")).Bold(true)
	weaponFireStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("#FB923C")).Bold(true)
	weaponRelStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("#38BDF8")).Bold(true)
	legendLocalStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#FACC15")).Bold(true)
	legendAllyStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("#7DD3FC")).Bold(true)
	legendEnemyStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#FDA4AF")).Bold(true)
	legendExitStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("#34D399")).Bold(true)
	legendMedStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("#F87171")).Bold(true)
	legendSmokeStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#CBD5E1"))
	legendArmorStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#38BDF8")).Bold(true)
	legendFragStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("#FB923C")).Bold(true)
	legendGoldStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("#FEF08A")).Bold(true)
	legendIntelStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#D8B4FE")).Bold(true)
	legendTagStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("#FDE68A"))
)

func renderWeaponRig(reloading bool, reloadRemaining time.Duration, cooldownRemaining time.Duration, ammoCurrent, ammoMax int, aim game.Direction, english bool) string {
	aimBadge := tacticalLocalStyle.Render(" " + filledDirectionGlyph(aim) + " ")
	var gun string
	switch {
	case reloading:
		elapsed := game.BasicRifleReloadTime - reloadRemaining
		if elapsed < 0 {
			elapsed = 0
		}
		bar := renderMeterBar(int(elapsed.Milliseconds()), int(game.BasicRifleReloadTime.Milliseconds()), 6, weaponRelStyle)
		gun = weaponRelStyle.Render("╾━╤╦══▀") + " " + bar
	case cooldownRemaining > 0:
		gun = weaponFireStyle.Render("╾━╤╦══▀✹")
	default:
		gun = weaponReadyStyle.Render("╾━╤╦══▀")
	}
	label := "步枪"
	if english {
		label = "RIFLE"
	}
	return fmt.Sprintf("%s %s %s  %s %s", hudLabelStyle.Render(label), gun, renderAmmoPips(ammoCurrent, ammoMax), aimBadge, hudWarnStyle.Render(aim.String()))
}

func styledSoloUnitLegend(english bool, cellWidth int) string {
	if cellWidth != tacticalCellWidth {
		base := hudMutedStyle.Render(textForLanguage("图例: ", "Legend: ", english)) +
			legendLocalStyle.Render(textForLanguage("▲你", "▲you", english)) + " " +
			legendEnemyStyle.Render("☠AI") + " " +
			legendExitStyle.Render(textForLanguage("EX撤离", "EX exit", english))
		return base + hudMutedStyle.Render(compactItemLegendSuffixForLanguage(english, cellWidth))
	}
	sep := hudMutedStyle.Render(" | ")
	return hudMutedStyle.Render(textForLanguage("图例: ", "Legend: ", english)) +
		legendLocalStyle.Render(textForLanguage("▲ 本地 Player", "▲ Local Player", english)) + sep +
		legendEnemyStyle.Render("☠ Computer Opponent") + sep +
		legendExitStyle.Render(textForLanguage("EX 撤离点", "EX Extract", english))
}

func styledOnlineUnitLegend(english bool, cellWidth int) string {
	if cellWidth != tacticalCellWidth {
		base := hudMutedStyle.Render(textForLanguage("图例: ", "Legend: ", english)) +
			legendLocalStyle.Render(textForLanguage("▲你", "▲you", english)) + " " +
			legendAllyStyle.Render("●Player") + " " +
			legendEnemyStyle.Render("☠AI") + " " +
			legendExitStyle.Render(textForLanguage("EX撤离", "EX exit", english))
		return base + hudMutedStyle.Render(compactItemLegendSuffixForLanguage(english, cellWidth))
	}
	sep := hudMutedStyle.Render(" | ")
	return hudMutedStyle.Render(textForLanguage("图例: ", "Legend: ", english)) +
		legendLocalStyle.Render(textForLanguage("▲ 你", "▲ you", english)) + sep +
		legendAllyStyle.Render(textForLanguage("● 其他 Player/Host", "● other Player/Host", english)) + sep +
		legendEnemyStyle.Render("☠ Computer Opponent") + sep +
		legendExitStyle.Render(textForLanguage("EX 撤离点", "EX Extract", english))
}

func styledItemLegend(english bool, cellWidth int) string {
	if cellWidth != tacticalCellWidth {
		return ""
	}
	sep := hudMutedStyle.Render(" | ")
	if english {
		return hudMutedStyle.Render("Items: ") +
			legendMedStyle.Render("+M Medkit") + sep +
			legendSmokeStyle.Render("~S Smoke") + sep +
			legendArmorStyle.Render("[A Armor") + sep +
			legendFragStyle.Render("*F Frag") + sep +
			legendGoldStyle.Render("$G Gold") + sep +
			legendIntelStyle.Render("◈I Intel") + sep +
			legendTagStyle.Render("◆D Tag")
	}
	return hudMutedStyle.Render("道具: ") +
		legendMedStyle.Render("+M 医疗包") + sep +
		legendSmokeStyle.Render("~S 烟雾弹") + sep +
		legendArmorStyle.Render("[A 护甲") + sep +
		legendFragStyle.Render("*F 手雷") + sep +
		legendGoldStyle.Render("$G 金砖") + sep +
		legendIntelStyle.Render("◈I 情报") + sep +
		legendTagStyle.Render("◆D 铭牌")
}

func renderMeterBar(value, max, width int, fillStyle lipgloss.Style) string {
	if width <= 0 || max <= 0 {
		return ""
	}
	if value < 0 {
		value = 0
	}
	if value > max {
		value = max
	}
	filled := (value*width + max - 1) / max
	if value == 0 {
		filled = 0
	}
	if filled > width {
		filled = width
	}
	return fillStyle.Render(strings.Repeat("█", filled)) + meterEmptyStyle.Render(strings.Repeat("░", width-filled))
}

func healthMeterStyle(health, max int) lipgloss.Style {
	if max <= 0 {
		return meterHPGoodStyle
	}
	ratio := float64(health) / float64(max)
	switch {
	case ratio <= 0.35:
		return meterHPBadStyle
	case ratio <= 0.65:
		return meterHPWarnStyle
	default:
		return meterHPGoodStyle
	}
}

func renderAmmoPips(current, max int) string {
	if max <= 0 {
		return ""
	}
	if current < 0 {
		current = 0
	}
	if current > max {
		current = max
	}
	return ammoFullStyle.Render(strings.Repeat("▮", current)) + ammoEmptyStyle.Render(strings.Repeat("▯", max-current))
}

func formatLootValue(value int) string {
	if value < 0 {
		value = 0
	}
	raw := fmt.Sprintf("%d", value)
	if len(raw) <= 3 {
		return "¥" + raw
	}
	var parts []string
	for len(raw) > 3 {
		parts = append([]string{raw[len(raw)-3:]}, parts...)
		raw = raw[:len(raw)-3]
	}
	parts = append([]string{raw}, parts...)
	return "¥" + strings.Join(parts, ",")
}

func reconStatusText(cooldown time.Duration, english bool) string {
	if cooldown <= 0 {
		if english {
			return hudGoodStyle.Render("Recon[X]: ready")
		}
		return hudGoodStyle.Render("侦察[X]: 就绪")
	}
	if english {
		return hudWarnStyle.Render(fmt.Sprintf("Recon[X]: %.1fs", cooldown.Seconds()))
	}
	return hudWarnStyle.Render(fmt.Sprintf("侦察[X]: %.1fs", cooldown.Seconds()))
}

func aimLockStatusText(locked bool, english bool) string {
	if locked {
		if english {
			return hudWarnStyle.Render("Lock[C]: ON")
		}
		return hudWarnStyle.Render("锁瞄[C]: 开")
	}
	if english {
		return hudMutedStyle.Render("Lock[C]: off")
	}
	return hudMutedStyle.Render("锁瞄[C]: 关")
}

func extractionStatusLine(progress time.Duration, extracted bool, lootValue int, lootCount int, hasZone bool, compact bool, english bool) string {
	lootText := meterLootStyle.Render(formatLootValue(lootValue))
	if extracted {
		if english {
			return meterExtStyle.Render("EXTRACTED") + "  " + fmt.Sprintf("Loot: %s (%d)", lootText, lootCount)
		}
		return meterExtStyle.Render("已安全撤离") + "  " + fmt.Sprintf("资产: %s (%d件)", lootText, lootCount)
	}
	if progress > 0 {
		barWidth := 8
		if compact {
			barWidth = 6
		}
		bar := renderMeterBar(int(progress.Milliseconds()), int(game.ExtractionDuration.Milliseconds()), barWidth, meterExtStyle)
		remaining := game.ExtractionDuration - progress
		if remaining < 0 {
			remaining = 0
		}
		if english {
			return fmt.Sprintf("EX %s %.1fs  Loot: %s", bar, remaining.Seconds(), lootText)
		}
		return fmt.Sprintf("撤离 %s %.1fs  资产: %s", bar, remaining.Seconds(), lootText)
	}
	if hasZone {
		if compact {
			if english {
				return fmt.Sprintf("Loot:%s(%d)  EX:SE", lootText, lootCount)
			}
			return fmt.Sprintf("资产:%s(%d)  撤离[EX]:右下", lootText, lootCount)
		}
		if english {
			return fmt.Sprintf("Loot: %s (%d)  Extract[EX]: SE Helipad", lootText, lootCount)
		}
		return fmt.Sprintf("战利品: %s (%d件)  撤离点[EX]: 右下停机坪", lootText, lootCount)
	}
	if english {
		return fmt.Sprintf("Loot: %s (%d)", lootText, lootCount)
	}
	return fmt.Sprintf("战利品: %s (%d件)", lootText, lootCount)
}

func localizedItemName(kind game.ItemKind, english bool) string {
	lang := i18n.LanguageChinese
	if english {
		lang = i18n.LanguageEnglish
	}
	return game.ItemName(lang, kind)
}

func resolveArrowAimDirection(pressed game.Direction, last game.Direction, lastAt time.Time, now time.Time) (game.Direction, time.Time) {
	if !lastAt.IsZero() && now.Sub(lastAt) <= arrowDiagonalChordWindow {
		if combined, ok := combineCardinalDirections(last, pressed); ok {
			return combined, time.Time{}
		}
	}
	return pressed, now
}

func combineCardinalDirections(a, b game.Direction) (game.Direction, bool) {
	if a == b {
		return a, false
	}
	da := a.Delta()
	db := b.Delta()
	dx := da.X + db.X
	dy := da.Y + db.Y
	if dx == 0 || dy == 0 {
		return a, false
	}
	return game.DirectionFromDelta(dx, dy), true
}

func cardinalArrowDirection(key string) (game.Direction, bool) {
	switch key {
	case "up":
		return game.DirectionNorth, true
	case "down":
		return game.DirectionSouth, true
	case "left":
		return game.DirectionWest, true
	case "right":
		return game.DirectionEast, true
	default:
		return game.DirectionNorth, false
	}
}

func weaponReloadLine(reloading bool, reloadRemaining, cooldownRemaining time.Duration, english bool) string {
	if reloading {
		if english {
			return fmt.Sprintf("Reloading: %.1fs", reloadRemaining.Seconds())
		}
		return fmt.Sprintf("装弹中: %.1fs", reloadRemaining.Seconds())
	}
	if cooldownRemaining > 0 {
		if english {
			return fmt.Sprintf("Reload: ready, cooldown %.1fs", cooldownRemaining.Seconds())
		}
		return fmt.Sprintf("装弹: 就绪，冷却 %.1fs", cooldownRemaining.Seconds())
	}
	if english {
		return "Reload: ready"
	}
	return "装弹: 就绪"
}

func writeMatchColumns(b *strings.Builder, mapLines, panelLines []string, arenaWidth, cellWidth int) {
	lineCount := len(mapLines)
	if len(panelLines) > lineCount {
		lineCount = len(panelLines)
	}
	blank := tacticalMapBlankForCellWidth(arenaWidth, cellWidth)
	divider := hudMutedStyle.Render("  │  ")
	for i := 0; i < lineCount; i++ {
		if i < len(mapLines) {
			b.WriteString(mapLines[i])
		} else {
			b.WriteString(blank)
		}
		b.WriteString(divider)
		if i < len(panelLines) {
			b.WriteString(panelLines[i])
		}
		b.WriteByte('\n')
	}
}
