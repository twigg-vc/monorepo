package bug

import "time"

type Status string

const (
	Status_Open   Status = "open"
	Status_Closed Status = "closed"
)

func (s Status) IsValid() bool {
	return s == Status_Open || s == Status_Closed
}

type Priority string

const (
	Priority_None Priority = ""
	Priority_P0   Priority = "P0"
	Priority_P1   Priority = "P1"
	Priority_P2   Priority = "P2"
)

func (p Priority) IsValid() bool {
	return p == Priority_None || p == Priority_P0 || p == Priority_P1 || p == Priority_P2
}

const (
	MaxTitleLen = 200 // in characters
	MaxBodyLen  = 64 * 1024
)

// Number is sequential per repo and is what users see (e.g. "b/3").
// AssigneeUserId is 0 when unassigned.
type Bug struct {
	Number         uint64
	Title          string
	Body           string
	Status         Status
	AuthorUserId   int64
	AssigneeUserId int64
	Priority       Priority
	CommentCount   int64
	CommitCount    int64 // submitted commits linked by a bug or fix tag
	LinesAdded     int64 // sum of the lines added by those commits
	LinesRemoved   int64 // sum of the lines removed by those commits
	CreatedOn      time.Time
	UpdatedOn      time.Time
}

func NewBug(number uint64, title, body string, status Status,
	authorUserId, assigneeUserId int64, priority Priority, commentCount int64,
	commitCount, linesAdded, linesRemoved int64, createdOn, updatedOn time.Time) Bug {
	return Bug{
		Number:         number,
		Title:          title,
		Body:           body,
		Status:         status,
		AuthorUserId:   authorUserId,
		AssigneeUserId: assigneeUserId,
		Priority:       priority,
		CommentCount:   commentCount,
		CommitCount:    commitCount,
		LinesAdded:     linesAdded,
		LinesRemoved:   linesRemoved,
		CreatedOn:      createdOn,
		UpdatedOn:      updatedOn,
	}
}

// Identifies what happened in an Event. Stored in the db: never reuse a value.
type EventKind uint8

const (
	EventKind_Comment         EventKind = 1
	EventKind_StatusChange    EventKind = 2
	EventKind_DescriptionEdit EventKind = 3
	EventKind_TitleEdit       EventKind = 4
	EventKind_Assignment      EventKind = 5
	EventKind_SubmittedCommit EventKind = 6
	EventKind_ClosingCommit   EventKind = 7
	EventKind_PriorityChange  EventKind = 8
)

// Something that happened to a bug, shown in its timeline. Only the details
// field matching Kind is set.
type Event struct {
	Id              uint64
	Kind            EventKind
	AuthorUserId    int64
	CreatedOn       time.Time
	Comment         Comment
	StatusChange    StatusChange
	DescriptionEdit DescriptionEdit
	TitleEdit       TitleEdit
	Assignment      Assignment
	SubmittedCommit SubmittedCommit
	ClosingCommit   ClosingCommit
	PriorityChange  PriorityChange
}

func NewEvent(id uint64, kind EventKind, authorUserId int64, createdOn time.Time) Event {
	return Event{
		Id:           id,
		Kind:         kind,
		AuthorUserId: authorUserId,
		CreatedOn:    createdOn,
	}
}

type Comment struct {
	Body string
}

func NewComment(body string) Comment {
	return Comment{Body: body}
}

type StatusChange struct {
	NewStatus Status
}

func NewStatusChange(newStatus Status) StatusChange {
	return StatusChange{NewStatus: newStatus}
}

// The new body is the OldBody of the next edit, or the bug's Body for the
// latest edit.
type DescriptionEdit struct {
	OldBody string
}

func NewDescriptionEdit(oldBody string) DescriptionEdit {
	return DescriptionEdit{OldBody: oldBody}
}

// The new title is the OldTitle of the next edit, or the bug's Title for the
// latest edit.
type TitleEdit struct {
	OldTitle string
}

func NewTitleEdit(oldTitle string) TitleEdit {
	return TitleEdit{OldTitle: oldTitle}
}

type Assignment struct {
	// NewAssigneeUserId is 0 when the bug was unassigned.
	NewAssigneeUserId int64
}

func NewAssignment(newAssigneeUserId int64) Assignment {
	return Assignment{NewAssigneeUserId: newAssigneeUserId}
}

type SubmittedCommit struct {
	CommitL uint64
}

func NewSubmittedCommit(commitL uint64) SubmittedCommit {
	return SubmittedCommit{CommitL: commitL}
}

// A submitted commit that closed the bug.
type ClosingCommit struct {
	CommitL uint64
}

func NewClosingCommit(commitL uint64) ClosingCommit {
	return ClosingCommit{CommitL: commitL}
}

type PriorityChange struct {
	NewPriority Priority
}

func NewPriorityChange(newPriority Priority) PriorityChange {
	return PriorityChange{NewPriority: newPriority}
}
