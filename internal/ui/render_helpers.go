package ui

import (
	"bytes"
	"fmt"
	"html/template"

	"github.com/rojoherrero/rivendell-forge-mf-commerce/internal/domain"
)

var tmplFuncs = template.FuncMap{
	"statusLabel":        domain.StatusLabel,
	"statusTone":         domain.StatusTone,
	"priorityLabel":      domain.PriorityLabel,
	"priorityTone":       domain.PriorityTone,
	"categoryLabel":      domain.CategoryLabel,
	"reservationLabel":   domain.ReservationLabel,
	"reservationTone":    domain.ReservationTone,
	"formatQuote":        domain.FormatQuote,
	"formatTS":           domain.FormatTimestamp,
	"formatTSVal":        domain.FormatTimestampValue,
	"shortID":            domain.ShortID,
	"isStaff":            domain.IsStaff,
	"canSubmit":          domain.CanSubmit,
	"canApprove":         domain.CanApprove,
	"canAssign":          domain.CanAssign,
	"canStart":           domain.CanStart,
	"startBlockedReason": domain.StartBlockedReason,
	"canComplete":        domain.CanComplete,
	"canCancel":          domain.CanCancel,
	"deactivatedWarn":    domain.HasDeactivatedSmithWarning,
	"allStatuses":        func() []string { return domain.AllStatuses },
	"allCategories":      func() []string { return domain.AllItemCategories },
	"allPriorities":      func() []string { return domain.AllPriorities },
	"smithMatches": func(s domain.ProjectedSmith, category string) bool {
		return s.HasSpecialty(category)
	},
	"materialName": func(materials []domain.Material, id string) string {
		for _, m := range materials {
			if m.ID == id {
				return fmt.Sprintf("%s (%s)", m.Name, m.Unit)
			}
		}
		return domain.ShortID(id)
	},
	"derefStr": func(p *string) string {
		if p == nil {
			return ""
		}
		return *p
	},
}

var rootTemplate = template.Must(
	template.New("commerce").
		Funcs(tmplFuncs).
		Parse(pageTemplate + cardTemplate + drawerTemplate + modalsTemplate),
)

// RenderApp renders the full Commerce MFE HTML tree safely escaped via html/template.
func RenderApp(state *State) string {
	var buf bytes.Buffer
	if err := rootTemplate.ExecuteTemplate(&buf, "page", state); err != nil {
		return fmt.Sprintf(`<div class="mf-commerce"><div class="mf-alert mf-alert--error">Render error: %s</div></div>`, template.HTMLEscapeString(err.Error()))
	}
	return buf.String()
}

// RenderGrid renders only the commissions grid slot for focus-preserving search filtering.
func RenderGrid(state *State) string {
	var buf bytes.Buffer
	if err := rootTemplate.ExecuteTemplate(&buf, "grid", state); err != nil {
		return fmt.Sprintf(`<div class="mf-alert mf-alert--error">Render error: %s</div>`, template.HTMLEscapeString(err.Error()))
	}
	return buf.String()
}
