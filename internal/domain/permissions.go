package domain

// IsStaff reports whether the user holds any forge staff role.
func IsStaff(auth AuthSnapshot) bool {
	return auth.IsSteward || auth.IsWorker ||
		auth.HasRole(RoleSteward) || auth.HasRole(RoleMasterSmith) || auth.HasRole(RoleSmith)
}

// CanManageCommissions reports whether the user can approve, quote, assign, or cancel any commission.
func CanManageCommissions(auth AuthSnapshot) bool {
	return auth.IsSteward || auth.CanManageProfiles ||
		auth.HasRole(RoleSteward) || auth.HasRole(RoleMasterSmith)
}

// CanSubmit reports whether the user can submit a new commission.
func CanSubmit(auth AuthSnapshot) bool {
	return CanManageCommissions(auth) || auth.HasRole(RolePatron)
}

// CanCheckMaterials reports whether the user can run stock availability checks.
func CanCheckMaterials(auth AuthSnapshot) bool {
	return IsStaff(auth)
}

// CanApprove reports whether the user can approve or re-reserve the given commission.
func CanApprove(auth AuthSnapshot, c Commission) bool {
	if !CanManageCommissions(auth) {
		return false
	}
	return c.Status == StatusSubmitted || c.Status == StatusMaterialsExpired
}

// CanAssign reports whether the user can assign or reassign a smith to the commission.
func CanAssign(auth AuthSnapshot, c Commission) bool {
	if !CanManageCommissions(auth) {
		return false
	}
	return c.Status == StatusSubmitted || c.Status == StatusApproved || c.Status == StatusMaterialsExpired
}

// IsAssignedSmithActive reports whether the commission has an assigned smith who is not deactivated.
func IsAssignedSmithActive(c Commission) bool {
	if c.AssignedSmithID == nil || *c.AssignedSmithID == "" {
		return false
	}
	if c.AssignedSmithActive != nil && !*c.AssignedSmithActive {
		return false
	}
	return true
}

// HasDeactivatedSmithWarning reports whether an assigned smith was deactivated and requires reassignment.
func HasDeactivatedSmithWarning(c Commission) bool {
	return c.AssignedSmithID != nil && *c.AssignedSmithID != "" &&
		c.AssignedSmithActive != nil && !*c.AssignedSmithActive
}

// IsAssignedToUser reports whether the given user is the assigned smith for the commission.
func IsAssignedToUser(auth AuthSnapshot, c Commission) bool {
	if auth.User == nil || c.AssignedSmithID == nil {
		return false
	}
	return auth.User.ID != "" && *c.AssignedSmithID == auth.User.ID
}

// CanStart reports whether the user can transition the commission from approved to in_progress.
func CanStart(auth AuthSnapshot, c Commission) bool {
	if c.Status != StatusApproved || !IsAssignedSmithActive(c) {
		return false
	}
	return CanManageCommissions(auth) || IsAssignedToUser(auth, c)
}

// StartBlockedReason explains why an approved commission cannot yet be started by an otherwise eligible user.
func StartBlockedReason(auth AuthSnapshot, c Commission) string {
	if c.Status != StatusApproved {
		return ""
	}
	if !CanManageCommissions(auth) && !IsAssignedToUser(auth, c) {
		return ""
	}
	if c.AssignedSmithID == nil || *c.AssignedSmithID == "" {
		return "Assign an active smith before starting forging."
	}
	if HasDeactivatedSmithWarning(c) {
		return "Assigned smith is deactivated — reassign to an active smith before starting."
	}
	return ""
}

// CanComplete reports whether the user can mark an in_progress commission completed.
func CanComplete(auth AuthSnapshot, c Commission) bool {
	if c.Status != StatusInProgress {
		return false
	}
	return CanManageCommissions(auth) || IsAssignedToUser(auth, c)
}

// CanCancel reports whether the user can cancel the given commission.
func CanCancel(auth AuthSnapshot, c Commission) bool {
	if c.Status == StatusCompleted || c.Status == StatusCancelled {
		return false
	}
	if CanManageCommissions(auth) {
		return true
	}
	return auth.User != nil && auth.HasRole(RolePatron) &&
		c.Status == StatusSubmitted && c.PatronID == auth.User.ID
}
