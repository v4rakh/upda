package encryption

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestEncryptsAndDecrypts(t *testing.T) {
	a := assert.New(t)

	testSecret := "mysecretpassword"
	testText := "the super secret text"

	encrypted, err := EncryptAndEncode(testText, testSecret)
	a.Nil(err)
	a.NotEmpty(encrypted)
	a.NotEqual(testText, encrypted)

	decrypted, err := DecryptAndDecode(encrypted, testSecret)
	a.Nil(err)
	a.Equal(testText, decrypted)
}

func TestEncodeAndDecode(t *testing.T) {
	a := assert.New(t)

	s := "my to be encoded value"

	encoded, err := convertToBase64([]byte(s))
	a.Nil(err)
	a.NotEmpty(encoded)

	decoded, err := convertFromBase64(encoded)
	a.Nil(err)
	a.Equal(s, string(decoded))

}

// a stored value shorter than the nonce used to panic in the GORM AfterFind hook
func TestDecryptAndDecodeRejectsShortInput(t *testing.T) {
	if _, err := DecryptAndDecode("YQ==", "0123456789abcdef"); err == nil {
		t.Fatal("DecryptAndDecode() error = nil, want an error for input shorter than the nonce")
	}
}
