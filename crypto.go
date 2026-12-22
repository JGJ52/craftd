package craftd

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
)

func generateKey() (*rsa.PrivateKey, error) {
	return rsa.GenerateKey(rand.Reader, 2048)
}

func der(privateKey *rsa.PrivateKey) ([]byte, error) {
	return x509.MarshalPKIXPublicKey(&privateKey.PublicKey)
}

func decryptRSA(privateKey *rsa.PrivateKey, encrypted []byte, size int) ([]byte, error) {
	decrypted := make([]byte, size)

	if _, err := rand.Read(decrypted); err != nil {
		return nil, err
	}

	if err := rsa.DecryptPKCS1v15SessionKey(nil, privateKey, encrypted, decrypted); err != nil {
		return nil, err
	}

	return decrypted, nil
}

func generateVerifyToken() ([]byte, error) {
	token := make([]byte, 4)

	if _, err := rand.Read(token); err != nil {
		return nil, err
	}

	return token, nil
}

type cfb8 struct {
	block   cipher.Block
	iv      []byte
	decrypt bool
}

func newCFB8(key []byte, decrypt bool) (*cfb8, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	return &cfb8{
		block:   block,
		iv:      append([]byte(nil), key...),
		decrypt: decrypt,
	}, nil
}

func (c *cfb8) XORKeyStream(dst, src []byte) {
	var encrypted [aes.BlockSize]byte

	for i, b := range src {
		c.block.Encrypt(encrypted[:], c.iv)

		dst[i] = b ^ encrypted[0]

		feedback := dst[i]
		if c.decrypt {
			feedback = b
		}

		copy(c.iv, c.iv[1:])
		c.iv[len(c.iv)-1] = feedback
	}
}
