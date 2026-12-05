package media

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/aws/smithy-go"
)

type S3 struct {
	client         *s3.Client
	bucket, prefix string
}

func NewS3(ctx context.Context, region, bucket, prefix string) (*S3, error) {
	if region == "" || bucket == "" || prefix == "" || strings.Contains(prefix, "..") || strings.ContainsAny(prefix, "\\\r\n") || strings.HasPrefix(prefix, "/") {
		return nil, errors.New("set AWS_REGION, S3_BUCKET and a dedicated S3_PREFIX")
	}
	cfg, err := awsconfig.LoadDefaultConfig(ctx, awsconfig.WithRegion(region))
	if err != nil {
		return nil, errors.New("could not load AWS configuration")
	}
	return &S3{client: s3.NewFromConfig(cfg), bucket: bucket, prefix: strings.TrimRight(prefix, "/") + "/"}, nil
}

// Check refuses buckets that could publish images or retain deleted photo versions.
// A dedicated unversioned bucket provides permanent, retryable object deletion.
func (s *S3) Check(ctx context.Context) error {
	block, err := s.client.GetPublicAccessBlock(ctx, &s3.GetPublicAccessBlockInput{Bucket: aws.String(s.bucket)})
	if err != nil {
		return errors.New("cannot inspect S3 public-access settings; check bucket, region and IAM permissions")
	}
	b := block.PublicAccessBlockConfiguration
	if b == nil || !aws.ToBool(b.BlockPublicAcls) || !aws.ToBool(b.IgnorePublicAcls) || !aws.ToBool(b.BlockPublicPolicy) || !aws.ToBool(b.RestrictPublicBuckets) {
		return errors.New("enable all four S3 Block Public Access settings")
	}
	v, err := s.client.GetBucketVersioning(ctx, &s3.GetBucketVersioningInput{Bucket: aws.String(s.bucket)})
	if err != nil {
		return errors.New("cannot inspect S3 versioning; check IAM permissions")
	}
	if v.Status != "" {
		return errors.New("use a dedicated S3 bucket with versioning never enabled so deleted photos are permanently removed")
	}
	return nil
}

func (s *S3) Put(ctx context.Context, key string, data []byte) error {
	if !validKey(key) {
		return ErrKey
	}
	sum := fmt.Sprintf("%x", sha256.Sum256(data))
	_, err := s.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket: aws.String(s.bucket), Key: aws.String(s.prefix + key), Body: bytes.NewReader(data),
		ContentType: aws.String("image/jpeg"), CacheControl: aws.String("private, no-store"),
		IfNoneMatch: aws.String("*"), ServerSideEncryption: types.ServerSideEncryptionAes256,
		Metadata: map[string]string{"sha256": sum},
	})
	return err
}

func (s *S3) Open(ctx context.Context, key string) (io.ReadCloser, error) {
	if !validKey(key) {
		return nil, ErrKey
	}
	res, err := s.client.GetObject(ctx, &s3.GetObjectInput{Bucket: aws.String(s.bucket), Key: aws.String(s.prefix + key)})
	if err != nil {
		var apiErr smithy.APIError
		if errors.As(err, &apiErr) && (apiErr.ErrorCode() == "NoSuchKey" || apiErr.ErrorCode() == "NotFound") {
			return nil, fs.ErrNotExist
		}
		return nil, err
	}
	return res.Body, nil
}

func (s *S3) Delete(ctx context.Context, key string) error {
	if !validKey(key) {
		return ErrKey
	}
	_, err := s.client.DeleteObject(ctx, &s3.DeleteObjectInput{Bucket: aws.String(s.bucket), Key: aws.String(s.prefix + key)})
	return err
}

func (s *S3) List(ctx context.Context, visit func(Object) error) error {
	pages := s3.NewListObjectsV2Paginator(s.client, &s3.ListObjectsV2Input{Bucket: aws.String(s.bucket), Prefix: aws.String(s.prefix)})
	for pages.HasMorePages() {
		page, err := pages.NextPage(ctx)
		if err != nil {
			return err
		}
		for _, item := range page.Contents {
			full := aws.ToString(item.Key)
			if !strings.HasPrefix(full, s.prefix) {
				continue
			}
			key := strings.TrimPrefix(full, s.prefix)
			if !validKey(key) || item.LastModified == nil {
				continue
			}
			if err := visit(Object{Key: key, Modified: *item.LastModified}); err != nil {
				return err
			}
		}
	}
	return nil
}
