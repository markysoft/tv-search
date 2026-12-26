package tvh

// Event is one EPG entry. Only the fields we need are declared; the decoder
// ignores the rest (genre, channelNumber, etc.).
type Event struct {
	EventID     int64  `json:"eventId"`
	ChannelName string `json:"channelName"`
	ChannelUUID string `json:"channelUuid"`
	Start       int64  `json:"start"`
	Stop        int64  `json:"stop"`
	Title       string `json:"title"`
	Subtitle    string `json:"subtitle"`
	Summary     string `json:"summary"`
	Description string `json:"description"`
}

type DVRConfig struct {
	UUID string `json:"uuid"`
	Name string `json:"name"`
}

type grid[T any] struct {
	Entries    []T `json:"entries"`
	TotalCount int `json:"totalCount"`
}
