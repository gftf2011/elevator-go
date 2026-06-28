package pasteStorage

import (
	"bytes"
	"compress/gzip"
	"context"
	"flag"
	"fmt"
	"io"
	"strings"
	"mime/multipart"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"

	pasteEnums "paste-bin-go/src/paste/domain/enums"
)

var testS3Client *s3.Client
var testEndpoint string

const testBucketName = "test-paste-bucket"

func TestMain(m *testing.M) {
	flag.Parse()
	if testing.Short() {
		os.Exit(m.Run())
	}

	ctx := context.Background()

	minioContainer, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: testcontainers.ContainerRequest{
			Image:        "minio/minio:latest",
			ExposedPorts: []string{"9000/tcp"},
			Env: map[string]string{
				"MINIO_ROOT_USER":     "minioadmin",
				"MINIO_ROOT_PASSWORD": "minioadmin",
			},
			Cmd:        []string{"server", "/data"},
			WaitingFor: wait.ForHTTP("/minio/health/live").WithPort("9000/tcp"),
		},
		Started: true,
	})
	if err != nil {
		panic(fmt.Sprintf("failed to start minio container: %v", err))
	}
	defer minioContainer.Terminate(ctx)

	minioHost, err := minioContainer.Host(ctx)
	if err != nil {
		panic(fmt.Sprintf("failed to get minio host: %v", err))
	}
	minioPort, err := minioContainer.MappedPort(ctx, "9000")
	if err != nil {
		panic(fmt.Sprintf("failed to get minio port: %v", err))
	}

	testEndpoint = fmt.Sprintf("http://%s:%s", minioHost, minioPort.Port())

	cfg, err := awsconfig.LoadDefaultConfig(ctx,
		awsconfig.WithRegion("us-east-1"),
		awsconfig.WithCredentialsProvider(credentials.NewStaticCredentialsProvider("minioadmin", "minioadmin", "")),
		awsconfig.WithBaseEndpoint(testEndpoint),
	)
	if err != nil {
		panic(fmt.Sprintf("failed to load aws config: %v", err))
	}

	testS3Client = s3.NewFromConfig(cfg, func(o *s3.Options) {
		o.UsePathStyle = true
	})

	if _, err := testS3Client.CreateBucket(ctx, &s3.CreateBucketInput{
		Bucket: aws.String(testBucketName),
	}); err != nil {
		panic(fmt.Sprintf("failed to create test bucket: %v", err))
	}

	os.Exit(m.Run())
}

func skipIfShort(t *testing.T) {
	t.Helper()
	if testing.Short() {
		t.Skip("skipping integration test")
	}
}

func TestUpload_WhenTextIsProvided_ThenShouldReturnCorrectURL(t *testing.T) {
	skipIfShort(t)

	gw := NewS3PasteStorageGateway(testS3Client, s3.NewPresignClient(testS3Client), testBucketName, testEndpoint)

	url, err := gw.Upload("aB3x9Z1q", "Hello, World!")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := fmt.Sprintf("%s/%s/paste/aB3x9Z1q.txt", testEndpoint, testBucketName)
	if url != expected {
		t.Errorf("expected URL %q, got %q", expected, url)
	}
}

func TestUpload_WhenFileIsUploaded_ThenShouldBeStoredAtCorrectKey(t *testing.T) {
	skipIfShort(t)

	gw := NewS3PasteStorageGateway(testS3Client, s3.NewPresignClient(testS3Client), testBucketName, testEndpoint)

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

	gw := NewS3PasteStorageGateway(testS3Client, s3.NewPresignClient(testS3Client), testBucketName, testEndpoint)
	text := "Hello, World!"

	if _, err := gw.Upload("aB3x9Z1q", text); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	result, err := testS3Client.GetObject(context.Background(), &s3.GetObjectInput{
		Bucket:                  aws.String(testBucketName),
		Key:                     aws.String("paste/aB3x9Z1q.txt"),
		ResponseContentEncoding: aws.String("gzip"),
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

	gw := NewS3PasteStorageGateway(testS3Client, s3.NewPresignClient(testS3Client), testBucketName, testEndpoint)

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

func postToPresignedURL(uploadUrl string, fields map[string]string, content []byte) (*http.Response, error) {
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	for k, v := range fields {
		if err := mw.WriteField(k, v); err != nil {
			return nil, err
		}
	}
	fw, err := mw.CreateFormFile("file", "paste.txt")
	if err != nil {
		return nil, err
	}
	if _, err := fw.Write(content); err != nil {
		return nil, err
	}
	mw.Close()
	return http.Post(uploadUrl, mw.FormDataContentType(), &body)
}

func TestGetSignedUploadUrl_WhenCalled_ThenShouldReturnUploadUrlFieldsAndObjectUrl(t *testing.T) {
	skipIfShort(t)

	gw := NewS3PasteStorageGateway(testS3Client, s3.NewPresignClient(testS3Client), testBucketName, testEndpoint)

	uploadUrl, uploadFields, objectUrl, err := gw.GetSignedUploadUrl("aB3x9Z1q", 15*time.Minute)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if uploadUrl == "" {
		t.Error("expected non-empty upload URL")
	}
	if len(uploadFields) == 0 {
		t.Error("expected non-empty upload fields")
	}
	if objectUrl == "" {
		t.Error("expected non-empty object URL")
	}
}

func TestGetSignedUploadUrl_WhenFileWithinLimit_ThenShouldUploadSuccessfully(t *testing.T) {
	skipIfShort(t)

	gw := NewS3PasteStorageGateway(testS3Client, s3.NewPresignClient(testS3Client), testBucketName, testEndpoint)

	uploadUrl, uploadFields, _, err := gw.GetSignedUploadUrl("withinLimit", 15*time.Minute)
	if err != nil {
		t.Fatalf("unexpected error getting presigned post: %v", err)
	}

	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	_, _ = gz.Write([]byte("Hello, World!"))
	gz.Close()

	resp, err := postToPresignedURL(uploadUrl, uploadFields, buf.Bytes())
	if err != nil {
		t.Fatalf("failed to upload: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent {
		body, _ := io.ReadAll(resp.Body)
		t.Fatalf("expected 204 on upload, got %d: %s", resp.StatusCode, body)
	}
}

func TestGetSignedUploadUrl_WhenFileExceedsLimit_ThenShouldRejectUpload(t *testing.T) {
	skipIfShort(t)

	gw := NewS3PasteStorageGateway(testS3Client, s3.NewPresignClient(testS3Client), testBucketName, testEndpoint)

	uploadUrl, uploadFields, _, err := gw.GetSignedUploadUrl("exceedsLimit", 15*time.Minute)
	if err != nil {
		t.Fatalf("unexpected error getting presigned post: %v", err)
	}

	resp, err := postToPresignedURL(uploadUrl, uploadFields, make([]byte, maxCompressedUploadBytes+1))
	if err != nil {
		t.Fatalf("failed to make request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("expected 400 for oversized upload, got %d", resp.StatusCode)
	}
}

func TestObjectExists_WhenObjectDoesNotExist_ThenShouldReturnFalse(t *testing.T) {
	skipIfShort(t)

	gw := NewS3PasteStorageGateway(testS3Client, s3.NewPresignClient(testS3Client), testBucketName, testEndpoint)

	nonExistentUrl := fmt.Sprintf("%s/%s/paste/does-not-exist.txt", testEndpoint, testBucketName)
	exists, err := gw.ObjectExists(nonExistentUrl)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if exists {
		t.Error("expected false for non-existent object, got true")
	}
}

func TestObjectExists_WhenObjectExists_ThenShouldReturnTrue(t *testing.T) {
	skipIfShort(t)

	gw := NewS3PasteStorageGateway(testS3Client, s3.NewPresignClient(testS3Client), testBucketName, testEndpoint)

	objectUrl, err := gw.Upload("existsCheck01", "hello world")
	if err != nil {
		t.Fatalf("unexpected error uploading: %v", err)
	}

	exists, err := gw.ObjectExists(objectUrl)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !exists {
		t.Error("expected true for existing object, got false")
	}
}

func TestCloneObject_WhenSourceExists_ThenShouldReturnFinalUrlAndObjectShouldBeAccessible(t *testing.T) {
	skipIfShort(t)

	gw := NewS3PasteStorageGateway(testS3Client, s3.NewPresignClient(testS3Client), testBucketName, testEndpoint)

	sourceUrl, err := gw.Upload("cloneSource01", "some content")
	if err != nil {
		t.Fatalf("unexpected error uploading: %v", err)
	}

	finalUrl, err := gw.CloneObject(sourceUrl, "cloneCode01")

	if err != nil {
		t.Fatalf("unexpected error cloning: %v", err)
	}

	expected := fmt.Sprintf("%s/%s/paste/final/cloneCode01.txt", testEndpoint, testBucketName)
	if finalUrl != expected {
		t.Errorf("expected final URL %q, got %q", expected, finalUrl)
	}

	exists, err := gw.ObjectExists(finalUrl)
	if err != nil {
		t.Fatalf("unexpected error checking existence of clone: %v", err)
	}
	if !exists {
		t.Error("expected cloned object to exist at final URL")
	}
}

func TestDeleteObject_WhenObjectExists_ThenShouldRemoveIt(t *testing.T) {
	skipIfShort(t)

	gw := NewS3PasteStorageGateway(testS3Client, s3.NewPresignClient(testS3Client), testBucketName, testEndpoint)

	objectUrl, err := gw.Upload("deleteTest01", "to be deleted")
	if err != nil {
		t.Fatalf("unexpected error uploading: %v", err)
	}

	if err := gw.DeleteObject(objectUrl); err != nil {
		t.Fatalf("unexpected error deleting: %v", err)
	}

	exists, err := gw.ObjectExists(objectUrl)
	if err != nil {
		t.Fatalf("unexpected error checking existence: %v", err)
	}
	if exists {
		t.Error("expected object to be deleted, but it still exists")
	}
}

func TestUpdateObjectTags_WhenCalled_ThenShouldSetLinkedTagAndExpirationType(t *testing.T) {
	skipIfShort(t)

	gw := NewS3PasteStorageGateway(testS3Client, s3.NewPresignClient(testS3Client), testBucketName, testEndpoint)

	objectUrl, err := gw.Upload("aB3x9Z1q", "Hello, World!")
	if err != nil {
		t.Fatalf("unexpected error uploading object: %v", err)
	}

	if err := gw.UpdateObjectTags(objectUrl, pasteEnums.ONE_DAY); err != nil {
		t.Fatalf("unexpected error updating tags: %v", err)
	}

	prefix := fmt.Sprintf("%s/%s/", testEndpoint, testBucketName)
	key := strings.TrimPrefix(objectUrl, prefix)

	tagging, err := testS3Client.GetObjectTagging(context.Background(), &s3.GetObjectTaggingInput{
		Bucket: aws.String(testBucketName),
		Key:    aws.String(key),
	})
	if err != nil {
		t.Fatalf("failed to get object tagging: %v", err)
	}

	tags := make(map[string]string, len(tagging.TagSet))
	for _, tag := range tagging.TagSet {
		tags[aws.ToString(tag.Key)] = aws.ToString(tag.Value)
	}

	if tags["status"] != "linked" {
		t.Errorf("expected tag status=linked, got %q", tags["status"])
	}
	if tags["expiration-type"] != "ONE_DAY" {
		t.Errorf("expected tag expiration-type=ONE_DAY, got %q", tags["expiration-type"])
	}
}
