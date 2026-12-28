package cfutils

type Progress struct {
	ID     string `json:"id"`
	Status string `json:"status"`
	Steps  []Step `json:"steps"`
}

type Step struct {
	Name            string   `json:"name"`
	Status          string   `json:"status,omitempty"`
	StartTimestamp  string   `json:"startTimestamp,omitempty"`
	FinishTimestamp string   `json:"finishTimestamp,omitempty"`
	Logs            []string `json:"logs"`
}
