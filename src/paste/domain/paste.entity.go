package domain

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	pasteEnums "paste-bin-go/src/paste/domain/enums"
	"paste-bin-go/src/paste/domain/validation"
	"paste-bin-go/src/shared/domain/notification"
)

type EXPOSURE int

const (
	PUBLIC   EXPOSURE = iota
	PRIVATE  EXPOSURE = iota
	UNLISTED EXPOSURE = iota
)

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

func validate(code, userId, title string, password *string) error {
	n := &notification.Notification{}

	validation.Code.Validate(code, n)
	validation.UserId.Validate(userId, n)
	validation.Title.Validate(title, n)
	if password != nil {
		validation.Password.Validate(*password, n)
	}

	if n.HasErrors() {
		return n.Error()
	}
	return nil
}

func (Paste) New(code string, userId string, title *string, expirationType *pasteEnums.EXPIRATION_TYPE, exposure EXPOSURE, folder *string, password *string, tags *[]string) (*Paste, error) {
	createdAt := time.Now()
	if title == nil {
		defaultTitle := "UNTITLED"
		title = &defaultTitle
	}
	if expirationType == nil {
		defaultExpiration := pasteEnums.NEVER
		expirationType = &defaultExpiration
	}

	if err := validate(code, userId, *title, password); err != nil {
		return nil, err
	}

	var hashedPassword *string
	var salt *string

	if password != nil {
		saltBytes, err := generateSalt()
		if err != nil {
			return nil, err
		}

		hash, err := hashPassword(*password, saltBytes)
		if err != nil {
			return nil, err
		}

		hashedPassword = &hash
		saltStr := hex.EncodeToString(saltBytes)
		salt = &saltStr
	}

	paste := &Paste{
		ID:             uuid.New(),
		Code:           code,
		UserId:         userId,
		Title:          title,
		CreatedAt:      createdAt,
		ExpirationType: *expirationType,
		Exposure:       exposure,
		Folder:         folder,
		Password:       hashedPassword,
		Salt:           salt,
		Tags:           tags,
		ExpiresAt:      expiresAt(*expirationType, createdAt),
	}

	return paste, nil
}

func (Paste) Existing(
	id uuid.UUID,
	code string,
	userId string,
	title *string,
	expirationType pasteEnums.EXPIRATION_TYPE,
	exposure EXPOSURE,
	folder *string,
	hashedPassword *string,
	salt *string,
	tags *[]string,
	createdAt time.Time,
) (*Paste, error) {
	titleStr := ""
	if title != nil {
		titleStr = *title
	}

	if err := validate(code, userId, titleStr, nil); err != nil {
		return nil, err
	}

	return &Paste{
		ID:             id,
		Code:           code,
		UserId:         userId,
		Title:          title,
		CreatedAt:      createdAt,
		ExpirationType: expirationType,
		Exposure:       exposure,
		Folder:         folder,
		Password:       hashedPassword,
		Salt:           salt,
		Tags:           tags,
		ExpiresAt:      expiresAt(expirationType, createdAt),
	}, nil
}

// expiresAt computes the absolute expiry instant for an expiration type relative
// to createdAt, or nil when the type never expires. Persisted alongside the
// paste so expired rows can be filtered directly in SQL instead of loading
// every row to evaluate IsExpired() in application code.
func expiresAt(expirationType pasteEnums.EXPIRATION_TYPE, createdAt time.Time) *time.Time {
	var duration time.Duration
	switch expirationType {
	case pasteEnums.TEN_MINUTES:
		duration = 10 * time.Minute
	case pasteEnums.ONE_HOUR:
		duration = time.Hour
	case pasteEnums.ONE_DAY:
		duration = 24 * time.Hour
	case pasteEnums.ONE_WEEK:
		duration = 7 * 24 * time.Hour
	case pasteEnums.TWO_WEEKS:
		duration = 14 * 24 * time.Hour
	case pasteEnums.ONE_MONTH:
		duration = 30 * 24 * time.Hour
	case pasteEnums.TWO_MONTHS:
		duration = 60 * 24 * time.Hour
	case pasteEnums.SIX_MONTHS:
		duration = 180 * 24 * time.Hour
	case pasteEnums.ONE_YEAR:
		duration = 365 * 24 * time.Hour
	default:
		return nil
	}
	expiry := createdAt.Add(duration)
	return &expiry
}

func (p *Paste) IsExpired() bool {
	exp := expiresAt(p.ExpirationType, p.CreatedAt)
	return exp != nil && time.Now().After(*exp)
}

func (p *Paste) VerifyPassword(password string) bool {
	if p.Password == nil || p.Salt == nil {
		return false
	}

	saltBytes, err := hex.DecodeString(*p.Salt)
	if err != nil {
		return false
	}

	mac := hmac.New(sha256.New, saltBytes)
	mac.Write([]byte(password))
	hmacPassword := mac.Sum(nil)

	return bcrypt.CompareHashAndPassword([]byte(*p.Password), hmacPassword) == nil
}

type Paste struct {
	ID             uuid.UUID
	Code           string
	UserId         string
	Title          *string
	CreatedAt      time.Time
	ExpirationType pasteEnums.EXPIRATION_TYPE
	Exposure       EXPOSURE
	Folder         *string
	Password       *string
	Salt           *string
	Tags           *[]string
	ExpiresAt      *time.Time
}
