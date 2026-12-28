package app

import (
	"net/http"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/yetone/alma/desktop-native/internal/i18n"
	"github.com/yetone/alma/desktop-native/internal/theme"
)

const bdTodayMaxRows = 7

// bdTodayCards is the compact list behind the personal Today card. A manual
// card without a plan date is kept out of this view because Today means the
// date the person explicitly chose in the task form.
func (st *bdState) bdTodayCards(today string) []*bdCard {
	if st.cardsFor != st.boardID {
		return nil
	}
	out := make([]*bdCard, 0)
	for i := range st.cards {
		cd := &st.cards[i]
		if (cd.BoardID == "" || cd.BoardID == st.boardID) && cd.Manual && cd.Column != "done" && cd.Plan.Date == today {
			out = append(out, cd)
		}
	}
	return out
}

func (a *App) bdTodayPanel(c *ui.Context, p *theme.Palette, st *bdState, today string, width float32) {
	_ = width
	cards := st.bdTodayCards(today)
	shown := cards
	if !st.todayExpanded && len(shown) > bdTodayMaxRows {
		shown = shown[:bdTodayMaxRows]
	}

	ui.Scroll(c.Key("bd-today-scroll")).Grow(1).MinHeight(0).FillWidth().Children(func() {
		panel := ui.Column(c.Key("bd-today-panel")).FillWidth().MaxWidth(640).AlignSelf(ui.Center).
			Padding(22, 14, 28, 14)
		panel.Children(func() {
			card := ui.Column(c.Key("bd-today-card")).FillWidth().Radius(20).Clip().Background(p.Card).Border(1, p.Border)
			card.Children(func() {
				ui.Row(c.Key("bd-today-heading")).Height(64).Shrink(0).Padding(0, 16).AlignItems(ui.Center).Gap(11).Children(func() {
					ui.Box(c.Key("bd-today-heading-icon")).Size(30, 30).Radius(15).Background(ui.Hex("#a64bc4")).Center().Children(func() {
						ui.Icon(c, bdICheck).Size(17, 17).TextColor(ui.Hex("#302438"))
					})
					ui.Text(c, bdToday()).FontSize(25).FontWeight(700).TextColor(p.Foreground).NoWrap()
					ui.Box(c).Grow(1)
					g := ghostIcon{w: 28, radius: 7, icon: 16, fg: p.SecondaryFg, hoverFg: p.Foreground}
					if g.build(c.Key("bd-today-add"), p, bdIPlus, i18n.T("board.matrix.add", "Add task")).Clicked() {
						st.newTask(3)
					}
				})
				ui.Box(c.Key("bd-today-rule")).FillWidth().Height(1).Shrink(0).Background(p.Border)
				if len(shown) == 0 {
					ui.Column(c.Key("bd-today-empty")).FillWidth().Padding(34, 20).AlignItems(ui.Center).Gap(10).Children(func() {
						ui.Icon(c, bdICheck).Size(20, 20).TextColor(p.MutedForeground)
						ui.Text(c, i18n.T("board.matrix.todayEmpty", "No personal tasks for today")).FontSize(13).TextColor(p.SecondaryFg)
					})
				}
				for _, cd := range shown {
					a.bdTodayRow(c, p, st, cd)
				}
				if hidden := len(cards) - len(shown); hidden > 0 || st.todayExpanded && len(cards) > bdTodayMaxRows {
					label := i18n.T("board.matrix.showLess", "Show less")
					if !st.todayExpanded {
						label = i18n.T("board.matrix.more", "+{{count}} more", "count", hidden)
					}
					more := ui.ButtonBase(c.Key("bd-today-more")).Height(47).FillWidth().Padding(0, 20).AlignItems(ui.Center).Label(label)
					more.Children(func() {
						ui.Text(c, label).FontSize(16).FontWeight(500).TextColor(p.SecondaryFg).NoWrap()
					})
					if more.Clicked() {
						st.todayExpanded = !st.todayExpanded
					}
				}
			})
		})
	})
}

func (a *App) bdTodayRow(c *ui.Context, p *theme.Palette, st *bdState, cd *bdCard) {
	row := ui.Row(c.Key("bd-today-row:"+cd.ID)).Height(54).FillWidth().Shrink(0).Gap(9).Padding(0, 18).AlignItems(ui.Center)
	if row.Hovered() {
		row.Background(rowHover(p))
	}
	row.Children(func() {
		complete := ui.ButtonBase(c.Key("complete:"+cd.ID)).Size(27, 38).Center().Shrink(0).Label(i18n.T("board.matrix.complete", "Complete") + " · " + cd.Title)
		complete.Children(func() {
			ui.Box(c).Size(20, 20).Radius(10).Border(2, p.MutedForeground).Center()
		})
		if complete.Clicked() {
			a.bdTodayComplete(st, cd)
		}

		ui.Box(c.Key("dot:"+cd.ID)).Size(9, 9).Radius(4.5).Shrink(0).Background(bdTodayCardColor(cd))
		main := ui.ButtonBase(c.Key("main:" + cd.ID)).Grow(1).Basis(0).MinWidth(0).FillHeight().AlignItems(ui.Center).Label(cd.Title)
		main.Children(func() {
			ui.Text(c, cd.Title).FontSize(15).FontWeight(500).TextColor(p.Foreground).MinWidth(0).Shrink(1).SingleLine().Ellipsis("…")
		})
		if main.Clicked() {
			a.bdOpenCard(cd.ID)
		}
	})
	ui.Box(c.Key("rule:" + cd.ID)).Height(1).FillWidth().Shrink(0).Background(p.Border.Alpha(.7))
}

func (a *App) bdTodayComplete(st *bdState, cd *bdCard) {
	if st.acting != "" {
		return
	}
	st.acting = "today:" + cd.ID
	a.bdMutateOf(st, http.MethodPatch, bdPath("cards", cd.ID), map[string]any{"column": "done"}, func(_ *bdCard, _ string, err error) {
		st.acting = ""
		if err != nil {
			a.pushToast(toastError, i18n.T("board.matrix.failed", "Couldn't save the task: {{error}}", "error", err.Error()), "")
		}
	})
}

var bdTodayCardColors = [...]ui.Color{
	ui.Hex("#90b9a7"),
	ui.Hex("#31b7ee"),
	ui.Hex("#9ccd64"),
	ui.Hex("#606ac4"),
	ui.Hex("#2f9faa"),
}

func bdTodayCardColor(cd *bdCard) ui.Color {
	key := strings.TrimSpace(cd.Plan.Project)
	if key == "" {
		key = cd.ID
	}
	index := 0
	for _, b := range []byte(key) {
		index = (index*31 + int(b)) % len(bdTodayCardColors)
	}
	return bdTodayCardColors[index]
}

func bdTodayOwner(cd *bdCard) string {
	if s := strings.TrimSpace(cd.Agent); s != "" {
		return s
	}
	if cd.Chat != nil {
		if s := strings.TrimSpace(cd.Chat.Agent); s != "" {
			return s
		}
	}
	return "self"
}

func bdTodayOwnerColor(owner string) ui.Color {
	switch strings.ToLower(owner) {
	case "self":
		return ui.Hex("#9e4bc1")
	case "claude":
		return ui.Hex("#a8d9c0")
	case "codex":
		return ui.Hex("#2da6e8")
	case "pi":
		return ui.Hex("#9bcf62")
	default:
		return ui.Hex("#5f75cf")
	}
}

// collabQuadrants remains as a named helper for the matrix tests and for
// callers that need the workflow grouping without changing the selected view.
func (st *bdState) collabQuadrants(today, running string) (out [4]bdQuadrant) {
	if st.cardsFor != st.boardID {
		return
	}
	for i := range st.cards {
		cd := &st.cards[i]
		if !st.filters.match(cd, today, cd.ID == running) {
			continue
		}
		q := &out[bdCollabQuadrant(cd)]
		q.cards = append(q.cards, cd)
		q.minutes += cd.Plan.Minutes
	}
	return
}

// bdCollabRow is the compact row used in the workflow matrix. It intentionally
// keeps the transition buttons in the column itself so a row remains useful on
// a narrow window.
func (a *App) bdCollabRow(c *ui.Context, p *theme.Palette, st *bdState, cd *bdCard) {
	row := ui.Row(c.Key("collab:"+cd.ID)).Height(54).FillWidth().Shrink(0).Gap(8).Padding(0, 5).AlignItems(ui.Center)
	if row.Hovered() {
		row.Background(rowHover(p))
	}
	row.Children(func() {
		if cd.NeedsYou {
			ui.Box(c).Size(8, 8).Radius(4).Shrink(0).Background(hdsOrange500)
		} else if label, status, ok := bdStatus(cd); ok {
			bdStatusMark(c, p, status, "collab:"+cd.ID)
			_ = label
		} else {
			ui.Box(c).Size(8, 8).Radius(4).Shrink(0).Background(bdTodayOwnerColor(bdTodayOwner(cd)))
		}
		main := ui.ButtonBase(c.Key("main:" + cd.ID)).Grow(1).Basis(0).MinWidth(0).FillHeight().Column().AlignItems(ui.Stretch).Justify(ui.Center).Gap(2).Label(cd.Title)
		main.Children(func() {
			ui.Text(c, cd.Title).FontSize(13).FontWeight(500).TextColor(p.Foreground).SingleLine().Ellipsis("…")
			label := bdColumnTitle(cd.Column)
			if status, _, ok := bdStatus(cd); ok {
				label = status
			} else if cd.Manual {
				label = i18n.T("board.personal", "Personal")
			}
			ui.Text(c, label).FontSize(10.5).TextColor(p.SecondaryFg).SingleLine().Ellipsis("…")
		})
		if main.Clicked() {
			a.bdOpenCard(cd.ID)
		}
		g := ghostIcon{w: 26, radius: 6, icon: 14, fg: p.SecondaryFg, hoverFg: p.Foreground}
		if cd.Column == "todo" {
			label := i18n.T("board.start", "Start")
			if cd.Manual {
				label = i18n.T("board.matrix.delegate", "Run with agent")
			}
			if g.build(c.Key("start:"+cd.ID), p, bdIPlay, label).Clicked() {
				if cd.Manual {
					a.bdRunCard(st, cd.ID)
				} else {
					a.bdStartTask(st, cd)
				}
			}
		}
		if chat := bdDockChat(cd); chat != "" {
			if g.build(c.Key("chat:"+cd.ID), p, bdIChat, i18n.T("board.openChat", "Open chat")).Clicked() {
				a.hdsOpenPane(st.host, chat)
			}
		}
		if cd.Column == "review" && g.build(c.Key("accept:"+cd.ID), p, bdICheck, i18n.T("board.accept", "Accept")).Clicked() {
			a.bdMutateOf(st, http.MethodPatch, bdPath("cards", cd.ID), map[string]any{"column": "done"}, a.bdPlanResult)
		}
	})
	ui.Box(c.Key("rule:" + cd.ID)).Height(1).FillWidth().Shrink(0).Background(p.Border.Alpha(.7))
}

// The navigation sidebar was moved into the matrix toolbar. Keep a compact
// compatibility version for old layout callers and screenshot tests.
func (a *App) bdPlanNav(c *ui.Context, p *theme.Palette, st *bdState) {
	ui.Column(c.Key("bd-plan-nav")).FillWidth().Padding(8, 9, 14, 9).Gap(4).Children(func() {
		ui.Text(c, i18n.T("board.matrix.views", "Views")).FontSize(11.5).FontWeight(600).TextColor(p.SecondaryFg).Margin(8, 8, 4, 8).NoWrap()
		for _, item := range []struct {
			label string
			view  bdViewMode
		}{
			{bdCollabTitle(), bdViewCollab},
			{bdMatrixTitle(), bdViewPriority},
			{bdTodayTitle(), bdViewToday},
		} {
			b := ui.ButtonBase(c.Key("bd-plan-nav:"+item.label)).FillWidth().Height(32).AlignItems(ui.Center).Padding(0, 10).Radius(7).Label(item.label)
			if st.view == item.view {
				b.Background(p.Foreground.Alpha(.085))
			}
			b.Children(func() { ui.Text(c, item.label).FontSize(13).TextColor(p.Foreground).NoWrap() })
			if b.Clicked() {
				st.setView(item.view)
			}
		}
	})
}
