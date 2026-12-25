package model

import (
	"encoding/json"
	"math"
)

type Amount int64

func (a Amount) MarshalJSON() ([]byte, error) {
	return json.Marshal(float64(a) / 100)
}

func (a *Amount) UnmarshalJSON(data []byte) error {
	var raw float64
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}

	rounded := math.Round(raw * 100)
	*a = Amount(int64(rounded))
	return nil
}
