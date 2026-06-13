# Data Model: Personal Style UI Refresh

## Entity: PersonalStylePageViewModel

Top-level page state consumed by the personal style page renderer.

### Fields
- `siteId` (string, required)
- `viewerRole` (enum: `visitor` | `owner`, required)
- `activeTabId` (string, required; current value: `personal-style`)
- `navigationVariant` (enum: `desktop-left-rail` | `small-screen-collapsed`, required)
- `contentState` (enum: `ready` | `empty` | `error`, required)
- `showOwnerCta` (boolean, required)

### Validation Rules
- `showOwnerCta=true` only when `viewerRole=owner` and `contentState=empty`.
- `activeTabId` must match one defined `NavigationTab`.
- `navigationVariant` selection must depend on viewport class, not on business role.

## Entity: NavigationTab

Defines one tab entry rendered in desktop and small-screen navigation.

### Fields
- `id` (string, required, unique; e.g. `personal-style`)
- `label` (string, required)
- `order` (integer, required)
- `enabled` (boolean, required)
- `isActive` (boolean, derived)

### Validation Rules
- Only one tab may have `isActive=true` at a time.
- `order` must be deterministic and stable for predictable navigation rendering.
- Disabled tabs are not interactive but can remain in configuration for staged rollout.

## Entity: PersonalStyleContentState

Represents content-area state semantics for rendering behavior.

### Fields
- `kind` (enum: `ready` | `empty` | `error`, required)
- `message` (string, optional; required for `empty` and `error`)
- `items` (array of `PublishedMaterialSummary`, optional; required for `ready`)
- `ownerAction` (enum: `go-create-personal-style` | `none`, required)

### Validation Rules
- `kind=empty` must produce a non-empty explanatory message.
- `ownerAction=go-create-personal-style` is valid only when `viewerRole=owner`.
- `items` must be omitted or empty when `kind` is not `ready`.

## Entity: PublishedMaterialSummary

Minimal published material shape used by the refreshed page.

### Fields
- `id` (string, required)
- `materialType` (enum: `photo` | `video` | `text`, required)
- `title` (string, required)
- `description` (string, optional)
- `displayOrder` (integer, required)

### Validation Rules
- Items must preserve deterministic ordering by `displayOrder`.
- Rendering must not expose owner-only draft data in this public summary model.

## Relationships

- `PersonalStylePageViewModel (1) -> (N) NavigationTab`
- `PersonalStylePageViewModel (1) -> (1) PersonalStyleContentState`
- `PersonalStyleContentState (ready) -> (N) PublishedMaterialSummary`

## State Transitions

- Page render lifecycle: `loading -> ready | empty | error`
- Responsive nav transition: `desktop-left-rail <-> small-screen-collapsed` on viewport class change
- Role-aware empty-state CTA:
  - `viewerRole=visitor & empty -> ownerAction=none`
  - `viewerRole=owner & empty -> ownerAction=go-create-personal-style`
