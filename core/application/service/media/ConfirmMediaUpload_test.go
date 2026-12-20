// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package media

import (
	"testing"

	domain "github.com/Jersyfi/hubtask/core/domain/model/media"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/port/storage"
)

// UC-INS-22 check 2: a picture's size is read at the confirmation. One whose size cannot be
// read is refused as its usage's not-a-picture, one past the bound as too large, and the bytes go.
func TestAPictureIsMeasuredAtItsConfirmation(t *testing.T) {
	for _, tc := range []struct {
		usage domain.Usage
		size  *storage.Dimensions
		want  string
	}{
		{domain.UsageAvatar, nil, "media.avatar_not_an_image"},
		{domain.UsageDeskLogo, nil, "media.logo_not_an_image"},
		{domain.UsageWorkspaceLogo, nil, "media.workspace_logo_not_an_image"},
		{domain.UsageAvatar, &storage.Dimensions{Width: 100_000, Height: 100_000}, "media.picture_too_large"},
		{domain.UsageDeskLogo, &storage.Dimensions{Width: 10_001, Height: 1}, "media.picture_too_large"},
		{domain.UsageWorkspaceLogo, &storage.Dimensions{Width: 640, Height: 480}, ""},
	} {
		t.Run(string(tc.usage), func(t *testing.T) {
			handler, records, bytesOf, judge, _ := confirmHarness(1 << 20)
			judge.size = tc.size
			object := staged(records, bytesOf, "image/png", int64(len(pngBytes)), pngBytes)
			object.Usage = tc.usage
			records.stored[object.ID] = object

			_, err := handler.Execute(t.Context(), actor(mediaWrite), ConfirmCommand{MediaID: mintedID})
			got := ""
			if problem := shared.AsError(err); problem != nil {
				got = problem.DetailCode
			} else if err != nil {
				t.Fatalf("confirming: %v", err)
			}
			if got != tc.want {
				t.Errorf("answered %q, want %q", got, tc.want)
			}
			if judge.measured != 1 {
				t.Errorf("measured %d times, want once", judge.measured)
			}
			if _, kept := bytesOf.content[object.StorageKey]; tc.want != "" && kept {
				t.Error("the refused picture's bytes were kept")
			}
		})
	}
}

// No other usage pays for the reading: an attachment's size is nobody's concern.
func TestOnlyAPictureIsMeasured(t *testing.T) {
	handler, records, bytesOf, judge, _ := confirmHarness(1 << 20)
	staged(records, bytesOf, "image/png", int64(len(pngBytes)), pngBytes)

	if _, err := handler.Execute(t.Context(), actor(mediaWrite), ConfirmCommand{MediaID: mintedID}); err != nil {
		t.Fatalf("confirming a cover: %v", err)
	}
	if judge.measured != 0 {
		t.Errorf("a cover was measured %d times", judge.measured)
	}
}
