// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package rest

import (
	"net/http"

	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/shared/correlation"
	"github.com/Jersyfi/hubtask/presentation/openapi"
)

// pending answers every operation the specification declares and this installation does not serve
// yet. RestController embeds it and overrides one method per use case it serves, so this file is
// the visible remainder of the contract: what is still missing is a list, not a guess.
//
// The routes are registered all the same. That is what lets the contract test compare the router
// against api/openapi.yaml as a whole (ADR-0004), and it keeps the metric labels bounded to the
// route templates the specification defines rather than to whatever a client asks for
// (observability-reliability.md §3.2).
type pending struct{}

var _ openapi.ServerInterface = pending{}

// notAvailable is the answer: 404 with the detail code saying which kind of 404 it is.
//
// Not 501. The status mapping in api-guidelines.md §6 knows no 501, and an adapter does not get
// to invent a contract status - a client that reads `not_found` treats the resource as absent,
// which is exactly what it is on this installation. The detail code separates "not built yet"
// from "no such object" for anyone debugging.
func notAvailable(w http.ResponseWriter, r *http.Request) {
	WriteProblem(w, shared.ErrNotFound.WithDetail("route.operation_not_available"),
		correlation.RequestIDFrom(r.Context()))
}

// The identity operations. Where RestController does not override one, the route exists because
// the contract declares it, and answers that this installation does not serve it yet.
func (pending) InviteAccount(w http.ResponseWriter, r *http.Request, _ openapi.InviteAccountParams) {
	notAvailable(w, r)
}

func (pending) CreateManagedAccount(
	w http.ResponseWriter, r *http.Request, _ openapi.CreateManagedAccountParams,
) {
	notAvailable(w, r)
}

func (pending) RenewInvitation(
	w http.ResponseWriter, r *http.Request, _ openapi.AccountId, _ openapi.RenewInvitationParams,
) {
	notAvailable(w, r)
}

func (pending) GetOwnAccount(w http.ResponseWriter, r *http.Request) {
	notAvailable(w, r)
}

func (pending) SetOwnAvatar(w http.ResponseWriter, r *http.Request) {
	notAvailable(w, r)
}

func (pending) RemoveOwnAvatar(w http.ResponseWriter, r *http.Request) {
	notAvailable(w, r)
}

// GetAccount is overridden by RestController, for the reason given at CreateContainer.
func (pending) GetAccount(w http.ResponseWriter, r *http.Request, _ openapi.AccountId) {
	notAvailable(w, r)
}

func (pending) ResolveAccounts(w http.ResponseWriter, r *http.Request) {
	notAvailable(w, r)
}

func (pending) ReadInvitationDeliveries(w http.ResponseWriter, r *http.Request) {
	notAvailable(w, r)
}

func (pending) ReadSignInDetails(w http.ResponseWriter, r *http.Request) {
	notAvailable(w, r)
}

func (pending) UpdateAccountPreferences(w http.ResponseWriter, r *http.Request, _ openapi.AccountId) {
	notAvailable(w, r)
}

func (pending) UpdateOwnAccount(w http.ResponseWriter, r *http.Request) {
	notAvailable(w, r)
}

// PreviewContainerMove is overridden by RestController, for the reason given at CreateContainer.
func (pending) PreviewContainerMove(w http.ResponseWriter, r *http.Request, _ openapi.ContainerId) {
	notAvailable(w, r)
}

// MoveWhiteboard is overridden by RestController, for the reason given at CreateContainer.
func (pending) MoveWhiteboard(w http.ResponseWriter, r *http.Request, _ openapi.WhiteboardId, _ openapi.MoveWhiteboardParams) {
	notAvailable(w, r)
}

// ListHubQueues is overridden by RestController, for the reason given at CreateContainer.
func (pending) ListHubQueues(w http.ResponseWriter, r *http.Request, _ openapi.HubId) {
	notAvailable(w, r)
}

// ListStars and ReplaceStars are overridden by RestController, for the reason given at
// CreateContainer.
func (pending) ListStars(w http.ResponseWriter, r *http.Request, _ openapi.AccountId) {
	notAvailable(w, r)
}

func (pending) ReplaceStars(w http.ResponseWriter, r *http.Request, _ openapi.AccountId, _ openapi.ReplaceStarsParams) {
	notAvailable(w, r)
}

// ListNotificationPreferences and SetNotificationPreference are overridden by RestController, for
// the reason given at CreateContainer.
func (pending) ListNotificationPreferences(w http.ResponseWriter, r *http.Request, _ openapi.AccountId) {
	notAvailable(w, r)
}

func (pending) SetNotificationPreference(w http.ResponseWriter, r *http.Request, _ openapi.AccountId, _ string, _ string) {
	notAvailable(w, r)
}

// ListMemberships, ListGroups and GetGroup are overridden by RestController, for the reason given
// at CreateContainer.
func (pending) ListMemberships(w http.ResponseWriter, r *http.Request, _ openapi.ListMembershipsParams) {
	notAvailable(w, r)
}

func (pending) ListGroups(w http.ResponseWriter, r *http.Request, _ openapi.ListGroupsParams) {
	notAvailable(w, r)
}

func (pending) GetGroup(w http.ResponseWriter, r *http.Request, _ openapi.GroupId) {
	notAvailable(w, r)
}

func (pending) GrantMembership(w http.ResponseWriter, r *http.Request, _ openapi.GrantMembershipParams) {
	notAvailable(w, r)
}

func (pending) RevokeMembership(w http.ResponseWriter, r *http.Request, _ openapi.MembershipId, _ openapi.RevokeMembershipParams) {
	notAvailable(w, r)
}

func (pending) CreateGroup(w http.ResponseWriter, r *http.Request, _ openapi.CreateGroupParams) {
	notAvailable(w, r)
}

func (pending) UpdateGroup(w http.ResponseWriter, r *http.Request, _ openapi.GroupId, _ openapi.UpdateGroupParams) {
	notAvailable(w, r)
}

func (pending) DeleteGroup(w http.ResponseWriter, r *http.Request, _ openapi.GroupId, _ openapi.DeleteGroupParams) {
	notAvailable(w, r)
}

// The session operations, for the reason given at InviteAccount.
func (pending) SignIn(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }

func (pending) RefreshSession(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }

func (pending) ListSessions(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }

func (pending) RevokeSession(w http.ResponseWriter, r *http.Request, _ openapi.SessionId) {
	notAvailable(w, r)
}

func (pending) RevokeAllSessions(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }

// Sign out everywhere else: served by RestController.
func (pending) RevokeOtherSessions(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }

func (pending) RedeemInvitation(w http.ResponseWriter, r *http.Request)  { notAvailable(w, r) }
func (pending) SetUpInstallation(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }

// The sign-in surface of ADR-0068.
func (pending) GetSignInRules(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }

func (pending) GetWorkspacePicture(
	w http.ResponseWriter, r *http.Request, _ openapi.MediaId, _ openapi.GetWorkspacePictureParams,
) {
	notAvailable(w, r)
}

func (pending) ChangePassword(w http.ResponseWriter, r *http.Request, _ openapi.ChangePasswordParams) {
	notAvailable(w, r)
}

func (pending) CheckPassword(w http.ResponseWriter, r *http.Request, _ openapi.CheckPasswordParams) {
	notAvailable(w, r)
}

func (pending) ForgetPassword(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }

func (pending) ResetPassword(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }

func (pending) SetPasswordAndSignIn(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }

// The instance layer of ADR-0070.
func (pending) ReadInstanceSettings(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }
func (pending) PlanInstanceSettings(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }
func (pending) WriteInstanceSettings(w http.ResponseWriter, r *http.Request, _ openapi.WriteInstanceSettingsParams) {
	notAvailable(w, r)
}
func (pending) ListOperators(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }

func (pending) ElevateSession(w http.ResponseWriter, r *http.Request, _ openapi.ElevateSessionParams) {
	notAvailable(w, r)
}
func (pending) AddOperator(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }

func (pending) RemoveOperator(w http.ResponseWriter, r *http.Request, _ openapi.AccountId) {
	notAvailable(w, r)
}

func (pending) RegenerateRecoveryCodes(
	w http.ResponseWriter, r *http.Request, _ openapi.RegenerateRecoveryCodesParams,
) {
	notAvailable(w, r)
}

// The MFA operations.
func (pending) CompleteSignIn(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }

func (pending) CompleteLink(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }

func (pending) AgreeToTerms(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }

func (pending) InspectInvitation(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }

func (pending) EnrollTotp(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }

func (pending) ConfirmTotp(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }

func (pending) DisableTotp(w http.ResponseWriter, r *http.Request, _ openapi.DisableTotpParams) {
	notAvailable(w, r)
}

func (pending) StartProviderStepUp(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }

func (pending) StartAuthenticatorReplacement(
	w http.ResponseWriter, r *http.Request, _ openapi.StartAuthenticatorReplacementParams,
) {
	notAvailable(w, r)
}

func (pending) ConfirmAuthenticatorReplacement(w http.ResponseWriter, r *http.Request) {
	notAvailable(w, r)
}

func (pending) StepUp(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }

// The keyring's census and the re-seal (ADR-0045).
func (pending) ReadEncryptionStatus(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }

func (pending) ResealSecrets(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }

// The control plane.
func (pending) ListTenants(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }

func (pending) ProvisionTenant(w http.ResponseWriter, r *http.Request, _ openapi.ProvisionTenantParams) {
	notAvailable(w, r)
}

// One workspace, its reference, and the query a platform finds workspaces with (§4.3).
func (pending) ReadTenant(w http.ResponseWriter, r *http.Request, _ openapi.AdminTenantId) {
	notAvailable(w, r)
}

func (pending) UpdateTenant(
	w http.ResponseWriter, r *http.Request, _ openapi.AdminTenantId, _ openapi.UpdateTenantParams,
) {
	notAvailable(w, r)
}

func (pending) QueryTenants(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }

// The plans (multi-tenancy.md §4.2).
func (pending) ListPlans(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }

func (pending) CreatePlan(w http.ResponseWriter, r *http.Request, _ openapi.CreatePlanParams) {
	notAvailable(w, r)
}

func (pending) ReadPlan(w http.ResponseWriter, r *http.Request, _ string) { notAvailable(w, r) }

func (pending) ChangePlan(w http.ResponseWriter, r *http.Request, _ string, _ openapi.ChangePlanParams) {
	notAvailable(w, r)
}

func (pending) RemovePlan(w http.ResponseWriter, r *http.Request, _ string) { notAvailable(w, r) }

func (pending) MoveTenantPlan(
	w http.ResponseWriter, r *http.Request, _ openapi.AdminTenantId, _ openapi.MoveTenantPlanParams,
) {
	notAvailable(w, r)
}

func (pending) SuspendTenant(w http.ResponseWriter, r *http.Request, _ openapi.AdminTenantId) {
	notAvailable(w, r)
}

func (pending) ResumeTenant(w http.ResponseWriter, r *http.Request, _ openapi.AdminTenantId) {
	notAvailable(w, r)
}

func (pending) CancelTenantDeletion(w http.ResponseWriter, r *http.Request, _ openapi.AdminTenantId) {
	notAvailable(w, r)
}

func (pending) RequestTenantDeletion(w http.ResponseWriter, r *http.Request, _ openapi.AdminTenantId, _ openapi.RequestTenantDeletionParams) {
	notAvailable(w, r)
}

// An operator's opening of the password for one workspace.
func (pending) OpenTenantPassword(w http.ResponseWriter, r *http.Request, _ openapi.AdminTenantId, _ openapi.OpenTenantPasswordParams) {
	notAvailable(w, r)
}

// ReplaceLegalHolds is overridden by RestController, for the reason given at CreateContainer.
func (pending) ReplaceLegalHolds(w http.ResponseWriter, r *http.Request, _ openapi.AdminTenantId) {
	notAvailable(w, r)
}

// ReapplyErasures is overridden by RestController, for the reason given at CreateContainer.
func (pending) ReapplyErasures(w http.ResponseWriter, r *http.Request, _ openapi.AdminTenantId, _ openapi.ReapplyErasuresParams) {
	notAvailable(w, r)
}

// ReplaceCases is overridden by RestController, for the reason given at CreateContainer.
func (pending) ReplaceCases(w http.ResponseWriter, r *http.Request, _ openapi.AdminTenantId, _ openapi.ReplaceCasesParams) {
	notAvailable(w, r)
}

func (pending) CloseTenantPassword(w http.ResponseWriter, r *http.Request, _ openapi.AdminTenantId) {
	notAvailable(w, r)
}

// The tenant export.
func (pending) ExportTenant(w http.ResponseWriter, r *http.Request, _ openapi.AdminTenantId) {
	notAvailable(w, r)
}

// The workspace's own view of itself. Overridden by RestController, for the reason
// given at CreateContainer.
func (pending) ReadWorkspace(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }

func (pending) UpdateWorkspace(w http.ResponseWriter, r *http.Request, _ openapi.UpdateWorkspaceParams) {
	notAvailable(w, r)
}

// The configuration lifecycle. All six are overridden by RestController, for the reason
// given at CreateContainer: the route exists because the contract declares it, and the pending set
// is what the contract test compares the router against.
func (pending) ListBackupSchedules(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }

func (pending) UpdateBackupSchedule(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID, _ openapi.UpdateBackupScheduleParams) {
	notAvailable(w, r)
}

func (pending) DeleteBackupSchedule(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID) {
	notAvailable(w, r)
}

func (pending) DeleteBackupTarget(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID) {
	notAvailable(w, r)
}

func (pending) UpdateRetentionPolicy(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID, _ openapi.UpdateRetentionPolicyParams) {
	notAvailable(w, r)
}

func (pending) DeleteRetentionPolicy(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID) {
	notAvailable(w, r)
}

// The quota surface.
func (pending) ReadQuotas(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }

func (pending) UpdateTenantQuotas(w http.ResponseWriter, r *http.Request, _ openapi.AdminTenantId) {
	notAvailable(w, r)
}

// The OAuth2 provider.
func (pending) ListOauthClients(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }

func (pending) ReadOauthClient(w http.ResponseWriter, r *http.Request, _ openapi.OauthClientId) {
	notAvailable(w, r)
}

func (pending) RegisterOauthClient(w http.ResponseWriter, r *http.Request, _ openapi.RegisterOauthClientParams) {
	notAvailable(w, r)
}

func (pending) DeleteOauthClient(w http.ResponseWriter, r *http.Request, _ openapi.OauthClientId) {
	notAvailable(w, r)
}

func (pending) AuthorizeOauthClient(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }

func (pending) ExchangeOauthCode(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }

func (pending) ListOauthGrants(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }

func (pending) RevokeOauthGrant(w http.ResponseWriter, r *http.Request, _ openapi.OauthGrantId) {
	notAvailable(w, r)
}

// The five credential operations. All of them are overridden by RestController; they stay
// here because the compile-time check above needs every method of the interface.
func (pending) ListAccessTokens(w http.ResponseWriter, r *http.Request, _ openapi.ListAccessTokensParams) {
	notAvailable(w, r)
}

func (pending) CreateAccessToken(w http.ResponseWriter, r *http.Request, _ openapi.CreateAccessTokenParams) {
	notAvailable(w, r)
}

func (pending) RevokeAccessToken(w http.ResponseWriter, r *http.Request, _ openapi.TokenId) {
	notAvailable(w, r)
}

func (pending) ListServiceAccounts(w http.ResponseWriter, r *http.Request) {
	notAvailable(w, r)
}

// The webhook subscriptions. All eight are overridden by RestController; they stay here
// because the compile-time check above needs every method of the interface.
func (pending) ListWebhookSubscriptions(w http.ResponseWriter, r *http.Request) {
	notAvailable(w, r)
}

func (pending) CreateWebhookSubscription(w http.ResponseWriter, r *http.Request, _ openapi.CreateWebhookSubscriptionParams) {
	notAvailable(w, r)
}

func (pending) GetWebhookSubscription(w http.ResponseWriter, r *http.Request, _ openapi.WebhookId) {
	notAvailable(w, r)
}

func (pending) UpdateWebhookSubscription(w http.ResponseWriter, r *http.Request, _ openapi.WebhookId, _ openapi.UpdateWebhookSubscriptionParams) {
	notAvailable(w, r)
}

func (pending) DeleteWebhookSubscription(w http.ResponseWriter, r *http.Request, _ openapi.WebhookId) {
	notAvailable(w, r)
}

func (pending) ListWebhookDeliveries(w http.ResponseWriter, r *http.Request, _ openapi.WebhookId, _ openapi.ListWebhookDeliveriesParams) {
	notAvailable(w, r)
}

func (pending) ReplayWebhookDelivery(w http.ResponseWriter, r *http.Request, _ openapi.WebhookId, _ openapi.DeliveryId) {
	notAvailable(w, r)
}

func (pending) RotateWebhookSecret(w http.ResponseWriter, r *http.Request, _ openapi.WebhookId, _ openapi.RotateWebhookSecretParams) {
	notAvailable(w, r)
}

func (pending) SendWebhook(w http.ResponseWriter, r *http.Request, _ openapi.WebhookId) {
	notAvailable(w, r)
}

//nolint:revive // the method name is oapi-codegen's, derived from the operationId.
func (pending) HttpRequest(w http.ResponseWriter, r *http.Request) {
	notAvailable(w, r)
}

// The automation rules. RestController overrides every one of them; they are here because pending
// implements the whole interface, which is what lets the contract test compare the router against
// the specification as a whole.
func (pending) ListRules(w http.ResponseWriter, r *http.Request, _ openapi.ListRulesParams) {
	notAvailable(w, r)
}

func (pending) CreateRule(w http.ResponseWriter, r *http.Request, _ openapi.CreateRuleParams) {
	notAvailable(w, r)
}

func (pending) GetRule(w http.ResponseWriter, r *http.Request, _ openapi.RuleId) {
	notAvailable(w, r)
}

func (pending) UpdateRule(w http.ResponseWriter, r *http.Request, _ openapi.RuleId) {
	notAvailable(w, r)
}

func (pending) DeleteRule(w http.ResponseWriter, r *http.Request, _ openapi.RuleId) {
	notAvailable(w, r)
}

func (pending) EnableRule(w http.ResponseWriter, r *http.Request, _ openapi.RuleId, _ openapi.EnableRuleParams) {
	notAvailable(w, r)
}

func (pending) DisableRule(w http.ResponseWriter, r *http.Request, _ openapi.RuleId, _ openapi.DisableRuleParams) {
	notAvailable(w, r)
}

// CheckRules is overridden by RestController, for the reason given at CreateContainer.
func (pending) CheckRules(w http.ResponseWriter, r *http.Request) {
	notAvailable(w, r)
}

func (pending) TestRule(w http.ResponseWriter, r *http.Request) {
	notAvailable(w, r)
}

func (pending) DescribeRule(w http.ResponseWriter, r *http.Request, _ openapi.DescribeRuleParams) {
	notAvailable(w, r)
}

func (pending) MakeEntries(
	w http.ResponseWriter, r *http.Request, _ openapi.ContainerId, _ openapi.MakeEntriesParams,
) {
	notAvailable(w, r)
}

func (pending) AskWorkspace(w http.ResponseWriter, r *http.Request, _ openapi.AskWorkspaceParams) {
	notAvailable(w, r)
}

// The jumble. RestController overrides them as the steps land.
func (pending) ListJumbleEntries(w http.ResponseWriter, r *http.Request, _ openapi.ListJumbleEntriesParams) {
	notAvailable(w, r)
}

func (pending) ListJumbleDestinations(w http.ResponseWriter, r *http.Request, _ openapi.ListJumbleDestinationsParams) {
	notAvailable(w, r)
}

func (pending) GetJumbleEntry(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID) {
	notAvailable(w, r)
}

func (pending) SubmitJumbleEntry(w http.ResponseWriter, r *http.Request, _ openapi.SubmitJumbleEntryParams) {
	notAvailable(w, r)
}

func (pending) ConvertJumbleEntry(
	w http.ResponseWriter, r *http.Request, _ openapi_types.UUID, _ openapi.ConvertJumbleEntryParams,
) {
	notAvailable(w, r)
}

func (pending) DismissJumbleEntry(
	w http.ResponseWriter, r *http.Request, _ openapi_types.UUID, _ openapi.DismissJumbleEntryParams,
) {
	notAvailable(w, r)
}

func (pending) RotateJumbleIntake(w http.ResponseWriter, r *http.Request, _ openapi.RotateJumbleIntakeParams) {
	notAvailable(w, r)
}

// The jumble's public door, overridden only when the composition root wires the intake - exactly
// as the inbound trigger's is.
func (pending) StartJumbleIntake(w http.ResponseWriter, r *http.Request, _ string) {
	notAvailable(w, r)
}

// The mail door beside it, and pending for the same reason: an installation that does not
// serve it tells the internet nothing about why.
func (pending) DeliverMail(w http.ResponseWriter, r *http.Request, _ string) {
	notAvailable(w, r)
}

func (pending) CommentJumbleEntry(
	w http.ResponseWriter, r *http.Request, _ openapi_types.UUID, _ openapi.CommentJumbleEntryParams,
) {
	notAvailable(w, r)
}

func (pending) ShowMailSettings(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }

func (pending) SaveMailSettings(w http.ResponseWriter, r *http.Request, _ openapi.SaveMailSettingsParams) {
	notAvailable(w, r)
}

func (pending) ListMailReceipts(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }

func (pending) ListMailboxes(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }

func (pending) ConnectMailbox(w http.ResponseWriter, r *http.Request, _ openapi.ConnectMailboxParams) {
	notAvailable(w, r)
}

func (pending) CheckMailbox(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID, _ openapi.CheckMailboxParams) {
	notAvailable(w, r)
}

func (pending) RemoveMailbox(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID) {
	notAvailable(w, r)
}

func (pending) AuthorizeMailbox(w http.ResponseWriter, r *http.Request, _ openapi.AuthorizeMailboxParams) {
	notAvailable(w, r)
}

func (pending) CompleteMailboxAuthorization(w http.ResponseWriter, r *http.Request, _ openapi.CompleteMailboxAuthorizationParams) {
	notAvailable(w, r)
}

func (pending) SetCollectionHandle(
	w http.ResponseWriter, r *http.Request, _ openapi_types.UUID, _ openapi.SetCollectionHandleParams,
) {
	notAvailable(w, r)
}

// The receiving domain's door, pending for the mail door's reason.
func (pending) DeliverAddressedMail(
	w http.ResponseWriter, r *http.Request, _ openapi.DeliverAddressedMailParams,
) {
	notAvailable(w, r)
}

func (pending) ShowVoiceSettings(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }

func (pending) SaveVoiceSettings(w http.ResponseWriter, r *http.Request, _ openapi.SaveVoiceSettingsParams) {
	notAvailable(w, r)
}

func (pending) TryVoiceSentence(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }

func (pending) ShowAlexaModel(w http.ResponseWriter, r *http.Request, _ openapi.ShowAlexaModelParams) {
	notAvailable(w, r)
}

// Alexa's endpoint, pending for the mail door's reason.
func (pending) AnswerAlexa(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }

func (pending) TriggerRuleManually(
	w http.ResponseWriter, r *http.Request, _ openapi.RuleId, _ openapi.TriggerRuleManuallyParams,
) {
	notAvailable(w, r)
}

func (pending) RotateInboundTrigger(
	w http.ResponseWriter, r *http.Request, _ openapi.RuleId, _ openapi.RotateInboundTriggerParams,
) {
	notAvailable(w, r)
}

// The public inbound route, which RestController overrides only when the composition root wires
// the starter - exactly as the calendar feed's is.
func (pending) StartInboundRun(w http.ResponseWriter, r *http.Request, _ string) {
	notAvailable(w, r)
}

// The run log. RestController overrides both; they are here because pending implements the whole
// interface, which is what lets the contract test compare the router against the specification.
func (pending) ListRuleRuns(w http.ResponseWriter, r *http.Request, _ openapi.ListRuleRunsParams) {
	notAvailable(w, r)
}

func (pending) GetRuleRun(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID) {
	notAvailable(w, r)
}

func (pending) ReplayRuleRun(
	w http.ResponseWriter, r *http.Request, _ openapi_types.UUID, _ openapi.ReplayRuleRunParams,
) {
	notAvailable(w, r)
}

func (pending) PollTriggerEvents(w http.ResponseWriter, r *http.Request, _ openapi.EventType, _ openapi.PollTriggerEventsParams) {
	notAvailable(w, r)
}

func (pending) CreateServiceAccount(w http.ResponseWriter, r *http.Request, _ openapi.CreateServiceAccountParams) {
	notAvailable(w, r)
}

// ListAuditEntries is overridden by RestController; it stays here because the compile-time
// assertion is on `pending` itself.
func (pending) ListAuditEntries(w http.ResponseWriter, r *http.Request, _ openapi.ListAuditEntriesParams) {
	notAvailable(w, r)
}

// VerifyAuditChain is overridden by RestController, for the reason ListAuditEntries is.
func (pending) ConfigureAuditAnchoring(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }

func (pending) VerifyAuditChain(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }

// ExportAuditTrail is overridden by RestController, for the reason ListAuditEntries is.
func (pending) ExportAuditTrail(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }

// The privacy operations. Overridden by RestController where a use case serves them; they
// stay here because the compile-time assertion is on `pending` itself.
func (pending) ListDataSubjectRequests(w http.ResponseWriter, r *http.Request, _ openapi.ListDataSubjectRequestsParams) {
	notAvailable(w, r)
}

func (pending) CreateDataSubjectRequest(w http.ResponseWriter, r *http.Request, _ openapi.CreateDataSubjectRequestParams) {
	notAvailable(w, r)
}

func (pending) UpdateDataSubjectRequest(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID) {
	notAvailable(w, r)
}

func (pending) ExtendDataSubjectRequest(
	w http.ResponseWriter, r *http.Request, _ openapi_types.UUID, _ openapi.ExtendDataSubjectRequestParams,
) {
	notAvailable(w, r)
}

func (pending) PreviewErasure(
	w http.ResponseWriter, r *http.Request, _ openapi_types.UUID, _ openapi.PreviewErasureParams,
) {
	notAvailable(w, r)
}

// RestrictProcessing and WithdrawConsent are overridden by RestController, for the reason
// ListDataSubjectRequests is.
func (pending) RestrictProcessing(w http.ResponseWriter, r *http.Request, _ openapi.AccountId) {
	notAvailable(w, r)
}

func (pending) WithdrawConsent(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }
func (pending) GiveConsent(w http.ResponseWriter, r *http.Request)     { notAvailable(w, r) }
func (pending) ListConsents(w http.ResponseWriter, r *http.Request, _ openapi.ListConsentsParams) {
	notAvailable(w, r)
}
func (pending) ReadOwnAiPosition(w http.ResponseWriter, r *http.Request) {
	notAvailable(w, r)
}
func (pending) AcknowledgeAiPosition(w http.ResponseWriter, r *http.Request) {
	notAvailable(w, r)
}

// The three target operations. Overridden by RestController; they stay here because the
// compile-time assertion is on `pending` itself.
func (pending) ListBackupTargets(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }

func (pending) CreateBackupTarget(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }

func (pending) TestBackupTarget(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID) {
	notAvailable(w, r)
}

// The backup run operations. Overridden by RestController; they stay here for the reason the job
// operations do - the compile-time assertion is on `pending` itself.
func (pending) ListBackupsAtTarget(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID, _ openapi.ListBackupsAtTargetParams) {
	notAvailable(w, r)
}

func (pending) CreateBackupSchedule(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }

func (pending) StartBackup(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }

func (pending) GetBackupRun(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID) {
	notAvailable(w, r)
}

func (pending) VerifyBackup(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID) {
	notAvailable(w, r)
}

// The two job operations. Overridden by RestController; they stay here because the compile-time
// assertion is on `pending` itself.
func (pending) GetJob(w http.ResponseWriter, r *http.Request, _ openapi.JobId) {
	notAvailable(w, r)
}

func (pending) CancelJob(w http.ResponseWriter, r *http.Request, _ openapi.JobId, _ openapi.CancelJobParams) {
	notAvailable(w, r)
}

// ListContainers is overridden by RestController, for the reason given at CreateContainer.
func (pending) ListContainers(w http.ResponseWriter, r *http.Request, _ openapi.ListContainersParams) {
	notAvailable(w, r)
}

// CreateContainer is overridden by RestController. It stays here because the compile-time
// assertion above is on `pending` itself: the set has to be complete, and an operation that lands
// is one this file no longer answers rather than one it stops declaring.
func (pending) CreateContainer(w http.ResponseWriter, r *http.Request, _ openapi.CreateContainerParams) {
	notAvailable(w, r)
}

func (pending) TrashContainer(w http.ResponseWriter, r *http.Request, _ openapi.ContainerId, _ openapi.TrashContainerParams) {
	notAvailable(w, r)
}

// GetContainer is overridden by RestController, for the reason given at CreateContainer.
func (pending) GetContainer(w http.ResponseWriter, r *http.Request, _ openapi.ContainerId) {
	notAvailable(w, r)
}

// The container lifecycle. All of these are overridden by RestController; they stay here for the
// reason CreateContainer does.
func (pending) RenameContainer(w http.ResponseWriter, r *http.Request, _ openapi.ContainerId, _ openapi.RenameContainerParams) {
	notAvailable(w, r)
}

func (pending) UpdateContainerPolicies(w http.ResponseWriter, r *http.Request, _ openapi.ContainerId, _ openapi.UpdateContainerPoliciesParams) {
	notAvailable(w, r)
}

func (pending) SetHubPrivacy(w http.ResponseWriter, r *http.Request, _ openapi.ContainerId, _ openapi.SetHubPrivacyParams) {
	notAvailable(w, r)
}

func (pending) MoveContainer(w http.ResponseWriter, r *http.Request, _ openapi.ContainerId, _ openapi.MoveContainerParams) {
	notAvailable(w, r)
}

func (pending) ReorderContainer(w http.ResponseWriter, r *http.Request, _ openapi.ContainerId, _ openapi.ReorderContainerParams) {
	notAvailable(w, r)
}

func (pending) ArchiveContainer(w http.ResponseWriter, r *http.Request, _ openapi.ContainerId, _ openapi.ArchiveContainerParams) {
	notAvailable(w, r)
}

func (pending) UnarchiveContainer(w http.ResponseWriter, r *http.Request, _ openapi.ContainerId, _ openapi.UnarchiveContainerParams) {
	notAvailable(w, r)
}

// ListBuckets and CreateBucket are overridden by RestController, for the reason given at
// CreateContainer.
func (pending) ListBuckets(w http.ResponseWriter, r *http.Request, _ openapi.ContainerId) {
	notAvailable(w, r)
}

func (pending) CreateBucket(w http.ResponseWriter, r *http.Request, _ openapi.ContainerId) {
	notAvailable(w, r)
}

func (pending) UpdateBucket(w http.ResponseWriter, r *http.Request, _ openapi.ContainerId, _ openapi.BucketId, _ openapi.UpdateBucketParams) {
	notAvailable(w, r)
}

func (pending) ReorderBucket(w http.ResponseWriter, r *http.Request, _ openapi.ContainerId, _ openapi.BucketId, _ openapi.ReorderBucketParams) {
	notAvailable(w, r)
}

func (pending) DeleteBucket(w http.ResponseWriter, r *http.Request, _ openapi.ContainerId, _ openapi.BucketId, _ openapi.DeleteBucketParams) {
	notAvailable(w, r)
}

// ListLabels and CreateLabel are overridden by RestController, for the reason given at
// CreateContainer.
func (pending) ListLabels(w http.ResponseWriter, r *http.Request, _ openapi.ContainerId, _ openapi.ListLabelsParams) {
	notAvailable(w, r)
}

func (pending) CreateLabel(w http.ResponseWriter, r *http.Request, _ openapi.ContainerId) {
	notAvailable(w, r)
}

func (pending) UpdateLabel(w http.ResponseWriter, r *http.Request, _ openapi.ContainerId, _ openapi.LabelId, _ openapi.UpdateLabelParams) {
	notAvailable(w, r)
}

func (pending) DeleteLabel(w http.ResponseWriter, r *http.Request, _ openapi.ContainerId, _ openapi.LabelId, _ openapi.DeleteLabelParams) {
	notAvailable(w, r)
}

func (pending) RestoreLabel(w http.ResponseWriter, r *http.Request, _ openapi.ContainerId, _ openapi.LabelId, _ openapi.RestoreLabelParams) {
	notAvailable(w, r)
}

// AddLabel and RemoveLabel are overridden by RestController, for the reason given at
// CreateContainer.
func (pending) AddLabel(w http.ResponseWriter, r *http.Request, _ openapi.ItemId, _ openapi.LabelId) {
	notAvailable(w, r)
}

func (pending) RemoveLabel(w http.ResponseWriter, r *http.Request, _ openapi.ItemId, _ openapi.LabelId) {
	notAvailable(w, r)
}

// ReadKudos, GiveKudos and TakeBackKudos are overridden by RestController, for the reason given at
// CreateContainer.
func (pending) ReadKudos(w http.ResponseWriter, r *http.Request, _ openapi.ItemId) {
	notAvailable(w, r)
}

func (pending) GiveKudos(w http.ResponseWriter, r *http.Request, _ openapi.ItemId) {
	notAvailable(w, r)
}

func (pending) TakeBackKudos(w http.ResponseWriter, r *http.Request, _ openapi.ItemId) {
	notAvailable(w, r)
}

// AssignWorkItem and UnassignWorkItem are overridden by RestController, for the reason given at
// CreateContainer.
func (pending) AssignWorkItem(w http.ResponseWriter, r *http.Request, _ openapi.ItemId, _ openapi.AssignWorkItemParams) {
	notAvailable(w, r)
}

func (pending) UnassignWorkItem(w http.ResponseWriter, r *http.Request, _ openapi.ItemId, _ openapi.UnassignWorkItemParams) {
	notAvailable(w, r)
}

func (pending) NotifyAccount(w http.ResponseWriter, r *http.Request, _ openapi.ItemId) {
	notAvailable(w, r)
}

func (pending) NotifyGroup(w http.ResponseWriter, r *http.Request, _ openapi.ItemId) {
	notAvailable(w, r)
}

func (pending) NotifyRole(w http.ResponseWriter, r *http.Request, _ openapi.ItemId) {
	notAvailable(w, r)
}

func (pending) AutoAssignWorkItem(w http.ResponseWriter, r *http.Request, _ openapi.ItemId, _ openapi.AutoAssignWorkItemParams) {
	notAvailable(w, r)
}

// AddMember and RemoveMember are overridden by RestController, for the reason given at
// CreateContainer.

func (pending) AddMember(w http.ResponseWriter, r *http.Request, _ openapi.ItemId, _ openapi.AccountId) {
	notAvailable(w, r)
}

func (pending) RemoveMember(w http.ResponseWriter, r *http.Request, _ openapi.ItemId, _ openapi.AccountId) {
	notAvailable(w, r)
}

// CreateWorkItem is overridden by RestController, for the reason given at CreateContainer.
func (pending) CreateWorkItem(w http.ResponseWriter, r *http.Request, _ openapi.CreateWorkItemParams) {
	notAvailable(w, r)
}

// ListWorkItems is overridden by RestController, for the reason given at CreateContainer.
func (pending) ListWorkItems(w http.ResponseWriter, r *http.Request, _ openapi.ListWorkItemsParams) {
	notAvailable(w, r)
}

// TrashWorkItem is overridden by RestController, for the reason given at CreateContainer.
func (pending) TrashWorkItem(w http.ResponseWriter, r *http.Request, _ openapi.ItemId, _ openapi.TrashWorkItemParams) {
	notAvailable(w, r)
}

// GetWorkItem is overridden by RestController, for the reason given at CreateContainer.
func (pending) GetWorkItem(w http.ResponseWriter, r *http.Request, _ openapi.ItemId, _ openapi.GetWorkItemParams) {
	notAvailable(w, r)
}

// UpdateWorkItem is overridden by RestController, for the reason given at CreateContainer.
func (pending) UpdateWorkItem(w http.ResponseWriter, r *http.Request, _ openapi.ItemId, _ openapi.UpdateWorkItemParams) {
	notAvailable(w, r)
}

// ListActivity is overridden by RestController, for the reason given at CreateContainer.
func (pending) ListActivity(w http.ResponseWriter, r *http.Request, _ openapi.ItemId, _ openapi.ListActivityParams) {
	notAvailable(w, r)
}

func (pending) ListComments(w http.ResponseWriter, r *http.Request, _ openapi.ItemId, _ openapi.ListCommentsParams) {
	notAvailable(w, r)
}

func (pending) AddComment(w http.ResponseWriter, r *http.Request, _ openapi.ItemId, _ openapi.AddCommentParams) {
	notAvailable(w, r)
}

func (pending) EditComment(w http.ResponseWriter, r *http.Request, _ openapi.ItemId, _ openapi.CommentId, _ openapi.EditCommentParams) {
	notAvailable(w, r)
}

func (pending) DeleteComment(w http.ResponseWriter, r *http.Request, _ openapi.ItemId, _ openapi.CommentId, _ openapi.DeleteCommentParams) {
	notAvailable(w, r)
}

// The custom field operations.
func (pending) ListCustomFields(w http.ResponseWriter, r *http.Request, _ openapi.ListCustomFieldsParams) {
	notAvailable(w, r)
}

func (pending) DefineCustomField(w http.ResponseWriter, r *http.Request, _ openapi.DefineCustomFieldParams) {
	notAvailable(w, r)
}

func (pending) UpdateCustomField(w http.ResponseWriter, r *http.Request, _ openapi.CustomFieldId, _ openapi.UpdateCustomFieldParams) {
	notAvailable(w, r)
}

func (pending) DeleteCustomField(w http.ResponseWriter, r *http.Request, _ openapi.CustomFieldId, _ openapi.DeleteCustomFieldParams) {
	notAvailable(w, r)
}

func (pending) SetCustomField(w http.ResponseWriter, r *http.Request, _ openapi.ItemId, _ openapi.CustomFieldKey, _ openapi.SetCustomFieldParams) {
	notAvailable(w, r)
}

// SetDueDate and ClearDueDate are overridden by RestController, for the reason given at
// CreateContainer.
func (pending) SetDueDate(w http.ResponseWriter, r *http.Request, _ openapi.ItemId, _ openapi.SetDueDateParams) {
	notAvailable(w, r)
}

func (pending) ClearDueDate(w http.ResponseWriter, r *http.Request, _ openapi.ItemId, _ openapi.ClearDueDateParams) {
	notAvailable(w, r)
}

// The media operations.
func (pending) SetCover(w http.ResponseWriter, r *http.Request, _ openapi.ItemId, _ openapi.SetCoverParams) {
	notAvailable(w, r)
}

func (pending) ClearCover(w http.ResponseWriter, r *http.Request, _ openapi.ItemId, _ openapi.ClearCoverParams) {
	notAvailable(w, r)
}

func (pending) ListAttachments(w http.ResponseWriter, r *http.Request, _ openapi.ItemId, _ openapi.ListAttachmentsParams) {
	notAvailable(w, r)
}

func (pending) AttachMedia(w http.ResponseWriter, r *http.Request, _ openapi.ItemId, _ openapi.MediaId) {
	notAvailable(w, r)
}

func (pending) DetachMedia(w http.ResponseWriter, r *http.Request, _ openapi.ItemId, _ openapi.MediaId) {
	notAvailable(w, r)
}

func (pending) RequestMediaUpload(w http.ResponseWriter, r *http.Request, _ openapi.RequestMediaUploadParams) {
	notAvailable(w, r)
}

func (pending) GetMedia(w http.ResponseWriter, r *http.Request, _ openapi.MediaId) {
	notAvailable(w, r)
}

func (pending) DeleteMedia(w http.ResponseWriter, r *http.Request, _ openapi.MediaId) {
	notAvailable(w, r)
}

func (pending) ConfirmMediaUpload(w http.ResponseWriter, r *http.Request, _ openapi.MediaId, _ openapi.ConfirmMediaUploadParams) {
	notAvailable(w, r)
}

func (pending) UploadMediaContent(w http.ResponseWriter, r *http.Request, _ openapi.MediaId, _ openapi.UploadMediaContentParams) {
	notAvailable(w, r)
}

func (pending) DownloadMediaContent(w http.ResponseWriter, r *http.Request, _ openapi.MediaId, _ openapi.DownloadMediaContentParams) {
	notAvailable(w, r)
}

func (pending) StartMediaEditing(w http.ResponseWriter, r *http.Request, _ openapi.MediaId, _ openapi.StartMediaEditingParams) {
	notAvailable(w, r)
}

func (pending) ConvertMediaToPdf(w http.ResponseWriter, r *http.Request, _ openapi.MediaId) {
	notAvailable(w, r)
}

func (pending) CheckWopiFileInfo(w http.ResponseWriter, r *http.Request, _ openapi.MediaId, _ openapi.CheckWopiFileInfoParams) {
	notAvailable(w, r)
}

func (pending) LockWopiFile(w http.ResponseWriter, r *http.Request, _ openapi.MediaId, _ openapi.LockWopiFileParams) {
	notAvailable(w, r)
}

func (pending) GetWopiFile(w http.ResponseWriter, r *http.Request, _ openapi.MediaId, _ openapi.GetWopiFileParams) {
	notAvailable(w, r)
}

func (pending) PutWopiFile(w http.ResponseWriter, r *http.Request, _ openapi.MediaId, _ openapi.PutWopiFileParams) {
	notAvailable(w, r)
}

func (pending) DownloadWorkspaceArchive(w http.ResponseWriter, r *http.Request, _ openapi.DownloadWorkspaceArchiveParams) {
	notAvailable(w, r)
}

// CompleteWorkItem is overridden by RestController, for the reason given at CreateContainer.
func (pending) CompleteWorkItem(w http.ResponseWriter, r *http.Request, _ openapi.ItemId, _ openapi.CompleteWorkItemParams) {
	notAvailable(w, r)
}

// ReopenWorkItem is overridden by RestController, for the reason given at CreateContainer.
func (pending) ReopenWorkItem(w http.ResponseWriter, r *http.Request, _ openapi.ItemId, _ openapi.ReopenWorkItemParams) {
	notAvailable(w, r)
}

// MoveWorkItem is overridden by RestController, for the reason given at CreateContainer.
func (pending) MoveWorkItem(
	w http.ResponseWriter, r *http.Request, _ openapi.ItemId, _ openapi.MoveWorkItemParams,
) {
	notAvailable(w, r)
}

// ReorderWorkItem is overridden by RestController, for the reason given at CreateContainer.
func (pending) ReorderWorkItem(w http.ResponseWriter, r *http.Request, _ openapi.ItemId, _ openapi.ReorderWorkItemParams) {
	notAvailable(w, r)
}

// The lifecycle actions are overridden by RestController, for the reason given at CreateContainer.
func (pending) RestoreWorkItem(w http.ResponseWriter, r *http.Request, _ openapi.ItemId, _ openapi.RestoreWorkItemParams) {
	notAvailable(w, r)
}

func (pending) RestoreContainer(w http.ResponseWriter, r *http.Request, _ openapi.ContainerId, _ openapi.RestoreContainerParams) {
	notAvailable(w, r)
}

func (pending) ListTrash(w http.ResponseWriter, r *http.Request, _ openapi.ListTrashParams) {
	notAvailable(w, r)
}

func (pending) PurgeWorkItem(w http.ResponseWriter, r *http.Request, _ openapi.ItemId, _ openapi.PurgeWorkItemParams) {
	notAvailable(w, r)
}

func (pending) EmptyTrash(w http.ResponseWriter, r *http.Request, _ openapi.EmptyTrashParams) {
	notAvailable(w, r)
}

// ArchiveWorkItem and UnarchiveWorkItem are overridden by RestController, for the reason given at
// CreateContainer.
func (pending) ArchiveWorkItem(w http.ResponseWriter, r *http.Request, _ openapi.ItemId, _ openapi.ArchiveWorkItemParams) {
	notAvailable(w, r)
}

func (pending) UnarchiveWorkItem(w http.ResponseWriter, r *http.Request, _ openapi.ItemId, _ openapi.UnarchiveWorkItemParams) {
	notAvailable(w, r)
}

// Overridden by RestController; it stays here for the reason the others do - the compile-time
// assertion is on `pending` itself.
func (pending) RetainItem(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID) {
	notAvailable(w, r)
}

// The saved view operations are overridden by RestController, for the reason given at
// CreateContainer.
func (pending) ListSavedViews(w http.ResponseWriter, r *http.Request, _ openapi.ListSavedViewsParams) {
	notAvailable(w, r)
}

func (pending) CreateSavedView(w http.ResponseWriter, r *http.Request, _ openapi.CreateSavedViewParams) {
	notAvailable(w, r)
}

func (pending) GetSavedView(w http.ResponseWriter, r *http.Request, _ openapi.ViewId) {
	notAvailable(w, r)
}

func (pending) UpdateSavedView(w http.ResponseWriter, r *http.Request, _ openapi.ViewId, _ openapi.UpdateSavedViewParams) {
	notAvailable(w, r)
}

func (pending) DeleteSavedView(w http.ResponseWriter, r *http.Request, _ openapi.ViewId, _ openapi.DeleteSavedViewParams) {
	notAvailable(w, r)
}

func (pending) ShareSavedView(w http.ResponseWriter, r *http.Request, _ openapi.ViewId, _ openapi.ShareSavedViewParams) {
	notAvailable(w, r)
}

// SkipOccurrence is overridden by RestController, for the reason given at CreateContainer.
func (pending) SkipOccurrence(w http.ResponseWriter, r *http.Request, _ openapi.ItemId, _ openapi.SkipOccurrenceParams) {
	notAvailable(w, r)
}

// The template operations are overridden by RestController, for the reason given at
// CreateContainer.
func (pending) ListTemplates(w http.ResponseWriter, r *http.Request, _ openapi.ListTemplatesParams) {
	notAvailable(w, r)
}

func (pending) CreateTemplate(w http.ResponseWriter, r *http.Request, _ openapi.CreateTemplateParams) {
	notAvailable(w, r)
}

func (pending) GetTemplate(w http.ResponseWriter, r *http.Request, _ openapi.TemplateId) {
	notAvailable(w, r)
}

func (pending) UpdateTemplate(w http.ResponseWriter, r *http.Request, _ openapi.TemplateId, _ openapi.UpdateTemplateParams) {
	notAvailable(w, r)
}

func (pending) DeleteTemplate(w http.ResponseWriter, r *http.Request, _ openapi.TemplateId, _ openapi.DeleteTemplateParams) {
	notAvailable(w, r)
}

func (pending) InstantiateTemplate(w http.ResponseWriter, r *http.Request, _ openapi.TemplateId, _ openapi.InstantiateTemplateParams) {
	notAvailable(w, r)
}

// The recurrence operations are overridden by RestController, for the reason given at
// CreateContainer.
func (pending) GetRecurrence(w http.ResponseWriter, r *http.Request, _ openapi.ItemId) {
	notAvailable(w, r)
}

func (pending) SetRecurrence(w http.ResponseWriter, r *http.Request, _ openapi.ItemId, _ openapi.SetRecurrenceParams) {
	notAvailable(w, r)
}

func (pending) RemoveRecurrence(w http.ResponseWriter, r *http.Request, _ openapi.ItemId, _ openapi.RemoveRecurrenceParams) {
	notAvailable(w, r)
}

// The reminder operations are overridden by RestController, for the reason given at
// CreateContainer.
func (pending) ListReminders(w http.ResponseWriter, r *http.Request, _ openapi.ItemId) {
	notAvailable(w, r)
}

func (pending) CreateReminder(w http.ResponseWriter, r *http.Request, _ openapi.ItemId, _ openapi.CreateReminderParams) {
	notAvailable(w, r)
}

func (pending) UpdateReminder(w http.ResponseWriter, r *http.Request, _ openapi.ItemId, _ openapi.ReminderId, _ openapi.UpdateReminderParams) {
	notAvailable(w, r)
}

func (pending) DeleteReminder(w http.ResponseWriter, r *http.Request, _ openapi.ItemId, _ openapi.ReminderId, _ openapi.DeleteReminderParams) {
	notAvailable(w, r)
}

// AggregateItems is overridden by RestController, for the reason given at CreateContainer.
func (pending) AggregateItems(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }

// QueryItems is overridden by RestController, for the reason given at CreateContainer.
func (pending) QueryItems(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }

// SearchItems is overridden by RestController, for the same reason.
func (pending) SearchItems(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }

func (pending) ReindexSearch(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }
func (pending) SwitchBoard(w http.ResponseWriter, r *http.Request, _ openapi.ContainerId) {
	notAvailable(w, r)
}
func (pending) AddColumns(w http.ResponseWriter, r *http.Request, _ openapi.ContainerId, _ openapi.AddColumnsParams) {
	notAvailable(w, r)
}
func (pending) RemoveColumns(w http.ResponseWriter, r *http.Request, _ openapi.ContainerId, _ openapi.RemoveColumnsParams) {
	notAvailable(w, r)
}
func (pending) MakeBoardWorkflow(w http.ResponseWriter, r *http.Request, _ openapi.ContainerId) {
	notAvailable(w, r)
}

// BulkUpdateWorkItems and DuplicateWorkItem are overridden by RestController, for the reason given
// at CreateContainer.
func (pending) BulkUpdateWorkItems(w http.ResponseWriter, r *http.Request, _ openapi.BulkUpdateWorkItemsParams) {
	notAvailable(w, r)
}

func (pending) DuplicateWorkItem(w http.ResponseWriter, r *http.Request, _ openapi.ItemId, _ openapi.DuplicateWorkItemParams) {
	notAvailable(w, r)
}

func (pending) GetCapabilities(w http.ResponseWriter, r *http.Request, _ openapi.GetCapabilitiesParams) {
	notAvailable(w, r)
}

func (pending) GetHealthReport(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }

// The restore operations. Overridden by RestController; they stay here for the reason the others
// do - the compile-time assertion is on `pending` itself.
func (pending) StartRestore(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }

func (pending) GetRestoreRun(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID) {
	notAvailable(w, r)
}

// The legal hold operations. Overridden by RestController; they stay here for the reason the
// others do - the compile-time assertion is on `pending` itself.
func (pending) ListLegalHolds(w http.ResponseWriter, r *http.Request, _ openapi.ListLegalHoldsParams) {
	notAvailable(w, r)
}

func (pending) PlaceLegalHold(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }

func (pending) ReleaseLegalHold(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID) {
	notAvailable(w, r)
}

// The three retention operations. Overridden by RestController; they stay here for the reason the
// others do - the compile-time assertion is on `pending` itself.
func (pending) ListRetentionPolicies(w http.ResponseWriter, r *http.Request, _ openapi.ListRetentionPoliciesParams) {
	notAvailable(w, r)
}

func (pending) CreateRetentionPolicy(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }

func (pending) PreviewRetentionPolicy(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID) {
	notAvailable(w, r)
}

// ListSyncDevices and ForgetSyncDevice are overridden by RestController, for the reason given at
// CreateContainer.
func (pending) ListSyncDevices(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }

func (pending) ForgetSyncDevice(w http.ResponseWriter, r *http.Request, _ openapi.DeviceId) {
	notAvailable(w, r)
}

// SyncPull and SyncPush are overridden by RestController, for the reason given at
// CreateContainer.
func (pending) SyncPull(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }

func (pending) SyncPush(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }

func (pending) SyncSnapshot(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }

func (pending) OpenRealtimeDocument(w http.ResponseWriter, r *http.Request, _ string, _ openapi_types.UUID) {
	notAvailable(w, r)
}

func (pending) ProbeRealtime(w http.ResponseWriter, r *http.Request) {
	notAvailable(w, r)
}

func (pending) StreamChanges(w http.ResponseWriter, r *http.Request, _ openapi.StreamChangesParams) {
	notAvailable(w, r)
}

// The three feed operations are overridden by RestController, for the reason given at
// CreateContainer.
func (pending) ListCalendarFeeds(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }

func (pending) CreateCalendarFeed(w http.ResponseWriter, r *http.Request, _ openapi.CreateCalendarFeedParams) {
	notAvailable(w, r)
}

func (pending) RevokeCalendarFeed(w http.ResponseWriter, r *http.Request, _ openapi.FeedId) {
	notAvailable(w, r)
}

func (pending) GetCalendarFeedDocument(w http.ResponseWriter, r *http.Request, _ string) {
	notAvailable(w, r)
}

func (pending) AggregateView(w http.ResponseWriter, r *http.Request, _ openapi.ViewId) {
	notAvailable(w, r)
}

func (pending) ExportView(w http.ResponseWriter, r *http.Request, _ openapi.ViewId, _ openapi.ExportViewParams) {
	notAvailable(w, r)
}

func (pending) ExportItems(w http.ResponseWriter, r *http.Request, _ openapi.ExportItemsParams) {
	notAvailable(w, r)
}

// The relying party. RestController serves all five of its routes; these stand behind
// them, as they do behind every operation this installation does serve.
func (pending) StartOidcSignIn(w http.ResponseWriter, r *http.Request) {
	notAvailable(w, r)
}

func (pending) CompleteOidcSignIn(w http.ResponseWriter, r *http.Request) {
	notAvailable(w, r)
}

func (pending) ReadIdentityProvider(w http.ResponseWriter, r *http.Request) {
	notAvailable(w, r)
}

func (pending) ConfigureFirstIdentityProvider(w http.ResponseWriter, r *http.Request, _ openapi.ConfigureFirstIdentityProviderParams) {
	notAvailable(w, r)
}

func (pending) OfferIdentityProvider(
	w http.ResponseWriter, r *http.Request, _ openapi.ProviderId, _ openapi.OfferIdentityProviderParams,
) {
	notAvailable(w, r)
}

func (pending) ListIdentityProviders(w http.ResponseWriter, r *http.Request) {
	notAvailable(w, r)
}

func (pending) CountAccountsWithoutProvider(w http.ResponseWriter, r *http.Request) {
	notAvailable(w, r)
}

func (pending) CreateIdentityProvider(w http.ResponseWriter, r *http.Request, _ openapi.CreateIdentityProviderParams) {
	notAvailable(w, r)
}

func (pending) ConfigureIdentityProvider(
	w http.ResponseWriter, r *http.Request, _ openapi.ProviderId, _ openapi.ConfigureIdentityProviderParams,
) {
	notAvailable(w, r)
}

func (pending) RemoveIdentityProvider(
	w http.ResponseWriter, r *http.Request, _ openapi.ProviderId, _ openapi.RemoveIdentityProviderParams,
) {
	notAvailable(w, r)
}

func (pending) ListIdentityProviderPresets(w http.ResponseWriter, r *http.Request) {
	notAvailable(w, r)
}

// The installation at a glance, and its own record (ADR-0070 §5).
func (pending) ReadInstanceOverview(w http.ResponseWriter, r *http.Request) {
	notAvailable(w, r)
}

func (pending) ListWorkspacesNearQuota(w http.ResponseWriter, r *http.Request) {
	notAvailable(w, r)
}

func (pending) ListPlatformEvents(
	w http.ResponseWriter, r *http.Request, _ openapi.ListPlatformEventsParams,
) {
	notAvailable(w, r)
}

// The installation's subscriptions for a purchase platform (UC-INS-14).
func (pending) ListPlatformSubscriptions(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }

func (pending) CreatePlatformSubscription(
	w http.ResponseWriter, r *http.Request, _ openapi.CreatePlatformSubscriptionParams,
) {
	notAvailable(w, r)
}

func (pending) DeletePlatformSubscription(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID) {
	notAvailable(w, r)
}

func (pending) ReadPlatformSubscription(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID) {
	notAvailable(w, r)
}

func (pending) UpdatePlatformSubscription(
	w http.ResponseWriter, r *http.Request, _ openapi_types.UUID, _ openapi.UpdatePlatformSubscriptionParams,
) {
	notAvailable(w, r)
}

func (pending) ListPlatformDeliveries(
	w http.ResponseWriter, r *http.Request, _ openapi_types.UUID, _ openapi.ListPlatformDeliveriesParams,
) {
	notAvailable(w, r)
}

func (pending) RedeliverPlatformSubscription(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID) {
	notAvailable(w, r)
}

func (pending) RotatePlatformSubscriptionSecret(
	w http.ResponseWriter, r *http.Request, _ openapi_types.UUID, _ openapi.RotatePlatformSubscriptionSecretParams,
) {
	notAvailable(w, r)
}

func (pending) ListInstanceJournal(
	w http.ResponseWriter, r *http.Request, _ openapi.ListInstanceJournalParams,
) {
	notAvailable(w, r)
}

// The providers the installation offers every workspace (ADR-0070 §2).
func (pending) ListInstanceIdentityProviders(w http.ResponseWriter, r *http.Request) {
	notAvailable(w, r)
}

func (pending) CreateInstanceIdentityProvider(w http.ResponseWriter, r *http.Request, _ openapi.CreateInstanceIdentityProviderParams) {
	notAvailable(w, r)
}

func (pending) ConfigureInstanceIdentityProvider(
	w http.ResponseWriter, r *http.Request, _ openapi.ProviderId, _ openapi.ConfigureInstanceIdentityProviderParams,
) {
	notAvailable(w, r)
}

func (pending) RemoveInstanceIdentityProvider(
	w http.ResponseWriter, r *http.Request, _ openapi.ProviderId, _ openapi.RemoveInstanceIdentityProviderParams,
) {
	notAvailable(w, r)
}

// The AI provider's configuration. RestController serves all three; these stand behind
// them, as they do behind every operation this installation does serve.
func (pending) ReadAiProvider(w http.ResponseWriter, r *http.Request) {
	notAvailable(w, r)
}

func (pending) ConfigureAiProvider(w http.ResponseWriter, r *http.Request) {
	notAvailable(w, r)
}

func (pending) RemoveAiProvider(w http.ResponseWriter, r *http.Request) {
	notAvailable(w, r)
}

// Asking AI what an entry should become. RestController serves it; this stands behind it.
func (pending) SuggestFromJumbleEntry(
	w http.ResponseWriter, r *http.Request, _ openapi_types.UUID,
	_ openapi.SuggestFromJumbleEntryParams,
) {
	notAvailable(w, r)
}

// The suggestions. RestController serves all three.
func (pending) ListSuggestions(w http.ResponseWriter, r *http.Request, _ openapi.ListSuggestionsParams) {
	notAvailable(w, r)
}

func (pending) AcceptSuggestion(w http.ResponseWriter, r *http.Request, _ openapi.SuggestionId) {
	notAvailable(w, r)
}

func (pending) DismissSuggestion(w http.ResponseWriter, r *http.Request, _ openapi.SuggestionId) {
	notAvailable(w, r)
}

func (pending) AiSuggestFields(w http.ResponseWriter, r *http.Request, _ openapi.ItemId) {
	notAvailable(w, r)
}

func (pending) AiSummarize(w http.ResponseWriter, r *http.Request, _ openapi.ItemId) {
	notAvailable(w, r)
}

func (pending) AiClassify(w http.ResponseWriter, r *http.Request, _ openapi.ItemId) {
	notAvailable(w, r)
}

func (pending) AiTranslate(w http.ResponseWriter, r *http.Request, _ openapi.ItemId) {
	notAvailable(w, r)
}

func (pending) AskQuery(w http.ResponseWriter, r *http.Request) {
	notAvailable(w, r)
}

// AiSummarizeThread and AiSummarizeContainer are overridden by RestController, for the reason
// given at CreateContainer.
func (pending) AiSummarizeThread(w http.ResponseWriter, r *http.Request, _ openapi.ItemId) {
	notAvailable(w, r)
}

func (pending) AiSummarizeContainer(w http.ResponseWriter, r *http.Request, _ openapi.ContainerId) {
	notAvailable(w, r)
}

// SuggestDuplicates is overridden by RestController, for the reason given at CreateContainer.
func (pending) SuggestDuplicates(w http.ResponseWriter, r *http.Request, _ openapi.ItemId) {
	notAvailable(w, r)
}

func (pending) SuggestDecomposition(
	w http.ResponseWriter, r *http.Request, _ openapi.ItemId,
	_ openapi.SuggestDecompositionParams,
) {
	notAvailable(w, r)
}

func (pending) AiGenerateTemplate(
	w http.ResponseWriter, r *http.Request, _ openapi.AiGenerateTemplateParams,
) {
	notAvailable(w, r)
}

// The imports are overridden by RestController, for the reason given at CreateContainer.
func (pending) ImportEntries(w http.ResponseWriter, r *http.Request, _ openapi.ImportEntriesParams) {
	notAvailable(w, r)
}

func (pending) GetImport(w http.ResponseWriter, r *http.Request, _ openapi.ImportId) {
	notAvailable(w, r)
}

// The withdrawal of an offered provider (ADR-0076): served by RestController.
func (pending) WithdrawInstanceIdentityProvider(
	w http.ResponseWriter, r *http.Request, _ openapi.ProviderId,
	_ openapi.WithdrawInstanceIdentityProviderParams,
) {
	notAvailable(w, r)
}

func (pending) CancelInstanceIdentityProviderWithdrawal(
	w http.ResponseWriter, r *http.Request, _ openapi.ProviderId,
	_ openapi.CancelInstanceIdentityProviderWithdrawalParams,
) {
	notAvailable(w, r)
}

func (pending) ListPrivateHubs(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }

// IssueStartPassword is overridden by RestController, for the reason given at CreateContainer.
func (pending) IssueStartPassword(
	w http.ResponseWriter, r *http.Request, _ openapi.AccountId, _ openapi.IssueStartPasswordParams,
) {
	notAvailable(w, r)
}

// ResetSecondFactor is overridden by RestController, for the reason given at CreateContainer.
func (pending) ResetSecondFactor(
	w http.ResponseWriter, r *http.Request, _ openapi.AccountId, _ openapi.ResetSecondFactorParams,
) {
	notAvailable(w, r)
}

// RequestAddress is overridden by RestController, for the reason given at CreateContainer.
func (pending) RequestAddress(w http.ResponseWriter, r *http.Request, _ openapi.AccountId) {
	notAvailable(w, r)
}

// ConfirmAddress is overridden by RestController, for the reason given at CreateContainer.
func (pending) ConfirmAddress(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }

// The AI models the installation offers. RestController serves all four; these stand behind them.
func (pending) ListInstanceAiProviders(w http.ResponseWriter, r *http.Request) {
	notAvailable(w, r)
}

func (pending) CreateInstanceAiProvider(w http.ResponseWriter, r *http.Request) {
	notAvailable(w, r)
}

func (pending) ConfigureInstanceAiProvider(w http.ResponseWriter, r *http.Request, _ openapi.ProviderId) {
	notAvailable(w, r)
}

func (pending) RemoveInstanceAiProvider(w http.ResponseWriter, r *http.Request, _ openapi.ProviderId) {
	notAvailable(w, r)
}

// The workspace's AI source. RestController serves both; these stand behind them.
func (pending) ReadAiSource(w http.ResponseWriter, r *http.Request) {
	notAvailable(w, r)
}

func (pending) ChooseAiSource(w http.ResponseWriter, r *http.Request) {
	notAvailable(w, r)
}

func (pending) SetOwnAiBudget(w http.ResponseWriter, r *http.Request) {
	notAvailable(w, r)
}

func (pending) SetAiArrivalProposals(w http.ResponseWriter, r *http.Request) {
	notAvailable(w, r)
}

func (pending) SetAiPersonOptOut(w http.ResponseWriter, r *http.Request) {
	notAvailable(w, r)
}

// The emergency access to a private hub (ADR-0073 §4).
func (pending) ListPrivateHubAccesses(w http.ResponseWriter, r *http.Request, _ openapi.HubId) {
	notAvailable(w, r)
}

func (pending) OpenPrivateHub(
	w http.ResponseWriter, r *http.Request, _ openapi.HubId, _ openapi.OpenPrivateHubParams,
) {
	notAvailable(w, r)
}

func (pending) ListEmergencyNotices(w http.ResponseWriter, r *http.Request) {
	notAvailable(w, r)
}

func (pending) AcknowledgeEmergencyNotice(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID) {
	notAvailable(w, r)
}

// ListOwnIdentities is overridden by RestController, for the reason given at CreateContainer.
func (pending) ListOwnIdentities(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }

// StartProviderConnect is overridden by RestController, for the reason given at CreateContainer.
func (pending) StartProviderConnect(
	w http.ResponseWriter, r *http.Request, _ openapi.StartProviderConnectParams,
) {
	notAvailable(w, r)
}

// CompleteProviderConnect is overridden by RestController, for the reason given at CreateContainer.
func (pending) CompleteProviderConnect(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }

// Signing in with a passkey (identity.md §23.4). Both are overridden by RestController, for the
// reason given at CreateContainer.
func (pending) StartPasskeySignIn(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }

func (pending) CompletePasskeySignIn(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }

// A passkey or security key as the second factor and the fresh proof (identity.md §23).
// StartPasskeyStepUp is overridden by RestController, for the reason given at CreateContainer.
func (pending) StartPasskeyStepUp(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }

// StartPasskeyEnrollment and CompletePasskeyEnrollment are overridden by RestController, for the
// reason given at CreateContainer.
func (pending) StartPasskeyEnrollment(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }

func (pending) CompletePasskeyEnrollment(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }

// The passkeys of the caller's own account (identity.md §23).

// ListOwnPasskeys is overridden by RestController, for the reason given at CreateContainer.
func (pending) ListOwnPasskeys(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }

// StartPasskeyRegistration is overridden by RestController, for the reason given at CreateContainer.
func (pending) StartPasskeyRegistration(
	w http.ResponseWriter, r *http.Request, _ openapi.StartPasskeyRegistrationParams,
) {
	notAvailable(w, r)
}

// CompletePasskeyRegistration is overridden by RestController, for the reason given at CreateContainer.
func (pending) CompletePasskeyRegistration(w http.ResponseWriter, r *http.Request) {
	notAvailable(w, r)
}

// RenameOwnPasskey is overridden by RestController, for the reason given at CreateContainer.
func (pending) RenameOwnPasskey(w http.ResponseWriter, r *http.Request, _ openapi.PasskeyId) {
	notAvailable(w, r)
}

// RemoveOwnPasskey is overridden by RestController, for the reason given at CreateContainer.
func (pending) RemoveOwnPasskey(
	w http.ResponseWriter, r *http.Request, _ openapi.PasskeyId, _ openapi.RemoveOwnPasskeyParams,
) {
	notAvailable(w, r)
}

// The installation's own backup targets (backup-restore.md §2).
func (pending) ListInstanceBackupTargets(w http.ResponseWriter, r *http.Request) {
	notAvailable(w, r)
}

func (pending) CreateInstanceBackupTarget(
	w http.ResponseWriter, r *http.Request, _ openapi.CreateInstanceBackupTargetParams,
) {
	notAvailable(w, r)
}

func (pending) DeleteInstanceBackupTarget(
	w http.ResponseWriter, r *http.Request, _ openapi_types.UUID, _ openapi.DeleteInstanceBackupTargetParams,
) {
	notAvailable(w, r)
}

func (pending) TestInstanceBackupTarget(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID) {
	notAvailable(w, r)
}

// LocateOidcFlow is overridden by RestController, for the reason given at CreateContainer.
func (pending) LocateOidcFlow(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }

// LocateConnectorReturn is overridden by RestController, for the reason given at CreateContainer.
func (pending) LocateConnectorReturn(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }

// IssueDeviceListEntry and CheckDeviceList are overridden by RestController, for the reason given at
// CreateContainer.
func (pending) IssueDeviceListEntry(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }
func (pending) CheckDeviceList(w http.ResponseWriter, r *http.Request)      { notAvailable(w, r) }

// ReadUsage is the control plane's use read (multi-tenancy.md §4.3).
func (pending) ReadUsage(w http.ResponseWriter, r *http.Request, _ openapi.ReadUsageParams) {
	notAvailable(w, r)
}

// The structure of hubs and collections (domain-model.md §2).
func (pending) ListPresets(w http.ResponseWriter, r *http.Request) {
	notAvailable(w, r)
}

func (pending) SetContainerStructure(
	w http.ResponseWriter, r *http.Request, _ openapi.ContainerId, _ openapi.SetContainerStructureParams,
) {
	notAvailable(w, r)
}

func (pending) PreviewContainerStructure(w http.ResponseWriter, r *http.Request, _ openapi.ContainerId) {
	notAvailable(w, r)
}

func (pending) SetWorkspaceStructure(w http.ResponseWriter, r *http.Request, _ openapi.SetWorkspaceStructureParams) {
	notAvailable(w, r)
}

func (pending) SavePreset(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }

func (pending) ChangePreset(
	w http.ResponseWriter, r *http.Request, _ openapi.PresetId, _ openapi.ChangePresetParams,
) {
	notAvailable(w, r)
}

func (pending) WithdrawPreset(
	w http.ResponseWriter, r *http.Request, _ openapi.PresetId, _ openapi.WithdrawPresetParams,
) {
	notAvailable(w, r)
}

func (pending) ListInstallationPresets(w http.ResponseWriter, r *http.Request) {
	notAvailable(w, r)
}

func (pending) CreateInstallationPreset(w http.ResponseWriter, r *http.Request) {
	notAvailable(w, r)
}

func (pending) ChangeInstallationPreset(
	w http.ResponseWriter, r *http.Request, _ openapi.PresetId, _ openapi.ChangeInstallationPresetParams,
) {
	notAvailable(w, r)
}

func (pending) WithdrawInstallationPreset(
	w http.ResponseWriter, r *http.Request, _ openapi.PresetId, _ openapi.WithdrawInstallationPresetParams,
) {
	notAvailable(w, r)
}

func (pending) CloseStarter(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }

func (pending) ApplyStarter(w http.ResponseWriter, r *http.Request, _ openapi.ApplyStarterParams) {
	notAvailable(w, r)
}

func (pending) CreateHubFromTemplate(w http.ResponseWriter, r *http.Request, _ openapi.CreateHubFromTemplateParams) {
	notAvailable(w, r)
}

// AI where its subject is (UC-AI-04 checks 7 and 9).
func (pending) FindDuplicatesByTitle(w http.ResponseWriter, r *http.Request) {
	notAvailable(w, r)
}

func (pending) ReadAiBudgetState(w http.ResponseWriter, r *http.Request) {
	notAvailable(w, r)
}

func (pending) ListModules(w http.ResponseWriter, r *http.Request, _ openapi.ListModulesParams) {
	notAvailable(w, r)
}

func (pending) SetModule(w http.ResponseWriter, r *http.Request, _ openapi.Module) {
	notAvailable(w, r)
}

func (pending) ListContainerModules(w http.ResponseWriter, r *http.Request, _ openapi.ContainerId) {
	notAvailable(w, r)
}

func (pending) ListModuleOptions(w http.ResponseWriter, r *http.Request, _ openapi.Module, _ openapi.ListModuleOptionsParams) {
	notAvailable(w, r)
}

func (pending) SetModuleOption(w http.ResponseWriter, r *http.Request, _ openapi.Module, _ string, _ openapi.SetModuleOptionParams) {
	notAvailable(w, r)
}

func (pending) SetModuleStandardSet(w http.ResponseWriter, r *http.Request, _ openapi.Module) {
	notAvailable(w, r)
}

func (pending) PreviewModuleOptionReach(w http.ResponseWriter, r *http.Request, _ openapi.Module, _ string, _ openapi.PreviewModuleOptionReachParams) {
	notAvailable(w, r)
}

func (pending) ReadSettingsCatalogue(w http.ResponseWriter, r *http.Request) {
	notAvailable(w, r)
}

func (pending) ReadOwnSettings(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }

func (pending) CopyPage(w http.ResponseWriter, r *http.Request, _ openapi.PageId) { notAvailable(w, r) }

func (pending) PublishPage(w http.ResponseWriter, r *http.Request, _ openapi.PageId, _ openapi.PublishPageParams) {
	notAvailable(w, r)
}

func (pending) DiscardPageDraft(w http.ResponseWriter, r *http.Request, _ openapi.PageId) {
	notAvailable(w, r)
}

func (pending) ReadSpaceDrafts(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID) {
	notAvailable(w, r)
}

func (pending) SetSpaceDrafts(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID) {
	notAvailable(w, r)
}

func (pending) ListPageLabels(w http.ResponseWriter, r *http.Request, _ openapi.PageId) {
	notAvailable(w, r)
}

func (pending) SetPageLabels(w http.ResponseWriter, r *http.Request, _ openapi.PageId) {
	notAvailable(w, r)
}

func (pending) ListSpaceLabels(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID) {
	notAvailable(w, r)
}

func (pending) ReadEntryRequester(w http.ResponseWriter, r *http.Request, _ openapi.ItemId) {
	notAvailable(w, r)
}

func (pending) MergeWorkItems(w http.ResponseWriter, r *http.Request, _ openapi.ItemId) {
	notAvailable(w, r)
}

func (pending) SplitWorkItem(w http.ResponseWriter, r *http.Request, _ openapi.ItemId, _ openapi.SplitWorkItemParams) {
	notAvailable(w, r)
}

func (pending) ListLevels(w http.ResponseWriter, r *http.Request, _ openapi.ListLevelsParams) {
	notAvailable(w, r)
}
func (pending) CreateLevel(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }
func (pending) ChangeLevel(w http.ResponseWriter, r *http.Request, _ string, _ openapi.ChangeLevelParams) {
	notAvailable(w, r)
}
func (pending) DeleteLevel(w http.ResponseWriter, r *http.Request, _ string) { notAvailable(w, r) }
func (pending) ChangeEntryLevel(w http.ResponseWriter, r *http.Request, _ openapi.ItemId, _ openapi.ChangeEntryLevelParams) {
	notAvailable(w, r)
}
func (pending) PreviewLevelChange(w http.ResponseWriter, r *http.Request, _ string) {
	notAvailable(w, r)
}
func (pending) SetEntryPartOf(w http.ResponseWriter, r *http.Request, _ openapi.ItemId, _ openapi.SetEntryPartOfParams) {
	notAvailable(w, r)
}
func (pending) ClearEntryPartOf(w http.ResponseWriter, r *http.Request, _ openapi.ItemId, _ openapi.ClearEntryPartOfParams) {
	notAvailable(w, r)
}
func (pending) ListEntryParts(w http.ResponseWriter, r *http.Request, _ openapi.ItemId, _ openapi.ListEntryPartsParams) {
	notAvailable(w, r)
}
func (pending) ListEntryTypes(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }

func (pending) CreateEntryType(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }

func (pending) ChangeEntryType(w http.ResponseWriter, r *http.Request, _ string, _ openapi.ChangeEntryTypeParams) {
	notAvailable(w, r)
}

func (pending) DeleteEntryType(w http.ResponseWriter, r *http.Request, _ string) { notAvailable(w, r) }
func (pending) CopyEntryTypeHere(w http.ResponseWriter, r *http.Request, _ string) {
	notAvailable(w, r)
}

func (pending) SetEntryTypeForm(w http.ResponseWriter, r *http.Request, _ string, _ openapi.SetEntryTypeFormParams) {
	notAvailable(w, r)
}

func (pending) EvaluateEntryForm(w http.ResponseWriter, r *http.Request, _ string) {
	notAvailable(w, r)
}

func (pending) CopyCustomFieldHere(w http.ResponseWriter, r *http.Request, _ openapi.CustomFieldId) {
	notAvailable(w, r)
}

func (pending) PreviewCustomFieldReach(w http.ResponseWriter, r *http.Request, _ openapi.CustomFieldId) {
	notAvailable(w, r)
}

func (pending) SetItemEntryType(w http.ResponseWriter, r *http.Request, _ openapi.ItemId, _ openapi.SetItemEntryTypeParams) {
	notAvailable(w, r)
}

func (pending) ListLinkTypes(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }

func (pending) CreateLinkType(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }

func (pending) ChangeLinkType(w http.ResponseWriter, r *http.Request, _ string, _ openapi.ChangeLinkTypeParams) {
	notAvailable(w, r)
}

func (pending) DeleteLinkType(w http.ResponseWriter, r *http.Request, _ string) { notAvailable(w, r) }

func (pending) ListEntryLinks(w http.ResponseWriter, r *http.Request, _ openapi.ItemId) {
	notAvailable(w, r)
}

func (pending) LinkEntries(w http.ResponseWriter, r *http.Request, _ openapi.ItemId) {
	notAvailable(w, r)
}

func (pending) UnlinkEntries(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID) {
	notAvailable(w, r)
}

func (pending) ListLinksAmong(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }

func (pending) ResolveReferences(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }

func (pending) ListWorkflows(w http.ResponseWriter, r *http.Request)  { notAvailable(w, r) }
func (pending) CreateWorkflow(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }
func (pending) SaveWorkflowDraft(w http.ResponseWriter, r *http.Request, _ string, _ openapi.SaveWorkflowDraftParams) {
	notAvailable(w, r)
}
func (pending) DeleteWorkflow(w http.ResponseWriter, r *http.Request, _ string)   { notAvailable(w, r) }
func (pending) CopyWorkflowHere(w http.ResponseWriter, r *http.Request, _ string) { notAvailable(w, r) }
func (pending) PreviewWorkflowPublish(w http.ResponseWriter, r *http.Request, _ string) {
	notAvailable(w, r)
}
func (pending) PublishWorkflow(w http.ResponseWriter, r *http.Request, _ string, _ openapi.PublishWorkflowParams) {
	notAvailable(w, r)
}
func (pending) TryWorkflowStep(w http.ResponseWriter, r *http.Request, _ string, _ string) {
	notAvailable(w, r)
}
func (pending) SetWorkflowScheme(w http.ResponseWriter, r *http.Request)     { notAvailable(w, r) }
func (pending) PreviewWorkflowScheme(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }
func (pending) ListEntrySteps(w http.ResponseWriter, r *http.Request, _ openapi.ItemId) {
	notAvailable(w, r)
}
func (pending) DropItemOnColumn(w http.ResponseWriter, r *http.Request, _ openapi.ItemId, _ openapi.DropItemOnColumnParams) {
	notAvailable(w, r)
}

func (pending) DropItemOnGroup(w http.ResponseWriter, r *http.Request, _ openapi.ItemId, _ openapi.DropItemOnGroupParams) {
	notAvailable(w, r)
}

func (pending) TakeStep(w http.ResponseWriter, r *http.Request, _ openapi.ItemId, _ openapi.TakeStepParams) {
	notAvailable(w, r)
}

func (pending) ListRoles(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }

func (pending) CreateRole(w http.ResponseWriter, r *http.Request, _ openapi.CreateRoleParams) {
	notAvailable(w, r)
}

func (pending) ChangeRole(w http.ResponseWriter, r *http.Request, _ string, _ openapi.ChangeRoleParams) {
	notAvailable(w, r)
}

func (pending) DeleteRole(w http.ResponseWriter, r *http.Request, _ string) { notAvailable(w, r) }

func (pending) GrantRole(w http.ResponseWriter, r *http.Request, _ openapi.GrantRoleParams) {
	notAvailable(w, r)
}

func (pending) RevokeRoleGrant(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID) {
	notAvailable(w, r)
}

func (pending) ExplainAccess(w http.ResponseWriter, r *http.Request, _ openapi.ExplainAccessParams) {
	notAvailable(w, r)
}

// The configuration document (F-6).
func (pending) ReadConfigSchema(w http.ResponseWriter, r *http.Request)   { notAvailable(w, r) }
func (pending) ReadConfigSandbox(w http.ResponseWriter, r *http.Request)  { notAvailable(w, r) }
func (pending) WriteConfigSandbox(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }
func (pending) ExportConfig(w http.ResponseWriter, r *http.Request, _ openapi.ExportConfigParams) {
	notAvailable(w, r)
}
func (pending) ExplainConfig(w http.ResponseWriter, r *http.Request, _ openapi.ExplainConfigParams) {
	notAvailable(w, r)
}
func (pending) CheckConfig(w http.ResponseWriter, r *http.Request, _ openapi.CheckConfigParams) {
	notAvailable(w, r)
}
func (pending) ValidateConfig(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }
func (pending) PlanConfig(w http.ResponseWriter, r *http.Request)     { notAvailable(w, r) }
func (pending) ProposeConfig(w http.ResponseWriter, r *http.Request)  { notAvailable(w, r) }
func (pending) ApplyConfig(w http.ResponseWriter, r *http.Request, _ openapi.ApplyConfigParams) {
	notAvailable(w, r)
}
func (pending) ListConfigVersions(w http.ResponseWriter, r *http.Request, _ openapi.ListConfigVersionsParams) {
	notAvailable(w, r)
}
func (pending) ReadConfigVersion(w http.ResponseWriter, r *http.Request, _ int) { notAvailable(w, r) }
func (pending) ListConfigProposals(w http.ResponseWriter, r *http.Request, _ openapi.ListConfigProposalsParams) {
	notAvailable(w, r)
}
func (pending) DecideConfigProposal(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID, _ openapi.DecideConfigProposalParams) {
	notAvailable(w, r)
}
func (pending) SetConfigPolicy(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }
func (pending) ListConfigTemplates(w http.ResponseWriter, r *http.Request, _ openapi.ListConfigTemplatesParams) {
	notAvailable(w, r)
}
func (pending) PublishConfigTemplate(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }
func (pending) PlanConfigTemplate(w http.ResponseWriter, r *http.Request, _ string) {
	notAvailable(w, r)
}

func (pending) PreviewWorkspaceStructure(w http.ResponseWriter, r *http.Request) {
	notAvailable(w, r)
}

func (pending) PreviewModuleReach(w http.ResponseWriter, r *http.Request, _ openapi.Module, _ openapi.PreviewModuleReachParams) {
	notAvailable(w, r)
}

// The Knowledge context's pages.

func (pending) AddPageComment(w http.ResponseWriter, r *http.Request, _ openapi.PageId) {
	notAvailable(w, r)
}

func (pending) ChangePageComment(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID, _ openapi.ChangePageCommentParams) {
	notAvailable(w, r)
}

func (pending) CreatePage(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID) {
	notAvailable(w, r)
}

func (pending) DeletePageComment(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID) {
	notAvailable(w, r)
}

func (pending) ExportPage(w http.ResponseWriter, r *http.Request, _ openapi.PageId) {
	notAvailable(w, r)
}

func (pending) ListPageBacklinks(w http.ResponseWriter, r *http.Request, _ openapi.PageId) {
	notAvailable(w, r)
}

func (pending) ListPageComments(w http.ResponseWriter, r *http.Request, _ openapi.PageId) {
	notAvailable(w, r)
}

func (pending) ListPageVersions(w http.ResponseWriter, r *http.Request, _ openapi.PageId, _ openapi.ListPageVersionsParams) {
	notAvailable(w, r)
}

func (pending) ListPages(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID, _ openapi.ListPagesParams) {
	notAvailable(w, r)
}

func (pending) ListTrashedPages(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID) {
	notAvailable(w, r)
}

func (pending) MovePage(w http.ResponseWriter, r *http.Request, _ openapi.PageId, _ openapi.MovePageParams) {
	notAvailable(w, r)
}

func (pending) NamePageVersion(w http.ResponseWriter, r *http.Request, _ openapi.PageId, _ int) {
	notAvailable(w, r)
}

func (pending) ReadPage(w http.ResponseWriter, r *http.Request, _ openapi.PageId) {
	notAvailable(w, r)
}

func (pending) ReadPageVersion(w http.ResponseWriter, r *http.Request, _ openapi.PageId, _ int) {
	notAvailable(w, r)
}

func (pending) RestorePage(w http.ResponseWriter, r *http.Request, _ openapi.PageId) {
	notAvailable(w, r)
}

func (pending) RestorePageVersion(w http.ResponseWriter, r *http.Request, _ openapi.PageId, _ int, _ openapi.RestorePageVersionParams) {
	notAvailable(w, r)
}

func (pending) SearchPages(w http.ResponseWriter, r *http.Request) {
	notAvailable(w, r)
}

func (pending) TrashPage(w http.ResponseWriter, r *http.Request, _ openapi.PageId) {
	notAvailable(w, r)
}

func (pending) UpdatePage(w http.ResponseWriter, r *http.Request, _ openapi.PageId, _ openapi.UpdatePageParams) {
	notAvailable(w, r)
}

func (pending) VerifyPage(w http.ResponseWriter, r *http.Request, _ openapi.PageId) {
	notAvailable(w, r)
}

// The whiteboard module's boards.

func (pending) CreateWhiteboard(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID) {
	notAvailable(w, r)
}

func (pending) ExportWhiteboard(w http.ResponseWriter, r *http.Request, _ openapi.WhiteboardId) {
	notAvailable(w, r)
}

func (pending) ConvertWhiteboardFile(w http.ResponseWriter, r *http.Request, _ openapi.HubId, _ openapi.ConvertWhiteboardFileParams) {
	notAvailable(w, r)
}

func (pending) AttachWhiteboardMedia(w http.ResponseWriter, r *http.Request, _ openapi.WhiteboardId) {
	notAvailable(w, r)
}

func (pending) ListWhiteboardMedia(w http.ResponseWriter, r *http.Request, _ openapi.WhiteboardId, _ openapi.ListWhiteboardMediaParams) {
	notAvailable(w, r)
}

func (pending) ListWhiteboardTemplates(w http.ResponseWriter, r *http.Request, _ openapi.ListWhiteboardTemplatesParams) {
	notAvailable(w, r)
}

func (pending) CreateWhiteboardTemplate(w http.ResponseWriter, r *http.Request, _ openapi.CreateWhiteboardTemplateParams) {
	notAvailable(w, r)
}

func (pending) ReadWhiteboardTemplate(w http.ResponseWriter, r *http.Request, _ openapi.WhiteboardTemplateId) {
	notAvailable(w, r)
}

func (pending) ChangeWhiteboardTemplate(w http.ResponseWriter, r *http.Request, _ openapi.WhiteboardTemplateId, _ openapi.ChangeWhiteboardTemplateParams) {
	notAvailable(w, r)
}

func (pending) RemoveWhiteboardTemplate(w http.ResponseWriter, r *http.Request, _ openapi.WhiteboardTemplateId, _ openapi.RemoveWhiteboardTemplateParams) {
	notAvailable(w, r)
}

func (pending) ListWhiteboardBacklinks(w http.ResponseWriter, r *http.Request, _ openapi.WhiteboardId) {
	notAvailable(w, r)
}

func (pending) ListWhiteboardComments(w http.ResponseWriter, r *http.Request, _ openapi.WhiteboardId) {
	notAvailable(w, r)
}

func (pending) AddWhiteboardComment(w http.ResponseWriter, r *http.Request, _ openapi.WhiteboardId) {
	notAvailable(w, r)
}

func (pending) ChangeWhiteboardComment(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID, _ openapi.ChangeWhiteboardCommentParams) {
	notAvailable(w, r)
}

func (pending) DeleteWhiteboardComment(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID) {
	notAvailable(w, r)
}

func (pending) ListWhiteboardVersions(w http.ResponseWriter, r *http.Request, _ openapi.WhiteboardId, _ openapi.ListWhiteboardVersionsParams) {
	notAvailable(w, r)
}

func (pending) ReadWhiteboardVersion(w http.ResponseWriter, r *http.Request, _ openapi.WhiteboardId, _ int) {
	notAvailable(w, r)
}

func (pending) NameWhiteboardVersion(w http.ResponseWriter, r *http.Request, _ openapi.WhiteboardId, _ int) {
	notAvailable(w, r)
}

func (pending) ListWhiteboards(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID, _ openapi.ListWhiteboardsParams) {
	notAvailable(w, r)
}

func (pending) ReadWhiteboard(w http.ResponseWriter, r *http.Request, _ openapi.WhiteboardId) {
	notAvailable(w, r)
}

func (pending) RestoreWhiteboard(w http.ResponseWriter, r *http.Request, _ openapi.WhiteboardId) {
	notAvailable(w, r)
}

func (pending) TrashWhiteboard(w http.ResponseWriter, r *http.Request, _ openapi.WhiteboardId) {
	notAvailable(w, r)
}

func (pending) UpdateWhiteboard(w http.ResponseWriter, r *http.Request, _ openapi.WhiteboardId, _ openapi.UpdateWhiteboardParams) {
	notAvailable(w, r)
}

// The assets and configuration module.

func (pending) CreateCi(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID) {
	notAvailable(w, r)
}

func (pending) DefineCiClass(w http.ResponseWriter, r *http.Request, _ string, _ openapi.DefineCiClassParams) {
	notAvailable(w, r)
}

func (pending) DefineCiRelationType(w http.ResponseWriter, r *http.Request, _ string, _ openapi.DefineCiRelationTypeParams) {
	notAvailable(w, r)
}

func (pending) DefineCiSource(w http.ResponseWriter, r *http.Request, _ string, _ openapi.DefineCiSourceParams) {
	notAvailable(w, r)
}

func (pending) ListCiConnectors(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID) {
	notAvailable(w, r)
}

func (pending) DefineCiConnector(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID, _ string, _ openapi.DefineCiConnectorParams) {
	notAvailable(w, r)
}

func (pending) SetCiConnectorCredential(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID) {
	notAvailable(w, r)
}

func (pending) RunCiConnector(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID) {
	notAvailable(w, r)
}

func (pending) ListCiAlerts(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID, _ openapi.ListCiAlertsParams) {
	notAvailable(w, r)
}

func (pending) DeliverCiAlerts(w http.ResponseWriter, r *http.Request, _, _ openapi_types.UUID, _ openapi.DeliverCiAlertsParams) {
	notAvailable(w, r)
}

func (pending) DeliverCiInventory(w http.ResponseWriter, r *http.Request, _, _ openapi_types.UUID, _ openapi.DeliverCiInventoryParams) {
	notAvailable(w, r)
}

func (pending) DismissCiHold(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID) {
	notAvailable(w, r)
}

func (pending) ImportCiFile(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID) {
	notAvailable(w, r)
}

func (pending) ListCiClasses(w http.ResponseWriter, r *http.Request) {
	notAvailable(w, r)
}

func (pending) ListCiDuplicates(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID, _ openapi.ListCiDuplicatesParams) {
	notAvailable(w, r)
}

func (pending) ListCiHolds(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID, _ openapi.ListCiHoldsParams) {
	notAvailable(w, r)
}

func (pending) ListCiRelationTypes(w http.ResponseWriter, r *http.Request) {
	notAvailable(w, r)
}

func (pending) ListCiRuns(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID, _ openapi.ListCiRunsParams) {
	notAvailable(w, r)
}

func (pending) ListCiSources(w http.ResponseWriter, r *http.Request) {
	notAvailable(w, r)
}

func (pending) ListCis(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID, _ openapi.ListCisParams) {
	notAvailable(w, r)
}

func (pending) ReadCi(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID) {
	notAvailable(w, r)
}

func (pending) ListCiBacklinks(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID) {
	notAvailable(w, r)
}

func (pending) ReadCiImpact(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID, _ openapi.ReadCiImpactParams) {
	notAvailable(w, r)
}

func (pending) ReadCiRun(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID) {
	notAvailable(w, r)
}

func (pending) ReadCmdbHealth(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID) {
	notAvailable(w, r)
}

func (pending) ReconcileCis(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID) {
	notAvailable(w, r)
}

func (pending) RelateCis(w http.ResponseWriter, r *http.Request) {
	notAvailable(w, r)
}

func (pending) ResolveCiDuplicate(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID) {
	notAvailable(w, r)
}

func (pending) SetCiCompliance(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID, _ openapi.SetCiComplianceParams) {
	notAvailable(w, r)
}

func (pending) UnrelateCis(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID) {
	notAvailable(w, r)
}

func (pending) UpdateCi(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID, _ openapi.UpdateCiParams) {
	notAvailable(w, r)
}

// The service desk's calendars, SLA policies and an entry's SLA (M5), answered by the generated
// mapping.
func (pending) ListBusinessCalendars(w http.ResponseWriter, r *http.Request, _ openapi.ListBusinessCalendarsParams) {
	notAvailable(w, r)
}
func (pending) DeleteBusinessCalendar(w http.ResponseWriter, r *http.Request, _ string) {
	notAvailable(w, r)
}
func (pending) DefineBusinessCalendar(w http.ResponseWriter, r *http.Request, _ string, _ openapi.DefineBusinessCalendarParams) {
	notAvailable(w, r)
}
func (pending) ListHubCalendars(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID) {
	notAvailable(w, r)
}
func (pending) DeleteHubCalendar(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID, _ string) {
	notAvailable(w, r)
}
func (pending) DefineHubCalendar(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID, _ string, _ openapi.DefineHubCalendarParams) {
	notAvailable(w, r)
}

//nolint:revive // var-naming: the contract's operationId
func (pending) ReadEntrySla(w http.ResponseWriter, r *http.Request, _ openapi.ItemId) {
	notAvailable(w, r)
}

//nolint:revive // var-naming: the contract's operationId
func (pending) ListSlaPolicies(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }

//nolint:revive // var-naming: the contract's operationId
func (pending) DeleteSlaPolicy(w http.ResponseWriter, r *http.Request, _ string) { notAvailable(w, r) }

//nolint:revive // var-naming: the contract's operationId
func (pending) CopySlaPolicyHere(w http.ResponseWriter, r *http.Request, _ string) {
	notAvailable(w, r)
}

//nolint:revive // var-naming: the contract's operationId
func (pending) DefineSlaPolicy(w http.ResponseWriter, r *http.Request, _ string, _ openapi.DefineSlaPolicyParams) {
	notAvailable(w, r)
}

//nolint:revive // var-naming: the contract's operationId
func (pending) ReportSla(w http.ResponseWriter, r *http.Request, _ openapi.ReportSlaParams) {
	notAvailable(w, r)
}
func (pending) ReadMyDeadlinesKept(w http.ResponseWriter, r *http.Request, _ openapi.ReadMyDeadlinesKeptParams) {
	notAvailable(w, r)
}
func (pending) GetDeskLogo(w http.ResponseWriter, r *http.Request, _ openapi.ContainerId) {
	notAvailable(w, r)
}

func (pending) SetDeskLogo(w http.ResponseWriter, r *http.Request, _ openapi.ContainerId) {
	notAvailable(w, r)
}

func (pending) RemoveDeskLogo(w http.ResponseWriter, r *http.Request, _ openapi.ContainerId) {
	notAvailable(w, r)
}

func (pending) ReadWorkspaceLook(w http.ResponseWriter, r *http.Request) {
	notAvailable(w, r)
}

func (pending) SetWorkspaceHeader(w http.ResponseWriter, r *http.Request) {
	notAvailable(w, r)
}

func (pending) SetWorkspacePicture(w http.ResponseWriter, r *http.Request, _ openapi.WorkspacePicture) {
	notAvailable(w, r)
}

func (pending) RemoveWorkspacePicture(w http.ResponseWriter, r *http.Request, _ openapi.WorkspacePicture) {
	notAvailable(w, r)
}

func (pending) ListRequestCatalogue(w http.ResponseWriter, r *http.Request, _ openapi.ListRequestCatalogueParams) {
	notAvailable(w, r)
}
func (pending) ListMyRequests(w http.ResponseWriter, r *http.Request, _ openapi.ListMyRequestsParams) {
	notAvailable(w, r)
}
func (pending) RaiseRequest(w http.ResponseWriter, r *http.Request, _ openapi.RaiseRequestParams) {
	notAvailable(w, r)
}
func (pending) ReadMyRequest(w http.ResponseWriter, r *http.Request, _ openapi.ItemId) {
	notAvailable(w, r)
}
func (pending) ListMyOpenEntries(w http.ResponseWriter, r *http.Request, _ openapi.ListMyOpenEntriesParams) {
	notAvailable(w, r)
}
func (pending) SearchEverywhere(w http.ResponseWriter, r *http.Request) {
	notAvailable(w, r)
}
func (pending) SearchAll(w http.ResponseWriter, r *http.Request) {
	notAvailable(w, r)
}
func (pending) CommentOnMyRequest(w http.ResponseWriter, r *http.Request, _ openapi.ItemId, _ openapi.CommentOnMyRequestParams) {
	notAvailable(w, r)
}

// The service desk's canned replies (UC-SVC-06), answered by the generated mapping.
func (pending) ListReplyTemplates(w http.ResponseWriter, r *http.Request)         { notAvailable(w, r) }
func (pending) ListRequesterOrganisations(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }
func (pending) DeleteRequesterOrganisation(w http.ResponseWriter, r *http.Request, _ string) {
	notAvailable(w, r)
}
func (pending) DefineRequesterOrganisation(w http.ResponseWriter, r *http.Request, _ string, _ openapi.DefineRequesterOrganisationParams) {
	notAvailable(w, r)
}
func (pending) DeleteReplyTemplate(w http.ResponseWriter, r *http.Request, _ string) {
	notAvailable(w, r)
}
func (pending) DefineReplyTemplate(w http.ResponseWriter, r *http.Request, _ string, _ openapi.DefineReplyTemplateParams) {
	notAvailable(w, r)
}
func (pending) RenderReplyTemplate(w http.ResponseWriter, r *http.Request, _ openapi.ItemId, _ string) {
	notAvailable(w, r)
}
func (pending) RateMyRequest(w http.ResponseWriter, r *http.Request, _ openapi.ItemId) {
	notAvailable(w, r)
}
func (pending) ListMyApprovals(w http.ResponseWriter, r *http.Request, _ openapi.ListMyApprovalsParams) {
	notAvailable(w, r)
}
func (pending) ReadApprovalDelegation(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }
func (pending) SetApprovalDelegation(w http.ResponseWriter, r *http.Request)  { notAvailable(w, r) }
func (pending) EndApprovalDelegation(w http.ResponseWriter, r *http.Request)  { notAvailable(w, r) }
func (pending) DecideApproval(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID) {
	notAvailable(w, r)
}
func (pending) ReadEntryApprovals(w http.ResponseWriter, r *http.Request, _ openapi.ItemId) {
	notAvailable(w, r)
}
func (pending) ReadPlanSchedule(w http.ResponseWriter, r *http.Request, _ openapi.PlanId, _ openapi.ReadPlanScheduleParams) {
	notAvailable(w, r)
}
func (pending) ApplyPlanSchedule(w http.ResponseWriter, r *http.Request, _ openapi.PlanId) {
	notAvailable(w, r)
}
func (pending) ListBaselines(w http.ResponseWriter, r *http.Request, _ openapi.PlanId) {
	notAvailable(w, r)
}
func (pending) TakeBaseline(w http.ResponseWriter, r *http.Request, _ openapi.PlanId) {
	notAvailable(w, r)
}
func (pending) CompareBaseline(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID) {
	notAvailable(w, r)
}
func (pending) DeleteBaseline(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID) {
	notAvailable(w, r)
}
func (pending) SetDependencyTiming(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID) {
	notAvailable(w, r)
}
func (pending) SetEntryScheduling(w http.ResponseWriter, r *http.Request, _ openapi.ItemId) {
	notAvailable(w, r)
}
func (pending) ListSprints(w http.ResponseWriter, r *http.Request, _ openapi.SprintCollectionId, _ openapi.ListSprintsParams) {
	notAvailable(w, r)
}
func (pending) CreateSprint(w http.ResponseWriter, r *http.Request, _ openapi.SprintCollectionId) {
	notAvailable(w, r)
}
func (pending) ReadSprintBacklog(w http.ResponseWriter, r *http.Request, _ openapi.SprintCollectionId) {
	notAvailable(w, r)
}
func (pending) ReadVelocity(w http.ResponseWriter, r *http.Request, _ openapi.SprintCollectionId) {
	notAvailable(w, r)
}
func (pending) ListMyRunningSprints(w http.ResponseWriter, r *http.Request) {
	notAvailable(w, r)
}
func (pending) ReadSprint(w http.ResponseWriter, r *http.Request, _ openapi.SprintId, _ openapi.ReadSprintParams) {
	notAvailable(w, r)
}
func (pending) UpdateSprint(w http.ResponseWriter, r *http.Request, _ openapi.SprintId, _ openapi.UpdateSprintParams) {
	notAvailable(w, r)
}
func (pending) DeleteSprint(w http.ResponseWriter, r *http.Request, _ openapi.SprintId) {
	notAvailable(w, r)
}
func (pending) RestoreSprint(w http.ResponseWriter, r *http.Request, _ openapi.SprintId) {
	notAvailable(w, r)
}
func (pending) StartSprint(w http.ResponseWriter, r *http.Request, _ openapi.SprintId) {
	notAvailable(w, r)
}
func (pending) CloseSprint(w http.ResponseWriter, r *http.Request, _ openapi.SprintId) {
	notAvailable(w, r)
}
func (pending) AddSprintEntries(w http.ResponseWriter, r *http.Request, _ openapi.SprintId) {
	notAvailable(w, r)
}
func (pending) RemoveSprintEntries(w http.ResponseWriter, r *http.Request, _ openapi.SprintId) {
	notAvailable(w, r)
}
func (pending) SetEntryEstimate(w http.ResponseWriter, r *http.Request, _ openapi.ItemId) {
	notAvailable(w, r)
}
func (pending) ClearEntryEstimate(w http.ResponseWriter, r *http.Request, _ openapi.ItemId) {
	notAvailable(w, r)
}
func (pending) ListTimeRecords(w http.ResponseWriter, r *http.Request, _ openapi.ListTimeRecordsParams) {
	notAvailable(w, r)
}
func (pending) LogTime(w http.ResponseWriter, r *http.Request) {
	notAvailable(w, r)
}
func (pending) UpdateTimeRecord(w http.ResponseWriter, r *http.Request, _ openapi.TimeRecordId, _ openapi.UpdateTimeRecordParams) {
	notAvailable(w, r)
}
func (pending) DeleteTimeRecord(w http.ResponseWriter, r *http.Request, _ openapi.TimeRecordId, _ openapi.DeleteTimeRecordParams) {
	notAvailable(w, r)
}

func (pending) RestoreTimeRecord(w http.ResponseWriter, r *http.Request, _ openapi.TimeRecordId) {
	notAvailable(w, r)
}
func (pending) CorrectTimeRecord(w http.ResponseWriter, r *http.Request, _ openapi.TimeRecordId) {
	notAvailable(w, r)
}
func (pending) ReadTimeReport(w http.ResponseWriter, r *http.Request) {
	notAvailable(w, r)
}
func (pending) ExportTimeRecords(w http.ResponseWriter, r *http.Request) {
	notAvailable(w, r)
}
func (pending) ReadTimer(w http.ResponseWriter, r *http.Request) {
	notAvailable(w, r)
}
func (pending) DiscardTimer(w http.ResponseWriter, r *http.Request) {
	notAvailable(w, r)
}
func (pending) StartTimer(w http.ResponseWriter, r *http.Request) {
	notAvailable(w, r)
}
func (pending) StopTimer(w http.ResponseWriter, r *http.Request) {
	notAvailable(w, r)
}
func (pending) ListTimesheets(w http.ResponseWriter, r *http.Request, _ openapi.ListTimesheetsParams) {
	notAvailable(w, r)
}
func (pending) ReadTimesheet(w http.ResponseWriter, r *http.Request, _ openapi.WeekOfTimesheet, _ openapi.ReadTimesheetParams) {
	notAvailable(w, r)
}
func (pending) CopyTimesheetWeek(w http.ResponseWriter, r *http.Request, _ openapi.WeekOfTimesheet) {
	notAvailable(w, r)
}
func (pending) SubmitTimesheet(w http.ResponseWriter, r *http.Request, _ openapi.WeekOfTimesheet) {
	notAvailable(w, r)
}
func (pending) WithdrawTimesheet(w http.ResponseWriter, r *http.Request, _ openapi.WeekOfTimesheet) {
	notAvailable(w, r)
}
func (pending) ApproveTimesheet(w http.ResponseWriter, r *http.Request, _ openapi.WeekOfTimesheet) {
	notAvailable(w, r)
}
func (pending) RejectTimesheet(w http.ResponseWriter, r *http.Request, _ openapi.WeekOfTimesheet) {
	notAvailable(w, r)
}
func (pending) ListWorkTypes(w http.ResponseWriter, r *http.Request) {
	notAvailable(w, r)
}
func (pending) DefineWorkType(w http.ResponseWriter, r *http.Request, _ string) {
	notAvailable(w, r)
}
func (pending) ReadTimePolicy(w http.ResponseWriter, r *http.Request) {
	notAvailable(w, r)
}
func (pending) SetTimePolicy(w http.ResponseWriter, r *http.Request) {
	notAvailable(w, r)
}
func (pending) ReadEstimatesVsActuals(w http.ResponseWriter, r *http.Request, _ openapi.PlanId) {
	notAvailable(w, r)
}
func (pending) ReadWorkload(w http.ResponseWriter, r *http.Request, _ openapi.PlanId, _ openapi.ReadWorkloadParams) {
	notAvailable(w, r)
}
func (pending) ReadBudget(w http.ResponseWriter, r *http.Request, _ openapi.PlanId) {
	notAvailable(w, r)
}
func (pending) SetBudget(w http.ResponseWriter, r *http.Request, _ openapi.PlanId) {
	notAvailable(w, r)
}
func (pending) RemoveBudget(w http.ResponseWriter, r *http.Request, _ openapi.PlanId, _ openapi.RemoveBudgetParams) {
	notAvailable(w, r)
}
func (pending) ListCapacities(w http.ResponseWriter, r *http.Request, _ openapi.ListCapacitiesParams) {
	notAvailable(w, r)
}
func (pending) SetCapacity(w http.ResponseWriter, r *http.Request, _ string) {
	notAvailable(w, r)
}
func (pending) RemoveCapacity(w http.ResponseWriter, r *http.Request, _ string, _ openapi.RemoveCapacityParams) {
	notAvailable(w, r)
}
func (pending) ListAbsences(w http.ResponseWriter, r *http.Request, _ openapi.ListAbsencesParams) {
	notAvailable(w, r)
}
func (pending) RecordAbsence(w http.ResponseWriter, r *http.Request) {
	notAvailable(w, r)
}
func (pending) UpdateAbsence(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID, _ openapi.UpdateAbsenceParams) {
	notAvailable(w, r)
}
func (pending) RemoveAbsence(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID, _ openapi.RemoveAbsenceParams) {
	notAvailable(w, r)
}
func (pending) ListCostRates(w http.ResponseWriter, r *http.Request) {
	notAvailable(w, r)
}
func (pending) SetCostRate(w http.ResponseWriter, r *http.Request) {
	notAvailable(w, r)
}
func (pending) ChangeCostRate(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID, _ openapi.ChangeCostRateParams) {
	notAvailable(w, r)
}
func (pending) RemoveCostRate(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID, _ openapi.RemoveCostRateParams) {
	notAvailable(w, r)
}
func (pending) ListBillingRates(w http.ResponseWriter, r *http.Request, _ openapi.PlanId) {
	notAvailable(w, r)
}
func (pending) SetBillingRate(w http.ResponseWriter, r *http.Request, _ openapi.PlanId) {
	notAvailable(w, r)
}
func (pending) ChangeBillingRate(w http.ResponseWriter, r *http.Request, _ openapi.PlanId, _ openapi_types.UUID, _ openapi.ChangeBillingRateParams) {
	notAvailable(w, r)
}
func (pending) RemoveBillingRate(w http.ResponseWriter, r *http.Request, _ openapi.PlanId, _ openapi_types.UUID, _ openapi.RemoveBillingRateParams) {
	notAvailable(w, r)
}

// The goals and insight operations (M8).
func (pending) ListGoalPeriods(w http.ResponseWriter, r *http.Request) {
	notAvailable(w, r)
}

func (pending) DefineGoalPeriod(w http.ResponseWriter, r *http.Request) {
	notAvailable(w, r)
}

func (pending) ChangeGoalPeriod(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID, _ openapi.ChangeGoalPeriodParams) {
	notAvailable(w, r)
}

func (pending) CloseGoalPeriod(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID, _ openapi.CloseGoalPeriodParams) {
	notAvailable(w, r)
}

func (pending) ListGoals(w http.ResponseWriter, r *http.Request, _ openapi.ListGoalsParams) {
	notAvailable(w, r)
}

func (pending) ReadGoal(w http.ResponseWriter, r *http.Request, _ openapi.GoalId) {
	notAvailable(w, r)
}

func (pending) CreateGoal(w http.ResponseWriter, r *http.Request) {
	notAvailable(w, r)
}

func (pending) UpdateGoal(w http.ResponseWriter, r *http.Request, _ openapi.GoalId, _ openapi.UpdateGoalParams) {
	notAvailable(w, r)
}

func (pending) DeleteGoal(w http.ResponseWriter, r *http.Request, _ openapi.GoalId, _ openapi.DeleteGoalParams) {
	notAvailable(w, r)
}

func (pending) RestoreGoal(w http.ResponseWriter, r *http.Request, _ openapi.GoalId) {
	notAvailable(w, r)
}

func (pending) RestoreDashboard(w http.ResponseWriter, r *http.Request, _ openapi.DashboardId) {
	notAvailable(w, r)
}

func (pending) LinkGoalEntries(w http.ResponseWriter, r *http.Request, _ openapi.GoalId) {
	notAvailable(w, r)
}

func (pending) UnlinkGoalEntry(w http.ResponseWriter, r *http.Request, _ openapi.GoalId, _ openapi_types.UUID) {
	notAvailable(w, r)
}

func (pending) CheckInGoal(w http.ResponseWriter, r *http.Request, _ openapi.GoalId) {
	notAvailable(w, r)
}

func (pending) ListGoalCheckIns(w http.ResponseWriter, r *http.Request, _ openapi.GoalId) {
	notAvailable(w, r)
}

func (pending) ListEntryGoals(w http.ResponseWriter, r *http.Request, _ openapi.ItemId) {
	notAvailable(w, r)
}

func (pending) ListPortfolios(w http.ResponseWriter, r *http.Request) {
	notAvailable(w, r)
}

func (pending) ReadPortfolio(w http.ResponseWriter, r *http.Request, _ openapi.PortfolioId) {
	notAvailable(w, r)
}

func (pending) CreatePortfolio(w http.ResponseWriter, r *http.Request) {
	notAvailable(w, r)
}

func (pending) UpdatePortfolio(w http.ResponseWriter, r *http.Request, _ openapi.PortfolioId, _ openapi.UpdatePortfolioParams) {
	notAvailable(w, r)
}

func (pending) DeletePortfolio(w http.ResponseWriter, r *http.Request, _ openapi.PortfolioId, _ openapi.DeletePortfolioParams) {
	notAvailable(w, r)
}

func (pending) ReportPortfolioStatus(w http.ResponseWriter, r *http.Request, _ openapi.PortfolioId) {
	notAvailable(w, r)
}

func (pending) ListPortfolioUpdates(w http.ResponseWriter, r *http.Request, _ openapi.PortfolioId) {
	notAvailable(w, r)
}

func (pending) ListDashboards(w http.ResponseWriter, r *http.Request, _ openapi.ListDashboardsParams) {
	notAvailable(w, r)
}

func (pending) ReadDashboard(w http.ResponseWriter, r *http.Request, _ openapi.DashboardId) {
	notAvailable(w, r)
}

func (pending) CreateDashboard(w http.ResponseWriter, r *http.Request) {
	notAvailable(w, r)
}

func (pending) UpdateDashboard(w http.ResponseWriter, r *http.Request, _ openapi.DashboardId, _ openapi.UpdateDashboardParams) {
	notAvailable(w, r)
}

func (pending) DeleteDashboard(w http.ResponseWriter, r *http.Request, _ openapi.DashboardId, _ openapi.DeleteDashboardParams) {
	notAvailable(w, r)
}

func (pending) ReadDashboardFigures(w http.ResponseWriter, r *http.Request, _ openapi.DashboardId) {
	notAvailable(w, r)
}

func (pending) DraftDashboardFigures(w http.ResponseWriter, r *http.Request, _ openapi.DashboardId) {
	notAvailable(w, r)
}

func (pending) ReadDashboardDigest(w http.ResponseWriter, r *http.Request, _ openapi.DashboardId) {
	notAvailable(w, r)
}

func (pending) SetDashboardDigest(w http.ResponseWriter, r *http.Request, _ openapi.DashboardId) {
	notAvailable(w, r)
}

func (pending) DeleteDashboardDigest(w http.ResponseWriter, r *http.Request, _ openapi.DashboardId) {
	notAvailable(w, r)
}

func (pending) ListAgentModels(w http.ResponseWriter, r *http.Request) {
	notAvailable(w, r)
}

func (pending) RegisterAgentModel(w http.ResponseWriter, r *http.Request) {
	notAvailable(w, r)
}

func (pending) ChangeAgentModel(w http.ResponseWriter, r *http.Request, _ openapi.AgentModelId, _ openapi.ChangeAgentModelParams) {
	notAvailable(w, r)
}

func (pending) ListAgents(w http.ResponseWriter, r *http.Request, _ openapi.ListAgentsParams) {
	notAvailable(w, r)
}

func (pending) RegisterAgent(w http.ResponseWriter, r *http.Request) {
	notAvailable(w, r)
}

func (pending) ReadAgentHalt(w http.ResponseWriter, r *http.Request) {
	notAvailable(w, r)
}

func (pending) SetAgentHalt(w http.ResponseWriter, r *http.Request) {
	notAvailable(w, r)
}

func (pending) ReadAgentMetering(w http.ResponseWriter, r *http.Request, _ openapi.ReadAgentMeteringParams) {
	notAvailable(w, r)
}

func (pending) ReadAgent(w http.ResponseWriter, r *http.Request, _ openapi.AgentId) {
	notAvailable(w, r)
}

func (pending) ChangeAgent(w http.ResponseWriter, r *http.Request, _ openapi.AgentId, _ openapi.ChangeAgentParams) {
	notAvailable(w, r)
}

func (pending) ApproveAgent(w http.ResponseWriter, r *http.Request, _ openapi.AgentId) {
	notAvailable(w, r)
}

func (pending) ActivateAgent(w http.ResponseWriter, r *http.Request, _ openapi.AgentId) {
	notAvailable(w, r)
}

func (pending) SuspendAgent(w http.ResponseWriter, r *http.Request, _ openapi.AgentId) {
	notAvailable(w, r)
}

func (pending) RetireAgent(w http.ResponseWriter, r *http.Request, _ openapi.AgentId) {
	notAvailable(w, r)
}

func (pending) ListAgentActions(w http.ResponseWriter, r *http.Request, _ openapi.AgentId, _ openapi.ListAgentActionsParams) {
	notAvailable(w, r)
}

func (pending) ListAgentCases(w http.ResponseWriter, r *http.Request, _ openapi.AgentId) {
	notAvailable(w, r)
}

func (pending) AddAgentCase(w http.ResponseWriter, r *http.Request, _ openapi.AgentId) {
	notAvailable(w, r)
}

func (pending) RemoveAgentCase(w http.ResponseWriter, r *http.Request, _ openapi.AgentId, _ openapi_types.UUID) {
	notAvailable(w, r)
}

func (pending) ListAgentEvaluations(w http.ResponseWriter, r *http.Request, _ openapi.AgentId) {
	notAvailable(w, r)
}

func (pending) ListAgentJobs(w http.ResponseWriter, r *http.Request, _ openapi.AgentId) {
	notAvailable(w, r)
}

func (pending) StartAgentJob(w http.ResponseWriter, r *http.Request, _ openapi.AgentId) {
	notAvailable(w, r)
}

func (pending) RecordAgentEvaluation(w http.ResponseWriter, r *http.Request, _ openapi.AgentId) {
	notAvailable(w, r)
}

func (pending) RunAgentEvaluation(w http.ResponseWriter, r *http.Request, _ openapi.AgentId) {
	notAvailable(w, r)
}

func (pending) ListAgentRequests(w http.ResponseWriter, r *http.Request, _ openapi.ListAgentRequestsParams) {
	notAvailable(w, r)
}

func (pending) DecideAgentRequest(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID) {
	notAvailable(w, r)
}

func (pending) ListValueProvenance(w http.ResponseWriter, r *http.Request, _ openapi.ItemId) {
	notAvailable(w, r)
}

func (pending) GetScimServiceProviderConfig(w http.ResponseWriter, r *http.Request) {
	notAvailable(w, r)
}

func (pending) ListScimResourceTypes(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }

func (pending) ListScimSchemas(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }

func (pending) ListScimUsers(w http.ResponseWriter, r *http.Request, _ openapi.ListScimUsersParams) {
	notAvailable(w, r)
}

func (pending) CreateScimUser(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }

func (pending) GetScimUser(w http.ResponseWriter, r *http.Request, _ openapi.ScimUserId) {
	notAvailable(w, r)
}

func (pending) ReplaceScimUser(w http.ResponseWriter, r *http.Request, _ openapi.ScimUserId) {
	notAvailable(w, r)
}

func (pending) PatchScimUser(w http.ResponseWriter, r *http.Request, _ openapi.ScimUserId) {
	notAvailable(w, r)
}

func (pending) DeleteScimUser(w http.ResponseWriter, r *http.Request, _ openapi.ScimUserId) {
	notAvailable(w, r)
}

func (pending) ListScimGroups(w http.ResponseWriter, r *http.Request, _ openapi.ListScimGroupsParams) {
	notAvailable(w, r)
}

func (pending) CreateScimGroup(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }

func (pending) GetScimGroup(w http.ResponseWriter, r *http.Request, _ openapi.ScimGroupId, _ openapi.GetScimGroupParams) {
	notAvailable(w, r)
}

func (pending) ReplaceScimGroup(w http.ResponseWriter, r *http.Request, _ openapi.ScimGroupId) {
	notAvailable(w, r)
}

func (pending) PatchScimGroup(w http.ResponseWriter, r *http.Request, _ openapi.ScimGroupId) {
	notAvailable(w, r)
}

func (pending) DeleteScimGroup(w http.ResponseWriter, r *http.Request, _ openapi.ScimGroupId) {
	notAvailable(w, r)
}

func (pending) GetViewAs(w http.ResponseWriter, r *http.Request)       { notAvailable(w, r) }
func (pending) StartViewAs(w http.ResponseWriter, r *http.Request)     { notAvailable(w, r) }
func (pending) EndViewAs(w http.ResponseWriter, r *http.Request)       { notAvailable(w, r) }
func (pending) ReadAgentPolicy(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }
func (pending) SetAgentPolicy(w http.ResponseWriter, r *http.Request)  { notAvailable(w, r) }

func (pending) RestrictPage(w http.ResponseWriter, r *http.Request, _ openapi.PageId) {
	notAvailable(w, r)
}

func (pending) ReadPageAccess(w http.ResponseWriter, r *http.Request, _ openapi.PageId) {
	notAvailable(w, r)
}

func (pending) SharePage(w http.ResponseWriter, r *http.Request, _ openapi.PageId) {
	notAvailable(w, r)
}

func (pending) UnsharePage(w http.ResponseWriter, r *http.Request, _ openapi.PageId, _ openapi_types.UUID) {
	notAvailable(w, r)
}

func (pending) ListSharedPages(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }

func (pending) ReadPersonalSpace(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }

func (pending) OpenDailyNote(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }

func (pending) CreatePagePublicLink(w http.ResponseWriter, r *http.Request, _ openapi.PageId) {
	notAvailable(w, r)
}

func (pending) DeletePagePublicLink(w http.ResponseWriter, r *http.Request, _ openapi.PageId) {
	notAvailable(w, r)
}

func (pending) ReadPublicLinksPolicy(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }
func (pending) ReadDocumentServer(w http.ResponseWriter, r *http.Request)    { notAvailable(w, r) }
func (pending) SetDocumentServer(w http.ResponseWriter, r *http.Request)     { notAvailable(w, r) }
func (pending) CheckDocumentServer(w http.ResponseWriter, r *http.Request)   { notAvailable(w, r) }

func (pending) SetPublicLinksPolicy(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }

func (pending) GetPublicPage(w http.ResponseWriter, r *http.Request, _ string) { notAvailable(w, r) }

func (pending) GetPublicPageMedia(w http.ResponseWriter, r *http.Request, _ string, _ openapi.MediaId) {
	notAvailable(w, r)
}

func (pending) ReadPortfolioPublicLink(w http.ResponseWriter, r *http.Request, _ openapi.PortfolioId) {
	notAvailable(w, r)
}

func (pending) CreatePortfolioPublicLink(w http.ResponseWriter, r *http.Request, _ openapi.PortfolioId) {
	notAvailable(w, r)
}

func (pending) DeletePortfolioPublicLink(w http.ResponseWriter, r *http.Request, _ openapi.PortfolioId) {
	notAvailable(w, r)
}

func (pending) ReadPublicRoadmapsPolicy(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }

func (pending) SetPublicRoadmapsPolicy(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }

func (pending) GetPublicRoadmap(w http.ResponseWriter, r *http.Request, _ string, _ openapi.GetPublicRoadmapParams) {
	notAvailable(w, r)
}

func (pending) ReadPublicForm(w http.ResponseWriter, r *http.Request, _ openapi.PublicFormCollectionId) {
	notAvailable(w, r)
}

func (pending) CreatePublicForm(w http.ResponseWriter, r *http.Request, _ openapi.PublicFormCollectionId) {
	notAvailable(w, r)
}

func (pending) DeletePublicForm(w http.ResponseWriter, r *http.Request, _ openapi.PublicFormCollectionId) {
	notAvailable(w, r)
}

func (pending) ReadPublicFormsPolicy(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }

func (pending) SetPublicFormsPolicy(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }

func (pending) GetPublicForm(w http.ResponseWriter, r *http.Request, _ string) { notAvailable(w, r) }

func (pending) SubmitPublicForm(w http.ResponseWriter, r *http.Request, _ string) { notAvailable(w, r) }

func (pending) AnswerSatisfactionLink(w http.ResponseWriter, r *http.Request, _ string) {
	notAvailable(w, r)
}

func (pending) PublishPageToPortal(w http.ResponseWriter, r *http.Request, _ openapi.PageId) {
	notAvailable(w, r)
}

func (pending) UnpublishPageFromPortal(w http.ResponseWriter, r *http.Request, _ openapi.PageId, _ openapi_types.UUID) {
	notAvailable(w, r)
}

func (pending) ListPageLanguageVariants(w http.ResponseWriter, r *http.Request, _ openapi.PageId) {
	notAvailable(w, r)
}

func (pending) LinkPageLanguageVariant(w http.ResponseWriter, r *http.Request, _ openapi.PageId) {
	notAvailable(w, r)
}

func (pending) UnlinkPageLanguageVariant(w http.ResponseWriter, r *http.Request, _ openapi.PageId) {
	notAvailable(w, r)
}

func (pending) ListPortalKnowledge(w http.ResponseWriter, r *http.Request, _ openapi.ListPortalKnowledgeParams) {
	notAvailable(w, r)
}

func (pending) SuggestArticles(w http.ResponseWriter, r *http.Request, _ openapi.SuggestArticlesParams) {
	notAvailable(w, r)
}

func (pending) ReadArticle(w http.ResponseWriter, r *http.Request, _ openapi.PageId, _ openapi.ReadArticleParams) {
	notAvailable(w, r)
}

func (pending) RateArticle(w http.ResponseWriter, r *http.Request, _ openapi.PageId) {
	notAvailable(w, r)
}

func (pending) AttachPageMedia(w http.ResponseWriter, r *http.Request, _ openapi.PageId) {
	notAvailable(w, r)
}

func (pending) AffectEntryCi(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID, _ openapi_types.UUID) {
	notAvailable(w, r)
}

func (pending) AttestCi(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID, _ openapi_types.UUID) {
	notAvailable(w, r)
}

func (pending) CloseCiCampaign(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID, _ openapi.CloseCiCampaignParams) {
	notAvailable(w, r)
}

func (pending) DefineCiGroup(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID, _ string, _ openapi.DefineCiGroupParams) {
	notAvailable(w, r)
}

func (pending) DeleteCiGroup(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID, _ string, _ openapi.DeleteCiGroupParams) {
	notAvailable(w, r)
}

func (pending) ConfirmCi(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID) {
	notAvailable(w, r)
}

func (pending) RemindCiCampaign(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID) {
	notAvailable(w, r)
}

func (pending) DefineSoftwareAlias(w http.ResponseWriter, r *http.Request, _ openapi.DefineSoftwareAliasParams) {
	notAvailable(w, r)
}

func (pending) ListCiAssets(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID, _ openapi.ListCiAssetsParams) {
	notAvailable(w, r)
}

func (pending) ListCiCampaigns(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID, _ openapi.ListCiCampaignsParams) {
	notAvailable(w, r)
}

func (pending) ListCiGroupMembers(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID) {
	notAvailable(w, r)
}

func (pending) ListCiGroups(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID) {
	notAvailable(w, r)
}

func (pending) ListEntryCis(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID) {
	notAvailable(w, r)
}

func (pending) ListCiWork(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID) {
	notAvailable(w, r)
}

func (pending) ListCiAttachments(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID, _ openapi.ListCiAttachmentsParams) {
	notAvailable(w, r)
}

func (pending) ListCiHistory(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID, _ openapi.ListCiHistoryParams) {
	notAvailable(w, r)
}

func (pending) AttachCiMedia(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID, _ openapi.MediaId) {
	notAvailable(w, r)
}

func (pending) DetachCiMedia(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID, _ openapi.MediaId) {
	notAvailable(w, r)
}

func (pending) ListHubCiWork(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID) {
	notAvailable(w, r)
}

func (pending) ListSoftwareAliases(w http.ResponseWriter, r *http.Request) {
	notAvailable(w, r)
}

func (pending) ListSoftwareProducts(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID) {
	notAvailable(w, r)
}

func (pending) MoveCiAsset(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID, _ openapi.MoveCiAssetParams) {
	notAvailable(w, r)
}

func (pending) ReadCiAsset(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID) {
	notAvailable(w, r)
}

func (pending) ReadCiCampaign(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID) {
	notAvailable(w, r)
}

func (pending) ReadServiceMap(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID, _ openapi.ReadServiceMapParams) {
	notAvailable(w, r)
}

func (pending) RegisterCiAsset(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID, _ openapi.RegisterCiAssetParams) {
	notAvailable(w, r)
}

func (pending) RemoveSoftwareAlias(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID) {
	notAvailable(w, r)
}

func (pending) StartCiCampaign(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID) {
	notAvailable(w, r)
}

func (pending) UnaffectEntryCi(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID, _ openapi_types.UUID) {
	notAvailable(w, r)
}
func (pending) ListReleases(w http.ResponseWriter, r *http.Request, _ openapi.HubId, _ openapi.ListReleasesParams) {
	notAvailable(w, r)
}
func (pending) CreateRelease(w http.ResponseWriter, r *http.Request, _ openapi.HubId) {
	notAvailable(w, r)
}
func (pending) ReadRelease(w http.ResponseWriter, r *http.Request, _ openapi.ReleaseId) {
	notAvailable(w, r)
}
func (pending) UpdateRelease(w http.ResponseWriter, r *http.Request, _ openapi.ReleaseId, _ openapi.UpdateReleaseParams) {
	notAvailable(w, r)
}
func (pending) DeleteRelease(w http.ResponseWriter, r *http.Request, _ openapi.ReleaseId) {
	notAvailable(w, r)
}
func (pending) RestoreRelease(w http.ResponseWriter, r *http.Request, _ openapi.ReleaseId) {
	notAvailable(w, r)
}
func (pending) PublishRelease(w http.ResponseWriter, r *http.Request, _ openapi.ReleaseId) {
	notAvailable(w, r)
}
func (pending) AddReleaseEntries(w http.ResponseWriter, r *http.Request, _ openapi.ReleaseId) {
	notAvailable(w, r)
}
func (pending) RemoveReleaseEntries(w http.ResponseWriter, r *http.Request, _ openapi.ReleaseId) {
	notAvailable(w, r)
}
func (pending) ReadPlanTolerance(w http.ResponseWriter, r *http.Request, _ openapi.PlanId, _ openapi.ReadPlanToleranceParams) {
	notAvailable(w, r)
}
func (pending) SetPlanTolerance(w http.ResponseWriter, r *http.Request, _ openapi.PlanId) {
	notAvailable(w, r)
}
func (pending) ReadPortfolioRoadmap(w http.ResponseWriter, r *http.Request, _ openapi.PortfolioId, _ openapi.ReadPortfolioRoadmapParams) {
	notAvailable(w, r)
}
func (pending) ReadWorkspaceTolerance(w http.ResponseWriter, r *http.Request) {
	notAvailable(w, r)
}
func (pending) SetWorkspaceTolerance(w http.ResponseWriter, r *http.Request) {
	notAvailable(w, r)
}
func (pending) ImportPlan(w http.ResponseWriter, r *http.Request, _ openapi.SprintCollectionId) {
	notAvailable(w, r)
}

func (pending) ListCodeHooks(w http.ResponseWriter, r *http.Request, _ openapi.HubId) {
	notAvailable(w, r)
}

func (pending) CreateCodeHook(w http.ResponseWriter, r *http.Request, _ openapi.HubId) {
	notAvailable(w, r)
}

func (pending) UpdateCodeHook(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID) {
	notAvailable(w, r)
}

func (pending) RotateCodeHookSecret(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID) {
	notAvailable(w, r)
}

func (pending) ListEntryCodeLinks(w http.ResponseWriter, r *http.Request, _ openapi.ItemId) {
	notAvailable(w, r)
}

func (pending) DeliverCode(w http.ResponseWriter, r *http.Request, _, _ openapi_types.UUID, _ openapi.DeliverCodeParams) {
	notAvailable(w, r)
}

func (pending) DeliverChat(w http.ResponseWriter, r *http.Request, _, _ openapi_types.UUID) {
	notAvailable(w, r)
}

func (pending) ListEntryFileLinks(w http.ResponseWriter, r *http.Request, _ openapi.ItemId) {
	notAvailable(w, r)
}

func (pending) LinkEntryFile(w http.ResponseWriter, r *http.Request, _ openapi.ItemId) {
	notAvailable(w, r)
}

func (pending) UnlinkEntryFile(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID) {
	notAvailable(w, r)
}

func (pending) GetDataFeedService(w http.ResponseWriter, r *http.Request, _ openapi.DataFeedToken) {
	notAvailable(w, r)
}

func (pending) GetDataFeedMetadata(w http.ResponseWriter, r *http.Request, _ openapi.DataFeedToken) {
	notAvailable(w, r)
}

func (pending) GetDataFeedEntries(w http.ResponseWriter, r *http.Request, _ openapi.DataFeedToken, _ openapi.GetDataFeedEntriesParams) {
	notAvailable(w, r)
}

func (pending) ListCalendarPushes(w http.ResponseWriter, r *http.Request) {
	notAvailable(w, r)
}

func (pending) AuthorizeCalendarPush(w http.ResponseWriter, r *http.Request, _ openapi.AuthorizeCalendarPushParams) {
	notAvailable(w, r)
}

func (pending) CompleteCalendarPushAuthorization(w http.ResponseWriter, r *http.Request, _ openapi.CompleteCalendarPushAuthorizationParams) {
	notAvailable(w, r)
}

func (pending) DisconnectCalendarPush(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID) {
	notAvailable(w, r)
}

func (pending) ListFileStoreConnections(w http.ResponseWriter, r *http.Request) {
	notAvailable(w, r)
}

func (pending) ConnectFileStore(w http.ResponseWriter, r *http.Request, _ openapi.ConnectFileStoreParams) {
	notAvailable(w, r)
}

func (pending) CompleteFileStoreConnection(w http.ResponseWriter, r *http.Request, _ openapi.CompleteFileStoreConnectionParams) {
	notAvailable(w, r)
}

func (pending) DisconnectFileStore(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID) {
	notAvailable(w, r)
}

func (pending) BrowseFileStore(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID, _ openapi.BrowseFileStoreParams) {
	notAvailable(w, r)
}

func (pending) ShareFileStoreItem(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID, _ openapi.ShareFileStoreItemParams) {
	notAvailable(w, r)
}

func (pending) ListChatBots(w http.ResponseWriter, r *http.Request, _ openapi.HubId) {
	notAvailable(w, r)
}

func (pending) CreateChatBot(w http.ResponseWriter, r *http.Request, _ openapi.HubId) {
	notAvailable(w, r)
}

func (pending) UpdateChatBot(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID) {
	notAvailable(w, r)
}

func (pending) DeleteChatBot(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID) {
	notAvailable(w, r)
}

func (pending) LinkChatAccount(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID) {
	notAvailable(w, r)
}

func (pending) UnlinkChatAccount(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID) {
	notAvailable(w, r)
}

func (pending) ReceiveSamlResponse(w http.ResponseWriter, r *http.Request) {
	notAvailable(w, r)
}

func (pending) GetSamlMetadata(w http.ResponseWriter, r *http.Request) {
	notAvailable(w, r)
}

func (pending) ShowLdapDirectory(w http.ResponseWriter, r *http.Request) {
	notAvailable(w, r)
}

func (pending) ConfigureLdapDirectory(w http.ResponseWriter, r *http.Request, _ openapi.ConfigureLdapDirectoryParams) {
	notAvailable(w, r)
}

func (pending) RemoveLdapDirectory(w http.ResponseWriter, r *http.Request, _ openapi.RemoveLdapDirectoryParams) {
	notAvailable(w, r)
}

func (pending) SyncLdapDirectory(w http.ResponseWriter, r *http.Request, _ openapi.SyncLdapDirectoryParams) {
	notAvailable(w, r)
}

func (pending) ListSampleEntries(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID) {
	notAvailable(w, r)
}

func (pending) AddSampleEntry(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID) {
	notAvailable(w, r)
}

func (pending) RemoveSampleEntries(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID) {
	notAvailable(w, r)
}

func (pending) ListWorkspaceSamples(w http.ResponseWriter, r *http.Request) {
	notAvailable(w, r)
}

func (pending) MarkWorkspaceSample(w http.ResponseWriter, r *http.Request) {
	notAvailable(w, r)
}

func (pending) RemoveWorkspaceSamples(w http.ResponseWriter, r *http.Request) {
	notAvailable(w, r)
}

func (pending) ListConfigDrafts(w http.ResponseWriter, r *http.Request) {
	notAvailable(w, r)
}

func (pending) SaveConfigDraft(w http.ResponseWriter, r *http.Request, _, _ string, _ openapi.SaveConfigDraftParams) {
	notAvailable(w, r)
}

func (pending) DiscardConfigDraft(w http.ResponseWriter, r *http.Request, _, _ string) {
	notAvailable(w, r)
}

func (pending) ListHubTemplatePages(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID) {
	notAvailable(w, r)
}

func (pending) AddHubTemplatePage(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID) {
	notAvailable(w, r)
}

func (pending) ListGoalSets(w http.ResponseWriter, r *http.Request) {
	notAvailable(w, r)
}

func (pending) AddGoalSet(w http.ResponseWriter, r *http.Request) {
	notAvailable(w, r)
}

func (pending) ListDeadLetters(w http.ResponseWriter, r *http.Request, _ openapi.ListDeadLettersParams) {
	notAvailable(w, r)
}

func (pending) RequeueDeadLetter(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID) {
	notAvailable(w, r)
}

func (pending) ClearOwnMailUndeliverable(w http.ResponseWriter, r *http.Request) {
	notAvailable(w, r)
}

// A change of a workspace's address, and the notice a member without an address is told at sign-in.
func (pending) ChangeTenantAddress(w http.ResponseWriter, r *http.Request, _ openapi.AdminTenantId, _ openapi.ChangeTenantAddressParams) {
	notAvailable(w, r)
}

func (pending) ChangeWorkspaceAddress(w http.ResponseWriter, r *http.Request, _ openapi.ChangeWorkspaceAddressParams) {
	notAvailable(w, r)
}

func (pending) ListAddressNotices(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }

func (pending) AcknowledgeAddressNotices(w http.ResponseWriter, r *http.Request) {
	notAvailable(w, r)
}

func (pending) ListOwnDomains(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }

func (pending) BlockOwnDomain(w http.ResponseWriter, r *http.Request, _ string) { notAvailable(w, r) }

func (pending) SetUpOwnDomain(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }

func (pending) RemoveOwnDomain(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }

func (pending) MakeOwnDomainMain(w http.ResponseWriter, r *http.Request, _ openapi.MakeOwnDomainMainParams) {
	notAvailable(w, r)
}

func (pending) SwitchBackFromOwnDomain(w http.ResponseWriter, r *http.Request, _ openapi.SwitchBackFromOwnDomainParams) {
	notAvailable(w, r)
}

// The image library for covers (UC-DOC-16 check 5).
func (pending) SearchCoverImages(w http.ResponseWriter, r *http.Request, _ openapi.PageId, _ openapi.SearchCoverImagesParams) {
	notAvailable(w, r)
}
func (pending) FetchCoverImage(w http.ResponseWriter, r *http.Request, _ openapi.PageId, _ string) {
	notAvailable(w, r)
}
func (pending) ReadCoverImagesPolicy(w http.ResponseWriter, r *http.Request) { notAvailable(w, r) }
func (pending) SetCoverImagesPolicy(w http.ResponseWriter, r *http.Request)  { notAvailable(w, r) }

// Posts (work-surface concept E-15).
func (pending) ListHubPosts(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID, _ openapi.ListHubPostsParams) {
	notAvailable(w, r)
}
func (pending) FollowHubPosts(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID) {
	notAvailable(w, r)
}
func (pending) CreatePost(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID) {
	notAvailable(w, r)
}
func (pending) ListUnreadPosts(w http.ResponseWriter, r *http.Request)            { notAvailable(w, r) }
func (pending) ReadPost(w http.ResponseWriter, r *http.Request, _ openapi.PageId) { notAvailable(w, r) }
func (pending) SetPostSettings(w http.ResponseWriter, r *http.Request, _ openapi.PageId) {
	notAvailable(w, r)
}
func (pending) ReadPostConfirmations(w http.ResponseWriter, r *http.Request, _ openapi.PageId) {
	notAvailable(w, r)
}
func (pending) ListPostReplies(w http.ResponseWriter, r *http.Request, _ openapi.PageId) {
	notAvailable(w, r)
}
func (pending) AddPostReply(w http.ResponseWriter, r *http.Request, _ openapi.PageId) {
	notAvailable(w, r)
}
func (pending) DeletePostReply(w http.ResponseWriter, r *http.Request, _ openapi.PageId, _ openapi_types.UUID) {
	notAvailable(w, r)
}
func (pending) UnreactToPostReply(w http.ResponseWriter, r *http.Request, _ openapi.PageId, _ openapi_types.UUID, _ string) {
	notAvailable(w, r)
}
func (pending) ReactToPostReply(w http.ResponseWriter, r *http.Request, _ openapi.PageId, _ openapi_types.UUID, _ string) {
	notAvailable(w, r)
}
func (pending) ConfirmPost(w http.ResponseWriter, r *http.Request, _ openapi.PageId) {
	notAvailable(w, r)
}
func (pending) PublishPost(w http.ResponseWriter, r *http.Request, _ openapi.PageId) {
	notAvailable(w, r)
}
func (pending) RemindPost(w http.ResponseWriter, r *http.Request, _ openapi.PageId) {
	notAvailable(w, r)
}
func (pending) MarkPostSeen(w http.ResponseWriter, r *http.Request, _ openapi.PageId) {
	notAvailable(w, r)
}

func (pending) ListGoalHistory(w http.ResponseWriter, r *http.Request, _ openapi.GoalId, _ openapi.ListGoalHistoryParams) {
	notAvailable(w, r)
}

func (pending) ListDashboardHistory(w http.ResponseWriter, r *http.Request, _ openapi.DashboardId, _ openapi.ListDashboardHistoryParams) {
	notAvailable(w, r)
}

func (pending) ListSprintHistory(w http.ResponseWriter, r *http.Request, _ openapi.SprintId, _ openapi.ListSprintHistoryParams) {
	notAvailable(w, r)
}

func (pending) ListReleaseHistory(w http.ResponseWriter, r *http.Request, _ openapi.ReleaseId, _ openapi.ListReleaseHistoryParams) {
	notAvailable(w, r)
}

func (pending) ListTimeRecordHistory(w http.ResponseWriter, r *http.Request, _ openapi.TimeRecordId, _ openapi.ListTimeRecordHistoryParams) {
	notAvailable(w, r)
}

func (pending) ListPostHistory(w http.ResponseWriter, r *http.Request, _ openapi.PageId, _ openapi.ListPostHistoryParams) {
	notAvailable(w, r)
}

func (pending) ExportCis(w http.ResponseWriter, r *http.Request, _ openapi.HubId, _ openapi.ExportCisParams) {
	notAvailable(w, r)
}

func (pending) CopyGoal(w http.ResponseWriter, r *http.Request, _ openapi.GoalId, _ openapi.CopyGoalParams) {
	notAvailable(w, r)
}

func (pending) CopyCi(w http.ResponseWriter, r *http.Request, _ openapi_types.UUID, _ openapi.CopyCiParams) {
	notAvailable(w, r)
}

func (pending) CopyWhiteboard(w http.ResponseWriter, r *http.Request, _ openapi.WhiteboardId, _ openapi.CopyWhiteboardParams) {
	notAvailable(w, r)
}

func (pending) MovePageToHub(w http.ResponseWriter, r *http.Request, _ openapi.PageId, _ openapi.MovePageToHubParams) {
	notAvailable(w, r)
}

func (pending) PreviewPageMoveToHub(w http.ResponseWriter, r *http.Request, _ openapi.PageId) {
	notAvailable(w, r)
}

func (pending) MoveWhiteboardToHub(w http.ResponseWriter, r *http.Request, _ openapi.WhiteboardId, _ openapi.MoveWhiteboardToHubParams) {
	notAvailable(w, r)
}

func (pending) PreviewWhiteboardMoveToHub(w http.ResponseWriter, r *http.Request, _ openapi.WhiteboardId) {
	notAvailable(w, r)
}

func (pending) FileJumbleEntryAsNote(
	w http.ResponseWriter, r *http.Request, _ openapi_types.UUID, _ openapi.FileJumbleEntryAsNoteParams,
) {
	notAvailable(w, r)
}

func (pending) MakeEntryFromNote(w http.ResponseWriter, r *http.Request, _ openapi.PageId, _ openapi.MakeEntryFromNoteParams) {
	notAvailable(w, r)
}

func (pending) WriteNoteAboutEntry(w http.ResponseWriter, r *http.Request, _ openapi.ItemId, _ openapi.WriteNoteAboutEntryParams) {
	notAvailable(w, r)
}
