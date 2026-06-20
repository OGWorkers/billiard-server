package subscription

type PaymentInfoResponse struct {
	QRImageURL   string `json:"qrImageUrl"`
	Amount       int64  `json:"amount"`
	Currency     string `json:"currency"`
	PeriodMonths int    `json:"periodMonths"`
	PeriodLabel  string `json:"periodLabel"`
	Instructions string `json:"instructions"`
}

type UpdatePaymentSettingsRequest struct {
	QRImageURL   *string `json:"qrImageUrl"`
	Amount       *int64  `json:"amount"`
	Currency     *string `json:"currency"`
	PeriodMonths *int    `json:"periodMonths"`
	Instructions *string `json:"instructions"`
}
