// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// What `@hubtask/design-system/components` is. One entry point rather than a subpath per file:
// fifty export lines in package.json is fifty chances for one of them to be wrong, and a component
// that is in the tree but not here is a component nobody outside the package can reach.
//
// `.` stays the tokens (ADR-0029). A consumer imports values from one place and components from
// the other, which is the same separation the package already has on disk.

// Wave 0 - the primitives.
export { default as Box } from './Box.svelte';
export { default as Inline } from './Inline.svelte';
export { default as Stack } from './Stack.svelte';
export { default as VisuallyHidden } from './VisuallyHidden.svelte';

// Wave 1 - the icon, and the eight a form is made of.
export { default as Avatar } from './Avatar.svelte';
export { default as AvatarGroup } from './AvatarGroup.svelte';
export { default as ApiEndpointCard, type Method } from './ApiEndpointCard.svelte';
export { default as Badge, type BadgeEmphasis } from './Badge.svelte';
export { default as Banner } from './Banner.svelte';
export { default as Callout } from './Callout.svelte';
export { default as CodeBlock, type LineKind } from './CodeBlock.svelte';
export { default as Button } from './Button.svelte';
export { default as Checkbox } from './Checkbox.svelte';
export { default as CheckMark } from './CheckMark.svelte';
export { default as CheckboxGroup, type CheckboxOption } from './CheckboxGroup.svelte';
export { default as CodeField } from './CodeField.svelte';
export { default as MultiSelect } from './MultiSelect.svelte';
export type { ChoiceGroup, ChoiceOption, Presentation as MultiSelectPresentation, Summary as MultiSelectSummary } from './multiselect.ts';
export { presentationOf as multiSelectPresentationOf } from './multiselect.ts';
export { default as Dialog, type DialogAction } from './Dialog.svelte';
export { default as HelpTip } from './HelpTip.svelte';
export { default as Icon } from './Icon.svelte';
export { default as Kbd } from './Kbd.svelte';
export { default as IconButton } from './IconButton.svelte';
export { default as Input } from './Input.svelte';
export { default as Menu } from './Menu.svelte';
export { default as Popover } from './Popover.svelte';
export { default as Radio } from './Radio.svelte';
export { default as RadioItem } from './RadioItem.svelte';
export { default as RadioMark } from './RadioMark.svelte';
export { default as FilterChips, type FilterChip } from './FilterChips.svelte';
export { default as DoneMark } from './DoneMark.svelte';
export { default as Swatch } from './Swatch.svelte';
export { default as ChoiceCards, type ChoiceCard, type ChoiceCardGroup } from './ChoiceCards.svelte';
export { default as CreatableSelect } from './CreatableSelect.svelte';
export { default as Select } from './Select.svelte';
export type { CreatableChoice, Option as SelectOption, OptionGroup as SelectOptionGroup } from './select.ts';
export { default as Spinner } from './Spinner.svelte';
export { default as ProgressBar } from './ProgressBar.svelte';
export { default as RoleBadge } from './RoleBadge.svelte';
export { default as ParameterTable, type Parameter } from './ParameterTable.svelte';
export { default as PermissionMatrix, type MatrixRole } from './PermissionMatrix.svelte';
export { default as OneTimeSecret } from './OneTimeSecret.svelte';
export { default as RunStatusBadge, type RunStatus } from './RunStatusBadge.svelte';
export { default as SyncStatus, type Connection, type QueuedChange, type RefusedChange } from './SyncStatus.svelte';
export { default as Celebration } from './Celebration.svelte';
export { default as CoachMark } from './CoachMark.svelte';
export { default as Tour } from './Tour.svelte';
export { spotlightTo } from './anchor.ts';
export { default as ConflictResolver } from './ConflictResolver.svelte';
export { default as AutomationRuleCard, type RuleFact } from './AutomationRuleCard.svelte';
export { default as JumbleInboxItem, type JumbleStatus } from './JumbleInboxItem.svelte';
export { default as AISuggestion, type SuggestionState } from './AISuggestion.svelte';
export { canCopy, mask, mayDismiss } from './secret.ts';
export { default as QrCode } from './QrCode.svelte';
export { encode as encodeQr, type Matrix as QrMatrix } from './qr.ts';
export { default as Switch } from './Switch.svelte';
export { default as Textarea } from './Textarea.svelte';
export { default as Toast } from './Toast.svelte';
export { default as Tooltip } from './Tooltip.svelte';

// Wave 2 - the structure a screen is built out of.
export { default as Breadcrumb } from './Breadcrumb.svelte';
export { default as Drawer } from './Drawer.svelte';
export { default as SideNav, type RowMenu } from './SideNav.svelte';
export { default as Tabs, type Tab } from './Tabs.svelte';
export { default as Toolbar } from './Toolbar.svelte';
export { default as ReadOnlyNotice } from './ReadOnlyNotice.svelte';
export { default as SaveBar } from './SaveBar.svelte';

// ...and a list, with every state it can be in.
export { default as Disclosure } from './Disclosure.svelte';
export { default as EmptyState, type Emptiness } from './EmptyState.svelte';
export { default as ErrorState } from './ErrorState.svelte';
export { default as ListRow } from './ListRow.svelte';
export { default as LoadMore } from './LoadMore.svelte';
export { default as SearchField } from './SearchField.svelte';
export { default as Skeleton } from './Skeleton.svelte';
export { default as Table, type Column } from './Table.svelte';

// Wave 5 - the shell (ADR-0061). The first half; the workbench carries it before the product does.
export { default as AppBar, type NavigationToggle } from './AppBar.svelte';
export { default as NavDrawer } from './NavDrawer.svelte';
export { default as PageHeader, type PageAction } from './PageHeader.svelte';
export { default as BottomBar, type Destination } from './BottomBar.svelte';
export { default as TemplateCard } from './TemplateCard.svelte';
export { default as TemplateGallery } from './TemplateGallery.svelte';
export { default as DetailPane } from './DetailPane.svelte';
export { default as Logo } from './Logo.svelte';
export { type LogoSize } from './mark.ts';
export { default as ResizeHandle } from './ResizeHandle.svelte';
// Wave 5 - the sidebar's pieces (the navigation concept, design-system.md §11.3).
export { default as ProductTile, type ProductId } from './ProductTile.svelte';
export { default as NavItem, type RowAction, type RowBadge, type DropState } from './NavItem.svelte';
export { default as UnreadDot } from './UnreadDot.svelte';
export { default as NavGroup, type NavTreeNode, type FilterKind } from './NavGroup.svelte';
export { default as NavLevel, type HubHead } from './NavLevel.svelte';
export { default as NavFlyout } from './NavFlyout.svelte';
export { default as ViewBar, type View as ViewLink } from './ViewBar.svelte';
export { default as MoveCheck, type MoveCheckItem } from './MoveCheck.svelte';
export { default as Sheet } from './Sheet.svelte';
export { default as BrowseStack, type StackLevel } from './BrowseStack.svelte';
export {
  AUTO_SCROLL_EDGE_PX,
  INDENT_LEVELS,
  MAX_DEPTH,
  TREE_DRAG_THRESHOLD_PX,
  ancestorsOf,
  applyPlacement,
  autoScrollStep,
  createPeek,
  dropTarget,
  filterTree,
  indentOf,
  levelAtInline,
  moveIntent,
  peekDelayOf,
  positionOf,
  rowsOf,
  zoneAt,
  type DropTarget,
  type MoveIntent,
  type MoveKey,
  type Placement as TreePlacement,
  type Refusal,
  type TreeNode,
  type Zone,
} from './navtree.ts';

// Wave 3 - Hubtask's own. CapabilityGate comes first because every screen after it needs one.
export { default as CapabilityGate, type GateStatus } from './CapabilityGate.svelte';
export { default as SourceChip } from './SourceChip.svelte';
export { default as PlanSummary } from './PlanSummary.svelte';
export type { PlanLine, PlanTone } from './PlanSummary.svelte';
export { default as TaskRow, type Expansion } from './TaskRow.svelte';
export { rowIndentOf, outlineNumber, MAX_ENTRY_DEPTH } from './structure.ts';
export { default as LabelChip } from './LabelChip.svelte';
export { default as LevelChip } from './LevelChip.svelte';
export { default as LadderLine, type LadderRung } from './LadderLine.svelte';
export { default as ParentChip } from './ParentChip.svelte';
export { default as GroupHead } from './GroupHead.svelte';
export { default as OptionRow } from './OptionRow.svelte';
export { default as ProductCard } from './ProductCard.svelte';
export { default as LadderEditor, type Rung, type RungColumn } from './LadderEditor.svelte';
export { shapeMark, labelTokenOr, parentLink, progressOf, cardProgressOf, canAddRung, isBoardShape, LADDER_MAX, type ShapeMark, type ParentVariant, type Progress } from './levels.ts';
export { default as LabelPicker, type PickerLabel } from './LabelPicker.svelte';
export { default as AssigneeControl, type Candidate } from './AssigneeControl.svelte';
export { default as BucketColumn } from './BucketColumn.svelte';
export { default as WorkItemCard } from './WorkItemCard.svelte';
export {
  default as QueryBuilder,
  type QueryCondition,
  type QueryFieldOption,
  type QueryOperator,
} from './QueryBuilder.svelte';
export { default as SegmentedControl, type Segment } from './SegmentedControl.svelte';
export { default as ViewSwitcher, type View } from './ViewSwitcher.svelte';
export { default as CommentThread, type ThreadComment, type ThreadEvent } from './CommentThread.svelte';
export {
  default as CustomFieldRenderer,
  type CustomFieldKind,
  type FieldDefinition,
  type FieldValue,
  type NumberReading,
} from './CustomFieldRenderer.svelte';
export { default as ActivityFeed, type ActivityStep } from './ActivityFeed.svelte';
export { default as UploadField } from './UploadField.svelte';
export { default as DueDateControl, type DueDate } from './DueDateControl.svelte';
export {
  default as Timeline,
  type TimelineCarry,
  type TimelineColumn,
  type TimelineDependency,
  type TimelineLink,
  type TimelineRow,
  type TimelineTick,
} from './Timeline.svelte';
export {
  default as RecurrenceEditor,
  type Frequency,
  type RecurrenceEnd,
} from './RecurrenceEditor.svelte';
export {
  default as ReminderEditor,
  type OffsetUnit,
  type ReminderChannel,
} from './ReminderEditor.svelte';

export { STATUS_ICON } from './control.ts';
export type { Busyable, ButtonTone, ControlSize, Disableable, StatusTone } from './control.ts';

export type { Align, Justify, Space } from './space.ts';

export { anchorTo, positionArea, raiseToTopLayer, type Alignment, type Placement, type Side } from './anchor.ts';

export { isCompactWidth, setCloseLabel, setHelpName, setListWords, type ListWords } from './media.ts';
export { watchScrollbars } from './scrollbars.ts';
export { escapeHandler, focusFirst, focusReturn, focusables, rovingIndex, typeAheadIndex } from './focus.ts';
export { arrive, arrivals, enter, flip, isMotionReduced, leave, parseDuration, parseEasing, reveal } from './motion.ts';

export { menuItemRole, openOverlay, type MenuItem, type OverlayOptions } from './overlay.ts';

export {
  DRAG_THRESHOLD_PX,
  HOLD_MS,
  boundariesOf,
  columnAt,
  dropIndex,
  hasLeftTheHandle,
  rankIntent,
  rankTarget,
  type Extent,
  type RankCommand,
  type RankKey,
} from './reorder.ts';

export { comparing, nextSort, type Sort, type SortDirection } from './table.ts';

export {
  collapseTrail,
  flattenTree,
  levelOf,
  parentRow,
  treeIntent,
  type CollapsedTrail,
  type Crumb,
  type NavNode,
  type NavRow,
  type TreeIntent,
} from './structure.ts';

export { BASE_ICONS, CUSTOM_ICONS, ICON_NAMES, ICONS, type IconName, type IconNode } from './icons/index.ts';

export {
  DISMISSIBLE_LAYERS,
  LayerRegister,
  handleEscape,
  layers,
  type DismissibleLayer,
  type LayerEntry,
  type LayerHandle,
} from './layers.ts';

// The one reason a group of controls shares - a composite's, or an area's notice the caller draws
// (design-system.md §4): the parts point at it and draw no bubble of their own.
export { provideReasonGroup, sharedReason, type ReasonGroup } from './reason.ts';

// Wave 6 - the page system (docs/backlog/page-system/): the layer above the components, and the
// page kinds a screen is assembled from.
export { default as Grid, type GridColumns, type GridCount } from './Grid.svelte';
export { default as SectionNav, type SectionLink } from './SectionNav.svelte';
export { default as FilterBar, type Filter } from './FilterBar.svelte';
export { default as DataTable, type DataColumn, type RowMenu as DataRowMenu, type RowSwipe as DataRowSwipe } from './DataTable.svelte';
export { default as ResourceGrid } from './ResourceGrid.svelte';
export { default as ResourceCard } from './ResourceCard.svelte';
export { default as BulkBar, type BulkAction } from './BulkBar.svelte';
export { default as SettingsSection } from './SettingsSection.svelte';
export { default as SettingRow } from './SettingRow.svelte';
export { default as BlockList, type Block } from './BlockList.svelte';
export { default as FormLayout } from './FormLayout.svelte';
export { default as FormSection } from './FormSection.svelte';
export { default as RecordHead } from './RecordHead.svelte';
export { default as DangerZone, type DangerAct } from './DangerZone.svelte';
export { default as SummaryCard } from './SummaryCard.svelte';
export { default as SummaryStrip } from './SummaryStrip.svelte';
export { default as ListPage } from './ListPage.svelte';
export { default as RecordPage, type RecordList } from './RecordPage.svelte';
export { default as SettingsLayout } from './SettingsLayout.svelte';
export { default as EditorPage } from './EditorPage.svelte';
export { default as OverviewPage } from './OverviewPage.svelte';
export { default as LogPage } from './LogPage.svelte';
export { default as CreatePage } from './CreatePage.svelte';
export { default as WorkPage } from './WorkPage.svelte';
export { default as DetailPage } from './DetailPage.svelte';
export { default as StandalonePage } from './StandalonePage.svelte';
export { pageBar, providePageBar, type PageBack, type PageBar, type PageHead, type PageKind } from './page.ts';

// Wave 7 - the work surface (docs/backlog/work-surface/ §5): the shared blocks every work surface is
// built from, and the arithmetic behind them.
export { default as StateLozenge } from './StateLozenge.svelte';
export { default as StatusButton } from './StatusButton.svelte';
export { default as StateMark } from './StateMark.svelte';
export { markLook, type MarkForm } from './statemark.ts';
export { default as ObjectHead, type DeadlineChip, type ObjectKey } from './ObjectHead.svelte';
export { default as Property } from './Property.svelte';
export { default as PropertyRail, type RailSection } from './PropertyRail.svelte';
export { default as JumpMarks } from './JumpMarks.svelte';
export { default as StepBar } from './StepBar.svelte';
export { default as FoldingSection } from './FoldingSection.svelte';
export { default as ProductBand } from './ProductBand.svelte';
export { default as Card } from './Card.svelte';
export { default as Widget } from './Widget.svelte';
export { default as Composer, type ComposerMode } from './Composer.svelte';
export { default as QueryLine } from './QueryLine.svelte';
export { default as TrustLine } from './TrustLine.svelte';
export { default as PageOutline } from './PageOutline.svelte';
export { default as FloatingBar } from './FloatingBar.svelte';
export { default as BarSeam } from './BarSeam.svelte';
export { default as FloatingToolbar } from './FloatingToolbar.svelte';
export { default as Dock, type DockGroup, type DockTool, type DockPick } from './Dock.svelte';
export { default as CanvasIsland, type CanvasCorner } from './CanvasIsland.svelte';
export { default as CanvasPane } from './CanvasPane.svelte';
export { default as SessionBar } from './SessionBar.svelte';
export { default as BlockHandle } from './BlockHandle.svelte';
export { default as BoxPopover } from './BoxPopover.svelte';
export { default as ContextMenu } from './ContextMenu.svelte';
export { default as HandleSet, type HandleBox, type HandleId, type HandleKind } from './HandleSet.svelte';
export { default as DrawnIcon, tokenLength } from './DrawnIcon.svelte';
export { default as SwatchGroup, type SwatchColour, type SwatchOption } from './SwatchGroup.svelte';
export { default as InsertList } from './InsertList.svelte';
export type { InsertChoice, InsertGroup } from './InsertList.svelte';
export { default as LiveBlock } from './LiveBlock.svelte';
export { default as WidgetStrip } from './WidgetStrip.svelte';
export { default as PriorityMark } from './PriorityMark.svelte';
export { default as DeadlineBar } from './DeadlineBar.svelte';
export { default as DeadlineList, type Deadline } from './DeadlineList.svelte';
export { default as DensitySwitch } from './DensitySwitch.svelte';
export { LOZENGE_VOCABULARIES, lozengeLook, type LozengeLook, type LozengeTone, type LozengeVocabulary } from './lozenge.ts';
export { defaultSteps, primaryStep, splitSteps, type StatusCategory, type StatusRef, type WorkflowStep } from './steps.ts';
export { FOLD_LINES, foldWindow, type FoldFrom, type FoldLines, type FoldWindow } from './fold.ts';
export { SWIPE_MIN, SWIPE_SHARE, swipeIntent, swipeOffset, swipeOutcome, type SwipeOutcome } from './swipe.ts';
export { readDensity, writeDensity, type DensityStore, type ListDensity } from './density.ts';
export {
  lineText,
  suggest,
  type FieldCatalogue,
  type QueryField,
  type QueryLanguage,
  type QueryParse,
  type QueryProblem,
  type QuerySuggestion,
  type QueryToken,
  type QueryValue,
} from './query.ts';
