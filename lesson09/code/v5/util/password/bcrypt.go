package password

import "golang.org/x/crypto/bcrypt"

// bcrypt 限制的是字节数，中文字符可能占多个字节。
const MaxBytes = 72

func Hash(plain string) (string, error) {
	hashed, err := bcrypt.GenerateFromPassword([]byte(plain), bcrypt.DefaultCost)
	return string(hashed), err
}

func Compare(hash, plain string) error {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(plain))
}
