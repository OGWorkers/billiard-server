package subscription

type PaymentInfoResponse struct {
	QRImageURL   string `json:"qrImageUrl"`
	Amount       int64  `json:"amount"`
	Currency     string `json:"currency"`
	PeriodLabel  string `json:"periodLabel"`
	Instructions string `json:"instructions"`
}

type UpdatePaymentSettingsRequest struct {
	QRImageURL   *string `json:"qrImageUrl"`
	Amount       *int64  `json:"amount"`
	Currency     *string `json:"currency"`
	PeriodLabel  *string `json:"periodLabel"`
	Instructions *string `json:"instructions"`
}
