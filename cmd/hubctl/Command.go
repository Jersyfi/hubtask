// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"sort"
	"strings"
	"text/tabwriter"
	"time"

	openapitypes "github.com/oapi-codegen/runtime/types"

	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	env "github.com/Jersyfi/hubtask/core/port/environment"
	"github.com/Jersyfi/hubtask/infrastructure/i18n"
)

// The exit codes. Three, and no more: a script asks whether the command worked, and if not,
// whether it was the invocation or the answer. Anything finer would be a contract this CLI has
// to keep for ever.
const (
	exitOK    = 0
	exitError = 1
	exitUsage = 2
)

// defaultTimeout bounds every call the CLI makes (rule 7). Generous, because a create
// against a cold installation is slower than a get, and still short enough that a wrong address
// fails rather than hangs.
const defaultTimeout = 30 * time.Second

// printf writes to one of the CLI's streams.
//
// The write error is dropped on purpose, once here rather than at every call site: a CLI whose
// standard output is a closed pipe has nowhere left to report that to, and `hubctl item ls | head`
// closing the pipe early is a normal thing for a shell to do rather than a failure of the command.
func printf(w io.Writer, format string, args ...any) {
	_, _ = fmt.Fprintf(w, format, args...)
}

// Streams are the three files a command may touch. Passed rather than reached for, so that the
// whole CLI is testable without a terminal.
type Streams struct {
	In  io.Reader
	Out io.Writer
	Err io.Writer
}

// CLI is one invocation: the streams, the resolved profile, and the settings the global flags
// carry. Every command is handed one.
type CLI struct {
	Streams
	Env         func(string) string
	ProfilePath string
	Profile     Profile
	Catalogue   i18n.Catalogue

	// lines reads standard input a line at a time, for the prompts a sign-in makes. Held on the
	// invocation because a two-step sign-in asks twice and a fresh reader would lose whatever the
	// first question buffered past its own line.
	lines *bufio.Reader

	// JSON switches the output from a table for a person to the API's own payload for a pipe.
	JSON bool
	// Timeout bounds each command's call.
	Timeout time.Duration
	// agreeTerms is `login --agree-terms`: the terms of use a sign-in asks for are agreed to
	// without the question, for a script (UC-ID-19).
	agreeTerms bool
}

// command is one verb. It parses its own flags, because a command that declared them somewhere
// else would have them declared twice - once for parsing and once for the help.
type command struct {
	name    string
	usage   string
	summary string
	run     func(ctx context.Context, cli *CLI, args []string) error
	// waits says this command may sit and watch a job. `--timeout` bounds one call, and a backup
	// of a real workspace outlives any sane value for that; such a command bounds its own wait
	// instead, with `--wait`, and every request inside it stays bounded by the client's own
	// timeout (rule 7).
	waits bool
}

// group is a noun with verbs under it: `hubctl container ls`.
type group struct {
	name     string
	summary  string
	commands []command

	// usage and run make the group itself the command: `hubctl search`, `hubctl watch`. Some of
	// what a person does is a verb with no noun to hang it under, and forcing one - `hubctl item
	// search`? - would misname what it does. A group has either commands or run, never both.
	usage string
	run   func(ctx context.Context, cli *CLI, args []string) error
	// unbounded skips the per-command deadline. Only for a command whose whole point is to stay
	// connected: its connection attempt stays bounded by the transport, and Ctrl-C is its end.
	unbounded bool
}

// usageError is a mistake in the invocation rather than in the world. It exits 2; every other
// error exits 1.
type usageError struct {
	error
	// global says whether the command tree helps here. A mistyped flag has already had its own
	// command's usage printed by the flag set, and repeating the whole tree under it would bury
	// the one line that matters.
	global bool
}

func usagef(format string, args ...any) error {
	return usageError{error: fmt.Errorf(format, args...), global: true}
}

// errHelpRequested is `-h` on a command. Asking for help is not a mistake, so it exits 0 and
// prints nothing further - the flag set has already printed the usage.
var errHelpRequested = errors.New("help requested")

// groups is the command tree. One entry per noun, each in its own file.
func groups() []group {
	return withDoors([]group{
		loginGroup(), authGroup(), sessionGroup(), mfaGroup(), stepUpGroup(), tokenGroup(), serviceAccountGroup(), containerGroup(), presetGroup(), itemGroup(), dueGroup(), reminderGroup(), recurrenceGroup(),
		templateGroup(), viewGroup(), calendarGroup(), commentGroup(), fieldGroup(), mediaGroup(),
		trashGroup(), searchGroup(), importGroup(), watchGroup(), syncGroup(), conformanceGroup(), jobGroup(), backupGroup(), restoreGroup(), retentionGroup(), holdGroup(), auditGroup(), dsrGroup(),
		ruleGroup(), webhookGroup(), jumbleGroup(), eventsGroup(), oauthGroup(), quotaGroup(), moduleGroup(), configGroup(), entryTypeGroup(), peopleGroup(), workspaceGroup(), adminGroup(),
		aiGroup(), suggestionGroup(), mcpGroup(), whiteboardGroup(),
	})
}

// Run is main without the process. It returns the exit code rather than calling os.Exit, which is
// what makes the whole surface - flags, help, exit codes, error text - reachable from a test.
func Run(ctx context.Context, args []string, streams Streams, env func(string) string) int {
	cli := &CLI{Streams: streams, Env: env, Timeout: defaultTimeout}

	flags := flag.NewFlagSet("hubctl", flag.ContinueOnError)
	flags.SetOutput(streams.Err)
	flags.Usage = func() { writeUsage(streams.Err) }
	var flagURL string
	flags.BoolVar(&cli.JSON, "json", false, "print the API's own payload instead of a table")
	flags.StringVar(&flagURL, "url", "", "the installation to talk to, overriding the profile")
	flags.DurationVar(&cli.Timeout, "timeout", defaultTimeout, "how long one call may take")
	showVersion := flags.Bool("version", false, "print the version and exit")

	if err := flags.Parse(args); err != nil {
		// flag.ContinueOnError has already reported the mistake, and -h is not one.
		if errors.Is(err, flag.ErrHelp) {
			writeUsage(streams.Out)
			return exitOK
		}
		return exitUsage
	}

	if *showVersion {
		printf(streams.Out, "hubctl %s (%s, built %s)\n", version, commit, buildDate)
		return exitOK
	}

	rest := flags.Args()
	if len(rest) == 0 || rest[0] == "help" {
		writeUsage(streams.Out)
		return exitOK
	}

	if err := prepare(cli, flagURL); err != nil {
		return report(streams.Err, err)
	}
	// Before the command rather than inside it: the rotation retires the presented refresh token
	// as it mints the next one, so exactly one renewal may be in flight (see renewSession).
	cli.renewSession(ctx)
	if err := dispatch(ctx, cli, rest); err != nil {
		return report(streams.Err, err)
	}
	return exitOK
}

// prepare resolves everything a command may need before knowing which command it is. The
// catalogue and the profile are cheap and always needed; the client is built by the commands that
// make a call, because `hubctl auth logout` should not need an address.
func prepare(cli *CLI, flagURL string) error {
	renderer, err := i18n.NewRendererFromConfig(env.LocaleConfig{Directory: cli.Env(envLocaleDir)})
	if err != nil {
		return err
	}
	cli.Catalogue = renderer.For(shellLocale(cli.Env))

	path, err := ProfilePath(cli.Env)
	if err != nil {
		return err
	}
	cli.ProfilePath = path

	profile, err := ResolveProfile(cli.Env, path, flagURL)
	if err != nil {
		return err
	}
	cli.Profile = profile
	return nil
}

func dispatch(ctx context.Context, cli *CLI, args []string) error {
	name := args[0]
	for _, g := range groups() {
		if g.name != name {
			continue
		}
		if g.run != nil {
			if !g.unbounded {
				bounded, cancel := context.WithTimeout(ctx, cli.Timeout)
				defer cancel()
				ctx = bounded
			}
			return g.run(ctx, cli, args[1:])
		}
		if len(args) == 1 {
			return usagef("%s needs a command: %s", g.name, strings.Join(verbs(g), ", "))
		}
		if c, rest, found := verbOf(g, args[1:]); found {
			if !c.waits {
				bounded, cancel := context.WithTimeout(ctx, cli.Timeout)
				defer cancel()
				ctx = bounded
			}
			return c.run(ctx, cli, rest)
		}
		return usagef("%s has no command %q: %s", g.name, args[1], strings.Join(verbs(g), ", "))
	}
	return usagef("no such command: %s", name)
}

func verbs(g group) []string {
	names := make([]string, 0, len(g.commands))
	for _, c := range g.commands {
		names = append(names, c.name)
	}
	sort.Strings(names)
	return names
}

// report prints an error the way a command line tool does: the program name, a colon, one
// sentence, no stack and no JSON.
func report(w io.Writer, err error) int {
	if errors.Is(err, errHelpRequested) {
		return exitOK
	}
	var usage usageError
	if errors.As(err, &usage) {
		printf(w, "hubctl: %s\n", usage.error)
		if usage.global {
			printf(w, "\n")
			writeUsage(w)
		}
		return exitUsage
	}
	printf(w, "hubctl: %s\n", err)
	return exitError
}

func writeUsage(w io.Writer) {
	printf(w, "%s", `hubctl - the command line client for a Hubtask installation

Usage:
  hubctl [flags] <command> [arguments]

Flags:
  --url <address>    the installation to talk to, overriding the profile
  --json             print the API's own payload instead of a table
  --timeout <d>      how long one call may take (default 30s)
  --version          print the version and exit

Environment:
  HUBTASK_URL        the installation, as --url
  HUBTASK_TOKEN      the personal access token, overriding the stored credential
  HUBTASK_PASSWORD   the password a sign-in or a step-up asks for, instead of a prompt
  HUBTASK_TOTP       the authenticator's current code, instead of a prompt
  HUBTASK_STEP_UP    a proof from 'hubctl step-up', for a command that cannot mint one
  HUBTASK_TENANT     the workspace, where an installation runs more than one
  HUBTASK_PROFILE    where the profile is stored
  HUBTASK_LOCALE     the language hubctl speaks, as a BCP 47 tag; otherwise LC_ALL, LC_MESSAGES, LANG
  HUBTASK_LOCALE_DIR a directory of catalogues laid over the built-in ones, as on the server

Commands:
`)
	// A tabwriter per group. One for the whole tree would align a group's summary against the
	// longest argument list anywhere in it, which pushes every description off the right of an
	// eighty-column terminal.
	for _, g := range groups() {
		printf(w, "  %s - %s\n", g.name, g.summary)
		if g.run != nil {
			printf(w, "      %s\n", strings.TrimSpace(g.name+" "+g.usage))
			continue
		}
		tabbed := tabwriter.NewWriter(w, 0, 0, 3, ' ', 0)
		for _, c := range g.commands {
			printf(tabbed, "      %s\t%s\n", strings.TrimSpace(c.name+" "+c.usage), c.summary)
		}
		_ = tabbed.Flush()
	}
	printf(w, "  help - print this text\n")
}

// commandFlags builds a flag set that reports its mistakes under the command's own name, so that
// `hubctl container create --nonsense` says which command was meant rather than which binary.
func commandFlags(cli *CLI, group, name, usage string) *flag.FlagSet {
	// A top-level verb passes an empty name; trimming keeps its usage line from carrying the gap.
	command := strings.TrimSpace(group + " " + name)
	flags := flag.NewFlagSet(command, flag.ContinueOnError)
	flags.SetOutput(cli.Err)
	flags.Usage = func() {
		printf(cli.Err, "Usage:\n  hubctl %s %s\n\nFlags:\n", command, usage)
		flags.PrintDefaults()
	}
	return flags
}

// parseCommand parses a command's flags and turns any complaint into a usage error, so that a
// mistyped flag exits 2 like every other mistake in an invocation. `-h` is not a mistake.
func parseCommand(flags *flag.FlagSet, args []string) error {
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return errHelpRequested
		}
		return usageError{error: err}
	}
	return nil
}

// takeID reads the identifier a command operates on and hands back the flags that follow it.
//
// The identifier comes first, before any flag, because the standard library's flag package stops
// at the first argument that is not a flag: `hubctl item complete <id> --cascade` would otherwise
// leave --cascade unparsed and silently ignored. Reading it first makes the order a rule rather
// than a trap.
func (cli *CLI) takeID(args []string, usage string) (openapitypes.UUID, []string, error) {
	if len(args) == 0 || strings.HasPrefix(args[0], "-") {
		return openapitypes.UUID{}, nil, usagef("an identifier comes first: hubctl %s", usage)
	}
	parsed, err := cli.parseID("the identifier", args[0])
	if err != nil {
		return openapitypes.UUID{}, nil, err
	}
	return parsed, args[1:], nil
}

// parseOnlyFlags parses what follows the identifier and refuses anything left over. A second
// identifier is a mistake worth naming rather than ignoring.
func parseOnlyFlags(flags *flag.FlagSet, args []string, usage string) error {
	if err := parseCommand(flags, args); err != nil {
		return err
	}
	if flags.NArg() > 0 {
		return usagef("unexpected argument %q: hubctl %s takes one identifier", flags.Arg(0), usage)
	}
	return nil
}

// client builds the API client for the commands that make a call. Built here rather than in
// prepare, so that `hubctl auth logout` needs neither an address nor a credential.
func (cli *CLI) client() (*Client, error) {
	client, err := NewClient(cli.Profile, cli.Catalogue, cli.Timeout)
	if err != nil {
		return nil, err
	}
	// On standard error, like every other diagnostic: a pause the user did not ask for should be
	// visible, and it is not part of the answer a pipe is reading.
	client.Notice = func(format string, args ...any) {
		printf(cli.Err, "hubctl: "+format+"\n", args...)
	}
	return client, nil
}

// parseID checks an identifier before it becomes part of a request path or a payload.
//
// It goes through the domain's own parser, so that what hubctl accepts is exactly what the server
// accepts - down to the refusal of upper-case hex, which the domain rejects rather than folds -
// and so that the complaint is the catalogue's sentence rather than a second wording of it.
func (cli *CLI) parseID(what, raw string) (openapitypes.UUID, error) {
	if _, err := shared.ParseID(raw); err != nil {
		message, _ := cli.Catalogue.Message("shared.id_malformed", map[string]string{"value": raw})
		return openapitypes.UUID{}, usageError{error: fmt.Errorf("%s: %s", what, message)}
	}
	// Cannot fail: the domain's parser has already established the canonical form, and this is
	// the same 8-4-4-4-12 read into the type the generated payloads use.
	var parsed openapitypes.UUID
	if err := parsed.UnmarshalText([]byte(raw)); err != nil {
		return openapitypes.UUID{}, fmt.Errorf("%s: %w", what, err)
	}
	return parsed, nil
}

// parseIDs reads a comma-separated list of identifiers, refusing the whole list if any member is
// not one. Refusing the whole rather than the readable part: a command that reminded three of the
// four people somebody named would be doing something they did not ask for.
func (cli *CLI) parseIDs(what, raw string) ([]openapitypes.UUID, error) {
	parts := strings.Split(raw, ",")
	parsed := make([]openapitypes.UUID, 0, len(parts))
	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed == "" {
			continue
		}
		id, err := cli.parseID(what, trimmed)
		if err != nil {
			return nil, err
		}
		parsed = append(parsed, id)
	}
	return parsed, nil
}

// errorString is errors.New under a name that says what it is for: a sentence that has already
// been rendered from the catalogue and only needs to become an error.
func errorString(message string) error { return errors.New(message) }

// shellLocale is the language the person running the CLI reads, resolved the way every other
// piece of the environment is: HUBTASK_LOCALE, then the POSIX variables in their own order of
// precedence, then nothing - and nothing is the source language.
//
// A POSIX locale is `de_AT.UTF-8` or `de_AT@euro`; the tag is what stands before the dot or the
// at-sign, with its underscore made a hyphen. `C` and `POSIX` name no language and answer nothing.
func shellLocale(getenv func(string) string) string {
	if tag := strings.TrimSpace(getenv(envLocale)); tag != "" {
		return tag
	}
	for _, variable := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		value := strings.TrimSpace(getenv(variable))
		if value == "" {
			continue
		}
		value, _, _ = strings.Cut(value, ".")
		value, _, _ = strings.Cut(value, "@")
		if value == "C" || value == "POSIX" {
			return ""
		}
		return strings.ReplaceAll(value, "_", "-")
	}
	return ""
}
