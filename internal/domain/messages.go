package domain

type Message struct {
	FromName string `json:"from_name"`
	FromID   string `json:"from_id"`
	ToID     string `json:"to_id"`
	Time     string `json:"time"`
	Msg      string `json:"message"`
}

type MessageRequest struct {
	FromName string `json:"from_name"`
	ToID     string `json:"to_id"`
	Msg      string `json:"message"`
}

type ID struct {
	ID string `json:"id"`
}

type Online struct {
	Online string `json:"online"`
}
