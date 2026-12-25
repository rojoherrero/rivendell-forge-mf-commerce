package ui

const modalsTemplate = `
{{define "submitModal"}}
<div class="mf-backdrop mf-backdrop--center" data-action="close-modals">
  <section class="mf-modal" role="dialog" aria-modal="true" aria-label="Submit commission" data-stop-propagation="true">
    <div class="mf-modal-header">
      <div>
        <h3 class="mf-modal-title">New Commission</h3>
        <p class="mf-hint">Submit a new forging request to Rivendell Forge.</p>
      </div>
      <button type="button" class="mf-icon-btn" aria-label="Close modal" data-action="close-modals">&times;</button>
    </div>

    <form class="mf-modal-body" data-form="submit">
      {{if .SubmitDraft.Error}}
      <div role="alert" class="mf-alert mf-alert--error">{{.SubmitDraft.Error}}</div>
      {{end}}

      <div class="mf-field">
        <label class="mf-label" for="mf-submit-title">Title</label>
        <input id="mf-submit-title" type="text" class="mf-input" required maxlength="200" placeholder="e.g. Narsil Reforging" value="{{.SubmitDraft.Title}}" data-field="submit.title" />
      </div>

      <div class="mf-field">
        <label class="mf-label" for="mf-submit-desc">Description</label>
        <textarea id="mf-submit-desc" rows="3" class="mf-textarea" maxlength="2000" placeholder="Specifications, runes, balance, or restoration notes..." data-field="submit.description">{{.SubmitDraft.Description}}</textarea>
      </div>

      <div class="mf-two-col">
        <div class="mf-field">
          <label class="mf-label" for="mf-submit-cat">Item Category</label>
          <select id="mf-submit-cat" class="mf-select" data-field="submit.category">
            {{range allCategories}}
            <option value="{{.}}" {{if eq $.SubmitDraft.Category .}}selected{{end}}>{{categoryLabel .}}</option>
            {{end}}
          </select>
        </div>
        <div class="mf-field">
          <label class="mf-label" for="mf-submit-pri">Priority</label>
          <select id="mf-submit-pri" class="mf-select" data-field="submit.priority">
            {{range allPriorities}}
            <option value="{{.}}" {{if eq $.SubmitDraft.Priority .}}selected{{end}}>{{priorityLabel .}}</option>
            {{end}}
          </select>
        </div>
      </div>

      <div class="mf-field">
        <div class="mf-field-row">
          <span class="mf-label">Required Materials</span>
          <button type="button" class="mf-link-btn" data-action="submit-add-material">+ Add Material</button>
        </div>
        <div class="mf-mat-rows">
          {{range $idx, $row := .SubmitDraft.Materials}}
          <div class="mf-mat-row">
            <select class="mf-select" aria-label="Material {{$idx}}" data-field="submit.mat.id" data-index="{{$idx}}">
              <option value="">Select material...</option>
              {{range $.Materials}}
              <option value="{{.ID}}" {{if eq $row.MaterialID .ID}}selected{{end}}>{{.Name}} ({{.AvailableQty}} {{.Unit}} avail)</option>
              {{end}}
            </select>
            <input type="number" min="1" class="mf-input mf-input--qty" placeholder="Qty" aria-label="Quantity {{$idx}}" value="{{$row.Quantity}}" data-field="submit.mat.qty" data-index="{{$idx}}" />
            <button type="button" class="mf-icon-btn" aria-label="Remove material row" data-action="submit-remove-material" data-index="{{$idx}}">&times;</button>
          </div>
          {{end}}
        </div>
      </div>

      <div class="mf-modal-footer">
        <button type="button" class="mf-btn mf-btn--secondary" data-action="close-modals">Cancel</button>
        <button type="submit" class="mf-btn mf-btn--primary" {{if .SubmitDraft.Submitting}}disabled{{end}}>
          {{if .SubmitDraft.Submitting}}Submitting...{{else}}Submit Commission{{end}}
        </button>
      </div>
    </form>
  </section>
</div>
{{end}}

{{define "approveModal"}}
<div class="mf-backdrop mf-backdrop--center" data-action="close-modals">
  <section class="mf-modal mf-modal--wide" role="dialog" aria-modal="true" aria-label="Approve commission" data-stop-propagation="true">
    <div class="mf-modal-header">
      <div>
        <h3 class="mf-modal-title">Approve &amp; Reserve Materials</h3>
        <p class="mf-hint">Verify stock via Materials gRPC, set optional quote/TTL, and lock scarce materials.</p>
      </div>
      <button type="button" class="mf-icon-btn" aria-label="Close modal" data-action="close-modals">&times;</button>
    </div>

    <form class="mf-modal-body" data-form="approve">
      {{if .Approve.Error}}
      <div role="alert" class="mf-alert mf-alert--error">{{.Approve.Error}}</div>
      {{end}}

      <div class="mf-field">
        <div class="mf-field-row">
          <span class="mf-label">Materials to Reserve</span>
          <div class="mf-inline-links">
            <button type="button" class="mf-link-btn" data-action="approve-check-materials" {{if .Approve.Checking}}disabled{{end}}>
              {{if .Approve.Checking}}Checking stock...{{else}}Check Availability{{end}}
            </button>
            <button type="button" class="mf-link-btn" data-action="approve-add-material">+ Add Material</button>
          </div>
        </div>
        <div class="mf-mat-rows">
          {{range $idx, $row := .Approve.Materials}}
          <div class="mf-mat-row">
            <select class="mf-select" aria-label="Approve material {{$idx}}" data-field="approve.mat.id" data-index="{{$idx}}">
              <option value="">Select material...</option>
              {{range $.Materials}}
              <option value="{{.ID}}" {{if eq $row.MaterialID .ID}}selected{{end}}>{{.Name}} ({{.AvailableQty}} {{.Unit}} avail)</option>
              {{end}}
            </select>
            <input type="number" min="1" class="mf-input mf-input--qty" placeholder="Qty" aria-label="Approve quantity {{$idx}}" value="{{$row.Quantity}}" data-field="approve.mat.qty" data-index="{{$idx}}" />
            <button type="button" class="mf-icon-btn" aria-label="Remove approve material row" data-action="approve-remove-material" data-index="{{$idx}}">&times;</button>
          </div>
          {{end}}
        </div>
      </div>

      {{if .Approve.CheckError}}
      <div role="alert" class="mf-alert mf-alert--error">{{.Approve.CheckError}}</div>
      {{end}}

      {{if .Approve.CheckResult}}
      <div class="mf-check-box {{if .Approve.CheckResult.AllSufficient}}mf-check-box--ok{{else}}mf-check-box--warn{{end}}">
        <p class="mf-check-summary">
          {{if .Approve.CheckResult.AllSufficient}}All required materials are available in the vault.{{else}}Insufficient stock for one or more required materials.{{end}}
        </p>
        <ul class="mf-list">
          {{range .Approve.CheckResult.Items}}
          <li class="mf-list-item">
            <span>{{materialName $.Materials .MaterialID}}</span>
            <span class="mf-mono">
              need {{.RequestedQuantity}} / avail {{.AvailableQuantity}}
              <span class="mf-badge {{if .Sufficient}}badge--lorien{{else}}badge--crimson{{end}}">
                {{if .Sufficient}}OK{{else if not .Found}}Missing{{else}}Short{{end}}
              </span>
            </span>
          </li>
          {{end}}
        </ul>
      </div>
      {{end}}

      <div class="mf-two-col">
        <div class="mf-field">
          <label class="mf-label" for="mf-approve-quote">Quote Amount (optional)</label>
          <input id="mf-approve-quote" type="number" min="0" class="mf-input" placeholder="e.g. 2500" value="{{.Approve.QuotedAmount}}" data-field="approve.quotedAmount" />
        </div>
        <div class="mf-field">
          <label class="mf-label" for="mf-approve-cur">Currency</label>
          <input id="mf-approve-cur" type="text" maxlength="32" class="mf-input" value="{{.Approve.QuotedCurrency}}" data-field="approve.quotedCurrency" />
        </div>
      </div>

      <div class="mf-two-col">
        <div class="mf-field">
          <label class="mf-label" for="mf-approve-ttl">Reservation TTL (seconds, 0 = none)</label>
          <input id="mf-approve-ttl" type="number" min="0" class="mf-input" value="{{.Approve.TTLSeconds}}" data-field="approve.ttl" />
        </div>
        <div class="mf-field">
          <label class="mf-label" for="mf-approve-smith">Assign Smith (optional)</label>
          <select id="mf-approve-smith" class="mf-select" data-field="approve.smith">
            <option value="">Leave unassigned</option>
            {{range .ActiveSmiths}}
            <option value="{{.IdentityID}}" {{if eq $.Approve.AssignedSmithID .IdentityID}}selected{{end}}>{{.DisplayName}} ({{.Rank}} · {{.Availability}})</option>
            {{end}}
          </select>
        </div>
      </div>

      <div class="mf-modal-footer">
        <button type="button" class="mf-btn mf-btn--secondary" data-action="close-modals">Cancel</button>
        <button type="submit" class="mf-btn mf-btn--primary" {{if .Approve.Submitting}}disabled{{end}}>
          {{if .Approve.Submitting}}Reserving...{{else}}Approve &amp; Reserve{{end}}
        </button>
      </div>
    </form>
  </section>
</div>
{{end}}
`
