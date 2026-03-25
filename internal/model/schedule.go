package model

type Schedule struct {
	ID         string   `json:"id,omitempty"`
	RoomID     string   `json:"roomId"`
	DaysOfWeek []int    `json:"daysOfWeek"`
	StartTime  string   `json:"startTime"`
	EndTime    string   `json:"endTime"`
}

func (s *Schedule) Validate() error {
	if s.RoomID == "" {
		return ErrInvalidInput
	}
	if len(s.DaysOfWeek) == 0 {
		return ErrInvalidInput
	}
	for _, day := range s.DaysOfWeek {
		if day < 1 || day > 7 {
			return ErrInvalidInput
		}
	}
	if !isValidTime(s.StartTime) || !isValidTime(s.EndTime) {
		return ErrInvalidInput
	}
	return nil
}

func isValidTime(t string) bool {
	if len(t) != 5 || t[2] != ':' {
		return false
	}
	for i, c := range t {
		if i == 2 {
			continue
		}
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}