package pasteStorage

import (
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	s3types "github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/google/uuid"

	pasteEnums "paste-bin-go/src/paste/domain/enums"
)

type S3PasteStorageGateway struct {
	client           *s3.Client
	presignClient    *s3.PresignClient
	bucketName       string
	internalEndpoint string
}

func NewS3PasteStorageGateway(client *s3.Client, presignClient *s3.PresignClient, bucketName, internalEndpoint string) *S3PasteStorageGateway {
	return &S3PasteStorageGateway{
		client:           client,
		presignClient:    presignClient,
		bucketName:       bucketName,
		internalEndpoint: strings.TrimRight(internalEndpoint, "/"),
	}
}

func (g *S3PasteStorageGateway) Upload(id string, text string) (string, error) {
	key := fmt.Sprintf("paste/%s.txt", id)

	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	if _, err := gz.Write([]byte(text)); err != nil {
		return "", err
	}
	if err := gz.Close(); err != nil {
		return "", err
	}

	_, err := g.client.PutObject(context.Background(), &s3.PutObjectInput{
		Bucket:          aws.String(g.bucketName),
		Key:             aws.String(key),
		Body:            bytes.NewReader(buf.Bytes()),
		ContentType:     aws.String("text/plain"),
		ContentEncoding: aws.String("gzip"),
	})
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("%s/%s/%s", g.internalEndpoint, g.bucketName, key), nil
}

var expirationTypeNames = map[pasteEnums.EXPIRATION_TYPE]string{
	pasteEnums.TEN_MINUTES: "TEN_MINUTES",
	pasteEnums.ONE_HOUR:    "ONE_HOUR",
	pasteEnums.ONE_DAY:     "ONE_DAY",
	pasteEnums.ONE_WEEK:    "ONE_WEEK",
	pasteEnums.TWO_WEEKS:   "TWO_WEEKS",
	pasteEnums.ONE_MONTH:   "ONE_MONTH",
	pasteEnums.TWO_MONTHS:  "TWO_MONTHS",
	pasteEnums.SIX_MONTHS:  "SIX_MONTHS",
	pasteEnums.ONE_YEAR:    "ONE_YEAR",
}

func (g *S3PasteStorageGateway) GetSignedUploadUrl(id string, expiration time.Duration) (string, string, error) {
	key := fmt.Sprintf("paste/temp/%s_%s.txt", uuid.New().String(), id)

	req, err := g.presignClient.PresignPutObject(context.Background(), &s3.PutObjectInput{
		Bucket:          aws.String(g.bucketName),
		Key:             aws.String(key),
		ContentType:     aws.String("text/plain"),
		ContentEncoding: aws.String("gzip"),
	}, s3.WithPresignExpires(expiration))
	if err != nil {
		return "", "", err
	}

	objectUrl := fmt.Sprintf("%s/%s/%s", g.internalEndpoint, g.bucketName, key)
	return req.URL, objectUrl, nil
}

func (g *S3PasteStorageGateway) ObjectExists(objectUrl string) (bool, error) {
	prefix := fmt.Sprintf("%s/%s/", g.internalEndpoint, g.bucketName)
	key := strings.TrimPrefix(objectUrl, prefix)

	_, err := g.client.HeadObject(context.Background(), &s3.HeadObjectInput{
		Bucket: aws.String(g.bucketName),
		Key:    aws.String(key),
	})
	if err != nil {
		var notFound *s3types.NotFound
		if errors.As(err, &notFound) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

func (g *S3PasteStorageGateway) CloneObject(sourceUrl string, code string) (string, error) {
	prefix := fmt.Sprintf("%s/%s/", g.internalEndpoint, g.bucketName)
	sourceKey := strings.TrimPrefix(sourceUrl, prefix)
	destKey := fmt.Sprintf("paste/final/%s.txt", code)

	_, err := g.client.CopyObject(context.Background(), &s3.CopyObjectInput{
		Bucket:     aws.String(g.bucketName),
		CopySource: aws.String(g.bucketName + "/" + url.PathEscape(sourceKey)),
		Key:        aws.String(destKey),
	})
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("%s/%s/%s", g.internalEndpoint, g.bucketName, destKey), nil
}

func (g *S3PasteStorageGateway) DeleteObject(objectUrl string) error {
	prefix := fmt.Sprintf("%s/%s/", g.internalEndpoint, g.bucketName)
	key := strings.TrimPrefix(objectUrl, prefix)
	_, err := g.client.DeleteObject(context.Background(), &s3.DeleteObjectInput{
		Bucket: aws.String(g.bucketName),
		Key:    aws.String(key),
	})
	return err
}

func (g *S3PasteStorageGateway) GetSignedDownloadUrl(objectUrl string, expiration time.Duration) (string, error) {
	prefix := fmt.Sprintf("%s/%s/", g.internalEndpoint, g.bucketName)
	key := strings.TrimPrefix(objectUrl, prefix)

	req, err := g.presignClient.PresignGetObject(context.Background(), &s3.GetObjectInput{
		Bucket: aws.String(g.bucketName),
		Key:    aws.String(key),
	}, s3.WithPresignExpires(expiration))
	if err != nil {
		return "", err
	}

	return req.URL, nil
}

func (g *S3PasteStorageGateway) UpdateObjectTags(objectUrl string, expirationType pasteEnums.EXPIRATION_TYPE) error {
	prefix := fmt.Sprintf("%s/%s/", g.internalEndpoint, g.bucketName)
	key := strings.TrimPrefix(objectUrl, prefix)

	tags := []s3types.Tag{
		{Key: aws.String("status"), Value: aws.String("linked")},
	}
	if name, ok := expirationTypeNames[expirationType]; ok {
		tags = append(tags, s3types.Tag{
			Key:   aws.String("expiration-type"),
			Value: aws.String(name),
		})
	}

	_, err := g.client.PutObjectTagging(context.Background(), &s3.PutObjectTaggingInput{
		Bucket:  aws.String(g.bucketName),
		Key:     aws.String(key),
		Tagging: &s3types.Tagging{TagSet: tags},
	})
	return err
}
