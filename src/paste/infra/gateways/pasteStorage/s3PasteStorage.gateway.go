package pasteStorage

import (
	"bytes"
	"compress/gzip"
	"context"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"

	pasteEnums "paste-bin-go/src/paste/domain/enums"
)

type S3PasteStorageGateway struct {
	client     *s3.Client
	bucketName string
}

func NewS3PasteStorageGateway(client *s3.Client, bucketName string) *S3PasteStorageGateway {
	return &S3PasteStorageGateway{client: client, bucketName: bucketName}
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

	region := g.client.Options().Region
	return fmt.Sprintf("https://%s.s3.%s.amazonaws.com/%s", g.bucketName, region, key), nil
}

var expirationTypeNames = map[pasteEnums.EXPIRATION_TYPE]string{
	pasteEnums.TEN_MINUTES: "ONE_DAY",
	pasteEnums.ONE_HOUR:    "ONE_DAY",
	pasteEnums.ONE_DAY:     "ONE_DAY",
	pasteEnums.ONE_WEEK:    "ONE_WEEK",
	pasteEnums.TWO_WEEKS:   "TWO_WEEKS",
	pasteEnums.ONE_MONTH:   "ONE_MONTH",
	pasteEnums.TWO_MONTHS:  "TWO_MONTHS",
	pasteEnums.SIX_MONTHS:  "SIX_MONTHS",
	pasteEnums.ONE_YEAR:    "ONE_YEAR",
}

func (g *S3PasteStorageGateway) GetSignedUploadUrl(id string, expiration time.Duration, expirationType pasteEnums.EXPIRATION_TYPE) (string, string, error) {
	key := fmt.Sprintf("paste/%d_%s.txt", time.Now().Unix(), id)

	input := &s3.PutObjectInput{
		Bucket:          aws.String(g.bucketName),
		Key:             aws.String(key),
		ContentType:     aws.String("text/plain"),
		ContentEncoding: aws.String("gzip"),
	}

	if name, ok := expirationTypeNames[expirationType]; ok {
		input.Tagging = aws.String(fmt.Sprintf("expiration-type=%s", name))
	}

	presigner := s3.NewPresignClient(g.client)

	req, err := presigner.PresignPutObject(context.Background(), input, s3.WithPresignExpires(expiration))
	if err != nil {
		return "", "", err
	}

	region := g.client.Options().Region
	objectUrl := fmt.Sprintf("https://%s.s3.%s.amazonaws.com/%s", g.bucketName, region, key)

	return req.URL, objectUrl, nil
}
