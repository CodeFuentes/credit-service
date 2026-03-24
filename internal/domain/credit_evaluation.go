package domain

type CreditEvaluationResult struct {
	Approved bool   `json:"approved"`
	Reason   string `json:"reason"`
	Score    int    `json:"score"`
}
