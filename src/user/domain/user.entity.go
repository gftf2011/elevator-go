package domain

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"paste-bin-go/src/shared/domain/notification"
	userValidation "paste-bin-go/src/user/domain/validation"
)

type User struct {
	ID        string
	Nickname  string
	Email     string
	Password  string
	Salt      string
	CreatedAt time.Time
}

func generateSalt() ([]byte, error) {
	salt := make([]byte, 32)
	if _, err := rand.Read(salt); err != nil {
		return nil, err
	}
	return salt, nil
}

func hashPassword(password string, salt []byte) (string, error) {
	mac := hmac.New(sha256.New, salt)
	mac.Write([]byte(password))
	hmacPassword := mac.Sum(nil)

	bcryptHash, err := bcrypt.GenerateFromPassword(hmacPassword, bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(bcryptHash), nil
}

func validate(id, nickname, email string, password *string) error {
	n := &notification.Notification{}

	userValidation.Id.Validate(id, n)
	userValidation.Nickname.Validate(nickname, n)
	userValidation.Email.Validate(email, n)
	if password != nil {
		userValidation.Password.Validate(*password, n)
	}

	if n.HasErrors() {
		return n.Error()
	}
	return nil
}

func (User) New(nickname, email, password string) (*User, error) {
	id := uuid.New().String()

	if err := validate(id, nickname, email, &password); err != nil {
		return nil, err
	}

	saltBytes, err := generateSalt()
	if err != nil {
		return nil, err
	}

	hashedPassword, err := hashPassword(password, saltBytes)
	if err != nil {
		return nil, err
	}

	return &User{
		ID:        id,
		Nickname:  nickname,
		Email:     email,
		Password:  hashedPassword,
		Salt:      hex.EncodeToString(saltBytes),
		CreatedAt: time.Now(),
	}, nil
}

func (User) Existing(id, nickname, email, hashedPassword, salt string, createdAt time.Time) (*User, error) {
	if err := validate(id, nickname, email, nil); err != nil {
		return nil, err
	}

	return &User{
		ID:        id,
		Nickname:  nickname,
		Email:     email,
		Password:  hashedPassword,
		Salt:      salt,
		CreatedAt: createdAt,
	}, nil
}

func (u *User) VerifyPassword(password string) bool {
	saltBytes, err := hex.DecodeString(u.Salt)
	if err != nil {
		return false
	}

	mac := hmac.New(sha256.New, saltBytes)
	mac.Write([]byte(password))
	hmacPassword := mac.Sum(nil)

	return bcrypt.CompareHashAndPassword([]byte(u.Password), hmacPassword) == nil
}
