# Comment Versioning Implementation

## Overview
Implemented comment versioning to track when comments are edited and display an "edited" indicator in the UI.

## Changes Made

### 1. Database Schema
- **Migration 004**: Updated initial comments table creation to include `edit_count` column (default: 0)
- **Migration 010**: Added migration to update existing databases with `edit_count` column

### 2. Domain Layer
**File**: `internal/modules/comment/domain/comment.go`
- Added `EditCount` field to `Comment` struct
- Added `IsEdited()` helper method that returns `true` when `EditCount > 0`

### 3. Repository Layer
**File**: `internal/modules/comment/adapters/sqlite_repository.go`
- Updated `GetByPublicID()` to read `edit_count` from database
- Updated `Update()` to increment `edit_count` automatically: `edit_count = edit_count + 1`
- Updated `ListByPostPublicID()` to include `edit_count` in results
- Updated `ListByUser()` to include `edit_count` in results
- Updated `ListByUserPaginated()` to include `edit_count` in results

### 4. Service Layer
**File**: `internal/modules/comment/application/service.go`
- Updated `UpdateComment()` to pass through `EditCount` field (incremented by repository)

### 5. API Handlers
**File**: `internal/modules/comment/adapters/http_handler_api.go`
- Added `is_edited` boolean field to all API responses:
  - `CreateCommentAPI` - shows false for new comments
  - `GetCommentAPI` - shows current edit status
  - `UpdateCommentAPI` - shows true after update
  - `ListCommentsByPostAPI` - includes edit status for all comments

### 6. Page Handlers
**Files**: 
- `internal/modules/post/adapters/http_handler_page.go` (PostDetailPage)
- `internal/modules/comment/adapters/http_handler_page.go` (MyCommentsPage, LoadMoreCommentsAPI)

Added `IsEdited` field to comment data passed to templates.

### 7. Templates
**Files**: `templates/post_detail.html`, `templates/comments.html`
- Added edited indicator: `{{if .IsEdited}}<span class="edited-badge" title="This comment has been edited">✏️ edited</span>{{end}}`
- Displays next to the comment date when a comment has been edited

### 8. CSS Styling
**File**: `static/css/comments.css`
- Added `.edited-badge` class with subtle styling:
  - Light background color
  - Italic text
  - Smaller font size
  - Muted color

### 9. JavaScript
**File**: `static/js/load-more-comments.js`
- Updated dynamic comment rendering to include edited indicator
- Checks `comment.IsEdited` flag and appends badge if true

## How It Works

1. **New Comments**: Created with `edit_count = 0`, `IsEdited()` returns `false`
2. **Editing Comments**: 
   - Repository automatically increments `edit_count` on each update
   - `IsEdited()` returns `true` when `edit_count > 0`
3. **UI Display**: 
   - Templates check `{{if .IsEdited}}`
   - Shows "✏️ edited" badge next to comment date
   - Tooltip shows "This comment has been edited"

## User Experience

- New comments appear normally without any indicator
- Edited comments show a subtle "✏️ edited" badge
- The indicator is visually consistent with the site's design
- Provides transparency about comment history without being intrusive

## Testing

The implementation maintains backward compatibility:
- Existing comments will have `edit_count = 0` after migration
- All API endpoints include the `is_edited` field
- Templates safely handle missing `IsEdited` field (defaults to false)

## Future Enhancements (Optional)

- Show edit timestamp: "edited 5 minutes ago"
- View edit history with previous versions
- Show number of edits: "edited 3 times"
- Admin view of all edits
