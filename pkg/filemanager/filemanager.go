package filemanager

import (
	"bufio"
	"encoding/json"
	"os"

	"github.com/moza0507/password-generator/pkg/config"
	"github.com/moza0507/password-generator/pkg/passwords"
)

type FileManager struct {
	FilePath string
}

func New(path string) (*FileManager, error) {
	data, err := os.ReadFile(path)

	if err != nil {
		return nil, err
	}

	var cfg config.Config

	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	return &FileManager{
		FilePath: cfg.File,
	}, nil
}

func (fm *FileManager) WriteFile(passStruct passwords.PasswordStruct) error {
	f, err := os.OpenFile(fm.FilePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)

	if err != nil {
		return err
	}

	defer f.Close()

	jsonData, err := json.Marshal(passStruct)
	if err != nil {
		return err
	}

	_, err = f.WriteString(string(jsonData) + "\n")

	return err
}

func (fm *FileManager) ReadFile() ([]passwords.PasswordStruct, error) {
	passwordsSlice := []passwords.PasswordStruct{}

	f, err := os.Open(fm.FilePath)

	if err != nil {
		return nil, err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)

	for scanner.Scan() {
		var p passwords.PasswordStruct
		if err := json.Unmarshal([]byte(scanner.Text()), &p); err != nil {
			return nil, err
		}
		passwordsSlice = append(passwordsSlice, p)
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return passwordsSlice, nil
}

func (fm *FileManager) WriteAll(passwordStructs []passwords.PasswordStruct) error {
	f, err := os.OpenFile(fm.FilePath, os.O_TRUNC|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}

	defer f.Close()

	for _, p := range passwordStructs {
		data, err := json.Marshal(p)
		if err != nil {
			return err
		}

		if _, err := f.WriteString(string(data) + "\n"); err != nil {
			return err
		}
	}
	return nil
}

func (fm *FileManager) DeleteFile() error {
	err := os.Remove(fm.FilePath)
	if err != nil {
		return err
	}
	return nil
}
