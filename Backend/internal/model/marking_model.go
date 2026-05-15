package model

type MarkingCheckRequest struct {
	Code string `json:"code"`
}

type MarkingCheckResult struct {
	Code              string   `json:"code"`
	ProductName       string   `json:"product_name"`
	SaleAllowed       bool     `json:"sale_allowed"`
	Status            string   `json:"status"`
	StatusTitle       string   `json:"status_title"`
	StatusMessage     string   `json:"status_message"`
	Checks            []string `json:"checks"`
	Country           string   `json:"country"`
	Manufacturer      string   `json:"manufacturer"`
	Category          string   `json:"category"`
	ExpiryTitle       string   `json:"expiry_title"`
	ExpiryDate        string   `json:"expiry_date"`
	Indications       []string `json:"indications"`
	InternationalName string   `json:"international_name"`
	Description       string   `json:"description"`
	PackageInfo       string   `json:"package_info"`
	Details           []Detail `json:"details"`
}

type Detail struct {
	Label string `json:"label"`
	Value string `json:"value"`
}
