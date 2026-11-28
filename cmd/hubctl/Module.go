// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package main

import (
	"context"
	"net/url"
	"strings"

	"github.com/Jersyfi/hubtask/presentation/openapi"
)

// The suite's modules at the workspace or one hub (UC-INS-21): which are on, which level decided
// it and which locked it, and the switch itself - the same use case the screen and MCP reach.

const modulesPath = "/tenant/modules"

func moduleGroup() group {
	return group{
		name:    "module",
		summary: "the modules switched on for the workspace or a hub",
		commands: []command{
			{name: "ls", summary: "every module, on or off, and who decided it", run: moduleList},
			{name: "on", summary: "switch a module on; at the workspace no existing hub changes but those in --hubs", run: moduleSwitch("on", openapi.ModuleSwitchSwitchON)},
			{name: "off", summary: "switch a module off; its data is kept and hidden", run: moduleSwitch("off", openapi.ModuleSwitchSwitchOFF)},
			{name: "inherit", summary: "leave a module to the level above", run: moduleSwitch("inherit", openapi.ModuleSwitchSwitchINHERIT)},
		},
	}
}

func moduleList(ctx context.Context, cli *CLI, args []string) error {
	flags := commandFlags(cli, "module", "ls", "[--hub <id>]")
	hub := flags.String("hub", "", "the hub to answer for; omitted is the workspace")
	if err := parseCommand(flags, args); err != nil {
		return err
	}
	query := url.Values{}
	if *hub != "" {
		parsed, err := cli.parseID("--hub", *hub)
		if err != nil {
			return err
		}
		query.Set("hub_id", parsed.String())
	}
	client, err := cli.client()
	if err != nil {
		return err
	}
	var list openapi.ModuleList
	if err := client.Get(ctx, modulesPath, query, &list); err != nil {
		return err
	}
	return cli.Emit(list, moduleTable(list))
}

// moduleSwitch is one of the three verbs: on, off and inherit take the module and an optional hub;
// on at the workspace also takes the existing hubs to switch it on in.
func moduleSwitch(verb string, to openapi.ModuleSwitchSwitch) func(context.Context, *CLI, []string) error {
	return func(ctx context.Context, cli *CLI, args []string) error {
		usage, hubs := "[--hub <id>] <module>", new(string)
		if to == openapi.ModuleSwitchSwitchON {
			usage = "[--hub <id> | --hubs <id>,<id>] <module>"
		}
		flags := commandFlags(cli, "module", verb, usage)
		hub := flags.String("hub", "", "the hub to switch it for; omitted is the workspace")
		if to == openapi.ModuleSwitchSwitchON {
			hubs = flags.String("hubs", "", "at the workspace: the existing hubs to switch it on in as well, separated by commas")
		}
		if err := parseCommand(flags, args); err != nil {
			return err
		}
		if *hub != "" && *hubs != "" {
			return usagef("hubctl module %s takes --hub for one hub's own switch or --hubs with the workspace's, not both", verb)
		}
		if flags.NArg() != 1 {
			return usagef("hubctl module %s takes one module: %s", verb, moduleNames())
		}
		name := openapi.Module(strings.ToUpper(flags.Arg(0)))
		if !name.Valid() {
			return usagef("%q is no module: %s", flags.Arg(0), moduleNames())
		}
		body := openapi.ModuleSwitch{Switch: to}
		if *hub != "" {
			parsed, err := cli.parseID("--hub", *hub)
			if err != nil {
				return err
			}
			body.HubId = &parsed
		}
		if *hubs != "" {
			chosen, err := cli.parseIDs("--hubs", *hubs)
			if err != nil {
				return err
			}
			body.HubIds = &chosen
		}
		client, err := cli.client()
		if err != nil {
			return err
		}
		var list openapi.ModuleList
		if err := client.Put(ctx, modulesPath+"/"+url.PathEscape(string(name)), body, &list); err != nil {
			return err
		}
		return cli.Emit(list, moduleTable(list))
	}
}

func moduleNames() string {
	return "workflows, planning, knowledge, posts, whiteboard, service_desk, assets, time, goals, insight, agents"
}

func moduleTable(list openapi.ModuleList) Table {
	rows := make([][]string, 0, len(list.Modules))
	for _, state := range list.Modules {
		on := "off"
		if state.On {
			on = "on"
		}
		locked := ""
		if state.LockedBy != nil {
			locked = string(*state.LockedBy)
		}
		var inUse []string
		if state.Options != nil {
			for _, option := range *state.Options {
				if option.On {
					inUse = append(inUse, option.Option)
				}
			}
		}
		rows = append(rows, []string{strings.ToLower(string(state.Module)), on, string(state.Source), locked, strings.Join(inUse, ", ")})
	}
	return Table{Columns: []string{"module", "state", "decided by", "locked by", "options"}, Rows: rows}
}
