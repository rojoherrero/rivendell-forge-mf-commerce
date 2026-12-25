package ui

const pageTemplate = `
{{define "page"}}
<div class="mf-commerce" data-testid="commerce-root">
  <header class="mf-header">
    <div>
      <p class="mf-eyebrow">Commission Intake · Go + WebAssembly</p>
      <h2 class="mf-title">Commissions</h2>
      <p class="mf-subtitle">Patron forge orders, quoting hooks, atomic material reservations, and smith dispatch.</p>
    </div>
    <div class="mf-header-actions">
      <button type="button" class="mf-btn mf-btn--secondary" data-action="refresh" {{if .Refreshing}}disabled{{end}}>
        {{if .Refreshing}}Refreshing...{{else}}Refresh{{end}}
      </button>
      {{if canSubmit .Auth}}
      <button type="button" class="mf-btn mf-btn--primary" data-action="open-submit">
        + New Commission
      </button>
      {{end}}
    </div>
  </header>

  <section class="mf-stats" aria-label="Commission summary">
    <div class="mf-stat">
      <span class="mf-stat-label">Submitted</span>
      <span class="mf-stat-value">{{.CountByStatus "submitted"}}</span>
    </div>
    <div class="mf-stat">
      <span class="mf-stat-label">Approved</span>
      <span class="mf-stat-value mf-stat-value--ember">{{.CountByStatus "approved"}}</span>
    </div>
    <div class="mf-stat">
      <span class="mf-stat-label">In Progress</span>
      <span class="mf-stat-value mf-stat-value--sky">{{.CountByStatus "in_progress"}}</span>
    </div>
    <div class="mf-stat">
      <span class="mf-stat-label">Completed</span>
      <span class="mf-stat-value mf-stat-value--lorien">{{.CountByStatus "completed"}}</span>
    </div>
  </section>

  <section class="mf-filters" aria-label="Filter commissions">
    <input
      type="search"
      class="mf-input mf-input--search"
      placeholder="Search title, description, smith, or ID..."
      aria-label="Search commissions"
      value="{{.Filter.Search}}"
      data-field="filter.search"
    />
    <select class="mf-select" aria-label="Filter by status" data-field="filter.status">
      <option value="">All statuses</option>
      {{range allStatuses}}
      <option value="{{.}}" {{if eq $.Filter.Status .}}selected{{end}}>{{statusLabel .}}</option>
      {{end}}
    </select>
    <select class="mf-select" aria-label="Filter by category" data-field="filter.category">
      <option value="">All categories</option>
      {{range allCategories}}
      <option value="{{.}}" {{if eq $.Filter.ItemCategory .}}selected{{end}}>{{categoryLabel .}}</option>
      {{end}}
    </select>
    <select class="mf-select" aria-label="Filter by priority" data-field="filter.priority">
      <option value="">All priorities</option>
      {{range allPriorities}}
      <option value="{{.}}" {{if eq $.Filter.Priority .}}selected{{end}}>{{priorityLabel .}}</option>
      {{end}}
    </select>
    {{if isStaff .Auth}}
    <select class="mf-select" aria-label="Filter by assigned smith" data-field="filter.smith">
      <option value="">All smiths</option>
      {{range .Smiths}}
      <option value="{{.IdentityID}}" {{if eq $.Filter.AssignedSmithID .IdentityID}}selected{{end}}>{{.DisplayName}}{{if not .Active}} (inactive){{end}}</option>
      {{end}}
    </select>
    {{end}}
  </section>

  <div data-slot="grid">
    {{template "grid" .}}
  </div>

  {{if .SelectedCommission}}
    {{template "drawer" .}}
  {{end}}
  {{if .ShowSubmit}}
    {{template "submitModal" .}}
  {{end}}
  {{if .ShowApprove}}
    {{template "approveModal" .}}
  {{end}}
</div>
{{end}}
`

const cardTemplate = `
{{define "grid"}}
  {{if .Loading}}
    <div class="mf-grid" aria-busy="true">
      <div class="mf-skeleton"></div>
      <div class="mf-skeleton"></div>
      <div class="mf-skeleton"></div>
    </div>
  {{else if .Error}}
    <div role="alert" class="mf-alert mf-alert--error">{{.Error}}</div>
  {{else}}
    {{$items := .FilteredCommissions}}
    {{if eq (len $items) 0}}
      <div class="mf-empty">
        <p class="mf-empty-title">No commissions found</p>
        <p class="mf-empty-copy">Adjust your filters or submit a new commission order for the Forge.</p>
      </div>
    {{else}}
      <div class="mf-grid">
        {{range $items}}
        <article class="mf-card" data-action="select-commission" data-id="{{.ID}}" tabindex="0" role="button" aria-label="Inspect {{.Title}}">
          <div class="mf-card-top">
            <span class="mf-badge {{statusTone .Status}}">{{statusLabel .Status}}</span>
            <span class="mf-badge {{priorityTone .Priority}}">{{priorityLabel .Priority}}</span>
          </div>
          <h3 class="mf-card-title">{{.Title}}</h3>
          <p class="mf-card-category">{{categoryLabel .ItemCategory}}</p>
          {{if .Description}}
          <p class="mf-card-desc">{{.Description}}</p>
          {{end}}
          {{if deactivatedWarn .}}
          <div class="mf-warn-pill" role="status">Assigned smith deactivated — reassign required</div>
          {{end}}
          <dl class="mf-card-meta">
            <div>
              <dt>Quote</dt>
              <dd>{{formatQuote .QuotedAmount .QuotedCurrency}}</dd>
            </div>
            <div>
              <dt>Materials</dt>
              <dd><span class="mf-badge {{reservationTone .ReservationStatus}}">{{reservationLabel .ReservationStatus}}</span></dd>
            </div>
            <div>
              <dt>Smith</dt>
              <dd>{{if .AssignedSmith}}{{.AssignedSmith.DisplayName}}{{else if .AssignedSmithID}}{{shortID (derefStr .AssignedSmithID)}}{{else}}Unassigned{{end}}</dd>
            </div>
          </dl>
        </article>
        {{end}}
      </div>
    {{end}}
  {{end}}
{{end}}
`
