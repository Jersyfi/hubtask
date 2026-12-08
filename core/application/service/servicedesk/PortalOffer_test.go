// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package servicedesk

import (
	"context"
	"testing"

	workrepo "github.com/Jersyfi/hubtask/core/application/repository/work"
	"github.com/Jersyfi/hubtask/core/domain/model/work"
)

type someTypes struct {
	workrepo.EntryTypes
	rows []work.EntryType
}

func (s someTypes) List(context.Context) ([]work.EntryType, error) { return s.rows, nil }

// UC-WRK-50 check 16: a collection's types carry a portal channel where one of them names it and
// leaves it open - what the portal's catalogue offers, not a closed or another channel.
func TestACollectionsTypesReachThePortalWhereTheCatalogueOffersOne(t *testing.T) {
	ctx := context.Background()
	typed := func(rules ...work.FormChannelRule) work.EntryType {
		return work.EntryType{Key: "incident", Level: work.ItemTask, Name: "Incident", Form: work.Form{Channels: rules}}
	}
	for _, c := range []struct {
		name string
		rows []work.EntryType
		want bool
	}{
		{"no type", nil, false},
		{"a type without a channel", []work.EntryType{typed()}, false},
		{"a type through mail alone", []work.EntryType{typed(work.FormChannelRule{Channel: work.ChannelMail})}, false},
		{"a type whose portal is closed", []work.EntryType{typed(work.FormChannelRule{Channel: work.ChannelPortal, Closed: true})}, false},
		{"a type through the portal", []work.EntryType{typed(work.FormChannelRule{Channel: work.ChannelPortal})}, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			offer := PortalOffer{EntryTypes: someTypes{rows: c.rows}}
			got, err := offer.OffersThroughPortal(ctx, work.Container{ID: collection, TenantID: tenantID, Type: work.ContainerCollection})
			if err != nil || got != c.want {
				t.Errorf("OffersThroughPortal = %v, %v, want %v", got, err, c.want)
			}
		})
	}
}
