// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package catalogue_test

import (
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/Jersyfi/hubtask/core/application/catalogue"
	automationservice "github.com/Jersyfi/hubtask/core/application/service/automation"
	appshared "github.com/Jersyfi/hubtask/core/application/shared"
	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/entitlement"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	port "github.com/Jersyfi/hubtask/core/port/audit"
)

// The catalogue is a list, so what is worth testing about it is what a list can get wrong: that it
// builds, that it holds each use case once, and that reading it cannot change it. What is *in* it
// is the architecture gate's question (test/architecture/parity_test.go), which reconciles this
// list with the source tree, with cmd/server and with the router.

func TestTheCatalogueBuildsARegistry(t *testing.T) {
	registry, err := usecase.NewRegistry(nil, catalogue.Descriptors()...)
	if err != nil {
		// The registry refuses an incomplete entry - a missing summary, a missing audit
		// declaration, a missing handler - so this failing means a use case would stop the server
		// at startup rather than being caught here.
		t.Fatalf("the catalogue does not build: %v", err)
	}
	if len(registry.All()) != len(catalogue.Descriptors()) {
		t.Errorf("%d of %d use cases reached the registry",
			len(registry.All()), len(catalogue.Descriptors()))
	}
}

func TestEveryUseCaseAppearsOnce(t *testing.T) {
	seen := map[string]int{}
	for _, descriptor := range catalogue.Descriptors() {
		seen[descriptor.Name]++
	}
	for name, times := range seen {
		if times != 1 {
			t.Errorf("%s is in the catalogue %d times", name, times)
		}
	}
}

// Reading the catalogue must not be able to change it. Two callers read it - a gate and the event
// matrix generator - and one that sorted the slice in place would change what the other saw.
func TestReadingTheCatalogueDoesNotChangeIt(t *testing.T) {
	first := catalogue.Descriptors()
	if len(first) == 0 {
		t.Fatal("the catalogue is empty")
	}

	first[0] = usecase.Descriptor{Name: "Tampered"}

	if catalogue.Descriptors()[0].Name == "Tampered" {
		t.Error("a caller changed the catalogue by reading it")
	}
}

// Scopes is derived rather than written down, so what is worth testing is the derivation: that it
// is the descriptors' own set, sorted, without repeats, and without the empty scope an operation
// that needs none declares.
func TestScopesAreTheDescriptorsOwnSetSortedAndUnique(t *testing.T) {
	scopes := catalogue.Scopes()
	if len(scopes) == 0 {
		t.Fatal("the build declares no scope at all")
	}
	if !slices.IsSorted(scopes) {
		t.Errorf("the scopes are not sorted: %v", scopes)
	}

	seen := map[string]bool{}
	for _, scope := range scopes {
		if scope == "" {
			t.Error("the empty scope is in the list; an operation that needs none declares it")
		}
		if seen[scope] {
			t.Errorf("%s appears twice", scope)
		}
		seen[scope] = true
	}

	// Every scope a use case asks for has to be one a token can be minted with. The reverse is
	// what CreateAccessToken refuses: a name nothing checks is a bound nothing applies.
	for _, descriptor := range catalogue.Descriptors() {
		if descriptor.TokenScope != "" && !seen[descriptor.TokenScope] {
			t.Errorf("%s needs %s, which no token could carry",
				descriptor.Name, descriptor.TokenScope)
		}
	}
}

// Sessions never carry the control plane (identity.md §15.4), nor the agent capability:
// whatever this build declares, SessionScopes leaves those two out - and changes nothing
// else.
// The action kinds the manifest answers are exactly the ones the rule writer accepts: one name
// per use case, sorted, and each resolvable through the lookup the writer uses.
func TestAutomationActionsAreTheDescriptorsOwnKindsSortedAndUnique(t *testing.T) {
	actions := catalogue.AutomationActions()
	if len(actions) != len(catalogue.Descriptors()) {
		t.Fatalf("%d actions for %d use cases", len(actions), len(catalogue.Descriptors()))
	}
	if !slices.IsSorted(actions) {
		t.Errorf("the actions are not sorted: %v", actions)
	}

	registry, err := usecase.NewRegistry(nil, catalogue.Descriptors()...)
	if err != nil {
		t.Fatalf("building the registry: %v", err)
	}
	seen := map[string]bool{}
	for _, action := range actions {
		if seen[action] {
			t.Errorf("%s appears twice", action)
		}
		seen[action] = true
		if _, found := registry.ByAutomationAction(action); !found {
			t.Errorf("the manifest would offer %s, which the rule writer refuses", action)
		}
	}
	if !seen["CREATE_CONTAINER"] {
		t.Error("CREATE_CONTAINER is not in the list; the derivation is broken")
	}
}

func TestSessionScopesLeaveOutTheControlPlaneAndTheAgentCapability(t *testing.T) {
	session := catalogue.SessionScopes()
	for _, scope := range session {
		if strings.HasPrefix(scope, "admin:") {
			t.Errorf("a session carries %q", scope)
		}
		// A session is a person at a keyboard, never an actor this system calls an agent - so the
		// scope would be one a session could carry and nothing would ever read.
		if scope == usecase.AgentDestructiveScope {
			t.Errorf("a session carries %q", scope)
		}
	}

	kept := make(map[string]bool, len(session))
	for _, scope := range session {
		kept[scope] = true
	}
	for _, scope := range catalogue.Scopes() {
		if strings.HasPrefix(scope, "admin:") || scope == usecase.AgentDestructiveScope {
			continue
		}
		if !kept[scope] {
			t.Errorf("SessionScopes dropped %q, which is neither the control plane's nor the agent's", scope)
		}
	}
}

// The agent capability is mintable. A scope a token cannot be created with is a guardrail nobody
// can switch off, which sounds safe and means the feature does not exist: every destructive use
// case would be permanently closed to agents, and the first person to notice would work around it.
func TestTheAgentCapabilityCanBeMinted(t *testing.T) {
	if !slices.Contains(catalogue.Scopes(), usecase.AgentDestructiveScope) {
		t.Errorf("%q is not a scope a token can be minted with", usecase.AgentDestructiveScope)
	}
}

// UC-AGT-06 check 3: the per-section apply scopes are minted like any scope - CreateAccessToken
// and the consent screen take what Scopes declares - and each is named on the consent screen
// (test/architecture/consentscopes_test.go holds the wording).
func TestTheSectionApplyScopesCanBeMinted(t *testing.T) {
	scopes := catalogue.Scopes()
	for _, want := range []string{"config:apply:types", "config:apply:workflows", "config:apply:settings"} {
		if !slices.Contains(scopes, want) {
			t.Errorf("%q is not a scope a token can be minted with", want)
		}
	}
}

// A hint can never say safe where the server would say no. `readOnlyHint` and
// `destructiveHint` are what an agent's client decides whether to ask for confirmation on, so a
// descriptor claiming both would be one whose client asks nothing and whose server refuses.
func TestNoDescriptorIsBothReadOnlyAndDestructive(t *testing.T) {
	for _, descriptor := range catalogue.Descriptors() {
		if descriptor.ReadOnly && descriptor.Destructive {
			t.Errorf("%s is announced as read-only and enforced as destructive", descriptor.Name)
		}
	}
}

// Every descriptor marked destructive is closed to an agent, rather than one example of one.
//
// What this catches is the use case somebody adds next: it goes in the catalogue, it is marked, and
// it is closed - with nothing for anybody to remember. And the other direction too, because a
// guardrail that also refused ordinary reads would be one somebody switches off wholesale.
func TestEveryDestructiveUseCaseIsClosedToAnAgent(t *testing.T) {
	agent := appshared.ActorContext{
		Kind:      appshared.ActorAIAgent,
		TenantID:  shared.MustParseID("0192f000-0000-7000-8000-00000000000a"),
		AccountID: shared.MustParseID("0192f000-0000-7000-8000-00000000000d"),
		Scopes:    []string{"items:write"},
	}
	permitted := agent
	permitted.Scopes = append(slices.Clone(agent.Scopes), usecase.AgentDestructiveScope)

	destructive := 0
	for _, descriptor := range catalogue.Descriptors() {
		if !descriptor.Destructive {
			if err := descriptor.PermitAgent(agent); err != nil {
				t.Errorf("%s is not destructive and was refused: %v", descriptor.Name, err)
			}
			continue
		}
		destructive++

		if err := descriptor.PermitAgent(agent); err == nil {
			t.Errorf("%s is destructive and open to an agent that holds no capability", descriptor.Name)
		}
		if err := descriptor.PermitAgent(permitted); err != nil {
			t.Errorf("%s is closed to an agent that holds the capability: %v", descriptor.Name, err)
		}
	}

	// A catalogue with nothing destructive in it would make every assertion above vacuous.
	if destructive == 0 {
		t.Fatal("no descriptor is marked destructive, so this test proved nothing")
	}
	t.Logf("%d destructive use cases are closed to an agent by default", destructive)
}

// The check's table from a parameter's name to what it names (ADR-0060) is held to the catalogue
// in one direction: every name in it is a field some use case declares with kind `id`, so a
// rename the table missed fails here by name rather than resolving nothing for ever. The other
// direction is deliberately not asserted - most `id` fields are the run's to supply.
func TestEveryReferenceFieldIsDeclaredAsAnIdentifierBySomeUseCase(t *testing.T) {
	declared := map[string]bool{}
	for _, descriptor := range catalogue.Descriptors() {
		for _, field := range descriptor.Input {
			if field.Kind == usecase.KindID {
				declared[field.Name] = true
			}
		}
	}
	for name := range automationservice.ReferenceFields() {
		if !declared[name] {
			t.Errorf("the check would resolve %q, which no use case declares as an identifier", name)
		}
	}
}

// The fields the manifest publishes per action are the use case's own declaration: one
// entry per action kind - the same key set as AutomationActions, so a client never meets a kind
// it has no form for - and each entry equal to what the descriptor declares, which is also what
// the MCP tool schema is derived from. A kind that takes nothing maps to an empty slice.
func TestAutomationActionFieldsAreTheDescriptorsOwnInputs(t *testing.T) {
	fields := catalogue.AutomationActionFields()
	actions := catalogue.AutomationActions()
	if len(fields) != len(actions) {
		t.Fatalf("%d field entries for %d actions", len(fields), len(actions))
	}
	for _, action := range actions {
		declared, present := fields[action]
		if !present {
			t.Errorf("%s has no fields entry", action)
			continue
		}
		if declared == nil {
			t.Errorf("%s maps to nil rather than an empty slice", action)
		}
	}
	for _, descriptor := range catalogue.Descriptors() {
		declared := fields[descriptor.AutomationAction()]
		if len(declared) != len(descriptor.Input) {
			t.Errorf("%s publishes %d fields, declares %d", descriptor.Name, len(declared), len(descriptor.Input))
			continue
		}
		for index, field := range descriptor.Input {
			if declared[index].Name != field.Name || declared[index].Kind != field.Kind ||
				declared[index].Required != field.Required || !slices.Equal(declared[index].Enum, field.Enum) {
				t.Errorf("%s field %d is published as %+v, declared %+v", descriptor.Name, index, declared[index], field)
			}
		}
	}
	// A copy, not the descriptor's own slice: a caller that sorted or appended must not reach into
	// the catalogue.
	first := catalogue.Descriptors()[0]
	published := catalogue.AutomationActionFields()[first.AutomationAction()]
	if len(published) > 0 {
		published[0].Name = "changed"
		if catalogue.Descriptors()[0].Input[0].Name == "changed" {
			t.Error("the published fields alias the descriptor's declaration")
		}
	}
}

// The caller's plumbing is marked wherever it is declared: a caller-minted identifier, a
// version read for If-Match, a reserved switch. The three names carry the same meaning in every
// use case, so a descriptor that declares one unmarked is a form that would ask a rule's writer
// about If-Match headers - which is what the second F8 walk read. And a string the description
// calls RFC 3339 says so as a format, or a form draws a date as a text field.
func TestPlumbingAndDatesAreMarkedOnEveryDescriptor(t *testing.T) {
	for _, descriptor := range catalogue.Descriptors() {
		for _, field := range descriptor.Input {
			switch field.Name {
			case "expected_version", "cascade_children":
				if !field.CallerOnly {
					t.Errorf("%s declares %s without CallerOnly", descriptor.Name, field.Name)
				}
			case "id":
				if field.Kind == usecase.KindID && !field.CallerOnly {
					t.Errorf("%s declares a caller-minted id without CallerOnly", descriptor.Name)
				}
			}
			if strings.Contains(field.Description, "RFC 3339") && field.Kind == usecase.KindString &&
				field.Format != usecase.FormatDateTime {
				t.Errorf("%s.%s is described as RFC 3339 and has no date-time format", descriptor.Name, field.Name)
			}
			if field.Format != "" && field.Kind != usecase.KindString {
				t.Errorf("%s.%s has a format and is not a string", descriptor.Name, field.Name)
			}
		}
	}
}

// The summaries are the descriptors' own, one per action kind - the same key set as the actions,
// so a catalogue in a rule editor never meets a kind it has no sentence for.
func TestAutomationActionSummariesAreTheDescriptorsOwn(t *testing.T) {
	summaries := catalogue.AutomationActionSummaries()
	actions := catalogue.AutomationActions()
	if len(summaries) != len(actions) {
		t.Fatalf("%d summaries for %d actions", len(summaries), len(actions))
	}
	for _, descriptor := range catalogue.Descriptors() {
		summary, present := summaries[descriptor.AutomationAction()]
		if !present {
			t.Errorf("%s has no summary entry", descriptor.Name)
			continue
		}
		if summary != descriptor.Summary {
			t.Errorf("%s is summarised as %q, declares %q", descriptor.Name, summary, descriptor.Summary)
		}
		if strings.TrimSpace(summary) == "" {
			t.Errorf("%s declares an empty summary; the catalogue would show its name alone", descriptor.Name)
		}
	}
}

// A rename is checked against what the catalogue declares: every current name in the table
// of renamed actions is an action a use case writes, and no use case writes a former one - a former
// name written again would be two actions under one name, which the table exists to prevent.
func TestRenamedActionsAgreeWithTheCatalogue(t *testing.T) {
	declared := map[port.Action]bool{}
	for _, descriptor := range catalogue.Descriptors() {
		declared[descriptor.Audit.Action] = true
	}
	for current, former := range port.Renamed() {
		if !declared[current] {
			t.Errorf("%s is renamed from %s, and no use case writes it", current, former)
		}
		if declared[former] {
			t.Errorf("%s was renamed to %s, and a use case still writes the old name", former, current)
		}
	}
}

// What a plan can leave out reaches exactly the operations that draft, create, change, switch on, run or
// send its feature (multi-tenancy.md §4.2) - a rule's dry run among them, which reads nothing it
// keeps but runs the rule - never an act that removes, and nothing outside the three features
// (UC-INS-13 checks 4 and 5).
func TestTheOperationsAPlanCanLeaveOutAreExactlyThese(t *testing.T) {
	want := map[string]entitlement.Feature{
		"CreateRule": entitlement.AutomationRules, "UpdateRule": entitlement.AutomationRules,
		"EnableRule": entitlement.AutomationRules, "TriggerRuleManually": entitlement.AutomationRules,
		"ReplayRuleRun": entitlement.AutomationRules, "TestRule": entitlement.AutomationRules,
		"DescribeRule":              entitlement.AutomationRules,
		"CreateWebhookSubscription": entitlement.Webhooks, "SendWebhook": entitlement.Webhooks,
		"ReplayWebhookDelivery":          entitlement.Webhooks,
		"ConfigureIdentityProvider":      entitlement.OwnSignInProviders,
		"ConfigureFirstIdentityProvider": entitlement.OwnSignInProviders,
		// An LDAP directory is an own sign-in provider (third answers 6).
		"ConfigureLdapDirectory": entitlement.OwnSignInProviders,
		"SyncLdapDirectory":      entitlement.OwnSignInProviders,
	}
	got := map[string]entitlement.Feature{}
	for _, descriptor := range catalogue.Descriptors() {
		if descriptor.Entitlement == "" {
			continue
		}
		got[descriptor.Name] = descriptor.Entitlement
		if descriptor.Destructive {
			t.Errorf("%s removes, and a plan cannot reach that", descriptor.Name)
		}
	}
	if !maps.Equal(got, want) {
		t.Errorf("the operations a plan leaves out are %v, want %v", got, want)
	}
}

// F-7: a use case declares the catalogue permission it asks for, which *who may do what* and *view
// as* read. The declarations grow towards every use case; the bound only falls, so a new use case
// declares one or names why it cannot. The 169 left ask none of the catalogue at their place: the
// installation's (admin, sealing, legal holds), a person's own (sign-in, sessions, tokens, devices,
// consent, their AI position, their own settings), an open read of the workspace's vocabulary, one decided per entry
// (exports, bulk changes, AI acts on an entry), or one asking only under a condition (a shared view,
// a service account's token). The time module's twenty are a person's own time - their records,
// a record's history, timer and week - or ask APPROVE_TIME only of other people's time
// (UC-TIM-01 ... 05); its seven more are a person's own capacity and absences, asking
// MANAGE_MEMBERS or APPROVE_TIME only of another person's, and the shared calendar of absences
// every member reads (UC-TIM-06, 07). The
// two of a view as somebody that ask none are a session's own: reading and ending its view (UC-ID-29).
// The three of a person's notes are their own: the pages shared with them, their personal space and
// its daily note (UC-DOC-07, UC-DOC-08). The five of approvals are a person's own or decided per
// approval: deciding one the reader is an approver of, their waiting list, and their delegation
// set, read and ended (UC-SVC-09, UC-SVC-10). The four of a calendar push are a person's own: their
// feed written into their own calendar, listed, connected and taken off (UC-INT-16). The six of a
// file store connection are a person's own sign-in to their own files (UC-INT-17). Planning the
// installation's level is the installation's, as reading it is (accepted.md D). The installation's
// dead letters, listed and requeued, are its operator's (UC-INS-12), as the list of workspaces near a
// quota is. Locating a connector's
// provider return is anonymous, as locating a sign-in's is. Resolving many names at once is
// GetAccount's batch and, like it, open to every member; so are listing the groups and reading one. Clearing one's own undeliverable mark is
// one's own, as renaming oneself is. The running sprints a person is in are judged per sprint on one
// of their own entries in it (UC-WRK-34). The twelve of a workspace's address are decided inside: a
// change, an own domain and its main address by the owner's role or the operator's register, the
// notices and the device's list are a person's own (UC-INS-15, UC-INS-19, UC-ID-25). The deadlines a
// handler kept are their own entries' (UC-SVC-02 check 15). Confirming the notice of an emergency
// access is a person's own, decided by the record that told them (UC-ID-16 check 10). The workspace's name and
// look are any member's, as the names behind identifiers are (UC-INS-22 checks 5 and 9). The
// workspace's levels are any member's to read, as its entry types are: every create offers from
// them (UC-WRK-47). Writing again the cases of a rewound period is the installation's operator's,
// as carrying out its erasures again is (backup-restore.md §8.5).
const undeclaredPermissionsAtMost = 225

func TestTheDeclaredPermissionsOnlyGrow(t *testing.T) {
	undeclared := 0
	for _, descriptor := range catalogue.Descriptors() {
		if descriptor.Permission == "" {
			undeclared++
		}
	}
	if undeclared > undeclaredPermissionsAtMost {
		t.Fatalf("%d use cases declare no permission, at most %d may", undeclared, undeclaredPermissionsAtMost)
	}
}
