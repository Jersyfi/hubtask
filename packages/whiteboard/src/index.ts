// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Jérôme Bastian Winkel

/**
 * A whiteboard's scene (M4): its objects in the live document, the projection a board saves, the
 * geometry the canvas draws and hits by, and the board as a picture. The application hands in the
 * live document's connection and the colours; this package knows no address and no screen.
 */

export { Doc } from 'yjs';
export {
  Board, BoardHistory, DEFAULT_SIZE, KNOWN_KINDS, MAX_ELEMENTS, MAX_SIZE, MEMBER_DEFAULTS, ROUTES, SCENE_VERSION, SHAPES, elementId, isDefaultMember, isKnownKind, isSeed, lineLook, wire,
} from './scene.ts';
export type { Element, ElementKind, Head, HistoryStep, Pen, Route, Shape, StrokeStyle, StrokeWidth } from './scene.ts';
export { normalised, normaliseMembers } from './normal.ts';
export type { Members } from './normal.ts';
export { OUTLINES, OUTLINE_GROUPS, edgeOf, innerBox, outlineName, outlinePath, polygonOf, shapeOf, shapePath } from './shapes.ts';
export { SIDES, anchorOf, autoSides, facingSides, isSide, nearestSide } from './sides.ts';
export type { Side } from './sides.ts';
export { HEADS, HEAD_SHAPES, HEAD_VIEW, labelBox, endsOf, freedEnds, headId, placeOfEnds, pointAlong, routeOf } from './route.ts';
export type { End, Path } from './route.ts';
export { FAILURES_BEFORE_SILENCE, LEAVE_SAVE_MS, LONGEST_WAIT_MS, PAUSE_MS, SAVES_FIELD, WRITES, WRITES_FIELD, isSaver, newerSaver, owesSave, pauseFor, seedLeft, waitFor } from './saver.ts';
export { SceneIndex, drawingOrder, nestedFrameZ } from './sceneindex.ts';
export type { Order, Ranked } from './sceneindex.ts';
export { TURNING, TURN_STEP, cornersOf, normalTurn, toLocal, toWorld, turnOf, turnTransform, turned, worldBox } from './rotation.ts';
export { ALIGNS, alignBoxes, distribute, equalGaps, tidyGrid } from './arrange.ts';
export type { Align, Gap, GapSnap, Item, Moves } from './arrange.ts';
export { GridIndex } from './spatial.ts';
export { dashOf } from './lines.ts';
export { captureEnd, captureMove, captureStart, straightTo, type Capture } from './capture.ts';
export { MAX_STROKE_POINTS, PEN_WIDTH, penWidth, simplify, strokeWidthOf, strokePath, strokePoints, strokesOf, touches, type PenOptions } from './draw.ts';
export { align, fromMinimap, minimap } from './guides.ts';
export type { Alignment, Guide, Minimap } from './guides.ts';
export { CLIPBOARD_FORMAT, copy, paste, readCopied, withGroups } from './clipboard.ts';
export type { Copied } from './clipboard.ts';
export { TEMPLATES, TEMPLATE_WORDS, template } from './templates.ts';
export type { TemplateInput, TemplateName } from './templates.ts';
export { Facilitation, MAX_TIMER, MAX_VOTES_PER_PERSON } from './facilitation.ts';
export { BACKGROUND_COLORS, BACKGROUNDS, backgroundColorIn, backgroundIn, drawnBackground, drawnBackgroundColor, isBackground, isBackgroundColor, observeBackground, patternStep, setBackground, setBackgroundColor } from './background.ts';
export type { Background, BackgroundColor } from './background.ts';
export type { Private, Timer, Voting } from './facilitation.ts';
export { pdfOfPages } from './pdf.ts';
export type { PdfPage } from './pdf.ts';
export { ZIP_LIMIT, ZipTooLargeError, crc32, zipStore } from './zip.ts';
export { carriedBoard, packageEntries } from './boardfile.ts';
export type { NativeDocument, NativeFile, PackedFile } from './boardfile.ts';
export type { ZipEntry } from './zip.ts';
export { notesCsv, notesOf } from './csv.ts';
export type { NoteRow } from './csv.ts';
export {
  CONNECTOR_REACH, CONNECTOR_REACH_COARSE, MAX_ZOOM, MIN_ZOOM, bounds, box, center, connectorPath, connectorPoints, corners, culled, pointsBox, ends, FIT_MARGIN, fit, hit, inside, labelPoint, localBox, outline, snap, toBoard,
  visibleBox, withinFrame, zoomAt,
} from './geometry.ts';
export type { Box, Point, Viewport } from './geometry.ts';
export { FRAME_FILL_OPACITY, PICTURE_MARGIN, linkHost, lines, toSvg } from './svg.ts';
export {
  BOX_ONLY_PX, CHIP_INSET, CHIP_ROUND, DEFAULT_TEXT_SIZE, LEAST_BOX, FAR_OUT_PX, LINE_HEIGHT, LIST_INDENT, MAKER_LINE, MAX_TEXT_SIZE, MIN_TEXT_SIZE, NOTE_PADDING, SIZED_KINDS, SIZE_NAMES, TEXT_ALIGNS, TEXT_PADDING, TEXT_SIZES,
  LABEL_LINES, MAX_TEXT_RUNES, detailOf, docOfText, grownHeight, layoutOf, layoutText, nearestStep, plainOf, runeCount, runsOf, scaledSize, storedText, shapeInner, stepped, textAlignOf, textOfDoc, textSizeOf, wholeSize, wordsBox, wordsTop,
} from './text.ts';
export type { Chip, ChipName, FontKey, Measurer, Paragraph, PlacedRun, Run, TextAlign, TextBox, TextLayout, TextLine, WordsBox } from './text.ts';
export type { CardWords, Colours, PictureOptions } from './svg.ts';
export { LEVEL_GAP, SIBLING_GAP, tidyTree, treeSides } from './tree.ts';
export type { TreeDirection } from './tree.ts';
export {
  CELL_PADDING, DRAG_MIN_WIDTH, MAX_COLS, MAX_COL_WIDTH, MAX_ROWS, MIN_COL_WIDTH, NEW_COLS, NEW_COL_WIDTH, NEW_ROWS, WIDTH_STEP, cellAt, cellLayout, filled, gridOf, gridOfRows, hasHead,
  headPath, htmlTableOf, insertCol, insertRow, isPastReading, isTsv, leastRowHeight, READ_COLS, READ_ROWS, newTable, nextCell, tableInBox, rangeOf, readTsv, removeCol, removeRow, stepCell, tableLayout, tableShape, TABLE_ROUND, tsvOf, valuesAs, valuesCount, valuesFit,
  widthsOf, withWidth, wordsOfValue, columnWidth, tableText,
} from './table.ts';
export type { Cell, Reshaped, SpannedCell, TableLayout, ValuesAs } from './table.ts';
