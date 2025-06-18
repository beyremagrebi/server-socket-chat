package types

type UserConnection struct {
	UserId     string `json:"userId"`
	FullName   string `json:"fullName"`
	FacilityId string `json:"FacilityId"`
}

type User struct {
	UserID   string `json:"userId"`
	SocketID string `json:"socketId"`
	Status   string `json:"status"`
}

type JoinChatRoomPayload struct {
	ChatIds []string `json:"chatIds"`
}
type TypingPayload struct {
	UserID string `json:"userId"`
	Room   string `json:"room"`
}

type MessagePayload struct {
	UserID  string `json:"userId"`
	Room    string `json:"room"`
	Message string `json:"message"`
}
