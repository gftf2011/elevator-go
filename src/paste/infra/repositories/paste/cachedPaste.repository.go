package paste

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"

	pasteDomain "paste-bin-go/src/paste/domain"
	pasteEnums "paste-bin-go/src/paste/domain/enums"
	pasteRepositories "paste-bin-go/src/paste/domain/repositories"
)

const pasteCacheTTL = 24 * time.Hour

type cachedPasteEntry struct {
	ID             uuid.UUID                  `json:"id"`
	Code           string                     `json:"code"`
	UserId         string                     `json:"user_id"`
	Title          *string                    `json:"title"`
	CreatedAt      time.Time                  `json:"created_at"`
	ExpirationType pasteEnums.EXPIRATION_TYPE `json:"expiration_type"`
	Exposure       pasteDomain.EXPOSURE       `json:"exposure"`
	Folder         *string                    `json:"folder"`
	Password       *string                    `json:"password"`
	Salt           *string                    `json:"salt"`
	Tags           *[]string                  `json:"tags"`
}

type CachedPasteRepository struct {
	cache redis.UniversalClient
	inner pasteRepositories.PasteRepository
}

func NewCachedPasteRepository(cache redis.UniversalClient, inner pasteRepositories.PasteRepository) *CachedPasteRepository {
	return &CachedPasteRepository{cache: cache, inner: inner}
}

func pasteCacheKey(code string) string {
	return "paste:" + code
}

func (r *CachedPasteRepository) Save(paste *pasteDomain.Paste) error {
	return r.inner.Save(paste)
}

func (r *CachedPasteRepository) FindByCode(code string) (*pasteDomain.Paste, error) {
	ctx := context.Background()

	if cached, err := r.cache.Get(ctx, pasteCacheKey(code)).Bytes(); err == nil {
		var entry cachedPasteEntry
		if json.Unmarshal(cached, &entry) == nil {
			return pasteDomain.Paste{}.Existing(
				entry.ID, entry.Code, entry.UserId, entry.Title,
				entry.ExpirationType, entry.Exposure, entry.Folder,
				entry.Password, entry.Salt, entry.Tags, entry.CreatedAt,
			)
		}
	}

	paste, err := r.inner.FindByCode(code)
	if err != nil || paste == nil {
		return paste, err
	}

	if data, err := json.Marshal(cachedPasteEntry{
		ID: paste.ID, Code: paste.Code, UserId: paste.UserId,
		Title: paste.Title, CreatedAt: paste.CreatedAt,
		ExpirationType: paste.ExpirationType, Exposure: paste.Exposure,
		Folder: paste.Folder, Password: paste.Password,
		Salt: paste.Salt, Tags: paste.Tags,
	}); err == nil {
		r.cache.Set(ctx, pasteCacheKey(code), data, pasteCacheTTL)
	}

	return paste, nil
}

func (r *CachedPasteRepository) FindPublic(limit, offset int, titleSearch string) ([]*pasteDomain.Paste, error) {
	return r.inner.FindPublic(limit, offset, titleSearch)
}

func (r *CachedPasteRepository) CountPublic(titleSearch string) (int64, error) {
	return r.inner.CountPublic(titleSearch)
}

func (r *CachedPasteRepository) FindByUserID(userID string) ([]*pasteDomain.Paste, error) {
	return r.inner.FindByUserID(userID)
}

func (r *CachedPasteRepository) DeleteByCode(code string) error {
	if err := r.inner.DeleteByCode(code); err != nil {
		return err
	}
	r.cache.Del(context.Background(), pasteCacheKey(code))
	return nil
}
