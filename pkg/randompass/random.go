package randompass

import "math/rand"

func RandomPassGenerator(length int) string {
	password := make([]byte, length)
	var characters = "abcdefghijklmnopqrstuvwxyz1234567890_?!@#$%&*-~"
	for i := range password {
		password[i] = characters[rand.Intn(len(characters))]
	}
	return string(password)
}
