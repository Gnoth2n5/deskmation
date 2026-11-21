package model

type WebhookReply struct {
	Mode    string
	Status  int
	Headers map[string]string
	Body    interface{}
	Binary  BinaryData
}
