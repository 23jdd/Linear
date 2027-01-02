//go:build js && wasm

package ui

import (
	"github.com/23jdd/dom"
	"time"
)

type CalendarWidget struct {
	*Widget[*CalendarWidget]
	title, days, weekdays             dom.Element
	month, selected, minimum, maximum time.Time
	weekStart                         time.Weekday
	change                            func(time.Time)
	monthChange                       func(time.Time)
}

func calendarDay(t time.Time) time.Time {
	if t.IsZero() {
		return time.Time{}
	}
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.Local)
}
func calendarMonth(t time.Time) time.Time {
	d := calendarDay(t)
	return time.Date(d.Year(), d.Month(), 1, 0, 0, 0, 0, time.Local)
}

// Calendar renders a month view with date selection. Values represent civil
// dates at local midnight; SetValue and SetMonth are silent programmatic updates.
func Calendar() *CalendarWidget {
	w := &CalendarWidget{month: calendarMonth(time.Now()), weekStart: time.Monday, title: span("lu-calendar-title"), weekdays: div("lu-calendar-weekdays"), days: div("lu-calendar-days")}
	prev := IconButton(IconChevronDown, "Previous month").Size(Small).OnClick(func() { w.navigate(-1) })
	prev.node.Class("lu-calendar-prev")
	next := IconButton(IconChevronRight, "Next month").Size(Small).OnClick(func() { w.navigate(1) })
	w.Widget = widget(div("lu-calendar").Children(div("lu-calendar-header").Children(prev.element(), w.title, next.element()), w.weekdays, w.days), w)
	w.render()
	return w
}
func (w *CalendarWidget) navigate(offset int) {
	w.month = w.month.AddDate(0, offset, 0)
	w.render()
	if w.monthChange != nil {
		w.monthChange(w.month)
	}
}
func (w *CalendarWidget) allowed(date time.Time) bool {
	return (w.minimum.IsZero() || !date.Before(w.minimum)) && (w.maximum.IsZero() || !date.After(w.maximum))
}
func (w *CalendarWidget) render() {
	w.title.Text(w.month.Format("January 2006"))
	clearComponentChildren(w.weekdays)
	clearComponentChildren(w.days)
	for i := 0; i < 7; i++ {
		day := time.Weekday((int(w.weekStart) + i) % 7)
		w.weekdays.Children(span().Text(day.String()[:3]).Attr("aria-label", day.String()))
	}
	offset := (int(w.month.Weekday()) - int(w.weekStart) + 7) % 7
	start := w.month.AddDate(0, 0, -offset)
	today := calendarDay(time.Now())
	for i := 0; i < 42; i++ {
		date := start.AddDate(0, 0, i)
		outside := date.Month() != w.month.Month()
		selected := date.Equal(w.selected)
		b := dom.Button().Type("button").Class("lu-calendar-day").Text(str(date.Day())).Attr("aria-label", date.Format("Monday, 2 January 2006")).Attr("data-date", date.Format("2006-01-02")).Attr("aria-pressed", boolstr(selected)).Disabled(!w.allowed(date))
		b.ToggleClass("lu-calendar-outside", outside).ToggleClass("lu-calendar-selected", selected).ToggleClass("lu-calendar-today", date.Equal(today))
		b.Onclick(func(dom.Event) {
			if !w.allowed(date) {
				return
			}
			changed := !date.Equal(w.selected)
			oldMonth := w.month
			w.SetValue(date)
			active := w.days.Query("[data-date='" + date.Format("2006-01-02") + "']")
			if active.Exists() {
				active.Focus()
			}
			if !oldMonth.Equal(w.month) && w.monthChange != nil {
				w.monthChange(w.month)
			}
			if changed && w.change != nil {
				w.change(w.selected)
			}
		})
		w.days.Children(b)
	}
}

// SetValue selects a date and navigates to its month. Zero clears selection;
// dates outside DateRange are ignored.
func (w *CalendarWidget) SetValue(date time.Time) *CalendarWidget {
	date = calendarDay(date)
	if !date.IsZero() && !w.allowed(date) {
		return w
	}
	w.selected = date
	if !date.IsZero() {
		w.month = calendarMonth(date)
	}
	w.render()
	return w
}
func (w *CalendarWidget) Value() time.Time { return w.selected }
func (w *CalendarWidget) SetMonth(date time.Time) *CalendarWidget {
	if !date.IsZero() {
		w.month = calendarMonth(date)
		w.render()
	}
	return w
}
func (w *CalendarWidget) Month() time.Time { return w.month }
func (w *CalendarWidget) WeekStart(day time.Weekday) *CalendarWidget {
	if day >= time.Sunday && day <= time.Saturday {
		w.weekStart = day
		w.render()
	}
	return w
}
func (w *CalendarWidget) DateRange(minimum, maximum time.Time) *CalendarWidget {
	lo, hi := calendarDay(minimum), calendarDay(maximum)
	if !lo.IsZero() && !hi.IsZero() && hi.Before(lo) {
		return w
	}
	w.minimum, w.maximum = lo, hi
	if !w.selected.IsZero() && !w.allowed(w.selected) {
		w.selected = time.Time{}
	}
	w.render()
	return w
}
func (w *CalendarWidget) OnChange(fn func(time.Time)) *CalendarWidget { w.change = fn; return w }
func (w *CalendarWidget) OnMonthChanged(fn func(time.Time)) *CalendarWidget {
	w.monthChange = fn
	return w
}
func (w *CalendarWidget) PreviousMonth() *CalendarWidget { w.navigate(-1); return w }
func (w *CalendarWidget) NextMonth() *CalendarWidget     { w.navigate(1); return w }
