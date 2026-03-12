package models

type ConversionRequest struct {
	From  string  `json:"from"`
	To    string  `json:"to"`
	Value float64 `json:"value"`
}

type ConversionResponse struct {
	Result float64 `json:"result"`
}
