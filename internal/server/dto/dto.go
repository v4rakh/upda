package dto

// ActionPayloadShoutrrrDto payload for shoutrrr
type ActionPayloadShoutrrrDto struct {
	Body string   `binding:"required" json:"body" validate:"required"`
	Urls []string `binding:"required" json:"urls" validate:"required,min=1"`
}

// ActionPayloadYafeDto payload for enqueueing a yafe job
type ActionPayloadYafeDto struct {
	Url    string            `binding:"required" json:"url"  validate:"required"`
	ApiKey string            `json:"apiKey"`
	Flow   string            `binding:"required" json:"flow" validate:"required"`
	Inputs map[string]string `json:"inputs"`
}

// EventPayloadInformationDto general event payload
type EventPayloadInformationDto struct {
	Host           string
	Application    string
	Provider       string
	Version        string
	State          string
	StateLabel     string
	CommentAuthor  string
	CommentContent string
}

// ActionMatchers select the events an action runs for, a nil matcher matches every event
type ActionMatchers struct {
	Event       *string
	Host        *string
	Application *string
	Provider    *string
}

// UpdateStateReorderItem represents an item to reorder with its new sort order
type UpdateStateReorderItem struct {
	ID        string
	SortOrder int
}
