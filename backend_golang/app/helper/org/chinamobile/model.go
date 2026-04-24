package chinamobile

type IoTMessage struct {
	Data     string `json:"data"`
	SuperMsg *int   `json:"superMsg,omitempty"`
	Pv       string `json:"pv"`
	T        int64  `json:"t"`
	Sign     string `json:"sign,omitempty"`
}

type MessageHandler func(message *PulsarMessage) error

type PulsarMessage struct {
	MessageID   string
	PublishTime int64
	Payload     string
	RawData     []byte
	DecryptedData string
}


