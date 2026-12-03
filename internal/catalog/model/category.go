package model

import "time"

type Category struct {
	ID         string
	Name       string
	Is_active  bool
	Created_at time.Time
	Created_by string
	Updated_at time.Time
	Updated_by string
}
