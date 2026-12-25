package ui

const drawerTemplate = `
{{define "drawer"}}
{{$c := .SelectedCommission}}
<div class="mf-backdrop mf-backdrop--center" data-action="close-drawer">
  <section class="mf-modal mf-modal--detail" role="dialog" aria-modal="true" aria-label="Commission details" data-stop-propagation="true">
    <div class="mf-modal-header">
      <div>
        <div class="mf-badge-row">
          <span class="mf-badge {{statusTone $c.Status}}">{{statusLabel $c.Status}}</span>
          <span class="mf-badge {{priorityTone $c.Priority}}">{{priorityLabel $c.Priority}}</span>
          <span class="mf-badge badge--slate">{{categoryLabel $c.ItemCategory}}</span>
        </div>
        <h3 class="mf-modal-title">{{$c.Title}}</h3>
        <p class="mf-mono-meta">ID {{shortID $c.ID}} · Patron {{shortID $c.PatronID}}</p>
      </div>
      <button type="button" class="mf-icon-btn" aria-label="Close commission details" data-action="close-drawer">&times;</button>
    </div>

    <div class="mf-modal-body mf-detail-body">
      {{if .Drawer.Error}}
      <div role="alert" class="mf-alert mf-alert--error mf-detail-full">{{.Drawer.Error}}</div>
      {{end}}

      <div class="mf-detail-col">
        {{if $c.Description}}
        <section class="mf-section">
          <h4 class="mf-section-title">Brief</h4>
          <p class="mf-copy">{{$c.Description}}</p>
        </section>
        {{end}}

        <section class="mf-section mf-two-col">
          <div class="mf-panel">
            <h4 class="mf-section-title">Quote</h4>
            <p class="mf-metric">{{formatQuote $c.QuotedAmount $c.QuotedCurrency}}</p>
            <p class="mf-hint">Quoted: {{formatTS $c.QuotedAt}}</p>
          </div>
          <div class="mf-panel">
            <h4 class="mf-section-title">Material Reservation</h4>
            <p><span class="mf-badge {{reservationTone $c.ReservationStatus}}">{{reservationLabel $c.ReservationStatus}}</span></p>
            {{if $c.ReservationKey}}
            <p class="mf-mono-meta">{{$c.ReservationKey}} (v{{$c.ReservationAttempt}})</p>
            {{end}}
            {{if $c.ReservationExpiresAt}}
            <p class="mf-hint">Expires: {{formatTS $c.ReservationExpiresAt}}</p>
            {{end}}
          </div>
        </section>

        <section class="mf-section">
          <h4 class="mf-section-title">Required Materials ({{len $c.RequiredMaterials}})</h4>
          {{if eq (len $c.RequiredMaterials) 0}}
          <p class="mf-hint">No scarce materials required (labor/restoration only).</p>
          {{else}}
          <ul class="mf-list">
            {{range $c.RequiredMaterials}}
            <li class="mf-list-item">
              <span>{{materialName $.Materials .MaterialID}}</span>
              <strong class="mf-mono">{{.Quantity}}</strong>
            </li>
            {{end}}
          </ul>
          {{end}}
        </section>

        <section class="mf-section">
          <h4 class="mf-section-title">Lifecycle Timeline</h4>
          <dl class="mf-timeline">
            <div><dt>Submitted</dt><dd>{{formatTSVal $c.CreatedAt}}</dd></div>
            <div><dt>Approved</dt><dd>{{formatTS $c.ApprovedAt}}</dd></div>
            <div><dt>Started</dt><dd>{{formatTS $c.StartedAt}}</dd></div>
            <div><dt>Completed</dt><dd>{{formatTS $c.CompletedAt}}</dd></div>
            {{if $c.CancelledAt}}
            <div><dt>Cancelled</dt><dd>{{formatTS $c.CancelledAt}}</dd></div>
            {{end}}
          </dl>
          {{if $c.CompletionNotes}}
          <p class="mf-note"><strong>Completion notes:</strong> {{$c.CompletionNotes}}</p>
          {{end}}
          {{if $c.CancellationReason}}
          <p class="mf-note mf-note--danger"><strong>Cancellation reason:</strong> {{$c.CancellationReason}}</p>
          {{end}}
        </section>
      </div>

      <div class="mf-detail-col mf-detail-side">
        <section class="mf-section">
          <h4 class="mf-section-title">Assigned Smith</h4>
          {{if deactivatedWarn $c}}
          <div role="alert" class="mf-alert mf-alert--warn">
            Assigned smith is deactivated. Reassign to an active smith before forging can start.
          </div>
          {{end}}
          {{if $c.AssignedSmith}}
          <div class="mf-panel">
            <p class="mf-smith-name">{{$c.AssignedSmith.DisplayName}}</p>
            <p class="mf-hint">Rank: {{$c.AssignedSmith.Rank}} · Availability: {{$c.AssignedSmith.Availability}}</p>
          </div>
          {{else if $c.AssignedSmithID}}
          <p class="mf-mono-meta">Smith ID: {{derefStr $c.AssignedSmithID}}</p>
          {{else}}
          <p class="mf-hint">Unassigned</p>
          {{end}}
        </section>

        <section class="mf-section mf-actions-box">
          <h4 class="mf-section-title">Workflow Actions</h4>

          {{if canApprove .Auth $c}}
          <div class="mf-action-row">
            <button type="button" class="mf-btn mf-btn--primary" data-action="open-approve" data-id="{{$c.ID}}">
              {{if eq $c.Status "materials_expired"}}Re-reserve &amp; Approve{{else}}Approve &amp; Reserve Materials{{end}}
            </button>
          </div>
          {{end}}

          {{if canAssign .Auth $c}}
          <form class="mf-inline-form" data-form="assign">
            <label class="mf-label" for="mf-assign-smith">Assign Active Smith</label>
            <div class="mf-inline-controls">
              <select id="mf-assign-smith" class="mf-select" data-field="drawer.assignSmithId">
                <option value="">Choose an active smith...</option>
                {{range .ActiveSmiths}}
                <option value="{{.IdentityID}}" {{if eq $.Drawer.AssignSmithID .IdentityID}}selected{{end}}>
                  {{.DisplayName}} ({{.Rank}} · {{.Availability}}){{if smithMatches . $c.ItemCategory}} ★ match{{end}}
                </option>
                {{end}}
              </select>
              <button type="submit" class="mf-btn mf-btn--secondary" {{if eq .Drawer.BusyAction "assign"}}disabled{{end}}>
                {{if eq .Drawer.BusyAction "assign"}}Assigning...{{else}}Assign{{end}}
              </button>
            </div>
          </form>
          {{end}}

          {{$blocked := startBlockedReason .Auth $c}}
          {{if $blocked}}
          <p class="mf-hint mf-hint--warn">{{$blocked}}</p>
          {{end}}

          {{if canStart .Auth $c}}
          <div class="mf-action-row">
            <button type="button" class="mf-btn mf-btn--lorien" data-action="start-commission" {{if eq .Drawer.BusyAction "start"}}disabled{{end}}>
              {{if eq .Drawer.BusyAction "start"}}Starting Forging...{{else}}Start Forging (Consume Materials){{end}}
            </button>
          </div>
          {{end}}

          {{if canComplete .Auth $c}}
          <form class="mf-stack-form" data-form="complete">
            <label class="mf-label" for="mf-complete-notes">Completion Notes (optional)</label>
            <textarea id="mf-complete-notes" rows="3" class="mf-textarea" placeholder="Tempering finish, rune inspection, delivery readiness..." data-field="drawer.completionNotes">{{.Drawer.CompletionNotes}}</textarea>
            <button type="submit" class="mf-btn mf-btn--lorien" {{if eq .Drawer.BusyAction "complete"}}disabled{{end}}>
              {{if eq .Drawer.BusyAction "complete"}}Completing...{{else}}Mark Completed{{end}}
            </button>
          </form>
          {{end}}

          {{if canCancel .Auth $c}}
          <form class="mf-stack-form mf-danger-zone" data-form="cancel">
            <label class="mf-label" for="mf-cancel-reason">Cancellation Reason (optional)</label>
            <input id="mf-cancel-reason" type="text" class="mf-input" placeholder="Patron withdrew, insufficient stock..." value="{{.Drawer.CancelReason}}" data-field="drawer.cancelReason" />
            <button type="submit" class="mf-btn mf-btn--danger" {{if eq .Drawer.BusyAction "cancel"}}disabled{{end}}>
              {{if eq .Drawer.BusyAction "cancel"}}Cancelling...{{else}}Cancel Commission{{end}}
            </button>
          </form>
          {{end}}
        </section>
      </div>
    </div>
  </section>
</div>
{{end}}
`
