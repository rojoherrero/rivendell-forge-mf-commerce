package domain

import (
	"fmt"
	"strings"
)

// StatusLabel returns the human-readable label for a commission status.
func StatusLabel(status string) string {
	switch status {
	case StatusSubmitted:
		return "Submitted"
	case StatusApproved:
		return "Approved"
	case StatusMaterialsExpired:
		return "Materials Expired"
	case StatusInProgress:
		return "In Progress"
	case StatusCompleted:
		return "Completed"
	case StatusCancelled:
		return "Cancelled"
	default:
		return humanizeToken(status)
	}
}

// StatusTone returns a CSS modifier class name for a commission status badge.
func StatusTone(status string) string {
	switch status {
	case StatusSubmitted:
		return "badge--slate"
	case StatusApproved:
		return "badge--ember"
	case StatusMaterialsExpired:
		return "badge--crimson"
	case StatusInProgress:
		return "badge--sky"
	case StatusCompleted:
		return "badge--lorien"
	case StatusCancelled:
		return "badge--muted"
	default:
		return "badge--slate"
	}
}

// PriorityLabel returns the display label for a commission priority.
func PriorityLabel(priority string) string {
	switch priority {
	case PriorityRoyal:
		return "Royal"
	case PriorityUrgent:
		return "Urgent"
	case PriorityStandard:
		return "Standard"
	default:
		return humanizeToken(priority)
	}
}

// PriorityTone returns a CSS modifier class name for a priority pill.
func PriorityTone(priority string) string {
	switch priority {
	case PriorityRoyal:
		return "badge--royal"
	case PriorityUrgent:
		return "badge--ember"
	default:
		return "badge--slate"
	}
}

// CategoryLabel returns the display label for an item category or smith specialty.
func CategoryLabel(category string) string {
	switch category {
	case "blades":
		return "Blades"
	case "armor":
		return "Armor"
	case "mithril_work":
		return "Mithril Work"
	case "runesmithing":
		return "Runesmithing"
	case "jewelry":
		return "Jewelry"
	case "archery_fletching":
		return "Archery & Fletching"
	case "restoration":
		return "Restoration"
	default:
		return humanizeToken(category)
	}
}

// ReservationLabel returns the human-readable reservation state label.
func ReservationLabel(status string) string {
	switch status {
	case ReservationNone, "":
		return "No Reservation"
	case ReservationReserved:
		return "Reserved"
	case ReservationConsumed:
		return "Consumed"
	case ReservationReleased:
		return "Released"
	case ReservationExpired:
		return "Expired"
	default:
		return humanizeToken(status)
	}
}

// ReservationTone returns a CSS modifier class name for a reservation status pill.
func ReservationTone(status string) string {
	switch status {
	case ReservationReserved:
		return "badge--ember"
	case ReservationConsumed:
		return "badge--lorien"
	case ReservationExpired:
		return "badge--crimson"
	default:
		return "badge--muted"
	}
}

// FormatQuote formats an optional quote amount and currency for display.
func FormatQuote(amount *int64, currency string) string {
	if amount == nil {
		return "Unquoted"
	}
	cur := strings.TrimSpace(currency)
	if cur == "" {
		cur = "silver_pieces"
	}
	return fmt.Sprintf("%d %s", *amount, humanizeToken(cur))
}

// FormatTimestamp converts an RFC3339 timestamp into a compact readable UTC display string.
func FormatTimestamp(ts *string) string {
	if ts == nil || strings.TrimSpace(*ts) == "" {
		return "—"
	}
	return FormatTimestampValue(*ts)
}

// FormatTimestampValue formats a raw RFC3339 timestamp string cleanly without timezone clutter.
func FormatTimestampValue(ts string) string {
	raw := strings.TrimSpace(ts)
	if raw == "" {
		return "—"
	}
	if len(raw) >= 16 && (raw[10] == 'T' || raw[10] == ' ') {
		return raw[:10] + " " + raw[11:16] + " UTC"
	}
	return raw
}

// ShortID returns a compact prefix for displaying UUIDs in secondary metadata.
func ShortID(id string) string {
	id = strings.TrimSpace(id)
	if len(id) <= 8 {
		return id
	}
	return id[:8]
}

func humanizeToken(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "Unknown"
	}
	parts := strings.Split(raw, "_")
	for i, part := range parts {
		if part == "" {
			continue
		}
		parts[i] = strings.ToUpper(part[:1]) + strings.ToLower(part[1:])
	}
	return strings.Join(parts, " ")
}
