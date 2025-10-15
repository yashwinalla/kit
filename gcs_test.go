package gcs

import (
	"bytes"
	"context"
	"errors"
	"io"
	"testing"
	"time"
)

type mockGCS struct {
	WriteFileFunc           func(ctx context.Context, fileID string, data []byte, contentType string) (string, error)
	WriteFileFromReaderFunc func(ctx context.Context, fileID string, reader io.Reader, contentType string) (string, error)
	GetPresignedURLFunc     func(ctx context.Context, fileID string, expiration time.Duration) (string, error)
	FileExistsFunc          func(ctx context.Context, fileID string) (bool, error)
	DeleteFileFunc          func(ctx context.Context, fileID string) error
}

func (m *mockGCS) WriteFile(ctx context.Context, fileID string, data []byte, contentType string) (string, error) {
	return m.WriteFileFunc(ctx, fileID, data, contentType)
}
func (m *mockGCS) WriteFileFromReader(ctx context.Context, fileID string, reader io.Reader, contentType string) (string, error) {
	return m.WriteFileFromReaderFunc(ctx, fileID, reader, contentType)
}
func (m *mockGCS) GetPresignedURL(ctx context.Context, fileID string, expiration time.Duration) (string, error) {
	return m.GetPresignedURLFunc(ctx, fileID, expiration)
}
func (m *mockGCS) FileExists(ctx context.Context, fileID string) (bool, error) {
	return m.FileExistsFunc(ctx, fileID)
}
func (m *mockGCS) DeleteFile(ctx context.Context, fileID string) error {
	return m.DeleteFileFunc(ctx, fileID)
}

func TestWriteFile_Success(t *testing.T) {
	mock := &mockGCS{
		WriteFileFunc: func(ctx context.Context, fileID string, data []byte, contentType string) (string, error) {
			if fileID != "test.txt" {
				t.Errorf("unexpected fileID: %s", fileID)
			}
			if !bytes.Equal(data, []byte("hello")) {
				t.Errorf("unexpected data: %s", data)
			}
			if contentType != "text/plain" {
				t.Errorf("unexpected contentType: %s", contentType)
			}
			return fileID, nil
		},
	}
	err := func(gcs GCS) error {
		_, err := gcs.WriteFile(context.Background(), "test.txt", []byte("hello"), "text/plain")
		return err
	}(mock)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestWriteFile_Error(t *testing.T) {
	mock := &mockGCS{
		WriteFileFunc: func(ctx context.Context, fileID string, data []byte, contentType string) (string, error) {
			return "", errors.New("write error")
		},
	}
	err := func(gcs GCS) error {
		_, err := gcs.WriteFile(context.Background(), "test.txt", []byte("hello"), "text/plain")
		return err
	}(mock)
	if err == nil || err.Error() != "write error" {
		t.Errorf("expected write error, got: %v", err)
	}
}

func TestGetPresignedURL_Error(t *testing.T) {
	mock := &mockGCS{
		GetPresignedURLFunc: func(ctx context.Context, fileID string, expiration time.Duration) (string, error) {
			return "", errors.New("signed url error")
		},
	}
	_, err := mock.GetPresignedURL(context.Background(), "file.txt", time.Minute)
	if err == nil || err.Error() != "signed url error" {
		t.Errorf("expected signed url error, got: %v", err)
	}
}

func TestWriteFileFromReader_Success(t *testing.T) {
	mock := &mockGCS{
		WriteFileFromReaderFunc: func(ctx context.Context, fileID string, reader io.Reader, contentType string) (string, error) {
			buf := new(bytes.Buffer)
			_, err := io.Copy(buf, reader)
			if err != nil {
				return "", err
			}
			if fileID != "test.txt" {
				t.Errorf("unexpected fileID: %s", fileID)
			}
			if buf.String() != "hello" {
				t.Errorf("unexpected data: %s", buf.String())
			}
			if contentType != "text/plain" {
				t.Errorf("unexpected contentType: %s", contentType)
			}
			return fileID, nil
		},
	}
	err := func(gcs GCS) error {
		_, err := gcs.WriteFileFromReader(context.Background(), "test.txt", bytes.NewReader([]byte("hello")), "text/plain")
		return err
	}(mock)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestWriteFileFromReader_Error(t *testing.T) {
	mock := &mockGCS{
		WriteFileFromReaderFunc: func(ctx context.Context, fileID string, reader io.Reader, contentType string) (string, error) {
			return "", errors.New("reader error")
		},
	}
	err := func(gcs GCS) error {
		_, err := gcs.WriteFileFromReader(context.Background(), "test.txt", bytes.NewReader([]byte("fail")), "text/plain")
		return err
	}(mock)
	if err == nil || err.Error() != "reader error" {
		t.Errorf("expected reader error, got: %v", err)
	}
}

func TestFileExists_Exists(t *testing.T) {
	mock := &mockGCS{
		FileExistsFunc: func(ctx context.Context, fileID string) (bool, error) {
			if fileID != "exists.txt" {
				t.Errorf("unexpected fileID: %s", fileID)
			}
			return true, nil
		},
	}
	exists, err := mock.FileExists(context.Background(), "exists.txt")
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if !exists {
		t.Error("expected file to exist")
	}
}

func TestFileExists_NotExists(t *testing.T) {
	mock := &mockGCS{
		FileExistsFunc: func(ctx context.Context, fileID string) (bool, error) {
			return false, nil
		},
	}
	exists, err := mock.FileExists(context.Background(), "notfound.txt")
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if exists {
		t.Error("expected file to not exist")
	}
}

func TestFileExists_Error(t *testing.T) {
	mock := &mockGCS{
		FileExistsFunc: func(ctx context.Context, fileID string) (bool, error) {
			return false, errors.New("exists error")
		},
	}
	exists, err := mock.FileExists(context.Background(), "err.txt")
	if err == nil || err.Error() != "exists error" {
		t.Errorf("expected exists error, got: %v", err)
	}
	if exists {
		t.Error("expected file to not exist on error")
	}
}

func TestDeleteFile_Success(t *testing.T) {
	mock := &mockGCS{
		DeleteFileFunc: func(ctx context.Context, fileID string) error {
			if fileID != "delete.txt" {
				t.Errorf("unexpected fileID: %s", fileID)
			}
			return nil
		},
	}
	err := mock.DeleteFile(context.Background(), "delete.txt")
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestDeleteFile_Error(t *testing.T) {
	mock := &mockGCS{
		DeleteFileFunc: func(ctx context.Context, fileID string) error {
			return errors.New("delete error")
		},
	}
	err := mock.DeleteFile(context.Background(), "fail.txt")
	if err == nil || err.Error() != "delete error" {
		t.Errorf("expected delete error, got: %v", err)
	}
}
