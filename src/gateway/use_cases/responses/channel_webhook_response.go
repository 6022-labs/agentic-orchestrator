package responses

type ChannelWebhookResponse struct {
	StatusCode  int
	ContentType string
	Body        []byte
}
