// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package main

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/Jersyfi/hubtask/core/port/stepup"
	"github.com/Jersyfi/hubtask/presentation/openapi"
)

// The step-up, once, for every act that demands one (security.md §5).
//
// The server mints the demand in exactly one place - `stepup.Required`, "so that two operations
// cannot describe the same demand differently" - and this file is the client's half of that
// bargain: one place that recognises the refusal, asks the person, and repeats the call. A
// re-implementation per command is how `hubctl admin tenant delete` and `hubctl restore run` end
// up prompting differently for the same proof.
//
// What differs between the acts is only where the proof travels, and that is the caller's one
// line: `X-Hubtask-Step-Up` for the operations that take a header, and the request field for the
// restore.

// envStepUp carries a proof that was minted elsewhere.
//
// It exists because the two halves of a privileged act need not be the same credential: the proof
// lands on the account (`StepUps.Consume` asks whether the token is fresh "on a live session of
// this account"), while the act itself may be made with a personal access token. That is not an
// oddity, it is the control plane's only shape - `admin:tenants` is a scope no session carries,
// and ending a workspace still demands proving the person afresh.
const envStepUp = "HUBTASK_STEP_UP"

const (
	stepUpPath = "/auth/step-up"
	// stepUpHeader is where the proof travels for every act but the restore. Spelled here rather
	// than imported from the server's package for `restTenantHeader`'s reason: a header name is
	// part of the published contract, and this binary reads the contract.
	stepUpHeader = "X-Hubtask-Step-Up"
)

// stepUpProof is the header carrying a proof, or no header at all where there is none yet.
func stepUpProof(token string) map[string][]string {
	if token == "" {
		return nil
	}
	return map[string][]string{stepUpHeader: {token}}
}

// proveAgain runs an act, and runs it once more with a fresh proof of identity if that is what the
// act was refused for.
//
// Once more, not in a loop: the proof is consumed by the one privileged action it is presented to,
// so a second refusal means the proof was rejected rather than missing, and asking a person for
// their password again on the same command would be a client arguing with a server.
func (cli *CLI) proveAgain(ctx context.Context, client *Client, act func(stepUp string) error) error {
	// A proof minted elsewhere travels on the first attempt rather than after a refusal. It is
	// single-use and lives minutes, and spending a round trip to discover it was wanted would
	// waste a good part of that.
	switch carried := strings.Fields(cli.Env(envStepUp)); len(carried) {
	case 0:
	case 1:
		return act(carried[0])
	default:
		// Several are for a batched command; spending the first here would leave the operator
		// to guess which one went (C-54).
		return errorString(fmt.Sprintf("%s holds %d step-up proofs; this command spends one. "+
			"Pass it alone.", envStepUp, len(carried)))
	}

	err := act("")
	methods, demanded := stepUpDemand(err)
	if !demanded {
		return err
	}

	token, err := cli.stepUp(ctx, client, methods)
	if err != nil {
		return err
	}
	return act(token)
}

// proveEach runs a batched act with one proof per batch: the server spends a proof on the one
// request it is presented to. Proofs minted elsewhere travel in HUBTASK_STEP_UP, separated by
// spaces, one per batch in order. Too few is refused before anything is sent, because a run cut
// short after a batch leaves the rest unsent. Without any, each batch asks for its own. A batch
// that fails ends the run; the error names it and how many went through before it.
func (cli *CLI) proveEach(
	ctx context.Context, client *Client, command string, batches int,
	act func(batch int, stepUp string) error,
) error {
	carried := strings.Fields(cli.Env(envStepUp))
	if len(carried) > 0 && len(carried) < batches {
		return errorString(fmt.Sprintf("%s sends %d batches and each spends one step-up proof; %s "+
			"holds %d. Mint %d with `hubctl step-up`, each lives minutes, and pass them in %s "+
			"separated by spaces.", command, batches, envStepUp, len(carried), batches, envStepUp))
	}
	for batch := range batches {
		var err error
		if len(carried) > 0 {
			err = act(batch, carried[batch])
		} else {
			err = cli.proveAgain(ctx, client, func(stepUp string) error { return act(batch, stepUp) })
		}
		if err != nil {
			return fmt.Errorf("%s: batch %d of %d failed, %d went through before it: %w",
				command, batch+1, batches, batch, err)
		}
	}
	return nil
}

// stepUpDemand reads the one refusal, and the methods it named. A 403 carrying any other code is
// somebody's answer to give, not this file's.
func stepUpDemand(err error) (string, bool) {
	var refusal APIError
	if !errors.As(err, &refusal) || refusal.DetailCode != stepup.CodeRequired {
		return "", false
	}
	methods, named := refusal.Params["methods"]
	if named && strings.TrimSpace(methods) == "" {
		// Named, and empty: the account holds neither a password nor a factor (UC-ID-05 check 5).
		return noMethod, true
	}
	return methods, true
}

// noMethod stands for a demand that named an empty list, which is an answer rather than an old
// server that named nothing: there is no proof this account can give here.
const noMethod = "-"

// stepUp proves the person afresh and hands back the token the retry carries.
func (cli *CLI) stepUp(ctx context.Context, client *Client, methods string) (string, error) {
	// A step-up is a session's act - "a personal access token cannot prove a person afresh"
	// (auth.step_up_session_required). Said here rather than after the round trip, because the
	// answer is about this machine's configuration and a person who reads it has to sign in
	// rather than retype anything.
	if cli.Profile.Session.IsEmpty() {
		message, _ := cli.Catalogue.Message("auth.step_up_session_required", nil)
		return "", errorString(message + "\n  Mint one where you are signed in - `hubctl step-up` - " +
			"and pass it to this command in " + envStepUp + ".")
	}

	request, err := cli.stepUpRequest(methods)
	if err != nil {
		return "", err
	}
	var grant openapi.StepUpGrant
	if err := client.Post(ctx, stepUpPath, request, &grant); err != nil {
		return "", err
	}
	// On standard error, like every diagnostic: what happened is worth seeing, and it is not part
	// of the answer the command was asked for.
	printf(cli.Err, "hubctl: proved again with the %s; retrying\n", strings.ToLower(string(grant.Method)))
	return grant.StepUpToken, nil
}

// stepUpRequest asks for exactly one of the proofs the account holds (ADR-0075 §1).
//
// A recovery code handed in the environment wins, because somebody who set it meant it. Then the
// authenticator's code where there is one to hand, because it is the stronger proof and because a
// session under an armed factor is one whose password has already been typed today; then the
// password; then a recovery code asked for. A provider is the one method a terminal cannot answer
// - a fresh sign-in there takes a browser - so an account that holds only that is pointed to the
// web app rather than asked for something it could not use.
func (cli *CLI) stepUpRequest(methods string) (openapi.StepUpRequest, error) {
	if methods == noMethod {
		message, _ := cli.Catalogue.Message("app.step_up.no_method", nil)
		return openapi.StepUpRequest{}, errorString(message)
	}
	offered := strings.Fields(methods)
	offers := func(method string) bool { return methods == "" || slices.Contains(offered, method) }
	if offers("RECOVERY") && methods != "" && cli.Env(envRecovery) != "" {
		code, err := cli.readCredential(envRecovery, "")
		if err != nil {
			return openapi.StepUpRequest{}, err
		}
		return openapi.StepUpRequest{RecoveryCode: &code}, nil
	}
	if !offers("TOTP") && !offers("PASSWORD") && !offers("RECOVERY") {
		message, _ := cli.Catalogue.Message("app.step_up.provider_in_browser", nil)
		return openapi.StepUpRequest{}, errorString(message)
	}
	offersTOTP := offers("TOTP")
	if offersTOTP && (cli.Env(envTotp) != "" || !offers("PASSWORD")) {
		code, err := cli.readCredential(envTotp, "This needs proving again. The authenticator's current code: ")
		if err != nil {
			return openapi.StepUpRequest{}, err
		}
		return openapi.StepUpRequest{Code: &code}, nil
	}

	password, err := cli.readCredential(envPassword, "This needs proving again. Password (it will be visible): ")
	if err != nil {
		return openapi.StepUpRequest{}, err
	}
	return openapi.StepUpRequest{Password: &password}, nil
}

func stepUpGroup() group {
	return group{
		name: "step-up",
		summary: "prove yourself again, and print the proof for a command that cannot ask for it " +
			"itself",
		usage: "",
		run:   mintStepUp,
	}
}

// mintStepUp is the proof as its own command, for the act whose credential cannot mint one.
//
// Every other privileged call asks for itself: it is refused, this client prompts, and it goes
// again. The control plane cannot, because it is reached with a personal access token and a token
// "cannot prove a person afresh" - so the proof is minted here, in the session, and carried to
// that command in the environment. The account is what ties the two together.
func mintStepUp(ctx context.Context, cli *CLI, args []string) error {
	flags := commandFlags(cli, "step-up", "", "")
	if err := parseCommand(flags, args); err != nil {
		return err
	}

	client, err := cli.client()
	if err != nil {
		return err
	}
	// No methods named, because nothing refused anything here: the demand's own list is what
	// narrows the choice, and there is no demand to read.
	token, err := cli.stepUp(ctx, client, "")
	if err != nil {
		return err
	}

	printf(cli.Out, "%s\n", token)
	printf(cli.Err,
		"that proof is single-use, lives minutes, and is shown once: pass it in %s to the one "+
			"command it is for\n", envStepUp)
	return nil
}
