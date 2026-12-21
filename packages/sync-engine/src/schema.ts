// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

// The local store's shape, as types and nothing else.
//
// ADR-0033 §2 names the store, the mutation queue, HLC generation and cursor handling as this
// package's work. This file holds the *shape* and none of the behaviour: the queue and the HLC
// implement `:pull` and `:push` elsewhere, against the client requirements of offline-sync.md §9.
//
// Types with no implementation are still worth having now. They are what the Storage port is
// parameterised over, they say what the collections are called before two people name them
// differently, and they make the one decision this file *does* carry visible: a record keeps the
// server's version and the server's timestamps, and nothing here computes either.

import type { components } from '@hubtask/api-client';

/** The collections the store holds. A string union rather than free strings: a typo is a silent
 *  empty collection, and an empty collection looks exactly like a synced-but-empty one. */
export type Collection = 'containers' | 'items' | 'buckets' | 'labels' | 'comments' | (string & {});

/**
 * How a record is held locally: the server's document, plus the little the client needs to know
 * about it that the document does not say.
 */
export interface StoredRecord<T> {
  readonly id: string;
  /** Exactly what the server sent. Never a merged version - merging is the server's (ADR-0021). */
  readonly document: T;
  /** The version the document was read at, for the `If-Match` of the next write. */
  readonly version: number;
  /** When this client last saw it, by the injected Clock rather than by the machine's. */
  readonly seenAt: number;
  /**
   * The sets the entry carries - labels, members, watchers, attachments - as element
   * identifiers, kept beside the document rather than in it: the server sends an entry's document
   * without them and its sets element by element (`offline-sync.md` §4.2), so a whole object
   * arriving later replaces the document and leaves the sets where they are.
   */
  readonly sets?: Readonly<Record<string, readonly string[]>>;
  /** The clock of the last record that touched this copy, for a device comparing its own. */
  readonly hlc?: string;
  /**
   * Where the server filed the record: the container its envelope named, `null` for a record of
   * the whole workspace (entry types, workflows, roles), and no key at all for a record held from
   * before the filing. A revocation removes by it; the device's own writes keep it.
   */
  readonly containerId?: string | null;
  /**
   * A copy the device wrote itself and the server has not yet confirmed: the prediction
   * a queued mutation made. A screen marks it; the server's answer clears it.
   */
  readonly pending?: true;
  /**
   * Written by nothing: a deletion removes the record. Older reads of the web app still skip a
   * record that carries it.
   */
  readonly tombstone?: true;
}

/**
 * What a device can do offline, as the contract names them: the seven an entry takes
 * (offline-sync.md §3.2), the kinds beyond the entry (§4.2), and the three that write the
 * workspace's vocabulary (§4.4).
 */
export type MutationKind =
  | 'ITEM_CREATE' | 'ITEM_PATCH' | 'ITEM_DELETE' | 'SET_ADD' | 'SET_REMOVE' | 'MOVE' | 'COMMENT_ADD'
  | 'REMINDER_CREATE' | 'REMINDER_PATCH' | 'REMINDER_DELETE'
  | 'RECURRENCE_CREATE' | 'RECURRENCE_PATCH' | 'RECURRENCE_DELETE'
  | 'TEMPLATE_APPLY'
  | 'CONTAINER_CREATE' | 'CONTAINER_PATCH' | 'CONTAINER_DELETE'
  | 'LABEL_CREATE' | 'LABEL_PATCH' | 'LABEL_DELETE'
  | 'BUCKET_CREATE' | 'BUCKET_PATCH' | 'BUCKET_DELETE'
  | 'ENTITY_UPSERT' | 'ENTITY_PATCH' | 'ENTITY_DELETE'
  | 'PAGE_MOVE' | 'WHITEBOARD_MOVE' | 'CONTAINER_REORDER';

/**
 * What an `ENTITY_*` mutation writes, named as the change log names it (§4.4): the vocabulary, and
 * the person's own timer.
 */
export type VocabularyEntity = 'entry_type' | 'link_type' | 'entry_link' | 'workflow' | 'custom_role' | 'time_timer' | 'time_record';

/**
 * What waits in the queue: a mutation the contract names, or a file captured offline - the
 * installed apps' alone (`holdsFiles`) - whose bytes are uploaded once the server answers and
 * which then becomes the `SET_ADD` that attaches it. Never sent as such.
 */
export type QueuedKind = MutationKind | 'ATTACHMENT_CAPTURE';

/** The four sets an entry carries, as `SET_ADD` and `SET_REMOVE` name them. */
export type SetName = 'labels' | 'members' | 'watchers' | 'attachments';

/**
 * What a write becomes when it is queued: the mutation without its clocks. The application
 * answers this from a write's method, path and body (`mutationFor`, the counterpart of
 * `pathsFor`); the engine mints the operation identifier and stamps the fields, because the clock
 * and the device are the engine's.
 */
export interface QueuedWrite {
  readonly kind: MutationKind;
  /**
   * The entry the mutation is about - the client-minted identifier on an ITEM_CREATE (§9.1) -
   * or the entry a reminder or a series hangs off; empty for a container, a label, a bucket and
   * a template applied. For an `ENTITY_*` mutation, the replica's identifier of the record it
   * predicts: the held one's, or one minted for a creation, which the server's answer replaces.
   */
  readonly itemId: string;
  /**
   * The reminder, series, container, label or bucket, minted here on its creation; the page, board
   * or container a place move moves.
   */
  readonly entityId?: string;
  /** The collection a label or a bucket belongs to, on its patch and deletion. */
  readonly containerId?: string;
  /** `ENTITY_*`: which vocabulary, and its key - for an `entry_link` the identifier minted here. */
  readonly entity?: VocabularyEntity;
  readonly entityKey?: string;
  readonly baseVersion?: number | null;
  /**
   * ITEM_PATCH and every `*_PATCH`: the fields that moved, each stamped with its own clock. A place
   * move: the place the prediction writes - a parent and a key minted between the held neighbours -,
   * which never travels: the server places by the payload.
   */
  readonly fields?: Readonly<Record<string, unknown>>;
  /** SET_ADD and SET_REMOVE: which set, and which element. */
  readonly set?: SetName;
  readonly element?: string;
  /**
   * ITEM_CREATE, MOVE, COMMENT_ADD, every `*_CREATE`, TEMPLATE_APPLY, `ENTITY_UPSERT` /
   * `ENTITY_PATCH` and a place move (the online move's body): what the applier takes - for an entity, the use case's input; a comment's `id`
   * is minted here too.
   */
  readonly payload?: Readonly<Record<string, unknown>>;
  /** Which held reads the write makes stale, as the caller named them. */
  readonly invalidates?: readonly string[];
}

/** A device of the account as `GET /sync/devices` lists it: forgotten stays listed as `blocked`. */
export type SyncDevice = components['schemas']['SyncDevice'];

/** One mutation as `:push` carries it - `SyncMutation` in the contract. */
export type SyncMutation = components['schemas']['SyncMutation'];
export type SyncMutationResult = components['schemas']['SyncMutationResult'];

/**
 * A write the client has made and the server has not yet acknowledged.
 *
 * Held in the store's `queue` collection in the order it was made, which is the order it is
 * pushed in (§3.2: ordering within one device is preserved). `id` is the operation identifier -
 * minted once per intent, so a repeated push takes effect exactly once (§9.2) - and `mutation` is
 * the wire shape, stamped, as it will be sent however many times it takes.
 */
export interface PendingMutation {
  /** The operation identifier, a UUIDv7. */
  readonly id: string;
  /** The order it was made in: what the push sorts by. */
  readonly seq: number;
  readonly kind: QueuedKind;
  readonly itemId: string;
  /** The reminder, series, container, label or bucket the mutation is about. */
  readonly entityId?: string;
  /** The wire shape; for a captured file, the `SET_ADD` it becomes once its bytes are up. */
  readonly mutation: SyncMutation;
  /** A captured file: what its upload declares; its bytes wait in the store's `files`. */
  readonly file?: CapturedFileRecord;
  readonly invalidates?: readonly string[];
  readonly queuedAt: number;
  readonly attempts: number;
}

/** One field a refusal names, with the message code and values of its reason. */
export interface RefusedField {
  readonly path: string;
  readonly code: string;
  readonly params?: Readonly<Record<string, string>>;
}

/** What a captured file declares at upload; its bytes are held in `FILES`, not here. */
export interface CapturedFileRecord {
  readonly fileName: string | null;
  readonly contentType: string | null;
  readonly size: number;
  /** The key the file is staged under once staged anew; the step's own identifier before. */
  readonly stagedKey?: string;
  /** How many pushes a quota refusal of the new staging was taken as "not now". */
  readonly quotaWaits?: number;
}

/**
 * A mutation the server refused (§9.5): kept with its code until the person dismisses it, so
 * that what they did offline is shown to them rather than swallowed. `sync.gone` (§7) and
 * `forbidden` (§6) are the two codes the requirements name; `local` is what the mutation
 * carried, offered back for safekeeping.
 */
export interface RejectedMutation {
  readonly id: string;
  readonly kind: QueuedKind;
  readonly itemId: string;
  readonly code: string;
  readonly messageCode?: string;
  /** The values of the message, as the server answered them. */
  readonly params?: Readonly<Record<string, string>>;
  /** What the refusal says about single fields: `path` is a JSON Pointer into the values. */
  readonly fieldErrors?: readonly RefusedField[];
  readonly local: unknown;
  readonly at: number;
  /**
   * The mutation as it was sent, so the change can be opened as a draft and sent again
   * (`SyncEngine.resendRejected`). Absent on a record kept before it was stored.
   */
  readonly mutation?: SyncMutation;
  readonly invalidates?: readonly string[];
  /**
   * A captured file refused for a reason the person can lift (the workspace's storage full): what
   * it declares, its bytes kept in `FILES` under the record's id until it is sent again
   * (`SyncEngine.sendFileAgain`) or dismissed. Absent where the bytes were deleted.
   */
  readonly file?: Pick<CapturedFileRecord, 'fileName' | 'contentType' | 'size'>;
}

/**
 * A field that lost a merge (§5): both values, and the comment the server filed the displaced
 * one in. Kept beside the entry for `ConflictResolver` to show.
 */
export interface ConflictRecord {
  readonly id: string;
  readonly itemId: string;
  readonly field: string;
  readonly mine: unknown;
  readonly theirs: unknown;
  readonly preservedCommentId?: string;
  readonly at: number;
}

/** What `engine.queue()` publishes: what `SyncStatus` renders. */
export interface QueueState {
  /** How many mutations wait to be pushed. */
  readonly count: number;
  /** When the oldest of them was made, by the injected clock. */
  readonly oldestAt?: number;
  /** Whether a push is on its way. */
  readonly pushing: boolean;
  readonly rejected: readonly RejectedMutation[];
  readonly conflicts: readonly ConflictRecord[];
}

/** Where a collection's pull left off. Opaque to the client: it is the server's cursor. */
export interface SyncCursor {
  readonly collection: Collection;
  readonly cursor: string;
  readonly at: number;
}

// The documents themselves come from the contract rather than being described a second time
// (ADR-0004). Re-exported so a consumer imports one package rather than two.
export type Account = components['schemas']['Account'];

/** An account as another member of the same tenant may see it: a name and a kind, and no more. */
export type AccountSummary = components['schemas']['AccountSummary'];
/** A private hub as an administrator sees it: whose and how big, never its name (ADR-0073 §3). */
export type PrivateHubSummary = components['schemas']['PrivateHubSummary'];
export type PrivateHubAccess = components['schemas']['PrivateHubAccess'];
/** An access a person was told of, with when that person confirmed it (`null` until then). */
export type EmergencyNotice = components['schemas']['EmergencyNotice'];
/** A session's view as another person (UC-ID-29): read only, online only. */
export type ViewAs = components['schemas']['ViewAs'];
/** The suite's modules at a place, each on or off with where that comes from (UC-INS-21). */
export type ModuleList = components['schemas']['ModuleList'];
export type ModulesOn = components['schemas']['ModulesOn'];
export type ModuleState = components['schemas']['ModuleState'];
export type ModuleSwitch = components['schemas']['ModuleSwitch'];
/** One option of a product at a place: whether it is on, where that comes from, what locks it. */
export type ModuleOption = components['schemas']['ModuleOption'];
/** Every option of a product at a place, as an option's write and the standard set answer. */
export type ModuleOptionList = components['schemas']['ModuleOptionList'];
/** An option's write: its value at the workspace, a hub or a collection, or INHERIT. */
export type ModuleOptionSwitch = components['schemas']['ModuleOptionSwitch'];
/** The product's standard set at the workspace, saved in one write. */
export type ModuleStandardSet = components['schemas']['ModuleStandardSet'];
/**
 * A place's modules as the `setting` change record carries them (contract §16): each module with
 * its options. `collection_id` is null at the workspace and a hub; a collection's record holds
 * only its collection-marked options.
 */
export interface SettingRecord {
  readonly hub_id: string | null;
  readonly collection_id: string | null;
  readonly modules: readonly {
    readonly module: ModuleState['module'];
    readonly on: boolean;
    readonly options: readonly { readonly option: string; readonly on: boolean }[];
  }[];
}
/** Whom and what switching a module off reaches, before the switch: counts only. */
export type ModuleReach = components['schemas']['ModuleReach'];
/** The configuration document and its plans, versions and proposals (F-6). */
export type ConfigExport = components['schemas']['ConfigExport'];
export type ConfigPlan = components['schemas']['ConfigPlan'];
export type ConfigApplyResult = components['schemas']['ConfigApplyResult'];
export type ConfigVersion = components['schemas']['ConfigVersion'];
export type ConfigVersionList = components['schemas']['ConfigVersionList'];
export type ConfigProposal = components['schemas']['ConfigProposal'];
/** The configuration check's findings (configuration.md §11). */
export type ConfigCheck = components['schemas']['ConfigCheck'];
export type ConfigFinding = components['schemas']['ConfigFinding'];
/** A person's own settings with the level each comes from (model.md §4). */
export type OwnSettings = components['schemas']['OwnSettings'];
export type ConfigProposalList = components['schemas']['ConfigProposalList'];
/** The sandbox: a copy of the configuration where changes run nothing, and its promotion's plan. */
export type ConfigSandbox = components['schemas']['ConfigSandbox'];
/** A block's draft beside the one in force (ui.md A4): a type with its form, an SLA policy, a role. */
export type ConfigDraft = components['schemas']['ConfigDraft'];
export type ConfigDraftList = components['schemas']['ConfigDraftList'];
/** Templates: bundles of blocks with a version, and the plan of taking or upgrading one (D-17). */
export type ConfigTemplate = components['schemas']['ConfigTemplate'];
export type ConfigTemplateList = components['schemas']['ConfigTemplateList'];
export type ConfigTemplatePlan = components['schemas']['ConfigTemplatePlan'];
export type ConfigUpgradeChange = components['schemas']['ConfigUpgradeChange'];
/** Every setting the product declares, with its levels and writers - no place's value. */
export type SettingsCatalogue = components['schemas']['SettingsCatalogue'];
export type SettingDefinition = components['schemas']['SettingDefinition'];
/** A kind of entry the workspace names on one level, with its icon, colour and behaviours (UC-FLW-01). */
export type EntryType = components['schemas']['EntryType'];
export type EntryTypeList = components['schemas']['EntryTypeList'];
export type EntryTypeCreate = components['schemas']['EntryTypeCreate'];
export type EntryTypeChange = components['schemas']['EntryTypeChange'];
/** How the workspace's work moves: statuses in categories, steps, the scheme, the preview of a change (UC-FLW-02 … 05). */
export type Workflow = components['schemas']['Workflow'];
export type WorkflowList = components['schemas']['WorkflowList'];
export type WorkflowShape = components['schemas']['WorkflowShape'];
export type WorkflowStatus = components['schemas']['WorkflowStatus'];
export type WorkflowStep = components['schemas']['WorkflowStep'];
export type WorkflowCreate = components['schemas']['WorkflowCreate'];
export type WorkflowDraft = components['schemas']['WorkflowDraft'];
export type WorkflowPublish = components['schemas']['WorkflowPublish'];
export type WorkflowPreview = components['schemas']['WorkflowPreview'];
export type WorkflowSchemeChange = components['schemas']['WorkflowSchemeChange'];
export type WorkflowSchemeResult = components['schemas']['WorkflowSchemeResult'];
export type StepVerdict = components['schemas']['StepVerdict'];
export type EntrySteps = components['schemas']['EntrySteps'];
/** A type's form - its layout and logic - and how it stands for a draft (UC-FLW-01 check 2). */
export type EntryForm = components['schemas']['EntryForm'];
export type EntryFormField = components['schemas']['EntryFormField'];
export type EntryFormChannel = components['schemas']['EntryFormChannel'];
export type EntryFormDraft = components['schemas']['EntryFormDraft'];
export type EntryFormState = components['schemas']['EntryFormState'];
/** A kind of relation between two entries, with its direction, cardinality and cycle rule (UC-PLN-01). */
export type LinkType = components['schemas']['LinkType'];
export type LinkTypeList = components['schemas']['LinkTypeList'];
export type LinkTypeCreate = components['schemas']['LinkTypeCreate'];
export type LinkTypeChange = components['schemas']['LinkTypeChange'];
/** A hub's pages, their versions and comments, and what search and backlinks answer of them (M3). */
export type Page = components['schemas']['Page'];
export type PageRead = components['schemas']['PageRead'];
export type PageList = components['schemas']['PageList'];
export type PageCreate = components['schemas']['PageCreate'];
export type PageSubpage = components['schemas']['PageSubpage'];
export type PageSpaceDrafts = components['schemas']['PageSpaceDrafts'];
export type PageMediaAttachment = components['schemas']['PageMediaAttachment'];
export type PageDraft = components['schemas']['PageDraft'];
export type PageChange = components['schemas']['PageChange'];
export type PageMove = components['schemas']['PageMove'];
export type PageVerify = components['schemas']['PageVerify'];
export type PageTrashed = components['schemas']['PageTrashed'];
export type PageVersion = components['schemas']['PageVersion'];
export type PageVersionRead = components['schemas']['PageVersionRead'];
export type PageVersionList = components['schemas']['PageVersionList'];
export type PageVersionName = components['schemas']['PageVersionName'];
export type PageVersionNamed = components['schemas']['PageVersionNamed'];
export type PageComment = components['schemas']['PageComment'];
export type PageCommentList = components['schemas']['PageCommentList'];
export type PageCommentCreate = components['schemas']['PageCommentCreate'];
export type PageCommentChange = components['schemas']['PageCommentChange'];
export type PageBacklinkList = components['schemas']['PageBacklinkList'];
export type PageExport = components['schemas']['PageExport'];
export type PageSearch = components['schemas']['PageSearch'];
export type PageHitList = components['schemas']['PageHitList'];
export type PageLabels = components['schemas']['PageLabels'];
export type PageLabelCounts = components['schemas']['PageLabelCounts'];
export type PageRestrict = components['schemas']['PageRestrict'];
export type PageAccess = components['schemas']['PageAccess'];
export type PageShare = components['schemas']['PageShare'];
export type SharedPageList = components['schemas']['SharedPageList'];
export type PersonalSpace = components['schemas']['PersonalSpace'];
export type PagePublicLink = components['schemas']['PagePublicLink'];
export type PagePublicLinkMinted = components['schemas']['PagePublicLinkMinted'];
export type PublicLinksPolicy = components['schemas']['PublicLinksPolicy'];
export type CoverImagesPolicy = components['schemas']['CoverImagesPolicy'];
export type CoverImageSearch = components['schemas']['CoverImageSearch'];
export type Post = components['schemas']['Post'];
export type PostList = components['schemas']['PostList'];
export type PostFollowing = components['schemas']['PostFollowing'];
export type UnreadPostList = components['schemas']['UnreadPostList'];
export type PostReply = components['schemas']['PostReply'];
export type PostReplyList = components['schemas']['PostReplyList'];
export type PostConfirmations = components['schemas']['PostConfirmations'];
export type PostSettings = components['schemas']['PostSettings'];
export type PostCreate = components['schemas']['PostCreate'];
export type PostReplyCreate = components['schemas']['PostReplyCreate'];
export type PostReminded = components['schemas']['PostReminded'];
export type CoverImageFetched = components['schemas']['CoverImageFetched'];
export type PageArticle = components['schemas']['PageArticle'];
export type PageLanguageLink = components['schemas']['PageLanguageLink'];
export type PageLanguageVariant = components['schemas']['PageLanguageVariant'];
export type PageLanguageVariants = components['schemas']['PageLanguageVariants'];
export type ArticleSuggestionList = components['schemas']['ArticleSuggestionList'];
export type PortalKnowledge = components['schemas']['PortalKnowledge'];
export type Article = components['schemas']['Article'];
/** The service desk (M5): the requester portal, calendars, SLA policies and an entry's goals, canned replies. */
export type ArticleRating = components['schemas']['ArticleRating'];
export type RequestCatalogue = components['schemas']['RequestCatalogue'];
export type DeskLogo = components['schemas']['DeskLogo'];
export type PublicForm = components['schemas']['PublicForm'];
export type PublicFormMinted = components['schemas']['PublicFormMinted'];
export type PublicFormView = components['schemas']['PublicFormView'];
export type PublicFormSubmission = components['schemas']['PublicFormSubmission'];
export type PortalRequest = components['schemas']['PortalRequest'];
export type PortalRequestPage = components['schemas']['PortalRequestPage'];
export type PortalRequestDetail = components['schemas']['PortalRequestDetail'];
export type RequestSatisfaction = components['schemas']['RequestSatisfaction'];
export type EntrySlaGoal = components['schemas']['EntrySlaGoal'];
export type EntrySlaList = components['schemas']['EntrySlaList'];
export type SlaReport = components['schemas']['SlaReport'];
export type BusinessCalendar = components['schemas']['BusinessCalendar'];
export type BusinessCalendarList = components['schemas']['BusinessCalendarList'];
export type SampleEntryList = components['schemas']['SampleEntryList'];
export type BusinessCalendarDefine = components['schemas']['BusinessCalendarDefine'];
export type SlaPolicy = components['schemas']['SlaPolicy'];
export type SlaPolicyList = components['schemas']['SlaPolicyList'];
export type SlaPolicyDefine = components['schemas']['SlaPolicyDefine'];
export type ReplyTemplate = components['schemas']['ReplyTemplate'];
export type ReplyTemplateList = components['schemas']['ReplyTemplateList'];
export type ReplyTemplateDefine = components['schemas']['ReplyTemplateDefine'];
export type RequesterOrganisation = components['schemas']['RequesterOrganisation'];
export type RequesterOrganisationList = components['schemas']['RequesterOrganisationList'];
export type RequesterOrganisationDefine = components['schemas']['RequesterOrganisationDefine'];
export type PortalOrganisation = components['schemas']['PortalOrganisation'];
export type RenderedReply = components['schemas']['RenderedReply'];
export type SlaGoal = components['schemas']['SlaGoal'];
export type Approval = components['schemas']['Approval'];
export type ApprovalList = components['schemas']['ApprovalList'];
export type ApprovalDelegation = components['schemas']['ApprovalDelegation'];
/** A hub's whiteboards and the objects on them (M4). */
export type Whiteboard = components['schemas']['Whiteboard'];
export type WhiteboardRead = components['schemas']['WhiteboardRead'];
export type WhiteboardList = components['schemas']['WhiteboardList'];
export type WhiteboardCreate = components['schemas']['WhiteboardCreate'];
export type WhiteboardChange = components['schemas']['WhiteboardChange'];
export type WhiteboardMove = components['schemas']['WhiteboardMove'];
export type WhiteboardMediaPlacement = components['schemas']['WhiteboardMediaPlacement'];
export type ContainerMovePreview = components['schemas']['ContainerMovePreview'];
export type MoveFinding = components['schemas']['MoveFinding'];
export type WhiteboardElement = components['schemas']['WhiteboardElement'];
export type WhiteboardExport = components['schemas']['WhiteboardExport'];
export type WhiteboardExportRequest = components['schemas']['WhiteboardExportRequest'];
export type WhiteboardConvertRequest = components['schemas']['WhiteboardConvertRequest'];
export type WhiteboardConversion = components['schemas']['WhiteboardConversion'];
export type WhiteboardReportRow = components['schemas']['WhiteboardReportRow'];
/** A workspace's own board templates (UC-CNV-12). */
export type WhiteboardTemplate = components['schemas']['WhiteboardTemplate'];
export type WhiteboardTemplateRead = components['schemas']['WhiteboardTemplateRead'];
export type WhiteboardTemplateList = components['schemas']['WhiteboardTemplateList'];
export type WhiteboardTemplateCreate = components['schemas']['WhiteboardTemplateCreate'];
export type WhiteboardTemplateChange = components['schemas']['WhiteboardTemplateChange'];
export type WhiteboardVersion = components['schemas']['WhiteboardVersion'];
export type WhiteboardVersionRead = components['schemas']['WhiteboardVersionRead'];
export type WhiteboardVersionName = components['schemas']['WhiteboardVersionName'];
export type WhiteboardVersionList = components['schemas']['WhiteboardVersionList'];
/** A person's stars and a hub's queues with their counts (the navigation concept). */
export type Star = components['schemas']['Star'];
export type StarList = components['schemas']['StarList'];
export type HubQueue = components['schemas']['HubQueue'];
export type HubQueueList = components['schemas']['HubQueueList'];
export type DeadlinesKept = components['schemas']['DeadlinesKept'];
export type WhiteboardBacklinkList = components['schemas']['WhiteboardBacklinkList'];
export type WhiteboardComment = components['schemas']['WhiteboardComment'];
export type WhiteboardCommentList = components['schemas']['WhiteboardCommentList'];
export type WhiteboardCommentCreate = components['schemas']['WhiteboardCommentCreate'];
export type WhiteboardCommentChange = components['schemas']['WhiteboardCommentChange'];
/** A hub's configuration items, their classes, relations and reconciliation (M6). */
export type CiAttribute = components['schemas']['CiAttribute'];
export type CiClass = components['schemas']['CiClass'];
export type CiClassList = components['schemas']['CiClassList'];
export type CiClassDefine = components['schemas']['CiClassDefine'];
export type CiRelationTypeDefine = components['schemas']['CiRelationTypeDefine'];
export type CiSourceDefine = components['schemas']['CiSourceDefine'];
export type CiRelationType = components['schemas']['CiRelationType'];
export type CiRelationTypeList = components['schemas']['CiRelationTypeList'];
export type CiSource = components['schemas']['CiSource'];
export type CiSourceList = components['schemas']['CiSourceList'];
export type CiFileMapping = components['schemas']['CiFileMapping'];
export type CiProtection = components['schemas']['CiProtection'];
export type CiOwnProtection = components['schemas']['CiOwnProtection'];
export type CiRelation = components['schemas']['CiRelation'];
export type CiDecision = components['schemas']['CiDecision'];
export type ConfigurationItem = components['schemas']['ConfigurationItem'];
export type ConfigurationItemList = components['schemas']['ConfigurationItemList'];
export type ConfigurationItemCreate = components['schemas']['ConfigurationItemCreate'];
export type ConfigurationItemUpdate = components['schemas']['ConfigurationItemUpdate'];
export type CiCompliance = components['schemas']['CiCompliance'];
export type CiFileImport = components['schemas']['CiFileImport'];
export type CiRun = components['schemas']['CiRun'];
export type CiRunList = components['schemas']['CiRunList'];
export type CiHold = components['schemas']['CiHold'];
export type CiHoldList = components['schemas']['CiHoldList'];
export type CiDuplicate = components['schemas']['CiDuplicate'];
export type CiDuplicateList = components['schemas']['CiDuplicateList'];
export type CiDuplicateResolved = components['schemas']['CiDuplicateResolved'];
export type CiRelate = components['schemas']['CiRelate'];
export type CiImpact = components['schemas']['CiImpact'];
export type CiReached = components['schemas']['CiReached'];
export type CmdbHealth = components['schemas']['CmdbHealth'];
export type CiBacklinkList = components['schemas']['CiBacklinkList'];
export type CiConnector = components['schemas']['CiConnector'];
export type CiConnectorList = components['schemas']['CiConnectorList'];
export type CiConnectorDefine = components['schemas']['CiConnectorDefine'];
export type CiConnectorRun = components['schemas']['CiConnectorRun'];
export type CiAlert = components['schemas']['CiAlert'];
export type CiAlertList = components['schemas']['CiAlertList'];
/** An entry's affected CIs, certification campaigns, CI groups and the service map, assets and software (M6). */
export type EntryCis = components['schemas']['EntryCis'];
export type EntryOnCi = components['schemas']['EntryOnCi'];
export type CiWork = components['schemas']['CiWork'];
export type CiWorkEntry = components['schemas']['CiWorkEntry'];
export type CiWorkCounts = components['schemas']['CiWorkCounts'];
export type CiCampaign = components['schemas']['CiCampaign'];
export type CiCampaignList = components['schemas']['CiCampaignList'];
export type CiCampaignDetail = components['schemas']['CiCampaignDetail'];
export type CiCampaignStart = components['schemas']['CiCampaignStart'];
export type CiAttest = components['schemas']['CiAttest'];
export type CiAttestation = components['schemas']['CiAttestation'];
export type CiCampaignReminded = components['schemas']['CiCampaignReminded'];
export type CiGroup = components['schemas']['CiGroup'];
export type CiGroupList = components['schemas']['CiGroupList'];
export type CiGroupDefine = components['schemas']['CiGroupDefine'];
export type CiGroupFilter = components['schemas']['CiGroupFilter'];
export type CiGroupMembers = components['schemas']['CiGroupMembers'];
export type ServiceMap = components['schemas']['ServiceMap'];
export type CiAsset = components['schemas']['CiAsset'];
export type CiAssetList = components['schemas']['CiAssetList'];
export type CiAssetRegister = components['schemas']['CiAssetRegister'];
export type CiAssetMove = components['schemas']['CiAssetMove'];
export type CiAssetStep = components['schemas']['CiAssetStep'];
export type CiAttachments = components['schemas']['CiAttachments'];
export type CiHistoryPage = components['schemas']['CiHistoryPage'];
export type CiHistoryStep = components['schemas']['CiHistoryStep'];
export type ObjectHistoryPage = components['schemas']['ObjectHistoryPage'];
export type ObjectHistoryStep = components['schemas']['ObjectHistoryStep'];
export type SoftwareAlias = components['schemas']['SoftwareAlias'];
export type SoftwareAliasList = components['schemas']['SoftwareAliasList'];
export type SoftwareAliasDefine = components['schemas']['SoftwareAliasDefine'];
export type SoftwareProductList = components['schemas']['SoftwareProductList'];
/** A link between two entries, an entry's links from both sides with its backlinks, and a view's links. */
export type EntryLink = components['schemas']['EntryLink'];
export type EntryLinkCreate = components['schemas']['EntryLinkCreate'];
export type EntryLinkList = components['schemas']['EntryLinkList'];
export type EntryLinks = components['schemas']['EntryLinks'];
/** A polymorphic reference and what it shows the reader - only its address where they may not see it. */
export type Reference = components['schemas']['Reference'];
export type ReferenceKind = components['schemas']['ReferenceKind'];
export type ReferenceStrength = components['schemas']['ReferenceStrength'];
export type ReferenceTarget = components['schemas']['ReferenceTarget'];
/** A provider identity connected to the reader's own account: which provider, since when. */
export type ConnectedIdentity = components['schemas']['ConnectedIdentity'];
/** Where to send the browser to connect a provider from a signed-in session (ADR-0078 §1). */
export type ProviderConnectAuthorization = components['schemas']['ProviderConnectAuthorization'];
/** The passkeys of the reader's own account, and whether another can be added now (identity.md §23). */
export type PasskeyList = components['schemas']['PasskeyList'];
export type Passkey = components['schemas']['Passkey'];
/** The options `navigator.credentials.create()` is asked with, in WebAuthn's JSON form. */
export type PasskeyRegistrationOptions = components['schemas']['PasskeyRegistrationOptions'];
/** What the browser's ceremony answered, encoded, and the name the person chose. */
export type PasskeyRegistration = components['schemas']['PasskeyRegistration'];
export type PasskeyRegistered = components['schemas']['PasskeyRegistered'];
/** The options for a passkey sign-in, and what the browser's ceremony answered (identity.md §23.4). */
export type PasskeySignInOptions = components['schemas']['PasskeySignInOptions'];
export type PasskeyAssertion = components['schemas']['PasskeyAssertion'];
/** The options for a key's ceremony as the second factor or a fresh proof, and a setup's answer. */
export type PasskeyAssertionOptions = components['schemas']['PasskeyAssertionOptions'];
export type PasskeyEnrolled = components['schemas']['PasskeyEnrolled'];
/** What the installation says about itself. The frame configures from it and hard-codes nothing. */
export type Capabilities = components['schemas']['Capabilities'];
/**
 * The deep report of `/meta/health`, in one of its two shapes.
 *
 * A credential holding `admin:tenants` is the installation's operator and receives the whole
 * report. Everybody else receives `status`, `version` and `degraded_features` - which is what the
 * banner renders - and needs the `ops:read` scope plus the permission a workspace administrator
 * holds. That is why `dependencies` is optional here: absent means "not yours to see", and it is
 * absent rather than empty so that it cannot be read as "nothing is monitored".
 */
export type HealthReport = components['schemas']['HealthReport'];
export type Container = components['schemas']['Container'];
/**
 * How much structure a hub, a collection or the workspace has (domain-model.md §2): each setting's
 * value in force, where it came from and which are locked. Resolved by the server and carried whole
 * on the container's record; the engine stores it as it arrives and decides nothing about it.
 */
export type EffectiveStructure = components['schemas']['EffectiveStructure'];
export type StructureSettings = components['schemas']['StructureSettings'];
/** One rung of a place's ladder: a level's key with its children, standalone, nests and board there. */
export type LadderLevel = components['schemas']['LadderLevel'];
/**
 * A level of the workspace or a hub (domain-model.md §3.4): its key, shape, names, icon and rules.
 * Levels are written online only, so `VocabularyEntity` names none.
 */
export type Level = components['schemas']['Level'];
export type LevelList = components['schemas']['LevelList'];
export type LevelCreate = components['schemas']['LevelCreate'];
export type LevelChange = components['schemas']['LevelChange'];
export type LevelChangePreview = components['schemas']['LevelChangePreview'];
/**
 * A level as its change record carries it (contract §16): the rank's key in place of the rank, so a
 * device orders the levels it holds as the server does.
 */
export type LevelRecord = Omit<Level, 'rank'> & { readonly rank_key: string };
export type StructureChange = components['schemas']['StructureChange'];
export type StructurePreview = components['schemas']['StructurePreview'];
export type WorkspaceStructure = components['schemas']['WorkspaceStructure'];
export type WorkspaceStructureChange = components['schemas']['WorkspaceStructureChange'];
/** The workspace's own name and logo as stored, and whether it may show them now (ADR-0112). */
export type WorkspaceBranding = components['schemas']['WorkspaceBranding'];
export type WorkspaceHeader = components['schemas']['WorkspaceHeader'];
/** The workspace's name and look as every member reads them (ADR-0112). */
export type WorkspaceLook = components['schemas']['WorkspaceLook'];
export type WorkspacePicture = components['schemas']['WorkspacePicture'];
/** The pictures the sign-in card draws at a workspace's own address. */
export type SignInPictures = components['schemas']['SignInPictures'];
/**
 * What counts in a collection, counted by the server on the collection's read for the reader
 * (domain-model.md §2): numbers and dates, which the client phrases. Never in a change record, so a
 * read the replica answers carries none.
 */
export type CollectionFigure = components['schemas']['CollectionFigure'];
/**
 * When a collection or hub was last left with nothing open (UC-WRK-29 check 4). Answered on a
 * container's read; never in a change record.
 */
export type ContainerMilestone = components['schemas']['ContainerMilestone'];
/**
 * What one reader may know of an entry's kudos: whether they gave theirs, and - only to the person
 * they went to - who gave kudos (UC-WRK-29 checks 5 and 6). Read online; never synchronised.
 */
export type Kudos = components['schemas']['Kudos'];
/**
 * A starting point for a hub or collection, with its origin: Hubtask's four by key, the
 * workspace's and the reader's own by id and name (UC-WRK-30).
 */
export type Preset = components['schemas']['Preset'];
/** A hub's or collection's structure saved as a preset. */
export type PresetCreate = components['schemas']['PresetCreate'];
/** A saved preset renamed, copied again or changed. */
export type PresetUpdate = components['schemas']['PresetUpdate'];

/**
 * Who holds which role at one scope, and the shapes around it.
 *
 * A row carries an identifier and no label, which is the contract's decision rather than an
 * omission: the name is one request away, and a copy of somebody's name stored beside their id is
 * a copy that outlives the change of it.
 */
export type Membership = components['schemas']['Membership'];
export type MembershipPage = components['schemas']['MembershipPage'];
export type MembershipGrant = components['schemas']['MembershipGrant'];
export type MembershipRole = components['schemas']['MembershipRole'];
export type MembershipScope = components['schemas']['MembershipScope'];
/** A group and, when read on its own, the accounts in it. */
export type Group = components['schemas']['Group'];
export type GroupPage = components['schemas']['GroupPage'];
export type GroupDetail = components['schemas']['GroupDetail'];
/** The permission catalogue, the shipped and the workspace's own roles, and what a person holds (UC-ID-26). */
export type RoleCatalogue = components['schemas']['RoleCatalogue'];
export type PermissionEntry = components['schemas']['PermissionEntry'];
export type ShippedRole = components['schemas']['ShippedRole'];
export type CustomRole = components['schemas']['CustomRole'];
export type CustomRoleCreate = components['schemas']['CustomRoleCreate'];
export type CustomRoleChange = components['schemas']['CustomRoleChange'];
export type CustomRoleGrant = components['schemas']['CustomRoleGrant'];
export type CustomRoleGrantCreate = components['schemas']['CustomRoleGrantCreate'];
export type AccessExplanation = components['schemas']['AccessExplanation'];
export type AccessSource = components['schemas']['AccessSource'];
/** What assigning takes, and what adding or removing a member answers. */
export type Assignment = components['schemas']['Assignment'];
export type ItemMembers = components['schemas']['ItemMembers'];
/** What one run of automatic assignment did, including the reason nobody got the entry. */
export type AutoAssignOutcome = components['schemas']['AutoAssignOutcome'];
export type AutoAssignStrategy = components['schemas']['AutoAssignStrategy'];
export type WorkItem = components['schemas']['WorkItem'];
/** An entry's parent as the reader may see it; out of reach it is `available: false` and nothing else. */
export type EntryParentRef = components['schemas']['EntryParentRef'];
/** How many of an entry's children are done, as the reader may count them. */
export type EntryProgress = components['schemas']['EntryProgress'];
/** What of an entry its place hides: its level, capabilities, and how many entries below. */
export type EntryHidden = components['schemas']['EntryHidden'];
/**
 * An entry as its change record carries it (contract §16): the parent in another place by its id,
 * present only for a reader of that parent's collection; any other reader gets
 * `part_of: {available: false}` and no id.
 */
export type WorkItemRecord = WorkItem & { readonly part_of_id?: string };
export type Problem = components['schemas']['Problem'];
export type Label = components['schemas']['Label'];
export type Bucket = components['schemas']['Bucket'];
/** A collection's level for its tasks: a list (NONE), board columns (COLUMNS), a workflow (WORKFLOW). */
export type StateMode = components['schemas']['StateMode'];
/** What a drop on a board's column did: moved, the one step taken, or the steps to choose among. */
export type DropAnswer = components['schemas']['DropAnswer'];
/** A list shown as a board, or a board as a list again - or what that would do. */
export type BoardSwitch = components['schemas']['BoardSwitch'];
/** A workflow made from a board's columns - or what it would be. */
export type BoardWorkflow = components['schemas']['BoardWorkflow'];
/** One board's columns before and after a workflow changes, with their statuses. */
export type BoardPreview = components['schemas']['BoardPreview'];
/**
 * One comment, including a removed one: `body` is null exactly when `deleted_at` is set, so a
 * tombstone still carries who wrote it and when — which is what keeps a reply from dangling.
 */
export type Comment = components['schemas']['Comment'];
export type CommentPage = components['schemas']['CommentPage'];
/**
 * One thing AI proposed about one entry, with its provenance. A record, and nothing more:
 * it becomes a change only when somebody accepts it as their own write. `payload` is data in the
 * shape the kind fixes and never an instruction - the client renders it and acts on none of it.
 */
export type Suggestion = components['schemas']['Suggestion'];
export type AcceptedSuggestion = components['schemas']['AcceptedSuggestion'];
export type SuggestionPage = components['schemas']['SuggestionPage'];
export type SuggestionKind = components['schemas']['SuggestionKind'];
export type SuggestionStatus = components['schemas']['SuggestionStatus'];
export type SuggestionTargetType = components['schemas']['SuggestionTargetType'];
export type SuggestionAcceptance = components['schemas']['SuggestionAcceptance'];
/**
 * What a move answered: the entry where it landed, and what the destination could not carry.
 *
 * The second half is the point of the type. Invariant I-W6 is that an unresolvable reference is
 * **reported**, never silently dropped, and a client that read only `item` would turn a designed
 * behaviour into data loss — the chips would simply be gone, indistinguishable from a rendering
 * fault.
 */
export type MoveResult = components['schemas']['MoveResult'];
export type DroppedReference = components['schemas']['DroppedReference'];

/**
 * What `POST /items:query` accepts, as the installation reports it.
 *
 * The contract says what it is for in its own words: "a client builds its filter editor from this
 * rather than from a hard-coded list, because the set grows with the installation's features — a
 * field whose use case this version does not have is not in it, and filtering on it is refused
 * rather than silently matching nothing."
 */
export type QueryField = components['schemas']['QueryField'];
/** One node of the filter grammar: a leaf comparison, or a combination of them (ADR-0026). */
export type FilterNode = components['schemas']['FilterNode'];
export type ItemSearchQuery = components['schemas']['ItemSearchQuery'];

/**
 * The trash, as the API lists it: **one row per deletion**, not one per deleted row.
 *
 * A hub with two hundred entries under it went in as one act and comes back as one act (I-C2), so
 * what is listed is the root of each deletion — the thing somebody deleted — and the batch beside
 * it is what took the rest.
 */
export type TrashPage = components['schemas']['TrashPage'];
export type TrashEntry = components['schemas']['TrashEntry'];
/** What one pass of a removal did, including what it kept and why (`legal_hold`). */
export type PurgeSummary = components['schemas']['PurgeSummary'];
export type RetentionDataKind = components['schemas']['RetentionDataKind'];
export type RetentionPolicy = components['schemas']['RetentionPolicy'];
/** What one legal hold keeps, or kept, of an erasure, and what all of them would keep of one. */
export type ErasureKept = components['schemas']['ErasureKept'];
export type ErasurePreview = components['schemas']['ErasurePreview'];
/** What an erasure does to one kind of data, counted where the preview reads the rows. */
export type ErasureLine = components['schemas']['ErasureLine'];
/** How the last invitation mail to one account went, for the people list's row. */
export type InvitationDelivery = components['schemas']['InvitationDelivery'];
/** A person's address and whether an authenticator app stands, for an administrator's people list. */
export type SignInDetail = components['schemas']['SignInDetail'];

/**
 * How a workspace signs its people in through its own provider, and how that is set.
 *
 * The two are not one type, and the difference is the client secret: it is a member of the
 * configuration and never of the answer, because it is sealed on the way in and read only by the
 * token exchange. A screen that reached for it on the read would find nothing, by design.
 */
export type IdentityProvider = components['schemas']['IdentityProvider'];
/**
 * The workspace's AI provider as `GET /ai-provider` answers it: never the key, only whether one is
 * held (`has_api_key`), and `processing_allowed` - the consent `ai-first.md` §2 makes a switch of
 * its own, false until somebody says otherwise.
 */
export type AiProvider = components['schemas']['AiProvider'];
/**
 * An entry read in another language: display only, stored nowhere, with the provenance
 * every AI output carries. Not a record - no id, no status, nothing to accept.
 */
export type AiTranslation = components['schemas']['AiTranslation'];
export type AiTranslateRequest = components['schemas']['AiTranslateRequest'];
export type AiProviderConfiguration = components['schemas']['AiProviderConfiguration'];
export type AiProviderKind = components['schemas']['AiProviderKind'];
export type AiJurisdiction = components['schemas']['AiJurisdiction'];
/**
 * An AI model the installation offers every workspace, as the operator reads it: never the key,
 * only whether one is held (ADR-0072 §1).
 */
export type OfferedAiModel = components['schemas']['OfferedAiModel'];
export type OfferedAiModelConfiguration = components['schemas']['OfferedAiModelConfiguration'];
/**
 * Which AI answers a workspace: its own model, an offered one or none, with what the installation
 * allows and who set it. An offered model is named with its processor and jurisdiction only.
 */
export type AiSource = components['schemas']['AiSource'];
export type AiSourceChoice = components['schemas']['AiSourceChoice'];
export type AiSourceKind = components['schemas']['AiSourceKind'];
export type AiSources = components['schemas']['AiSources'];
/** The workspace's own budget for its own AI model; null is no budget. */
export type OwnAiBudget = components['schemas']['OwnAiBudget'];
export type AiMinJurisdiction = components['schemas']['AiMinJurisdiction'];
export type OfferedAiModelSummary = components['schemas']['OfferedAiModelSummary'];
/**
 * Whether each person may keep their own content out of AI, or AI is part of everybody's work on a
 * basis the workspace names (`data-protection.md` §4.1).
 */
export type AiPersonOptOut = components['schemas']['AiPersonOptOut'];
export type AiOptOutBasis = components['schemas']['AiOptOutBasis'];
export type AiPersonOptOutChoice = components['schemas']['AiPersonOptOutChoice'];
/** A person's own view of keeping their content out of AI. */
export type OwnAiPosition = components['schemas']['OwnAiPosition'];
/** One row of the consent register: who withdrew a purpose, since when. */
export type ConsentRegisterEntry = components['schemas']['ConsentRegisterEntry'];

/**
 * A minted credential as it is listed afterwards. The token itself is not a member of it: it
 * exists in the answer to the call that minted it and nowhere else.
 */
export type AccessToken = components['schemas']['AccessToken'];
export type IdentityProviderConfiguration =
  components['schemas']['IdentityProviderConfiguration'];
/** The LDAP directory a workspace synchronises its people from; never its password (UC-ID-31). */
export type LdapDirectory = components['schemas']['LdapDirectory'];
/** The directory as it is set, whole; the password sealed on the way in. */
export type LdapDirectoryConfiguration = components['schemas']['LdapDirectoryConfiguration'];
/** How a run went, or what a dry run would do. */
export type LdapSyncRun = components['schemas']['LdapSyncRun'];
/** What a run did, by kind of change. */
export type LdapSyncCounts = components['schemas']['LdapSyncCounts'];
/** When an offered provider is withdrawn, and for *Withdraw now* the count confirmed (ADR-0076). */
export type ProviderWithdrawal = components['schemas']['ProviderWithdrawal'];
/** The preset a provider was configured from, which decides the mark its button draws (ADR-0069). */
export type IdentityProviderKind = components['schemas']['IdentityProviderKind'];
/**
 * How freely an arriving subject may claim an account that already exists. The one axis with
 * a security answer: creating an account gives somebody an empty desk, and claiming one gives them
 * somebody else's.
 */
export type IdentityProviderProvisioning =
  components['schemas']['IdentityProviderProvisioning'];
/**
 * What follows from which provider a workspace picked: the scopes its registration has to permit,
 * whether it may sign in people nobody invited, and the instructions for registering with it.
 *
 * `instructions` and `particular` are message codes rendered with `redirect_uri` - there is no
 * display text in this answer, as there is none in any (ADR-0011).
 */
export type IdentityProviderPreset = components['schemas']['IdentityProviderPreset'];

/**
 * How many active people of the workspace no provider switched on there signs in (ADR-0078 §1): the
 * number the password switch says before the password goes off. A number, never a list.
 */
export type AccountsWithoutProvider = components['schemas']['AccountsWithoutProvider'];

/**
 * One step of an entry's history. `code` is a message the client renders, never a sentence — which
 * is what lets one history read in whichever language each client is set to (ADR-0011, §3.5).
 */
export type ActivityEntry = components['schemas']['ActivityEntry'];
export type ActivityPage = components['schemas']['ActivityPage'];

// The paged envelopes, for the reads that answer a page rather than a document. Re-exported for
// the same reason the documents are: a consumer that reached into `@hubtask/api-client` for one of
// these would be a consumer with two packages to keep in step.
export type ContainerPage = components['schemas']['ContainerPage'];
export type WorkItemPage = components['schemas']['WorkItemPage'];
export type ItemSearchPage = components['schemas']['ItemSearchPage'];
export type ItemQueryResult = components['schemas']['ItemQueryResult'];

/**
 * One change record, as `/stream` sends it, as `:pull` returns it and as `:snapshot` writes it.
 *
 * It is the server's decision, already taken, and the engine transcribes it to the replica
 * (`replica.ts`) — a whole object, one field, a set element, a tombstone, a revocation —
 * and hands it to the application's path mapping as a signal to re-read. Nothing in it is merged
 * with anything: merging is the server's (ADR-0021, `offline-sync.md` §4). The stream also carries
 * ordering and audit fields (`seq`, `occurred_at`, `actor_id`) that no client decision depends on.
 */
export type ChangeRecord = components['schemas']['SyncChange'];

/**
 * A media object: what was staged, what was judged, and where the bytes are.
 *
 * `content_type` is a **claim** while `PENDING` and the sniffed judgement once `READY` (T-11), and
 * `upload`/`download` are the two sides of the byte transfer — a presigned bucket URL, or this
 * server's token-protected content route. Both expire, and neither is a bearer's business: the URL
 * is its own credential, which is why `Transport.transfer` sends no token with it.
 */
export type MediaObject = components['schemas']['MediaObject'];
/** One side of the transfer: the URL, the verb, and the moment it stops working. */
export type MediaTransfer = components['schemas']['MediaTransfer'];
export type MediaUploadRequest = components['schemas']['MediaUploadRequest'];
export type MediaPage = components['schemas']['MediaPage'];
/** The workspace's document server, where office files are shown as PDF and edited (UC-MED-06). */
export type DocumentServer = components['schemas']['DocumentServer'];
export type DocumentServerCheck = components['schemas']['DocumentServerCheck'];
export type MediaEditingSession = components['schemas']['MediaEditingSession'];
/** The cover as the entry carries it: a colour token, or an image by its media identifier. */
export type Cover = components['schemas']['Cover'];
export type CoverInput = components['schemas']['CoverInput'];
/** What one entry carries, answered by attaching and detaching — never the entry itself. */
export type ItemAttachments = components['schemas']['ItemAttachments'];

/**
 * One field an installation added to its entries.
 *
 * The `key` is an identifier and never a label — it appears in `custom_fields.<key>` filters — and
 * neither it nor `kind` changes after definition: a key that moved would orphan every value stored
 * under it, and a kind that changed would reinterpret them. `collection_id` is `null` for a
 * workspace-wide definition and absent for nothing, because absent would say this server does not
 * know about scopes.
 */
export type CustomFieldDefinition = components['schemas']['CustomFieldDefinition'];
export type CustomFieldDefinitionCreate = components['schemas']['CustomFieldDefinitionCreate'];
export type CustomFieldDefinitionUpdate = components['schemas']['CustomFieldDefinitionUpdate'];
export type CustomFieldKind = components['schemas']['CustomFieldKind'];
/** One value for one key. `value` is required and may be null, which clears the key. */
export type CustomFieldValue = components['schemas']['CustomFieldValue'];

/**
 * One operation of a bulk: the same operation the route of the same name performs, on one entry.
 *
 * What a bulk may do is what a caller may do one entry at a time and never more — each operation
 * carries its own permission check, its own event and its own history entry, which is why one
 * bulk of five hundred is five hundred records rather than one.
 */
export type BulkOperation = components['schemas']['BulkOperation'];
/**
 * What one operation did. `status` is the status it would have answered on its own — and `409`
 * for an operation of an atomic bulk that never ran because another one failed.
 */
export type BulkResult = components['schemas']['BulkResult'];
/** What a duplicate produced: the copy, what it could not carry over, and how big it was. */
export type DuplicateResult = components['schemas']['DuplicateResult'];

/**
 * One reminder on an entry.
 *
 * `offset_spec` has two forms and no third: `REL:<duration>` counted from the due date, and
 * `ABS:<instant>`, a fixed moment. `fire_at` is the server's own answer — the due date plus the
 * offset, recomputed whenever the date moves, and **null** for a relative reminder whose entry has
 * lost its date, because the date may come back and nobody asked for the reminder to go.
 */
export type Reminder = components['schemas']['Reminder'];
export type ReminderInput = components['schemas']['ReminderInput'];
export type ReminderUpdate = components['schemas']['ReminderUpdate'];
/**
 * `PENDING`, `SENT`, `CANCELLED` — and a fourth the schema does not name.
 *
 * `LAPSED` is a real state (`core/domain/model/work/Reminder.go`, `offline-sync.md` §8): a reminder
 * whose moment passed while the data sat in an archive. The contract's enum omits it, so this type
 * is narrower than what a restored workspace can answer, and a client must read the field as the
 * string it is rather than as this union.
 */
export type ReminderState = components['schemas']['ReminderState'];
export type ReminderChannel = components['schemas']['ReminderChannel'];

/** A series on an entry. The DTSTART is the entry's own due date, never part of the rule. */
export type Recurrence = components['schemas']['Recurrence'];
export type RecurrenceInput = components['schemas']['RecurrenceInput'];
export type RecurrenceMode = components['schemas']['RecurrenceMode'];

/**
 * A shape the workspace stamps out.
 *
 * The tree is nested rather than flat — "each node carries its own children, so the document is the
 * shape the template stamps out rather than a flat list with parent pointers" — and it travels
 * whole on an update, because half a shape is a different shape.
 */
export type Template = components['schemas']['Template'];
/** One node of that tree. Its due date is an offset from the anchor, never an absolute date. */
export type TemplateNode = components['schemas']['TemplateNode'];
export type TemplateInput = components['schemas']['TemplateInput'];
export type TemplateUpdate = components['schemas']['TemplateUpdate'];
export type TemplatePage = components['schemas']['TemplatePage'];
export type TemplateScope = components['schemas']['TemplateScope'];
export type TemplateInstantiation = components['schemas']['TemplateInstantiation'];
/** What one stamping produced: the root, how many entries, and what the destination could not carry. */
export type TemplateInstance = components['schemas']['TemplateInstance'];

/**
 * A saved query with the layout it is drawn in.
 *
 * The server "interprets neither the layout nor the visible fields — both are the client's
 * vocabulary, echoed back exactly as stored". So a view is the one place where this client's own
 * words travel through the API and come back unchanged, and applying one means applying both
 * halves: the query the server validates, and the layout only a client knows what to do with.
 */
export type SavedView = components['schemas']['SavedView'];
export type SavedViewCreate = components['schemas']['SavedViewCreate'];
export type SavedViewUpdate = components['schemas']['SavedViewUpdate'];
/** What `POST /views/{id}:export` renders as JSON. The other two formats are text. */
export type ViewExportDocument = components['schemas']['ViewExportDocument'];
export type SavedViewShare = components['schemas']['SavedViewShare'];
export type ViewExport = components['schemas']['ViewExport'];
/** A query's result as a file without a saved view: `POST /items:export`. */
export type ItemExport = components['schemas']['ItemExport'];

/** One subscription: a token its owner holds, over one view, revocable. */
export type CalendarFeed = components['schemas']['CalendarFeed'];
export type CalendarFeedCreate = components['schemas']['CalendarFeedCreate'];
/** The only answer that ever carries the token. It exists here and nowhere else afterwards. */
export type CalendarFeedSecret = components['schemas']['CalendarFeedSecret'];

/** Locale, time zone and the first day of the week. An empty value clears one. */
export type AccountPreferences = components['schemas']['AccountPreferences'];
/** What a person may change about their own account: the display name. */
export type OwnAccountUpdate = components['schemas']['OwnAccountUpdate'];
/**
 * One row per category and channel, with the effective value.
 *
 * `is_default` is the field that matters: a pair nobody has written is answered with the
 * installation's default and marked, because "not stored" and "off" are different facts and a form
 * that showed a default as a choice somebody made would be lying about who made it.
 */
export type NotificationPreference = components['schemas']['NotificationPreference'];
export type NotificationPreferenceList = components['schemas']['NotificationPreferenceList'];
export type NotificationPreferenceUpdate = components['schemas']['NotificationPreferenceUpdate'];

/** An import from another system: the kinds the contract names, the request, and the run with its report. */
export type ImportKind = components['schemas']['ImportKind'];
export type ImportRequest = components['schemas']['ImportRequest'];
export type ImportRun = components['schemas']['ImportRun'];

/**
 * The level above the workspaces, as its dashboard reads it (ADR-0070 §5).
 *
 * Counts, states and limits — never rows. The tenant boundary is a database policy rather than a
 * role, and none of these answers goes around it: the overview is five integers, the journal holds
 * identifiers, slugs, counts and moments, and the workspace listing is the control plane's own view
 * of the `tenant` row rather than of anything inside it.
 */
export type InstanceOverview = components['schemas']['InstanceOverview'];
/** A workspace at 90% or more of a counted quota, with the quotas that put it there. */
export type WorkspaceNearQuota = components['schemas']['WorkspaceNearQuota'];
/** What the first start's setup card sends (UC-INS-01). */
export type InstallationSetUp = components['schemas']['InstallationSetUp'];
export type InstanceJournalEntry = components['schemas']['InstanceJournalEntry'];
export type InstanceJournalPage = components['schemas']['InstanceJournalPage'];
/**
 * The installation's subscriptions for a purchase platform (UC-INS-14): an address its events are
 * pushed to, with the dead letters waiting. The secret is answered once, at creation and rotation.
 */
export type PlatformSubscription = components['schemas']['PlatformSubscription'];
export type PlatformSubscriptionSecret = components['schemas']['PlatformSubscriptionSecret'];
export type PlatformDelivery = components['schemas']['PlatformDelivery'];
/** A job of the installation that ran out of attempts, as its operator runs it again (UC-INS-12). */
export type DeadLetter = components['schemas']['DeadLetter'];
/** One page of the installation's use per workspace and day (`GET /admin/usage`). */
export type UsagePage = components['schemas']['UsagePage'];
export type WorkspaceUsage = components['schemas']['WorkspaceUsage'];
/** The control plane's view of a workspace: its standing and its lifecycle, never its contents. */
export type AdminTenant = components['schemas']['AdminTenant'];
/** The installation's own switches, each with where its lock came from. */
export type InstanceSettings = components['schemas']['InstanceSettings'];
export type InstanceSettingsPlan = components['schemas']['InstanceSettingsPlan'];
export type InstanceSetting = components['schemas']['InstanceSetting'];
/** Who operates this installation. An empty register is the private installation (ADR-0070 §1). */
export type Operator = components['schemas']['Operator'];
/** How long this session carries the control plane's scope. It does not slide. */
export type SessionElevation = components['schemas']['SessionElevation'];
/** What provisioning a workspace asks for, and the owner's way in that it answers once. */
export type TenantProvision = components['schemas']['TenantProvision'];
export type ProvisionedTenant = components['schemas']['ProvisionedTenant'];
/** A workspace's limits, each absent where the installation's default applies. */
export type TenantQuotas = components['schemas']['TenantQuotas'];
/**
 * A plan: a provider's group of workspaces with its own values, locks and the features it leaves
 * out (multi-tenancy.md §4.2), and what writing one or moving a workspace onto one takes and answers.
 */
export type Plan = components['schemas']['Plan'];
export type PlanCreate = components['schemas']['PlanCreate'];
export type PlanChange = components['schemas']['PlanChange'];
export type PlanFeature = components['schemas']['PlanFeature'];
export type TenantPlanMove = components['schemas']['TenantPlanMove'];
export type TenantPlanMoved = components['schemas']['TenantPlanMoved'];
export type TenantAddressChange = components['schemas']['TenantAddressChange'];
export type TenantAddressChanged = components['schemas']['TenantAddressChanged'];
export type AddressChangeNotice = components['schemas']['AddressChangeNotice'];
export type DeviceListEntry = components['schemas']['DeviceListEntry'];
export type DeviceListChecked = components['schemas']['DeviceListChecked'];
export type DeviceListEntryState = components['schemas']['DeviceListEntryState'];
export type WorkspaceAddress = components['schemas']['WorkspaceAddress'];
export type WorkspaceAddressChanged = components['schemas']['WorkspaceAddressChanged'];
/** A workspace's own domain as its owner sees it, its two records, and the operator's row of it (UC-INS-15). */
export type OwnDomain = components['schemas']['OwnDomain'];
export type OwnDomainRecord = components['schemas']['OwnDomainRecord'];
export type AdminOwnDomain = components['schemas']['AdminOwnDomain'];
/** The owner's move of the main address to the own domain or back (UC-INS-15 checks 6 and 8). */
export type MainAddressSwitch = components['schemas']['MainAddressSwitch'];
/**
 * A preset the installation offers every workspace (UC-INS-18): its settings, whether it is the
 * default a new hub starts from, and - on the default - the settings it locks; and what writing one takes.
 */
export type InstallationPreset = components['schemas']['InstallationPreset'];
export type InstallationPresetCreate = components['schemas']['InstallationPresetCreate'];
export type InstallationPresetUpdate = components['schemas']['InstallationPresetUpdate'];
export type LimitExceeded = components['schemas']['LimitExceeded'];
/**
 * An operator's opening of the password for one workspace (ADR-0078 §3): until when, who asked and
 * why - and what opening one asks for.
 */
export type PasswordOpening = components['schemas']['PasswordOpening'];
export type PasswordOpeningRequest = components['schemas']['PasswordOpeningRequest'];
/** The same opening as the workspace reads it: who asked and why only for a configuration reader. */
export type WorkspacePasswordOpening = components['schemas']['WorkspacePasswordOpening'];
/**
 * The master keyring's census. Read at the instance layer and never turned there: a rotation is an
 * operator at a terminal with the new key in their hand (ADR-0045, the concept's §5.7).
 */
export type EncryptionStatus = components['schemas']['EncryptionStatus'];

/**
 * A right somebody exercised, as a case with a statutory deadline (data-protection.md §4), and what
 * recording, moving and extending one sends.
 */
export type DataSubjectRequest = components['schemas']['DataSubjectRequest'];
export type DataSubjectRequestKind = components['schemas']['DataSubjectRequestKind'];
export type DataSubjectRequestStatus = components['schemas']['DataSubjectRequestStatus'];
export type DataSubjectRequestCreate = components['schemas']['DataSubjectRequestCreate'];
export type DataSubjectRequestUpdate = components['schemas']['DataSubjectRequestUpdate'];
export type DataSubjectRequestExtension = components['schemas']['DataSubjectRequestExtension'];
export type DataSubjectRequestExtensionReason = components['schemas']['DataSubjectRequestExtensionReason'];
/** What an erasure does to other people's content. */
export type ErasureMode = components['schemas']['ErasureMode'];

/** A hub's or a collection's plan as the scheduler places it, and what is written to it (M2). */
export type PlanSchedule = components['schemas']['PlanSchedule'];
export type PlanScheduleEntry = components['schemas']['PlanScheduleEntry'];
export type PlanDependency = components['schemas']['PlanDependency'];
export type PlanConflict = components['schemas']['PlanConflict'];
export type PlanMoves = components['schemas']['PlanMoves'];
export type EntryScheduling = components['schemas']['EntryScheduling'];
export type PlanBaseline = components['schemas']['PlanBaseline'];
export type PlanBaselineList = components['schemas']['PlanBaselineList'];
export type PlanTolerance = components['schemas']['PlanTolerance'];
export type PortfolioRoadmap = components['schemas']['PortfolioRoadmap'];
export type PortfolioPublicLinkState = components['schemas']['PortfolioPublicLinkState'];
export type PortfolioPublicLinkMinted = components['schemas']['PortfolioPublicLinkMinted'];
export type WorkspaceTolerance = components['schemas']['WorkspaceTolerance'];
export type PlanImport = components['schemas']['PlanImport'];
export type BaselineVariance = components['schemas']['BaselineVariance'];
export type BaselineComparison = components['schemas']['BaselineComparison'];

/** A collection's sprints, their entries and burndown, the backlog, the velocity and an estimate (M2). */
export type Sprint = components['schemas']['Sprint'];
export type SprintList = components['schemas']['SprintList'];
export type MySprintList = components['schemas']['MySprintList'];
export type SprintDetail = components['schemas']['SprintDetail'];
export type SprintEntry = components['schemas']['SprintEntry'];
export type SprintClosure = components['schemas']['SprintClosure'];
export type SprintBacklog = components['schemas']['SprintBacklog'];
export type Release = components['schemas']['Release'];
export type ReleaseList = components['schemas']['ReleaseList'];
export type ReleaseDetail = components['schemas']['ReleaseDetail'];
export type BurndownPoint = components['schemas']['BurndownPoint'];
export type Velocity = components['schemas']['Velocity'];
export type Estimate = components['schemas']['Estimate'];
export type EntryEstimate = components['schemas']['EntryEstimate'];

/** Time records, the timer, weeks, kinds of work, the policy, reports and actuals (M7). */
export type TimeRecord = components['schemas']['TimeRecord'];
export type PlacedTimeRecord = components['schemas']['PlacedTimeRecord'];
export type TimeRecordList = components['schemas']['TimeRecordList'];
export type TimeReport = components['schemas']['TimeReport'];
export type TimeExport = components['schemas']['TimeExport'];
export type TimeTimer = components['schemas']['TimeTimer'];
export type Timesheet = components['schemas']['Timesheet'];
export type TimesheetList = components['schemas']['TimesheetList'];
export type TimesheetWeek = components['schemas']['TimesheetWeek'];
export type WorkType = components['schemas']['WorkType'];
export type WorkTypeList = components['schemas']['WorkTypeList'];
export type TimePolicy = components['schemas']['TimePolicy'];
export type EstimatesVsActuals = components['schemas']['EstimatesVsActuals'];
/** Capacity, absences, the workload, cost rates, a plan's billing rates and its budget with its burn (M7). */
export type Capacity = components['schemas']['Capacity'];
export type CapacityList = components['schemas']['CapacityList'];
export type Absence = components['schemas']['Absence'];
export type AbsenceList = components['schemas']['AbsenceList'];
export type Workload = components['schemas']['Workload'];
export type CostRate = components['schemas']['CostRate'];
export type CostRateList = components['schemas']['CostRateList'];
export type BillingRate = components['schemas']['BillingRate'];
export type BillingRateList = components['schemas']['BillingRateList'];
export type BudgetBurn = components['schemas']['BudgetBurn'];

/** Goal periods, goals with key results and check-ins, portfolios and dashboards (M8). */
export type GoalPeriod = components['schemas']['GoalPeriod'];
export type GoalPeriodList = components['schemas']['GoalPeriodList'];
export type KeyResult = components['schemas']['KeyResult'];
export type KeyResultWrite = components['schemas']['KeyResultWrite'];
export type Goal = components['schemas']['Goal'];
export type GoalWrite = components['schemas']['GoalWrite'];
export type GoalCreate = components['schemas']['GoalCreate'];
export type GoalList = components['schemas']['GoalList'];
export type GoalCheckIn = components['schemas']['GoalCheckIn'];
export type GoalCheckInList = components['schemas']['GoalCheckInList'];
export type Portfolio = components['schemas']['Portfolio'];
export type PortfolioWrite = components['schemas']['PortfolioWrite'];
export type PortfolioList = components['schemas']['PortfolioList'];
export type PortfolioUpdate = components['schemas']['PortfolioUpdate'];
export type PortfolioUpdateList = components['schemas']['PortfolioUpdateList'];
export type Dashboard = components['schemas']['Dashboard'];
export type DashboardWidget = components['schemas']['DashboardWidget'];
export type DashboardWidgetWrite = components['schemas']['DashboardWidgetWrite'];
export type DashboardWrite = components['schemas']['DashboardWrite'];
export type DashboardCreate = components['schemas']['DashboardCreate'];
export type DashboardList = components['schemas']['DashboardList'];
export type DashboardFigures = components['schemas']['DashboardFigures'];
export type DashboardDigest = components['schemas']['DashboardDigest'];
export type DashboardDigestWrite = components['schemas']['DashboardDigestWrite'];
export type ItemAggregateQuery = components['schemas']['ItemAggregateQuery'];
export type ItemAggregateResult = components['schemas']['ItemAggregateResult'];

/** Governed agents (M9): the registry, the models they call, held acts, the ledger, metering, jobs and evaluation. */
export type Agent = components['schemas']['Agent'];
export type AgentList = components['schemas']['AgentList'];
export type AgentWrite = components['schemas']['AgentWrite'];
export type AgentHalt = components['schemas']['AgentHalt'];
/** Whether MCP takes registered agents only (`agents.registered_only`, UC-AGT-02). */
export type WorkspaceAgentPolicy = components['schemas']['WorkspaceAgentPolicy'];
export type AgentModel = components['schemas']['AgentModel'];
export type AgentModelList = components['schemas']['AgentModelList'];
export type AgentModelCreate = components['schemas']['AgentModelCreate'];
export type AgentModelChange = components['schemas']['AgentModelChange'];
export type AgentMeteringList = components['schemas']['AgentMeteringList'];
export type AgentActionList = components['schemas']['AgentActionList'];
export type AgentJob = components['schemas']['AgentJob'];
export type AgentJobList = components['schemas']['AgentJobList'];
export type AgentCase = components['schemas']['AgentCase'];
export type AgentCaseList = components['schemas']['AgentCaseList'];
export type AgentCaseCreate = components['schemas']['AgentCaseCreate'];
export type AgentRun = components['schemas']['AgentRun'];
export type AgentRunList = components['schemas']['AgentRunList'];
export type AgentRequest = components['schemas']['AgentRequest'];
export type AgentRequestList = components['schemas']['AgentRequestList'];
export type ValueProvenance = components['schemas']['ValueProvenance'];
export type ValueProvenanceList = components['schemas']['ValueProvenanceList'];
export type CodeHook = components['schemas']['CodeHook'];
export type CodeHookList = components['schemas']['CodeHookList'];
export type CodeHookMinted = components['schemas']['CodeHookMinted'];
export type CodeLink = components['schemas']['CodeLink'];
export type CodeLinkList = components['schemas']['CodeLinkList'];
export type FileLink = components['schemas']['FileLink'];
export type CalendarPush = components['schemas']['CalendarPush'];
export type CalendarPushList = components['schemas']['CalendarPushList'];
export type CalendarPushAuthorization = components['schemas']['CalendarPushAuthorization'];
export type FileStoreConnection = components['schemas']['FileStoreConnection'];
export type FileStoreConnectionList = components['schemas']['FileStoreConnectionList'];
export type ConnectorLocate = components['schemas']['ConnectorLocate'];
export type ConnectorLocated = components['schemas']['ConnectorLocated'];
export type FileStoreConnectionStart = components['schemas']['FileStoreConnectionStart'];
export type FileStoreItem = components['schemas']['FileStoreItem'];
export type FileStoreFolder = components['schemas']['FileStoreFolder'];
export type FileStoreShare = components['schemas']['FileStoreShare'];
export type ChatBot = components['schemas']['ChatBot'];
export type ChatBotList = components['schemas']['ChatBotList'];
export type ChatLinkCode = components['schemas']['ChatLinkCode'];
export type FileLinkList = components['schemas']['FileLinkList'];
