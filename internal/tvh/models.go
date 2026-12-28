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
	Summary     string `json:"summary"`
}

type Entry struct {
	EventID     int64  `json:"broadcast"`
	UUID        string `json:"uuid"`
	ChannelName string `json:"channelname"`
	ChannelUUID string `json:"channel"`
	Start       int64  `json:"start"`
	Stop        int64  `json:"stop"`
	Title       string `json:"disp_title"`
	Summary     string `json:"disp_description"`
}

type DVRConfig struct {
	UUID string `json:"uuid"`
	Name string `json:"name"`
}

type grid[T any] struct {
	Entries    []T `json:"entries"`
	TotalCount int `json:"totalCount"`
}

type Filter struct {
	Field string `json:"field"`
	Type  string `json:"type"`
	Value string `json:"value"`
}

func NewStringFilter(field, value string) Filter {
	return Filter{Field: field, Type: "string", Value: value}
}
