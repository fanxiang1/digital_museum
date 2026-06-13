# Feature Specification: Personal Profile Showcase Site

**Feature Branch**: `[001-personal-profile-showcase]`

**Created**: 2026-06-13

**Status**: Draft

**Input**: User description: "做一个初版的个人信息网站，有个tab是个人风采，可以上传照片、视频、文字等物料，页面要求美观，交互性好"

## Clarifications

### Session 2026-06-13

- Q: 个人风采物料的发布模式是什么？ → A: 先保存为草稿，需手动发布后公开。
- Q: 谁可以管理个人风采内容？ → A: 仅站点主人可上传/编辑/发布/删除，访客只读。
- Q: 上传限制策略是什么？ → A: 设定固定上传上限，超限拒绝。
- Q: 上传上限的具体数值是什么？ → A: 照片 <= 20MB；视频 < 5分钟。

## User Scenarios & Testing *(mandatory)*

<!--
  IMPORTANT: User stories should be PRIORITIZED as user journeys ordered by importance.
  Each user story/journey must be INDEPENDENTLY TESTABLE - meaning if you implement just ONE of them,
  you should still have a viable MVP (Minimum Viable Product) that delivers value.

  Assign priorities (P1, P2, P3, etc.) to each story, where P1 is the most critical.
  Think of each story as a standalone slice of functionality that can be:
  - Developed independently
  - Tested independently
  - Deployed independently
  - Demonstrated to users independently
-->

### User Story 1 - Build Personal Showcase Content (Priority: P1)

As a site owner, I can open a "Personal Style" tab and upload photos, videos, and text materials, so I can quickly publish a complete and expressive personal profile page.

**Why this priority**: This is the core value of the first release. Without mixed media upload and display, the site cannot represent personal style or meet the launch goal.

**Independent Test**: Can be fully tested by uploading at least one photo, one video, and one text entry as drafts, publishing them, and confirming they appear in the public view with correct ordering and metadata.

**Acceptance Scenarios**:

1. **Given** the site owner is on the "Personal Style" tab, **When** they upload a supported photo file and save as draft, **Then** the photo appears in management view with title and upload time but is not yet visible publicly.
2. **Given** the site owner is on the "Personal Style" tab, **When** they upload a supported video file and save as draft, **Then** the video appears in management view with preview but is not yet visible publicly.
3. **Given** the site owner is editing the "Personal Style" tab, **When** they create and save a text entry as draft, **Then** the entry is stored for later publishing.
4. **Given** draft materials exist, **When** the site owner explicitly publishes them, **Then** only published materials appear in the public page.

---

### User Story 2 - Curate and Maintain Materials (Priority: P2)

As the only content manager (site owner), I can edit, reorder, publish, and remove uploaded materials, so I can keep the "Personal Style" tab polished and up to date.

**Why this priority**: Launching content is critical, but maintaining quality over time determines whether the page stays useful and attractive.

**Independent Test**: Can be fully tested by editing one text item, changing display order of two items, deleting one media item, and confirming all changes are reflected correctly.

**Acceptance Scenarios**:

1. **Given** multiple materials exist, **When** the site owner drags or moves an item to a new position and saves, **Then** the public display order matches the saved order.
2. **Given** a material item exists, **When** the site owner edits its title or description, **Then** the updated content is shown immediately after save.
3. **Given** a material item exists, **When** the site owner deletes it and confirms the action, **Then** the item is removed from both management and public view.
4. **Given** a draft material item exists, **When** the site owner changes it to published, **Then** it becomes visible in the public page without exposing other drafts.
5. **Given** a visitor views the site, **When** they open the "Personal Style" tab, **Then** they can browse content but cannot access any content-management actions.

---

### User Story 3 - Enjoy an Attractive and Interactive Experience (Priority: P3)

As a visitor, I can browse the personal site with smooth interactions and visually pleasing layouts, so I can understand the person's profile and style without confusion.

**Why this priority**: Aesthetic quality and interaction quality are key requested outcomes, but depend on content availability first.

**Independent Test**: Can be fully tested by navigating all primary tabs and interactions as a visitor, including media preview and content exploration, and confirming no blocking UX issues occur.

**Acceptance Scenarios**:

1. **Given** a visitor enters the site home page, **When** they switch between tabs, **Then** tab transitions are clear, responsive, and keep context.
2. **Given** a visitor is viewing personal materials, **When** they open a photo or video preview, **Then** the interaction is smooth and can be closed easily to return to browsing.
3. **Given** a visitor uses a narrow mobile viewport, **When** they browse the same content, **Then** layout remains readable and core interactions remain accessible.

---

### Edge Cases

- Upload attempt includes unsupported file type.
- Upload attempt exceeds allowed file size limit.
- Upload attempt exceeds allowed video duration limit.
- Network interruption occurs during media upload.
- Site owner tries to save an empty text material entry.
- Visitor opens a material that was removed after page load.
- Multiple materials share similar titles and need clear identification.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: The site MUST provide a dedicated "Personal Style" tab visible from primary navigation.
- **FR-015**: The system MUST enforce that only the site owner can access content management actions (upload, edit, reorder, publish, delete) for "Personal Style" materials.
- **FR-002**: The site owner MUST be able to upload photos, videos, and text materials within the "Personal Style" tab.
- **FR-003**: The system MUST validate material inputs before save and provide clear, actionable error feedback for invalid uploads or missing required fields.
- **FR-004**: The site owner MUST be able to edit titles, descriptions, and textual content for existing materials.
- **FR-005**: The site owner MUST be able to reorder materials and persist the chosen display order.
- **FR-006**: The site owner MUST be able to remove previously uploaded materials with a confirmation step to prevent accidental deletion.
- **FR-007**: The system MUST support a draft state for materials and require an explicit publish action before public visibility.
- **FR-008**: The public page MUST display only published materials in the configured order and render each type with an appropriate viewing experience.
- **FR-009**: The browsing experience MUST maintain visual consistency across core sections, including typography hierarchy, spacing rhythm, and aligned visual blocks.
- **FR-010**: The interface MUST provide interactive feedback for key actions (tab switch, upload status, save success/failure, media preview open/close).
- **FR-011**: The site MUST support usable browsing on desktop and mobile viewport sizes for all core profile and showcase flows.
- **FR-012**: The system MUST preserve uploaded material records and metadata (type, title, description, created/updated time, display order) for ongoing management.
- **FR-013**: The system MUST provide a fallback display state when media cannot be loaded, without blocking the rest of the page content.
- **FR-014**: The system MUST allow the site owner to switch materials between draft and published states.
- **FR-016**: The system MUST enforce fixed upload limits and reject uploads exceeding limits with clear reasons: photo files must be `<= 20MB`; video duration must be `< 5 minutes`.

### Key Entities *(include if feature involves data)*

- **Profile Site**: Represents the personal website container, including owner identity, global navigation items, and section-level presentation settings.
- **Showcase Material**: Represents one item in the "Personal Style" tab; key attributes include material type (photo/video/text), title, description, content source, display order, status, and timestamps.
- **Media Asset**: Represents uploaded binary resources associated with a showcase material; key attributes include file name, media category, size, upload state, and preview reference.
- **Text Entry**: Represents rich text-based material authored by the site owner; key attributes include body content, optional highlight excerpt, and formatting metadata.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: In usability checks, the site owner can publish at least 3 mixed materials (photo, video, text) in under 8 minutes from an empty state.
- **SC-002**: At least 95% of valid material uploads complete successfully on first attempt under normal network conditions.
- **SC-003**: At least 90% of test visitors can locate and open the "Personal Style" tab within 10 seconds of entering the site.
- **SC-004**: At least 85% of test visitors rate the page visual appeal and interaction smoothness as "good" or higher in post-test feedback.
- **SC-005**: Across a defined mobile and desktop test set, 100% of primary flows (browse tab, open media, read text, return to list) complete without blocking defects.

## Assumptions

- The initial release has a single site owner maintaining content; multi-owner collaboration is out of scope.
- Site owner authentication and authorization mechanisms are handled by existing project conventions and are not redesigned in this feature.
- The first version focuses on core content publishing and presentation, not advanced analytics or recommendation features.
- Uploaded materials are expected to be original or authorized by the site owner; rights verification workflow is out of scope for v1.
- The feature should reuse existing site information architecture and add "Personal Style" as one primary tab rather than redesigning all navigation.

## Constitution Alignment *(mandatory)*

- **Backend Impact**: Requires support for material metadata persistence and media upload lifecycle handling; all backend work must remain compatible with Go 1.23.
- **Frontend Impact**: Requires new profile site views and interactions for tab browsing, media management, and preview states; all frontend work must use React 18+ and TypeScript.
- **Quality Gates**: Must pass backend tests for material lifecycle behaviors, frontend linting/type checks, and UI interaction tests covering upload/manage/browse primary flows.
- **Branch Strategy**: Feature must be implemented on a dedicated branch; direct commits to `main`/`master` are prohibited.
