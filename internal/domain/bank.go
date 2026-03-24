package domain

type BankType string

const (
	BankTypePrivate    BankType = "PRIVATE"
	BankTypeGovernment BankType = "GOVERNMENT"
)

type Bank struct {
	ID   string   `json:"id"`
	Name string   `json:"name"`
	Type BankType `json:"type"`
}
