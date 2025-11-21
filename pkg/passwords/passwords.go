package passwords

import (
	"fmt"
	"time"
)

type PasswordStruct struct {
	Site        string    `json:"site"`
	Password    string    `json:"pass"`
	LastUpdated time.Time `json:"lastUpdated"`
}

func NewPassStruct(site string, password string) *PasswordStruct {
	return &PasswordStruct{
		Site:        site,
		Password:    password,
		LastUpdated: time.Now(),
	}
}

func EditPassword(list []PasswordStruct, site string, password string) ([]PasswordStruct, error) {
	for i, ps := range list {
		if ps.Site == site {
			list[i].Password = password
			list[i].LastUpdated = time.Now()
			return list, nil
		}
	}
	return nil, fmt.Errorf("site %s not found", site)
}

func DeletePassword(list []PasswordStruct, site string) ([]PasswordStruct, error) {
	for i, p := range list {
		if p.Site == site {
			newList := append(list[:i], list[i+1:]...)
			return newList, nil
		}
	}
	return nil, fmt.Errorf("site %s not found", site)
}
