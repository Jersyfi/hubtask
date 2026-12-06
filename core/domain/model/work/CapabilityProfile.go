// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// Package work holds the model of what is being managed: containers, items, and the policy that
// says what each kind of item can do.
package work

import (
	"slices"

	"github.com/Jersyfi/hubtask/core/domain/model/shared"
)

// ItemType is the level of an item. Extensible by design: a new type is a new profile row and an
// adjustment to the permitted children, not a schema change and not an API change
// (domain-model.md §1).
type ItemType string

const (
	ItemTask        ItemType = "TASK"
	ItemWorkPackage ItemType = "WORK_PACKAGE"
	ItemActivity    ItemType = "ACTIVITY"
)

// Capability is one thing an item type may do. The values are the rows of the capability matrix
// in domain-model.md §2.
type Capability string

const (
	CapabilityCompletion   Capability = "COMPLETION"
	CapabilityDueDate      Capability = "DUE_DATE"
	CapabilityReminder     Capability = "REMINDER"
	CapabilityAssignment   Capability = "ASSIGNMENT"
	CapabilityMembers      Capability = "MEMBERS"
	CapabilityBucket       Capability = "BUCKET"
	CapabilityNotes        Capability = "NOTES"
	CapabilityLabels       Capability = "LABELS"
	CapabilityComments     Capability = "COMMENTS"
	CapabilityCover        Capability = "COVER"
	CapabilityAttachments  Capability = "ATTACHMENTS"
	CapabilityHistory      Capability = "HISTORY"
	CapabilityRecurrence   Capability = "RECURRENCE"
	CapabilityCustomFields Capability = "CUSTOM_FIELDS"
	// CapabilityAmount is an entry's amount - "2", "1 kg" - beside its title: what a shopping or
	// packing list carries (UC-WRK-25). Opt-in (OptIn).
	CapabilityAmount Capability = "AMOUNT"
)

// OptIn reports a capability the system offers but no collection carries unless one of its
// layers names it: Hubtask's default, and a type a layer leaves out of its fields, keep the
// behaviour from before the capability existed (domain-model.md §2).
func (c Capability) OptIn() bool { return c == CapabilityAmount }

// CapabilityProfile is what one item type may do, and what may sit underneath it.
//
// It is a policy rather than a rule, which is why it is data: the system ships defaults and a
// tenant may narrow them. Widening past the system boundary is not permitted, and the place that
// enforces that is whatever writes an override - not this type, which describes the profile in
// force rather than deciding it (domain-model.md §2).
type CapabilityProfile struct {
	Type              ItemType
	Capabilities      []Capability
	AllowedChildTypes []ItemType
	// MaxDepth is stored and answered for API compatibility; placement does not read it, the
	// hierarchy's own bound does (domain-model.md §2, L-3).
	MaxDepth int
	// Hidden are capabilities the installation carries and the entry's collection does not offer
	// (Offered.Narrow): absent from Capabilities, so a write is refused, and refused as hidden
	// rather than unsupported, because widening the collection brings them back.
	Hidden []Capability
}

// Allows reports whether the capability is active for this type. Setting a field whose capability
// is not active produces ErrCapabilityNotSupported rather than being ignored - silent ignoring is
// how a client comes to believe it stored something (domain-model.md §2).
func (p CapabilityProfile) Allows(capability Capability) bool {
	return slices.Contains(p.Capabilities, capability)
}

// AllowsChild reports whether an item of the given type may sit directly underneath one of this
// type.
func (p CapabilityProfile) AllowsChild(child ItemType) bool {
	return slices.Contains(p.AllowedChildTypes, child)
}

// Require refuses a field whose capability this type does not carry.
//
// It is the gate ADR-0006 asks for, in the one place that can produce it consistently. The
// refusal names the type and the capability rather than the field alone, because that is the
// information a client needs in order to act: `notes` is not wrong, `notes on an ACTIVITY` is,
// and the fix is to write to the work package above it instead.
//
// The field is a JSON pointer into the request, so a form can mark the input the caller filled
// in rather than the request as a whole (api-guidelines.md §6).
func (p CapabilityProfile) Require(capability Capability, field string) error {
	if p.Allows(capability) {
		return nil
	}
	if slices.Contains(p.Hidden, capability) {
		return shared.ErrCapabilityNotSupported.
			WithDetail("items.capability_hidden").
			WithParams(map[string]string{
				"item_type":  string(p.Type),
				"capability": string(capability),
			}).
			WithFields(shared.FieldError{Path: field, Code: "items.capability_hidden"})
	}
	return shared.ErrCapabilityNotSupported.
		WithDetail("items.capability_not_supported").
		WithParams(map[string]string{
			"item_type":  string(p.Type),
			"capability": string(capability),
		}).
		WithFields(shared.FieldError{Path: field, Code: "items.capability_not_supported"})
}

// HistoryIsCompact reports whether this type's history keeps the verb alone rather than the fields
// that moved with it.
//
// The capability matrix gives every type HISTORY and notes "compact history for activities"
// (domain-model.md §2), which leaves the form to be derived rather than declared - and derived from
// the matrix itself, so that a tenant narrowing a profile gets the form that goes with what it
// narrowed to. A type carrying none of the fields a diff would be about - notes, labels, comments,
// custom fields - has, apart from its title, only state a client reads off the entry: done or open,
// a date, an assignee. Recording a per-field diff of those would repeat what the reader already
// has in front of them.
//
// A capability the collection hides still counts: the form is the installation's, and a history
// whose shape changed with every switch of a collection's structure would be one nobody could read
// back across the switch.
func (p CapabilityProfile) HistoryIsCompact() bool {
	for _, capability := range []Capability{
		CapabilityNotes, CapabilityLabels, CapabilityComments, CapabilityCustomFields,
	} {
		if p.Allows(capability) || slices.Contains(p.Hidden, capability) {
			return false
		}
	}
	return true
}
