// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

package media_test

import (
	"strings"
	"testing"
	"time"

	"github.com/Jersyfi/hubtask/core/domain/model/media"
	"github.com/Jersyfi/hubtask/core/domain/model/shared"
	"github.com/Jersyfi/hubtask/core/port/text"
)

var stagedAt = time.Date(2026, 8, 23, 12, 0, 0, 0, time.UTC)

func staging() media.NewObjectInput {
	return media.NewObjectInput{
		ID:       "0192f000-0000-7000-8000-0000000000a1",
		TenantID: "0192f000-0000-7000-8000-00000000000a",
		FileName: "quarterly-report.pdf", ClaimedType: "application/pdf",
		DeclaredSize: 4096, SizeLimit: 1 << 20,
		Usage: media.UsageAttachment, CreatedBy: "0192f000-0000-7000-8000-00000000000d",
		Now: stagedAt, Text: text.Composing{},
	}
}

func TestAStagingCarriesItsRules(t *testing.T) {
	object, err := media.NewPendingObject(staging())
	if err != nil {
		t.Fatalf("staging failed: %v", err)
	}
	if object.Status != media.StatusPending || object.RefCount != 0 {
		t.Errorf("staged %+v", object)
	}
	if object.StorageKey != "media/"+object.TenantID.String()+"/"+object.ID.String() {
		t.Errorf("the key is %q - it has to be minted and tenant-prefixed", object.StorageKey)
	}
	if object.ContentType != "application/pdf" || object.ByteSize != 4096 {
		t.Errorf("the claim did not survive the staging: %+v", object)
	}
}

func TestAStagingIsBoundedAndNamedSafely(t *testing.T) {
	over := staging()
	over.DeclaredSize = 1<<20 + 1
	if _, err := media.NewPendingObject(over); shared.AsError(err).DetailCode != "media.too_large" {
		t.Errorf("a size past the limit was answered with %v", err)
	}

	empty := staging()
	empty.DeclaredSize = 0
	if _, err := media.NewPendingObject(empty); shared.AsError(err).DetailCode != "media.size_required" {
		t.Errorf("a sizeless staging was answered with %v", err)
	}

	pathy := staging()
	pathy.FileName = "../../etc/passwd"
	if _, err := media.NewPendingObject(pathy); shared.AsError(err).DetailCode != "media.file_name_invalid" {
		t.Errorf("a path as a name was answered with %v", err)
	}

	long := staging()
	long.FileName = strings.Repeat("a", 256)
	if _, err := media.NewPendingObject(long); shared.AsError(err).DetailCode != "media.file_name_too_long" {
		t.Errorf("an overlong name was answered with %v", err)
	}

	wrongUse := staging()
	wrongUse.Usage = media.Usage("EXPORT")
	if _, err := media.NewPendingObject(wrongUse); shared.AsError(err).DetailCode != "media.usage_unknown" {
		t.Errorf("a reserved usage was answered with %v", err)
	}
}

func TestSealingRecordsTheJudgementOnce(t *testing.T) {
	object, err := media.NewPendingObject(staging())
	if err != nil {
		t.Fatal(err)
	}

	sealed, err := object.Sealed("application/pdf", 4090)
	if err != nil {
		t.Fatalf("sealing failed: %v", err)
	}
	if sealed.Status != media.StatusReady || sealed.ByteSize != 4090 {
		t.Errorf("sealed %+v", sealed)
	}

	if _, err := sealed.Sealed("text/html", 1); shared.AsError(err).DetailCode != "media.already_confirmed" {
		t.Errorf("a second seal was answered with %v", err)
	}

	marked := object
	marked.DeletedAt = &stagedAt
	if _, err := marked.Sealed("application/pdf", 4090); shared.AsError(err).DetailCode != "media.not_found" {
		t.Errorf("sealing a marked object was answered with %v", err)
	}
}

func TestOnlyAReadyObjectOfTheRightUsageJoins(t *testing.T) {
	object, err := media.NewPendingObject(staging())
	if err != nil {
		t.Fatal(err)
	}

	if err := object.Attachable(media.UsageAttachment); shared.AsError(err).DetailCode != "media.not_ready" {
		t.Errorf("a pending object joined: %v", err)
	}

	sealed, err := object.Sealed("application/pdf", 4096)
	if err != nil {
		t.Fatal(err)
	}
	if err := sealed.Attachable(media.UsageAttachment); err != nil {
		t.Errorf("a ready attachment was refused: %v", err)
	}
	if err := sealed.Attachable(media.UsageCover); shared.AsError(err).DetailCode != "media.usage_mismatch" {
		t.Errorf("an attachment covered: %v", err)
	}

	// The one a person actually meets when the reconciliation got there first. It says which kind
	// of thing is missing rather than falling back to the category's "This entry does not exist.",
	// which is what the end-to-end session was told when a pass marked an upload mid-flight.
	marked := sealed
	marked.DeletedAt = &stagedAt
	if err := marked.Attachable(media.UsageAttachment); shared.AsError(err).DetailCode != "media.not_found" {
		t.Errorf("attaching a marked object was answered with %v", err)
	}
}

// A file name is the text most likely to arrive decomposed at all - one file system writes names
// that way and a browser hands them on as they are - and it is stored in normal form C
// (i18n-l10n.md §5), so that "Gru\u0308\u00dfe.pdf" and "Gr\u00fc\u00dfe.pdf" are one name.
func TestAFileNameIsStoredInNormalFormC(t *testing.T) {
	in := staging()
	in.FileName = "Jahresu\u0308bersicht.pdf"
	object, err := media.NewPendingObject(in)
	if err != nil {
		t.Fatalf("staging: %v", err)
	}
	if object.FileName != "Jahres\u00fcbersicht.pdf" {
		t.Errorf("file name = %q, want the composed form", object.FileName)
	}
	in.Text = nil
	if _, err := media.NewPendingObject(in); shared.AsError(err).DetailCode != "text.normalizer_missing" {
		t.Errorf("without a port the decomposed name was accepted: %v", err)
	}
}

func TestAPictureOfOneselfIsBoundedTighterThanAnAttachment(t *testing.T) {
	cases := []struct {
		name  string
		size  int64
		limit int64
		want  string
	}{
		{"within both", media.MaxAvatarBytes, 100 << 20, ""},
		{"past the picture's own bound", media.MaxAvatarBytes + 1, 100 << 20, "media.too_large"},
		{"past the installation's lower one", 2 << 20, 1 << 20, "media.too_large"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			input := staging()
			input.Usage, input.ClaimedType = media.UsageAvatar, "image/png"
			input.DeclaredSize, input.SizeLimit = tc.size, tc.limit
			_, err := media.NewPendingObject(input)
			if got := detailOf(err); got != tc.want {
				t.Errorf("staging %d bytes under %d answered %v, want %q", tc.size, tc.limit, err, tc.want)
			}
		})
	}
	if usage, err := media.ParseUsage("AVATAR"); err != nil || usage != media.UsageAvatar {
		t.Errorf("AVATAR parsed as %q, %v", usage, err)
	}
}

func TestOnlyAConfirmedImageStagedAsAnAvatarIsAPicture(t *testing.T) {
	ready := media.Object{Usage: media.UsageAvatar, Status: media.StatusReady, ContentType: "image/webp"}
	marked := ready
	marked.DeletedAt = &stagedAt
	pending := ready
	pending.Status = media.StatusPending
	cover := ready
	cover.Usage = media.UsageCover
	svg := ready
	svg.ContentType = "image/svg+xml"
	pdf := ready
	pdf.ContentType = "application/pdf"

	cases := []struct {
		name   string
		object media.Object
		want   string
	}{
		{"a confirmed WebP", ready, ""},
		{"one on its way out", marked, "media.not_found"},
		{"one not yet judged", pending, "media.not_ready"},
		{"one staged as a cover", cover, "media.usage_mismatch"},
		{"an SVG, which a browser may execute", svg, "media.avatar_not_an_image"},
		{"a document", pdf, "media.avatar_not_an_image"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.object.Portrayable()
			if got := detailOf(err); got != tc.want {
				t.Errorf("answered %v, want %q", err, tc.want)
			}
		})
	}
}

// A desk's logo is drawn on its portal for every requester (UC-SVC-05 check 9): bounded as a
// picture of oneself is, and only a confirmed image a browser renders without executing anything.
func TestOnlyAConfirmedImageStagedAsADeskLogoIsALogo(t *testing.T) {
	input := staging()
	input.Usage, input.ClaimedType = media.UsageDeskLogo, "image/png"
	input.DeclaredSize, input.SizeLimit = media.MaxAvatarBytes+1, 100<<20
	if _, err := media.NewPendingObject(input); detailOf(err) != "media.too_large" {
		t.Errorf("a logo past the picture's bound was staged: %v", err)
	}
	if usage, err := media.ParseUsage("DESK_LOGO"); err != nil || usage != media.UsageDeskLogo {
		t.Errorf("DESK_LOGO parsed as %q, %v", usage, err)
	}

	ready := media.Object{Usage: media.UsageDeskLogo, Status: media.StatusReady, ContentType: "image/png"}
	held := ready
	held.Status = media.StatusPendingScan
	avatar := ready
	avatar.Usage = media.UsageAvatar
	svg := ready
	svg.ContentType = "image/svg+xml"
	cases := []struct {
		name   string
		object media.Object
		want   string
	}{
		{"a confirmed PNG", ready, ""},
		{"one held for a scan", held, "media.not_ready"},
		{"one staged as somebody's picture", avatar, "media.usage_mismatch"},
		{"an SVG, which a browser may execute", svg, "media.logo_not_an_image"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := detailOf(tc.object.Emblem()); got != tc.want {
				t.Errorf("answered %q, want %q", got, tc.want)
			}
		})
	}
}

// A workspace's own picture is drawn in every member's header and on the sign-in card (UC-INS-22
// check 2): at most 5 MB whatever the installation allows, and only a confirmed PNG, JPEG, GIF or
// WebP - the judged type, so a file that claimed to be a PNG and was sniffed as an SVG is refused,
// and a video or a sound, which a browser plays inline, is no picture either.
func TestOnlyAConfirmedRasterImageStagedAsAWorkspaceLogoIsOne(t *testing.T) {
	input := staging()
	input.Usage, input.ClaimedType = media.UsageWorkspaceLogo, "image/png"
	input.DeclaredSize, input.SizeLimit = media.MaxAvatarBytes+1, 100<<20
	if _, err := media.NewPendingObject(input); detailOf(err) != "media.too_large" {
		t.Errorf("a workspace logo past the picture's bound was staged: %v", err)
	}
	input.DeclaredSize = media.MaxAvatarBytes
	if _, err := media.NewPendingObject(input); err != nil {
		t.Errorf("a workspace logo of 5 MB was refused: %v", err)
	}
	if usage, err := media.ParseUsage("WORKSPACE_LOGO"); err != nil || usage != media.UsageWorkspaceLogo {
		t.Errorf("WORKSPACE_LOGO parsed as %q, %v", usage, err)
	}

	ready := media.Object{Usage: media.UsageWorkspaceLogo, Status: media.StatusReady, ContentType: "image/webp"}
	pending := ready
	pending.Status = media.StatusPending
	desk := ready
	desk.Usage = media.UsageDeskLogo
	svg := ready
	svg.ContentType = "image/svg+xml"
	pdf := ready
	pdf.ContentType = "application/pdf"
	type judged struct {
		name   string
		object media.Object
		want   string
	}
	cases := []judged{
		{"a confirmed WebP", ready, ""},
		{"one not confirmed yet", pending, "media.not_ready"},
		{"one staged as a desk's logo", desk, "media.usage_mismatch"},
		{"an SVG, which a browser may execute", svg, "media.workspace_logo_not_an_image"},
		{"a document", pdf, "media.workspace_logo_not_an_image"},
	}
	for _, raster := range []string{"image/png", "image/jpeg", "image/gif", "image/webp"} {
		object := ready
		object.ContentType = raster
		cases = append(cases, judged{"a confirmed " + raster, object, ""})
	}
	// Inline is not enough: a browser plays these without executing anything, but none is a picture.
	for _, played := range []string{"video/mp4", "video/webm", "audio/mpeg", "audio/wav", "audio/ogg", "text/html"} {
		object := ready
		object.ContentType = played
		cases = append(cases, judged{"a file of type " + played, object, "media.workspace_logo_not_an_image"})
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := detailOf(tc.object.WorkspaceLogo()); got != tc.want {
				t.Errorf("answered %q, want %q", got, tc.want)
			}
		})
	}
}

func detailOf(err error) string {
	if err == nil {
		return ""
	}
	return shared.AsError(err).DetailCode
}

// A file the scanner could not answer for is held: confirmed, attachable as a cover or an
// attachment, never a picture, and cleared or found malicious once a scan answers.
func TestAHeldObjectJoinsButIsSettledOnlyByAScan(t *testing.T) {
	object, err := media.NewPendingObject(staging())
	if err != nil {
		t.Fatal(err)
	}
	held, err := object.HeldForScan("application/pdf", 4096)
	if err != nil || held.Status != media.StatusPendingScan || held.ContentType != "application/pdf" {
		t.Fatalf("held %+v, %v", held, err)
	}
	if _, err := held.Sealed("application/pdf", 4096); shared.AsError(err).DetailCode != "media.already_confirmed" {
		t.Errorf("sealing a held object was answered with %v", err)
	}
	if err := held.Attachable(media.UsageAttachment); err != nil {
		t.Errorf("a held attachment was refused: %v", err)
	}
	if !held.Held() || object.Held() {
		t.Errorf("Held() answered %v for the held object and %v for the staged one", held.Held(), object.Held())
	}

	cleared, err := held.Scanned(false)
	if err != nil || cleared.Status != media.StatusReady {
		t.Errorf("a clean scan answered %+v, %v", cleared, err)
	}
	infected, err := held.Scanned(true)
	if err != nil || infected.Status != media.StatusInfected {
		t.Errorf("a malicious scan answered %+v, %v", infected, err)
	}
	if err := infected.Attachable(media.UsageAttachment); shared.AsError(err).DetailCode != "media.infected" {
		t.Errorf("an infected object joined: %v", err)
	}
	if _, err := cleared.Scanned(false); shared.AsError(err).DetailCode != "media.not_held" {
		t.Errorf("scanning what is not held was answered with %v", err)
	}

	avatar := staging()
	avatar.Usage = media.UsageAvatar
	picture, err := media.NewPendingObject(avatar)
	if err != nil {
		t.Fatal(err)
	}
	heldPicture, err := picture.HeldForScan("image/png", 4096)
	if err != nil {
		t.Fatal(err)
	}
	if err := heldPicture.Portrayable(); shared.AsError(err).DetailCode != "media.not_ready" {
		t.Errorf("a held picture was shown: %v", err)
	}
}

// UC-SVC-05 check 9: a person's picture and a desk's logo are held to the four picture
// types a workspace's picture is, so a video or a sound is no picture either.
func TestAPersonsPictureAndADesksLogoAreOnlyTheFourPictureTypes(t *testing.T) {
	judges := map[media.Usage]struct {
		judge func(media.Object) error
		code  string
	}{
		media.UsageAvatar:   {media.Object.Portrayable, "media.avatar_not_an_image"},
		media.UsageDeskLogo: {media.Object.Emblem, "media.logo_not_an_image"},
	}
	for usage, rule := range judges {
		for contentType, want := range map[string]string{"video/mp4": rule.code, "audio/mpeg": rule.code, "image/webp": ""} {
			object := media.Object{Usage: usage, Status: media.StatusReady, ContentType: contentType}
			if got := detailOf(rule.judge(object)); got != want {
				t.Errorf("a %s of type %s answered %q, want %q", usage, contentType, got, want)
			}
		}
	}
}

// UC-INS-22 check 2: a picture is at most 10,000 pixels a side and 50 million in all.
func TestAPictureIsBoundedInPixels(t *testing.T) {
	for _, tc := range []struct {
		width, height int
		want          string
	}{
		{10_000, 5_000, ""},
		{7_000, 7_000, ""},
		{10_001, 10, "media.picture_too_large"},
		{10, 10_001, "media.picture_too_large"},
		{8_000, 7_000, "media.picture_too_large"},
		{100_000, 100_000, "media.picture_too_large"},
	} {
		err := media.PictureFits(tc.width, tc.height)
		if got := detailOf(err); got != tc.want {
			t.Errorf("%d x %d answered %q, want %q", tc.width, tc.height, got, tc.want)
		}
		if problem := shared.AsError(err); tc.want != "" && problem != nil {
			if params := problem.Params; params["max_side"] != "10000" || params["max_pixels"] != "50000000" {
				t.Errorf("the refusal names %v", params)
			}
		}
	}
}

// A cover is drawn on the entry's card: one of the four picture types, never an office file or a
// sound, which an edit would rewrite or nobody could draw.
func TestACoverIsOneOfTheFourPictureTypes(t *testing.T) {
	for contentType, want := range map[string]string{
		"image/png": "", "image/webp": "", "audio/mpeg": "media.cover_not_an_image",
		"application/vnd.openxmlformats-officedocument.wordprocessingml.document": "media.cover_not_an_image",
	} {
		object := media.Object{Usage: media.UsageCover, Status: media.StatusReady, ContentType: contentType}
		if got := detailOf(object.Cover()); got != want {
			t.Errorf("a cover of type %s answered %q, want %q", contentType, got, want)
		}
	}
	staged := media.Object{Usage: media.UsageAttachment, Status: media.StatusReady, ContentType: "image/png"}
	if got := detailOf(staged.Cover()); got != "media.usage_mismatch" {
		t.Errorf("an attachment as a cover answered %q", got)
	}
}
