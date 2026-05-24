package gateways

import (
	"compress/gzip"
	"context"
	"fmt"
	"io"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

var testS3Client *s3.Client

const testBucketName = "test-paste-bucket"

func skipIfShort(t *testing.T) {
	t.Helper()
	if testing.Short() {
		t.Skip("skipping integration test")
	}
}

func TestUpload_WhenTextIsProvided_ThenShouldReturnCorrectURL(t *testing.T) {
	skipIfShort(t)

	gw := NewS3PasteStorageGateway(testS3Client, testBucketName)

	url, err := gw.Upload("aB3x9Z1q", "Hello, World!")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := fmt.Sprintf("https://%s.s3.us-east-1.amazonaws.com/paste/aB3x9Z1q.txt", testBucketName)
	if url != expected {
		t.Errorf("expected URL %q, got %q", expected, url)
	}
}

func TestUpload_WhenFileIsUploaded_ThenShouldBeStoredAtCorrectKey(t *testing.T) {
	skipIfShort(t)

	gw := NewS3PasteStorageGateway(testS3Client, testBucketName)

	if _, err := gw.Upload("xY9z1K5m", "some content"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	_, err := testS3Client.GetObject(context.Background(), &s3.GetObjectInput{
		Bucket: aws.String(testBucketName),
		Key:    aws.String("paste/xY9z1K5m.txt"),
	})
	if err != nil {
		t.Errorf("expected object at key paste/xY9z1K5m.txt, got error: %v", err)
	}
}

func TestUpload_WhenFileIsUploaded_ThenBodyShouldBeGzipCompressed(t *testing.T) {
	skipIfShort(t)

	gw := NewS3PasteStorageGateway(testS3Client, testBucketName)
	text := "Hello, World!"

	if _, err := gw.Upload("aB3x9Z1q", text); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	result, err := testS3Client.GetObject(context.Background(), &s3.GetObjectInput{
		Bucket:                     aws.String(testBucketName),
		Key:                        aws.String("paste/aB3x9Z1q.txt"),
		ResponseContentEncoding:    aws.String("gzip"),
	})
	if err != nil {
		t.Fatalf("failed to get object: %v", err)
	}
	defer result.Body.Close()

	if result.ContentEncoding == nil || *result.ContentEncoding != "gzip" {
		t.Errorf("expected Content-Encoding gzip, got %v", result.ContentEncoding)
	}

	reader, err := gzip.NewReader(result.Body)
	if err != nil {
		t.Fatalf("failed to create gzip reader: %v", err)
	}
	defer reader.Close()

	decompressed, err := io.ReadAll(reader)
	if err != nil {
		t.Fatalf("failed to decompress body: %v", err)
	}

	if string(decompressed) != text {
		t.Errorf("expected decompressed content %q, got %q", text, string(decompressed))
	}
}

func TestUpload_WhenCalledWithSameId_ThenShouldOverwriteObject(t *testing.T) {
	skipIfShort(t)

	gw := NewS3PasteStorageGateway(testS3Client, testBucketName)

	if _, err := gw.Upload("aB3x9Z1q", "original content"); err != nil {
		t.Fatalf("unexpected error on first upload: %v", err)
	}
	if _, err := gw.Upload("aB3x9Z1q", "updated content"); err != nil {
		t.Fatalf("unexpected error on second upload: %v", err)
	}

	result, err := testS3Client.GetObject(context.Background(), &s3.GetObjectInput{
		Bucket: aws.String(testBucketName),
		Key:    aws.String("paste/aB3x9Z1q.txt"),
	})
	if err != nil {
		t.Fatalf("failed to get object: %v", err)
	}
	defer result.Body.Close()

	reader, err := gzip.NewReader(result.Body)
	if err != nil {
		t.Fatalf("failed to create gzip reader: %v", err)
	}
	defer reader.Close()

	decompressed, err := io.ReadAll(reader)
	if err != nil {
		t.Fatalf("failed to decompress body: %v", err)
	}

	if string(decompressed) != "updated content" {
		t.Errorf("expected %q after overwrite, got %q", "updated content", string(decompressed))
	}
}
