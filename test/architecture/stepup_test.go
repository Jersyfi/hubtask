// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package architecture

import (
	"testing"

	usecases "github.com/Jersyfi/hubtask/core/application/catalogue"
)

// privilegedUseCases is security.md §5's list, as far as its operations exist in this build: the
// use cases that must demand a fresh step-up, and why.
//
// The map and the descriptors' own StepUp declarations are reconciled in both directions, so the
// next privileged action ships with a declaration or fails this build - and a declaration nobody
// meant cannot appear without being named here (identity.md §16.3).
var privilegedUseCases = map[string]string{
	"ConfigureIdentityProvider":                "which provider may vouch for this workspace's people is a way in (identity.md §16.3)",
	"ConfigureFirstIdentityProvider":           "which provider may vouch for this workspace's people is a way in (identity.md §16.3)",
	"RemoveIdentityProvider":                   "which provider may vouch for this workspace's people is a way in (identity.md §16.3)",
	"ConfigureLdapDirectory":                   "the directory decides who is in the workspace (identity.md §27)",
	"RemoveLdapDirectory":                      "the directory decides who is in the workspace (identity.md §27)",
	"SyncLdapDirectory":                        "a confirmed run switches off more people than the guard allows (identity.md §27)",
	"OfferIdentityProvider":                    "which provider may vouch for this workspace's people is a way in (identity.md §16.3)",
	"ConfigureInstanceIdentityProvider":        "a way in offered to every workspace (identity.md §16.3)",
	"RemoveInstanceIdentityProvider":           "a way in offered to every workspace (identity.md §16.3)",
	"StartRestore":                             "the destructive restore modes replace data (backup-restore.md §8.3)",
	"GrantMembership":                          "granting OWNER is changing the OWNER role",
	"OpenPrivateHub":                           "it opens a hub nobody else reaches, a fresh proof and a reason (ADR-0073 §4)",
	"CreateManagedAccount":                     "placing the account as OWNER is granting OWNER",
	"RenewInvitation":                          "a link answered to the caller instead of mailed to the person is a way into that account (identity.md §12)",
	"IssueStartPassword":                       "an administrator replaces somebody else's password (identity.md §13)",
	"ResetSecondFactor":                        "an administrator removes somebody else's second factor (identity.md §9)",
	"StartProviderConnect":                     "a provider connected from a session is a new way into the account (identity.md §11)",
	"StartPasskeyRegistration":                 "a passkey added from a session is a new way into the account (identity.md §23.2)",
	"RemoveOwnPasskey":                         "a stolen session removing a factor is the attack the factor exists against (identity.md §23.2)",
	"RevokeMembership":                         "revoking an OWNER membership is changing the OWNER role",
	"UpdateGroup":                              "changing who is in a group holding OWNER places or takes the OWNER role",
	"DeleteGroup":                              "deleting a group holding OWNER takes the OWNER role",
	"CreateAccessToken":                        "an admin-scoped token reaches the control plane",
	"RequestTenantDeletion":                    "it is the request that ends a workspace (multi-tenancy.md §5)",
	"OpenTenantPassword":                       "it widens the way into somebody else's workspace (ADR-0078 §3)",
	"ChangeTenantAddress":                      "it ends every session and passkey of a workspace (multi-tenancy.md §3.1)",
	"ChangeWorkspaceAddress":                   "it ends every session and passkey of a workspace (multi-tenancy.md §3.1)",
	"MakeOwnDomainMain":                        "it ends every session and passkey of a workspace (multi-tenancy.md §3.1)",
	"SwitchBackFromOwnDomain":                  "it ends every session and passkey of a workspace (multi-tenancy.md §3.1)",
	"ReapplyErasures":                          "it deletes data for good, from cases the operator supplies (backup-restore.md §8.5)",
	"ReplaceCases":                             "an erasure in progress it writes is queued again and deletes for good (backup-restore.md §8.5)",
	"DisableTotp":                              "a stolen session removing the second factor is the attack the factor exists against (ADR-0075 §3)",
	"StartAuthenticatorReplacement":            "replacing the second factor is the same power as removing it (identity.md §8)",
	"WithdrawInstanceIdentityProvider":         "ends a way in every workspace is offered; Withdraw now is the answer to a compromised provider (ADR-0076 §3)",
	"CancelInstanceIdentityProviderWithdrawal": "offers a way in to every workspace again (ADR-0076 §2)",
	"CreateInstanceBackupTarget":               "a storage credential every workspace's export may be written with (backup-restore.md §2)",
	"DeleteInstanceBackupTarget":               "removes where the operator's exports go (backup-restore.md §2)",
	"CreatePlatformSubscription":               "sends every workspace's reference and state to an address outside the installation (multi-tenancy.md §4.3)",
	"UpdatePlatformSubscription":               "may send every workspace's reference and state to another address (multi-tenancy.md §4.3)",
	"RotatePlatformSubscriptionSecret":         "issues the secret a platform trusts the installation's events by (multi-tenancy.md §4.3)",
}

func TestEveryPrivilegedOperationDeclaresItsStepUp(t *testing.T) {
	declared := map[string]bool{}
	for _, descriptor := range usecases.Descriptors() {
		if descriptor.StepUp != "" {
			declared[descriptor.Name] = true
		}
		if privilegedUseCases[descriptor.Name] != "" && descriptor.StepUp == "" {
			t.Errorf("%s is a privileged operation (%s) and declares no step-up - "+
				"a list in a document is how the next privileged action ships without one",
				descriptor.Name, privilegedUseCases[descriptor.Name])
		}
	}
	for name := range declared {
		if privilegedUseCases[name] == "" {
			t.Errorf("%s declares a step-up and is not in the privileged list - "+
				"add it there with its reason, so the two cannot drift apart", name)
		}
	}
	if len(declared) == 0 {
		t.Fatal("nothing declares a step-up at all - the declaration no longer reaches the catalogue")
	}
}
