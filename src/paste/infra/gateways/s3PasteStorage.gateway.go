package gateways

import (
	"bytes"
	"compress/gzip"
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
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
