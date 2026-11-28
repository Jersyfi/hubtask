// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package servicedesk

import (
	"testing"

	"github.com/Jersyfi/hubtask/core/application/usecase"
	"github.com/Jersyfi/hubtask/core/domain/model/module"
	"github.com/Jersyfi/hubtask/core/domain/service"
)

// Working hours are the base (application.md §3.5): the six business calendar operations carry no
// product and no option; a read asks READ and a write STRUCTURE, at the workspace or the hub.
func TestBusinessCalendarsAreTheBase(t *testing.T) {
	for _, d := range []usecase.Descriptor{
		ListBusinessCalendars{}.Descriptor(), DefineBusinessCalendar{}.Descriptor(), DeleteBusinessCalendar{}.Descriptor(),
		ListHubCalendars{}.Descriptor(), DefineHubCalendar{}.Descriptor(), DeleteHubCalendar{}.Descriptor(),
	} {
		if d.Module != "" || d.Option != (module.OptionRef{}) {
			t.Errorf("%s is switched by %q %v, want neither", d.Name, d.Module, d.Option)
		}
		want := service.PermissionStructure
		if d.ReadOnly {
			want = service.PermissionRead
		}
		if d.Permission != want {
			t.Errorf("%s asks %q, want %q", d.Name, d.Permission, want)
		}
	}
}
