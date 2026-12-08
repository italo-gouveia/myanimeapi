package services

import (
	"bytes"
	"context"
	"mime/multipart"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func makeTestFileHeader(t *testing.T, filename, content string) *multipart.FileHeader {
	t.Helper()
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	fw, err := w.CreateFormFile("file", filename)
	require.NoError(t, err)
	_, err = fw.Write([]byte(content))
	require.NoError(t, err)
	_ = w.Close()

	r := multipart.NewReader(&buf, w.Boundary())
	form, err := r.ReadForm(1 << 20)
	require.NoError(t, err)
	files := form.File["file"]
	require.NotEmpty(t, files)
	return files[0]
}

func TestSanitizeFilename_Normal(t *testing.T) {
	assert.Equal(t, "photo.jpg", sanitizeFilename("photo.jpg"))
}

func TestSanitizeFilename_PathTraversal(t *testing.T) {
	result := sanitizeFilename("../../etc/passwd")
	assert.Equal(t, "passwd", result)
}

func TestSanitizeFilename_NestedPath(t *testing.T) {
	result := sanitizeFilename("uploads/subdir/image.png")
	assert.Equal(t, "image.png", result)
}

func TestNewLocalStorageStrategy_Success(t *testing.T) {
	dir := t.TempDir()
	svc, err := NewLocalStorageStrategy(dir, "http://localhost:8080")
	require.NoError(t, err)
	assert.NotNil(t, svc)

	uploadDir := filepath.Join(dir, "uploads")
	_, statErr := os.Stat(uploadDir)
	assert.NoError(t, statErr)
}

func TestLocalStorageStrategy_GetBaseURL(t *testing.T) {
	dir := t.TempDir()
	svc, err := NewLocalStorageStrategy(dir, "http://cdn.example.com")
	require.NoError(t, err)
	assert.Equal(t, "http://cdn.example.com", svc.GetBaseURL())
}

func TestStorageService_GetBaseURL(t *testing.T) {
	mock := &mockStorageSvc{}
	mock.On("GetBaseURL").Return("http://storage.example.com")

	svc := NewStorageService(mock)
	assert.Equal(t, "http://storage.example.com", svc.GetBaseURL())
	mock.AssertExpectations(t)
}

func TestStorageService_SaveFile(t *testing.T) {
	mock := &mockStorageSvc{}
	fh := makeTestFileHeader(t, "test.jpg", "content")
	mock.On("SaveFile", fh, "images").Return("http://cdn.example.com/images/test.jpg", nil)

	svc := NewStorageService(mock)
	url, err := svc.SaveFile(fh, "images")
	require.NoError(t, err)
	assert.Equal(t, "http://cdn.example.com/images/test.jpg", url)
	mock.AssertExpectations(t)
}

func TestStorageService_DeleteFile(t *testing.T) {
	mock := &mockStorageSvc{}
	ctx := context.Background()
	mock.On("DeleteFile", ctx, "http://storage.example.com/img.jpg").Return(nil)

	svc := NewStorageService(mock)
	err := svc.DeleteFile(ctx, "http://storage.example.com/img.jpg")
	require.NoError(t, err)
	mock.AssertExpectations(t)
}

func TestLocalStorageStrategy_DeleteFile_Success(t *testing.T) {
	dir := t.TempDir()
	svc, err := NewLocalStorageStrategy(dir, "http://localhost:8080")
	require.NoError(t, err)

	// Create a real file inside the upload dir
	uploadDir := filepath.Join(dir, "uploads")
	filePath := filepath.Join(uploadDir, "test.jpg")
	require.NoError(t, os.WriteFile(filePath, []byte("data"), 0644))

	fileURL := "http://localhost:8080/uploads/test.jpg"
	err = svc.DeleteFile(context.Background(), fileURL)
	require.NoError(t, err)

	_, statErr := os.Stat(filePath)
	assert.True(t, os.IsNotExist(statErr))
}

func TestLocalStorageStrategy_DeleteFile_NotExist(t *testing.T) {
	dir := t.TempDir()
	svc, err := NewLocalStorageStrategy(dir, "http://localhost:8080")
	require.NoError(t, err)

	err = svc.DeleteFile(context.Background(), "http://localhost:8080/uploads/ghost.jpg")
	assert.Error(t, err)
}

func TestNewLocalStorageStrategy_MkdirFails(t *testing.T) {
	dir := t.TempDir()
	// Place a file where the uploads/ directory should be, causing MkdirAll to fail
	uploadPath := filepath.Join(dir, "uploads")
	require.NoError(t, os.WriteFile(uploadPath, []byte("blocker"), 0644))

	_, err := NewLocalStorageStrategy(dir, "http://localhost:8080")
	assert.Error(t, err)
}

func TestLocalStorageStrategy_SaveFile_Success(t *testing.T) {
	dir := t.TempDir()
	svc, err := NewLocalStorageStrategy(dir, "http://localhost:8080")
	require.NoError(t, err)

	fh := makeTestFileHeader(t, "photo.jpg", "fake image data")
	url, err := svc.SaveFile(fh, "images")
	require.NoError(t, err)
	assert.Contains(t, url, "http://localhost:8080")
	assert.Contains(t, url, "photo.jpg")

	// Verify the file actually exists on disk
	savedPath := filepath.Join(dir, "uploads", "images", "photo.jpg")
	_, statErr := os.Stat(savedPath)
	assert.NoError(t, statErr)
}

func TestLocalStorageStrategy_SaveFile_TooLarge(t *testing.T) {
	dir := t.TempDir()
	svc, err := NewLocalStorageStrategy(dir, "http://localhost:8080")
	require.NoError(t, err)

	fh := makeTestFileHeader(t, "big.jpg", "small content")
	fh.Size = 11 << 20 // 11 MB — over the 10 MB limit

	_, err = svc.SaveFile(fh, "images")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "10 MB")
}

func TestLocalStorageStrategy_SaveFile_PathTraversal(t *testing.T) {
	dir := t.TempDir()
	svc, err := NewLocalStorageStrategy(dir, "http://localhost:8080")
	require.NoError(t, err)

	fh := makeTestFileHeader(t, "../../etc/passwd", "malicious content")
	url, err := svc.SaveFile(fh, "images")
	require.NoError(t, err)
	// Filename should be sanitized to just "passwd"
	assert.Contains(t, url, "passwd")
	assert.NotContains(t, url, "..")
}
