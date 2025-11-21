package config

import (
	"encoding/json"
	"fmt"
	"os"
)

type Config struct {
	File string `json:"file"`
}

func CreateConfig(path string) error {
	//f, err := os.Create("passwordCli.json")
	//if err != nil {
	//fmt.Println("Error: ", err)
	//return err
	//}

	data := map[string]string{"file": path}
	bytes, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		fmt.Println("Error marshaling data: ", err)
		return err
	}

	return os.WriteFile("passwordCli.json", bytes, 0644)

}
