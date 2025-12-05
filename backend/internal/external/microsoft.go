package external

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// MSGraphClient handles OneDrive and SharePoint file access via Microsoft Graph API
type MSGraphClient struct {
	clientID     string
	clientSecret string
	tenantID     string
	httpClient   *http.Client
}

type MSTokenResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int    `json:"expires_in"`
}

type DriveItem struct {
	ID               string    `json:"id"`
	Name             string    `json:"name"`
	Size             int64     `json:"size"`
	MimeType         string    `json:"mimeType,omitempty"`
	WebURL           string    `json:"webUrl"`
	DownloadURL      string    `json:"@microsoft.graph.downloadUrl,omitempty"`
	CreatedDateTime  time.Time `json:"createdDateTime"`
	ModifiedDateTime time.Time `json:"lastModifiedDateTime"`
	File             *struct {
		MimeType string `json:"mimeType"`
	} `json:"file,omitempty"`
	Folder *struct {
		ChildCount int `json:"childCount"`
	} `json:"folder,omitempty"`
}

type DriveItemsResponse struct {
	Value    []DriveItem `json:"value"`
	NextLink string      `json:"@odata.nextLink,omitempty"`
}

type SharePointSite struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	DisplayName string `json:"displayName"`
	WebURL      string `json:"webUrl"`
}

type SharePointSitesResponse struct {
	Value []SharePointSite `json:"value"`
}

func NewMSGraphClient(clientID, clientSecret, tenantID string) *MSGraphClient {
	return &MSGraphClient{
		clientID:     clientID,
		clientSecret: clientSecret,
		tenantID:     tenantID,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// GetAppToken gets an application token (client credentials flow) for app-only access
func (c *MSGraphClient) GetAppToken(ctx context.Context) (string, error) {
	tokenURL := fmt.Sprintf("https://login.microsoftonline.com/%s/oauth2/v2.0/token", c.tenantID)

	data := url.Values{}
	data.Set("client_id", c.clientID)
	data.Set("client_secret", c.clientSecret)
	data.Set("scope", "https://graph.microsoft.com/.default")
	data.Set("grant_type", "client_credentials")

	req, err := http.NewRequestWithContext(ctx, "POST", tokenURL, strings.NewReader(data.Encode()))
	if err != nil {
		return "", fmt.Errorf("create token request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("token request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("token request failed: %s - %s", resp.Status, string(body))
	}

	var tokenResp MSTokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&tokenResp); err != nil {
		return "", fmt.Errorf("decode token response: %w", err)
	}

	return tokenResp.AccessToken, nil
}

// GetUserToken exchanges an authorization code for a user token (delegated access)
func (c *MSGraphClient) GetUserToken(ctx context.Context, code, redirectURI string) (*MSTokenResponse, error) {
	tokenURL := fmt.Sprintf("https://login.microsoftonline.com/%s/oauth2/v2.0/token", c.tenantID)

	data := url.Values{}
	data.Set("client_id", c.clientID)
	data.Set("client_secret", c.clientSecret)
	data.Set("code", code)
	data.Set("redirect_uri", redirectURI)
	data.Set("grant_type", "authorization_code")
	data.Set("scope", "Files.Read.All Sites.Read.All offline_access")

	req, err := http.NewRequestWithContext(ctx, "POST", tokenURL, strings.NewReader(data.Encode()))
	if err != nil {
		return nil, fmt.Errorf("create token request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("token request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("token request failed: %s - %s", resp.Status, string(body))
	}

	var tokenResp MSTokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&tokenResp); err != nil {
		return nil, fmt.Errorf("decode token response: %w", err)
	}

	return &tokenResp, nil
}

// GetAuthURL generates the OAuth authorization URL
func (c *MSGraphClient) GetAuthURL(redirectURI, state string) string {
	params := url.Values{}
	params.Set("client_id", c.clientID)
	params.Set("response_type", "code")
	params.Set("redirect_uri", redirectURI)
	params.Set("scope", "Files.Read.All Sites.Read.All offline_access")
	params.Set("state", state)
	params.Set("response_mode", "query")

	return fmt.Sprintf("https://login.microsoftonline.com/%s/oauth2/v2.0/authorize?%s",
		c.tenantID, params.Encode())
}

// ListOneDriveFiles lists files from a user's OneDrive
func (c *MSGraphClient) ListOneDriveFiles(ctx context.Context, accessToken, folderPath string) ([]DriveItem, error) {
	endpoint := "https://graph.microsoft.com/v1.0/me/drive/root/children"
	if folderPath != "" && folderPath != "/" {
		endpoint = fmt.Sprintf("https://graph.microsoft.com/v1.0/me/drive/root:/%s:/children", url.PathEscape(folderPath))
	}

	return c.listDriveItems(ctx, accessToken, endpoint)
}

// ListSharePointSites lists SharePoint sites the user has access to
func (c *MSGraphClient) ListSharePointSites(ctx context.Context, accessToken string) ([]SharePointSite, error) {
	req, err := http.NewRequestWithContext(ctx, "GET",
		"https://graph.microsoft.com/v1.0/sites?search=*", nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("list sites request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("list sites failed: %s - %s", resp.Status, string(body))
	}

	var sitesResp SharePointSitesResponse
	if err := json.NewDecoder(resp.Body).Decode(&sitesResp); err != nil {
		return nil, fmt.Errorf("decode sites response: %w", err)
	}

	return sitesResp.Value, nil
}

// ListSharePointFiles lists files from a SharePoint site's document library
func (c *MSGraphClient) ListSharePointFiles(ctx context.Context, accessToken, siteID, folderPath string) ([]DriveItem, error) {
	endpoint := fmt.Sprintf("https://graph.microsoft.com/v1.0/sites/%s/drive/root/children", siteID)
	if folderPath != "" && folderPath != "/" {
		endpoint = fmt.Sprintf("https://graph.microsoft.com/v1.0/sites/%s/drive/root:/%s:/children",
			siteID, url.PathEscape(folderPath))
	}

	return c.listDriveItems(ctx, accessToken, endpoint)
}

func (c *MSGraphClient) listDriveItems(ctx context.Context, accessToken, endpoint string) ([]DriveItem, error) {
	var allItems []DriveItem

	for endpoint != "" {
		req, err := http.NewRequestWithContext(ctx, "GET", endpoint, nil)
		if err != nil {
			return nil, fmt.Errorf("create request: %w", err)
		}
		req.Header.Set("Authorization", "Bearer "+accessToken)

		resp, err := c.httpClient.Do(req)
		if err != nil {
			return nil, fmt.Errorf("list files request: %w", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			body, _ := io.ReadAll(resp.Body)
			return nil, fmt.Errorf("list files failed: %s - %s", resp.Status, string(body))
		}

		var itemsResp DriveItemsResponse
		if err := json.NewDecoder(resp.Body).Decode(&itemsResp); err != nil {
			return nil, fmt.Errorf("decode items response: %w", err)
		}

		allItems = append(allItems, itemsResp.Value...)
		endpoint = itemsResp.NextLink
	}

	return allItems, nil
}

// DownloadFile downloads a file from OneDrive or SharePoint
func (c *MSGraphClient) DownloadFile(ctx context.Context, accessToken, itemID string) (io.ReadCloser, string, error) {
	// First, get the download URL
	req, err := http.NewRequestWithContext(ctx, "GET",
		fmt.Sprintf("https://graph.microsoft.com/v1.0/me/drive/items/%s", itemID), nil)
	if err != nil {
		return nil, "", fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, "", fmt.Errorf("get item request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, "", fmt.Errorf("get item failed: %s - %s", resp.Status, string(body))
	}

	var item DriveItem
	if err := json.NewDecoder(resp.Body).Decode(&item); err != nil {
		return nil, "", fmt.Errorf("decode item response: %w", err)
	}

	if item.DownloadURL == "" {
		return nil, "", fmt.Errorf("no download URL available for item")
	}

	// Download the file content
	downloadReq, err := http.NewRequestWithContext(ctx, "GET", item.DownloadURL, nil)
	if err != nil {
		return nil, "", fmt.Errorf("create download request: %w", err)
	}

	downloadResp, err := c.httpClient.Do(downloadReq)
	if err != nil {
		return nil, "", fmt.Errorf("download request: %w", err)
	}

	if downloadResp.StatusCode != http.StatusOK {
		downloadResp.Body.Close()
		return nil, "", fmt.Errorf("download failed: %s", downloadResp.Status)
	}

	mimeType := ""
	if item.File != nil {
		mimeType = item.File.MimeType
	}

	return downloadResp.Body, mimeType, nil
}

// DownloadSharePointFile downloads a file from a SharePoint site
func (c *MSGraphClient) DownloadSharePointFile(ctx context.Context, accessToken, siteID, itemID string) (io.ReadCloser, string, error) {
	req, err := http.NewRequestWithContext(ctx, "GET",
		fmt.Sprintf("https://graph.microsoft.com/v1.0/sites/%s/drive/items/%s", siteID, itemID), nil)
	if err != nil {
		return nil, "", fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, "", fmt.Errorf("get item request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, "", fmt.Errorf("get item failed: %s - %s", resp.Status, string(body))
	}

	var item DriveItem
	if err := json.NewDecoder(resp.Body).Decode(&item); err != nil {
		return nil, "", fmt.Errorf("decode item response: %w", err)
	}

	if item.DownloadURL == "" {
		return nil, "", fmt.Errorf("no download URL available for item")
	}

	downloadReq, err := http.NewRequestWithContext(ctx, "GET", item.DownloadURL, nil)
	if err != nil {
		return nil, "", fmt.Errorf("create download request: %w", err)
	}

	downloadResp, err := c.httpClient.Do(downloadReq)
	if err != nil {
		return nil, "", fmt.Errorf("download request: %w", err)
	}

	if downloadResp.StatusCode != http.StatusOK {
		downloadResp.Body.Close()
		return nil, "", fmt.Errorf("download failed: %s", downloadResp.Status)
	}

	mimeType := ""
	if item.File != nil {
		mimeType = item.File.MimeType
	}

	return downloadResp.Body, mimeType, nil
}
