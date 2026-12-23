// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package archive

import "slices"

// liveDocumentTables are the live documents' tables, which a restore writes after every other: the
// page or board a document belongs to is in no foreign key, so only a restore that has settled both
// knows whether the document has an owner to come back to.
var liveDocumentTables = []string{"realtime_document", "realtime_update", "realtime_snapshot"}

// liveDocumentOwners are the tables whose rows own a live document, by the document's kind.
var liveDocumentOwners = map[string]string{"page": "page", "whiteboard": "whiteboard"}

// IsLiveDocument reports whether the entity's rows belong to a live document.
func (e Entity) IsLiveDocument() bool { return slices.Contains(liveDocumentTables, e.Table) }

// LiveDocumentOwner names the page or board a live document's row belongs to. The table is empty
// for a kind no table owns.
func LiveDocumentOwner(data map[string]any) (table, id string) {
	kind, _ := data["kind"].(string)
	id, _ = data["document_id"].(string)
	return liveDocumentOwners[kind], id
}
