package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"mime"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"path/filepath"
	"strings"
	"time"
)

type FaceAuthService interface {
	Enroll(ctx context.Context, personID string, image []byte, filename string, contentType string) error
	Identify(ctx context.Context, image []byte, filename string, contentType string) (string, error)
}

type faceAuthService struct {
	baseURL string
	client  *http.Client
}

type faceIdentifyResponse struct {
	Decision  string `json:"decision"`
	BestMatch *struct {
		PersonID string `json:"person_id"`
	} `json:"best_match"`
}

type faceErrorResponse struct {
	Detail  string `json:"detail"`
	Message string `json:"message"`
}

func NewFaceAuthService(baseURL string) FaceAuthService {
	return &faceAuthService{
		baseURL: strings.TrimRight(baseURL, "/"),
		client:  &http.Client{Timeout: 20 * time.Second},
	}
}

func (s *faceAuthService) Enroll(ctx context.Context, personID string, image []byte, filename string, contentType string) error {
	log.Printf("face enroll start base_url=%s person_id=%s filename=%s", s.baseURL, personID, filename)
	resp, err := s.sendMultipartRequest(
		ctx,
		http.MethodPost,
		"/v1/enroll",
		"image",
		filename,
		contentType,
		image,
		map[string]string{"person_id": personID},
	)
	if err != nil {
		log.Printf("face enroll primary request error path=/v1/enroll err=%v", err)
		return err
	}
	defer resp.Body.Close()
	log.Printf("face enroll primary response path=/v1/enroll status=%d", resp.StatusCode)

	if resp.StatusCode == http.StatusNotFound {
		_ = resp.Body.Close()
		log.Printf("face enroll fallback path=/register")
		resp, err = s.sendMultipartRequest(
			ctx,
			http.MethodPost,
			"/register",
			"photo",
			filename,
			contentType,
			image,
			map[string]string{"user_id": personID},
		)
		if err != nil {
			log.Printf("face enroll fallback request error path=/register err=%v", err)
			return err
		}
		defer resp.Body.Close()
		log.Printf("face enroll fallback response path=/register status=%d", resp.StatusCode)
	}

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		log.Printf("face enroll success person_id=%s status=%d", personID, resp.StatusCode)
		return nil
	}

	log.Printf("face enroll failed person_id=%s status=%d", personID, resp.StatusCode)
	return fmt.Errorf("face enroll failed: %s", parseFaceServiceError(resp))
}

func (s *faceAuthService) Identify(ctx context.Context, image []byte, filename string, contentType string) (string, error) {
	log.Printf("face identify start base_url=%s filename=%s", s.baseURL, filename)
	resp, err := s.sendMultipartRequest(
		ctx,
		http.MethodPost,
		"/v1/identify",
		"image",
		filename,
		contentType,
		image,
		nil,
	)
	if err != nil {
		log.Printf("face identify primary request error path=/v1/identify err=%v", err)
		return "", err
	}
	defer resp.Body.Close()
	log.Printf("face identify primary response path=/v1/identify status=%d", resp.StatusCode)

	if resp.StatusCode == http.StatusNotFound {
		_ = resp.Body.Close()
		log.Printf("face identify fallback path=/identify")
		resp, err = s.sendMultipartRequest(
			ctx,
			http.MethodPost,
			"/identify",
			"photo",
			filename,
			contentType,
			image,
			nil,
		)
		if err != nil {
			log.Printf("face identify fallback request error path=/identify err=%v", err)
			return "", err
		}
		defer resp.Body.Close()
		log.Printf("face identify fallback response path=/identify status=%d", resp.StatusCode)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		log.Printf("face identify failed status=%d", resp.StatusCode)
		return "", fmt.Errorf("face identify failed: %s", parseFaceServiceError(resp))
	}

	var payload faceIdentifyResponse
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		log.Printf("face identify decode error err=%v", err)
		return "", fmt.Errorf("failed to decode face identify response: %w", err)
	}
	if payload.Decision != "match" || payload.BestMatch == nil || payload.BestMatch.PersonID == "" {
		log.Printf("face identify no match decision=%s", payload.Decision)
		return "", nil
	}
	log.Printf("face identify success person_id=%s", payload.BestMatch.PersonID)
	return payload.BestMatch.PersonID, nil
}

func (s *faceAuthService) sendMultipartRequest(
	ctx context.Context,
	method string,
	path string,
	fileField string,
	filename string,
	contentType string,
	image []byte,
	fields map[string]string,
) (*http.Response, error) {
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	for key, value := range fields {
		if err := writer.WriteField(key, value); err != nil {
			return nil, fmt.Errorf("failed to write multipart field %s: %w", key, err)
		}
	}

	part, err := createFormFileWithContentType(writer, fileField, filename, contentType)
	if err != nil {
		return nil, fmt.Errorf("failed to create multipart file: %w", err)
	}
	if _, err := part.Write(image); err != nil {
		return nil, fmt.Errorf("failed to write multipart file: %w", err)
	}
	if err := writer.Close(); err != nil {
		return nil, fmt.Errorf("failed to finalize multipart payload: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, method, s.baseURL+path, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("face service request failed: %w", err)
	}
	return resp, nil
}

func createFormFileWithContentType(writer *multipart.Writer, fieldName string, filename string, contentType string) (io.Writer, error) {
	if contentType == "" {
		contentType = mime.TypeByExtension(strings.ToLower(filepath.Ext(filename)))
	}
	if contentType == "" {
		contentType = "image/jpeg"
	}

	header := make(textproto.MIMEHeader)
	header.Set("Content-Disposition", fmt.Sprintf(`form-data; name="%s"; filename="%s"`, fieldName, filename))
	header.Set("Content-Type", contentType)
	return writer.CreatePart(header)
}

func parseFaceServiceError(resp *http.Response) string {
	payload, err := io.ReadAll(resp.Body)
	if err != nil || len(payload) == 0 {
		return resp.Status
	}

	var apiError faceErrorResponse
	if err := json.Unmarshal(payload, &apiError); err == nil {
		if apiError.Message != "" {
			return apiError.Message
		}
		if apiError.Detail != "" {
			return apiError.Detail
		}
	}

	return string(payload)
}
