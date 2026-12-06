// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package servicedesk

import (
	"context"

	workrepo "github.com/Jersyfi/hubtask/core/application/repository/work"
	"github.com/Jersyfi/hubtask/core/application/service/work"
	domain "github.com/Jersyfi/hubtask/core/domain/model/servicedesk"
	workdomain "github.com/Jersyfi/hubtask/core/domain/model/work"
)

// PortalOffer answers whether a requester can raise one of a collection's types through the
// portal - whether its catalogue offers any (UC-WRK-50 check 16). It reads inside the caller's
// unit of work and authorises nothing (setting.PortalTypes).
type PortalOffer struct {
	EntryTypes workrepo.EntryTypes
	Gate       work.EntryGate
}

// OffersThroughPortal reports whether the collection's portal catalogue is not empty.
func (o PortalOffer) OffersThroughPortal(ctx context.Context, collection workdomain.Container) (bool, error) {
	rows, err := o.EntryTypes.List(ctx)
	if err != nil {
		return false, err
	}
	offered, err := o.Gate.OfferedTaskTypes(ctx, collection)
	if err != nil {
		return false, err
	}
	return len(domain.RequestCatalogue(workdomain.NewEntryTypes(rows), offered, nil, "")) > 0, nil
}
