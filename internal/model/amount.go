package model

import "encoding/json"

type Amount int64

func (a Amount) MarshalJSON() ([]byte, error) {
	return json.Marshal(float64(a) / 100)
}
