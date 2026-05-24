package domain

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"time"

	"golang.org/x/crypto/bcrypt"

	pasteEnums "paste-bin-go/src/paste/domain/enums"
	pasteEvents "paste-bin-go/src/paste/domain/events"
	"paste-bin-go/src/paste/domain/validation"
	sharedEvents "paste-bin-go/src/shared/domain/events"
	"paste-bin-go/src/shared/domain/notification"
)

type EXPOSURE int

const (
	PUBLIC		EXPOSURE = iota
	PRIVATE		EXPOSURE = iota
	UNLISTED	EXPOSURE = iota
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

func (p *Paste) validate() error {
	n := &notification.Notification{}

	validation.Id.Validate(p.ID, n)
	validation.UserId.Validate(p.UserId, n)
	validation.Title.Validate(*p.Title, n)

	if n.HasErrors() {
		return n.Error()
	}
	return nil
}

func (Paste) New(id string, userId string, title *string, bucketPath string, expirationType *pasteEnums.EXPIRATION_TYPE, exposure EXPOSURE, folder *string, password *string, tags *[]string) (*Paste, error) {
	createdAt := time.Now()
	if title == nil {
		defaultTitle := "UNTITLED"
		title = &defaultTitle
	}
	if expirationType == nil {
		defaultExpiration := pasteEnums.NEVER
		expirationType = &defaultExpiration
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
		saltStr := string(saltBytes)
		salt = &saltStr
	}

	paste := &Paste{
		ID:             id,
		UserId:         userId,
		Title:          title,
		BucketPath:     bucketPath,
		CreatedAt:      createdAt,
		ExpirationType: *expirationType,
		Exposure:       exposure,
		Folder:         folder,
		Password:       hashedPassword,
		Salt:           salt,
		Tags:           tags,
	}

	if err := paste.validate(); err != nil {
		return nil, err
	}

	paste.events = append(paste.events, pasteEvents.NewPasteCreatedEvent(paste.ID, paste.ExpirationType, paste.CreatedAt))

	return paste, nil
}

func (Paste) Existing(
	id string,
	userId string,
	title *string,
	bucketPath string,
	expirationType pasteEnums.EXPIRATION_TYPE,
	exposure EXPOSURE,
	folder *string,
	hashedPassword *string,
	salt *string,
	tags *[]string,
	createdAt time.Time,
) (*Paste, error) {
	paste := &Paste{
		ID:             id,
		UserId:         userId,
		Title:          title,
		BucketPath:     bucketPath,
		CreatedAt:      createdAt,
		ExpirationType: expirationType,
		Exposure:       exposure,
		Folder:         folder,
		Password:       hashedPassword,
		Salt:           salt,
		Tags:           tags,
	}

	if err := paste.validate(); err != nil {
		return nil, err
	}

	return paste, nil
}

func (p *Paste) PullEvents() []sharedEvents.Event {
	evts := p.events
	p.events = nil
	return evts
}

func (p *Paste) IsBurnAfterRead() bool {
	return p.ExpirationType == pasteEnums.BURN_AFTER_READ
}

func (p *Paste) IsExpired() bool {
	var duration time.Duration
	switch p.ExpirationType {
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
		return false
	}
	return time.Now().After(p.CreatedAt.Add(duration))
}

func (p *Paste) VerifyPassword(password string) bool {
	if p.Password == nil || p.Salt == nil {
		return false
	}

	mac := hmac.New(sha256.New, []byte(*p.Salt))
	mac.Write([]byte(password))
	hmacPassword := mac.Sum(nil)

	return bcrypt.CompareHashAndPassword([]byte(*p.Password), hmacPassword) == nil
}

type Paste struct {
	ID 				string
	UserId	 		string
	Title	 		*string
	BucketPath 		string
	CreatedAt 		time.Time
	ExpirationType	pasteEnums.EXPIRATION_TYPE
	Exposure		EXPOSURE
	Folder			*string
	Password		*string
	Salt			*string
	Tags			*[]string
	events			[]sharedEvents.Event
}
