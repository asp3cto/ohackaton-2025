package images

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

type API interface {
	ByHotelID(ctx context.Context, id int) (io.ReadCloser, error)
	Upload(ctx context.Context, id int, r io.Reader) error
}

var _ API = (*Client)(nil)

type Client struct {
	m      *minio.Client
	bucket string
}

func NewClient(ctx context.Context, endpoint string, id string, key string, bucket string) (*Client, error) {
	m, err := minio.New(endpoint, &minio.Options{
		Creds: credentials.NewStaticV4(id, key, ""),
	})
	if err != nil {
		return nil, fmt.Errorf("images client: %w", err)
	}

	exists, err := m.BucketExists(ctx, bucket)
	if err != nil {
		return nil, fmt.Errorf("checking s3 connection: %w", err)
	}

	if !exists {
		err = m.MakeBucket(ctx, bucket, minio.MakeBucketOptions{})
		if err != nil {
			return nil, fmt.Errorf("creating bucket: %w", err)
		}
	}

	return &Client{m: m, bucket: bucket}, nil
}

var ErrImageNotFound = fmt.Errorf("image not found")

func (c *Client) ByHotelID(ctx context.Context, id int) (io.ReadCloser, error) {
	name := fmt.Sprintf("%d.jpg", id)

	_, err := c.m.StatObject(ctx, c.bucket, name, minio.StatObjectOptions{})
	if err != nil {
		return nil, errors.Join(ErrImageNotFound, err)
	}

	res, err := c.m.GetObject(
		ctx,
		c.bucket,
		fmt.Sprintf("%d.jpg", id),
		minio.GetObjectOptions{},
	)
	if err != nil {
		return nil, fmt.Errorf("images by hotel id: %w", err)
	}

	return res, nil
}

func (c *Client) Upload(ctx context.Context, id int, r io.Reader) error {
	name := fmt.Sprintf("%d.jpg", id)

	_, err := c.m.PutObject(ctx, c.bucket, name, r, -1, minio.PutObjectOptions{
		ContentType: "image/jpeg",
	})
	if err != nil {
		return fmt.Errorf("uploading image: %w", err)
	}

	return nil
}
