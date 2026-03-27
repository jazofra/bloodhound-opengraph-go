package opengraph

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Client is a BloodHound API client with HMAC-SHA256 authentication.
type Client struct {
	URL        string
	KeyID      string
	KeySecret  string
	HTTPClient *http.Client
}

// NewClient creates a new BloodHound API client.
func NewClient(url, keyID, keySecret string) *Client {
	url = strings.TrimRight(url, "/")
	return &Client{
		URL:       url,
		KeyID:     keyID,
		KeySecret: keySecret,
		HTTPClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// Do performs an HTTP request with HMAC-SHA256 authentication.
func (c *Client) Do(req *http.Request) (*http.Response, error) {
	if err := c.signRequest(req); err != nil {
		return nil, err
	}
	return c.HTTPClient.Do(req)
}

// GetDomainMap retrieves domains from BloodHound and returns a map of NetBIOS -> FQDN.
func (c *Client) GetDomainMap() (map[string]string, error) {
	req, err := http.NewRequest("GET", c.URL+"/api/v2/available-domains", nil)
	if err != nil {
		return nil, err
	}

	resp, err := c.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("list available domains: status %d: %s", resp.StatusCode, string(body))
	}

	var apiResponse struct {
		Data []struct {
			Name string `json:"name"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&apiResponse); err != nil {
		return nil, err
	}

	domainMap := make(map[string]string)
	for _, d := range apiResponse.Data {
		fqdn := strings.ToUpper(d.Name)
		parts := strings.Split(fqdn, ".")
		if len(parts) > 0 {
			domainMap[parts[0]] = fqdn
		}
	}

	return domainMap, nil
}

// GetComputerMap fetches computers from BloodHound and returns a map of hostname -> objectid.
func (c *Client) GetComputerMap(domains []string) (map[string]string, error) {
	computerMap := make(map[string]string)

	for _, domain := range domains {
		skip := 0
		limit := 1000

		for {
			searchURL := fmt.Sprintf("%s/api/v2/search?q=.%s&limit=%d&skip=%d",
				c.URL, strings.ToLower(domain), limit, skip)
			req, err := http.NewRequest("GET", searchURL, nil)
			if err != nil {
				return nil, err
			}

			resp, err := c.Do(req)
			if err != nil {
				return nil, fmt.Errorf("search computers for domain %s: %w", domain, err)
			}

			if resp.StatusCode != http.StatusOK {
				body, _ := io.ReadAll(resp.Body)
				resp.Body.Close()
				return nil, fmt.Errorf("search computers for domain %s: status %d: %s", domain, resp.StatusCode, string(body))
			}

			var searchResponse struct {
				Data []struct {
					ObjectID string `json:"objectid"`
					Type     string `json:"type"`
					Name     string `json:"name"`
				} `json:"data"`
			}
			if err := json.NewDecoder(resp.Body).Decode(&searchResponse); err != nil {
				resp.Body.Close()
				return nil, fmt.Errorf("decode search response for domain %s: %w", domain, err)
			}
			resp.Body.Close()

			if len(searchResponse.Data) == 0 {
				break
			}

			for _, item := range searchResponse.Data {
				if item.Type == "Computer" && strings.HasSuffix(strings.ToUpper(item.Name), strings.ToUpper(domain)) {
					name := strings.ToUpper(item.Name)
					hostname := strings.Split(name, ".")[0]
					computerMap[hostname] = item.ObjectID
					computerMap[name] = item.ObjectID
				}
			}

			if len(searchResponse.Data) < limit {
				break
			}
			skip += limit
		}
	}

	return computerMap, nil
}

// UploadGraph uploads a Payload directly to the BloodHound file upload API.
func (c *Client) UploadGraph(payload *Payload) error {
	data, err := payload.JSON()
	if err != nil {
		return fmt.Errorf("marshal payload: %w", err)
	}

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("file", "graph.json")
	if err != nil {
		return err
	}
	if _, err := part.Write(data); err != nil {
		return err
	}
	if err := writer.Close(); err != nil {
		return err
	}

	req, err := http.NewRequest("POST", c.URL+"/api/v2/file-upload", &body)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())

	resp, err := c.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusAccepted {
		respBody, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("upload graph: status %d: %s", resp.StatusCode, string(respBody))
	}

	return nil
}

// UploadFile uploads a .json or .zip file to the BloodHound file upload API.
func (c *Client) UploadFile(filePath string) error {
	f, err := os.Open(filePath)
	if err != nil {
		return err
	}
	defer f.Close()

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("file", filepath.Base(filePath))
	if err != nil {
		return err
	}
	if _, err := io.Copy(part, f); err != nil {
		return err
	}
	if err := writer.Close(); err != nil {
		return err
	}

	req, err := http.NewRequest("POST", c.URL+"/api/v2/file-upload", &body)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())

	resp, err := c.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusAccepted {
		respBody, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("upload file: status %d: %s", resp.StatusCode, string(respBody))
	}

	return nil
}

// signRequest signs an HTTP request using the BloodHound HMAC-SHA256 scheme.
//
// Scheme:
//
//	H1 = HMAC(secret, method + uri)
//	H2 = HMAC(H1, timestamp[:13])
//	H3 = HMAC(H2, body)
//	Signature = base64(H3)
func (c *Client) signRequest(req *http.Request) error {
	ts := time.Now().Format(time.RFC3339)

	uri := req.URL.Path
	if req.URL.RawQuery != "" {
		uri += "?" + req.URL.RawQuery
	}

	// H1 = HMAC(secret, method + uri)
	h1 := hmac.New(sha256.New, []byte(c.KeySecret))
	h1.Write([]byte(req.Method + uri))
	d1 := h1.Sum(nil)

	// H2 = HMAC(H1, timestamp[:13])
	if len(ts) < 13 {
		return fmt.Errorf("timestamp format error")
	}
	h2 := hmac.New(sha256.New, d1)
	h2.Write([]byte(ts[:13]))
	d2 := h2.Sum(nil)

	// H3 = HMAC(H2, body)
	var d3 []byte
	if req.Body != nil {
		bodyBytes, err := io.ReadAll(req.Body)
		if err != nil {
			return err
		}
		req.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))

		h3 := hmac.New(sha256.New, d2)
		h3.Write(bodyBytes)
		d3 = h3.Sum(nil)
	} else {
		h3 := hmac.New(sha256.New, d2)
		d3 = h3.Sum(nil)
	}

	signature := base64.StdEncoding.EncodeToString(d3)

	req.Header.Set("Authorization", fmt.Sprintf("bhesignature %s", c.KeyID))
	req.Header.Set("RequestDate", ts)
	req.Header.Set("Signature", signature)

	return nil
}
