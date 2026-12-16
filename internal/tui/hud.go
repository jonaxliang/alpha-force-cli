package tui

import (
	"fmt"
	"strings"
	"time"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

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
			legendFragStyle.Render("*F Frag") + "\n" +
			legendGoldStyle.Render("$G Gold") + sep +
			legendIntelStyle.Render("◈I Intel") + sep +
			legendTagStyle.Render("◆D Tag")
	}
	return hudMutedStyle.Render("道具: ") +
		legendMedStyle.Render("+M 医疗包") + sep +
		legendSmokeStyle.Render("~S 烟雾弹") + sep +
		legendArmorStyle.Render("[A 护甲") + sep +
		legendFragStyle.Render("*F 手雷") + "\n" +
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

func (m Model) playerHUD(p game.Combatant, hasZone bool) []string {
	en := m.english()
	hp := renderMeterBar(p.Health, game.StartingHealth, 8, healthMeterStyle(p.Health, game.StartingHealth))
	ap := renderMeterBar(p.Armor, game.MaxArmor, 5, meterArmorStyle)
	stamina := renderMeterBar(p.Stamina, game.MaxStamina, 5, meterStamStyle)
	return []string{
		fmt.Sprintf("%s %s  (%d,%d)   %s %d", tacticalLocalStyle.Render(" "+filledDirectionGlyph(p.Aim)+" "), ansi.Truncate(p.Nickname, 20, "…"), p.Position.X+1, p.Position.Y+1, m.tr("淘汰数:", "Kills:"), p.Eliminations),
		fmt.Sprintf(m.tr("生命值: %d/%d %s   护甲: %d/%d %s", "Health: %d/%d %s   Armor: %d/%d %s"), p.Health, game.StartingHealth, hp, p.Armor, game.MaxArmor, ap),
		fmt.Sprintf("%s %s %d%%  %s  %s", m.tr("体力:", "ST:"), stamina, p.Stamina, reconStatusText(p.ReconCooldown, en), aimLockStatusText(m.aimLock, en)),
		renderWeaponRig(p.Reloading, p.ReloadRemaining, p.CooldownRemaining, p.AmmoCurrent, p.AmmoMax, p.Aim, en),
		fmt.Sprintf(m.tr("弹药: %d/%d   %s", "Ammo: %d/%d   %s"), p.AmmoCurrent, p.AmmoMax, weaponReloadLine(p.Reloading, p.ReloadRemaining, p.CooldownRemaining, en)),
		extractionStatusLine(p.ExtractionProgress, p.Extracted, p.LootValue, p.LootCount, hasZone, m.useCompactMatchMap(), en),
		m.tr("道具栏: ", "Inventory: ") + inventorySummaryForLanguage(p.Inventory, en),
	}
}

func (m Model) legend() []string {
	w := m.matchMapCellWidth()
	units := styledSoloUnitLegend(m.english(), w)
	if m.screen == screenOnline {
		units = styledOnlineUnitLegend(m.english(), w)
	}
	tiles := m.tr("█ 墙  ▰ 掩体  ━ 轨迹  ✧ 命中  K! 击杀  ## 阻挡", "█ wall  ▰ cover  ━ trail  ✧ hit  K! kill  ## block")
	lines := []string{units, hudMutedStyle.Render(tiles)}
	if items := styledItemLegend(m.english(), w); items != "" {
		lines = append(lines, strings.Split(items, "\n")...)
	}
	return lines
}

func (m Model) eventHUD(events []string, summary string) []string {
	lines := []string{"", dashboardCombatTitleStyle.Render(m.tr("COMBAT / 战斗反馈", "COMBAT")) + "  " + summary, dashboardEventsTitleStyle.Render(m.tr("EVENTS / 事件日志", "EVENTS"))}
	for _, e := range events {
		if countdownEvent(e) {
			continue
		}
		if len(lines) >= 10 {
			break
		}
		lines = append(lines, styleEvent(e))
	}
	return lines
}

func (m Model) dashboard(mapLines, panel []string, width int, mode, nickname string, remaining time.Duration) string {
	var b strings.Builder
	w := m.dashboardWidth(width)
	sound := m.tr("M 音效 开", "M SFX ON")
	if m.settings.Muted {
		sound = m.tr("M 音效 关", "M SFX OFF")
	}
	brand := appHeaderTitle()
	if !m.fx.hurt.IsZero() && m.fx.now.Sub(m.fx.hurt) < 200*time.Millisecond {
		brand = tacticalHitImpactStyle.Render(ansi.Strip(brand))
	}
	title := brand + "   " + dashboardMapTitleStyle.Render(m.tr("MAP / 地图", "MAP")) + "  " + mode
	b.WriteString(title + strings.Repeat(" ", max(1, w-lipgloss.Width(title)-lipgloss.Width(sound))) + hudGoodStyle.Render(sound) + "\n")
	status := m.status
	if remaining > 0 {
		status, panel = m.openingHUD(w, nickname, remaining, panel)
	} else if m.fx.now.Before(m.fx.startUntil) && status == "" {
		status = launchStyle.Width(w).Align(lipgloss.Center).Render(m.tr("行动开始！  WASD 移动   方向键瞄准   空格开火", "GO!  WASD to move   Arrows to aim   Space to fire"))
	}
	b.WriteString(ansi.Truncate(status, w, "…") + "\n")
	for _, warning := range m.warnings {
		b.WriteString(ansi.Truncate("! "+warning, w, "…") + "\n")
	}
	panelWidth := w - tacticalMapGridOffsetX - width*m.matchMapCellWidth() - 5
	footerRows := 2

	if m.height > 0 {
		panel = panel[:min(len(panel), max(0, m.height-strings.Count(b.String(), "\n")-footerRows))]
	}
	for i, line := range panel {
		panel[i] = ansi.Truncate(line, panelWidth, "…")
	}
	writeMatchColumns(&b, mapLines, panel, width, m.matchMapCellWidth())

	b.WriteString(dashboardControlsTitleStyle.Render(m.tr("CONTROLS / 操作", "CONTROLS")) + "  " + hudGoodStyle.Render(m.tr("WASD 移动  Shift/Z 冲刺  C 锁瞄  方向键/QE 瞄准  X 侦察", "WASD move  Shift/Z dash  C lock  Arrows/QE aim  X recon")))
	b.WriteString("\n" + hudGoodStyle.Render(m.tr("Space/F 开火  R 装弹  1-5 道具  V 像素模式  Esc 返回", "Space/F fire  R reload  1-5 item  V Pixel  Esc menu")))
	return centerBlock(b.String(), m.width)
}

func (m Model) dashboardWidth(width int) int {
	if m.width <= 0 {
		return 180
	}
	return min(m.width, max(100, tacticalMapGridOffsetX+width*m.matchMapCellWidth()+5+72))
}

func countdownEvent(e string) bool {
	return strings.HasPrefix(e, "开场倒计时") || strings.HasPrefix(e, "Opening countdown") ||
		e == "倒计时结束，行动开始。" || e == "Countdown complete. Action begins."
}
