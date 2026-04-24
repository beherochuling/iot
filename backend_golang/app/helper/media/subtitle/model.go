package subtitle

type SrtItem struct {
	Start int64  `json:"start,omitempty"`
	End   int64  `json:"end,omitempty"`
	Text  string `json:"text,omitempty"`
}
