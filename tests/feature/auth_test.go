package feature

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/goravel/framework/facades"
	"github.com/stretchr/testify/suite"
)

type AuthTestSuite struct {
	suite.Suite
	baseURL string
}

func TestAuthTestSuite(t *testing.T) {
	suite.Run(t, new(AuthTestSuite))
}

func (s *AuthTestSuite) SetupSuite() {
	config := facades.Config()
	url := config.GetString("http.url")
	if url == "" {
		url = os.Getenv("APP_URL")
	}
	if url == "" {
		url = "http://localhost"
	}

	port := config.GetString("http.port")
	if port == "" {
		port = os.Getenv("APP_PORT")
	}
	if port == "" {
		port = "3000"
	}

	s.baseURL = fmt.Sprintf("%s:%s", url, port)
}

func (s *AuthTestSuite) SetupTest() {
}

func (s *AuthTestSuite) TearDownTest() {
}

func (s *AuthTestSuite) TestRegister() {
	email := fmt.Sprintf("test_%d@example.com", rand.New(rand.NewSource(time.Now().UnixNano())).Int())
	payload := map[string]string{
		"name":                  "Test User",
		"email":                 email,
		"password":              "Password123",
		"password_confirmation": "Password123",
	}
	body, _ := json.Marshal(payload)

	resp, err := http.Post(s.baseURL+"/auth/register", "application/json", bytes.NewBuffer(body))
	s.Nil(err)
	if err == nil {
		defer resp.Body.Close()

		responseBody, _ := io.ReadAll(resp.Body)
		if resp.StatusCode != http.StatusOK {
			fmt.Printf("Register Failed: %s\n", string(responseBody))
		}
		s.Equal(http.StatusOK, resp.StatusCode)

		var response struct {
			Message string `json:"message"`
			Data    struct {
				AccessToken string `json:"access_token"`
			} `json:"data"`
		}
		err = json.Unmarshal(responseBody, &response)
		s.Nil(err)
		s.NotEmpty(response.Data.AccessToken)
	}
}

func (s *AuthTestSuite) TestRegisterStartWithExistingEmail() {
	email := fmt.Sprintf("test_duplicate_%d@example.com", rand.New(rand.NewSource(time.Now().UnixNano())).Int())
	payload := map[string]string{
		"name":                  "Test User",
		"email":                 email,
		"password":              "Password123",
		"password_confirmation": "Password123",
	}
	body, _ := json.Marshal(payload)

	// First registration
	resp, err := http.Post(s.baseURL+"/auth/register", "application/json", bytes.NewBuffer(body))
	s.Nil(err)
	s.Equal(http.StatusOK, resp.StatusCode)

	// Second registration with same email
	resp, err = http.Post(s.baseURL+"/auth/register", "application/json", bytes.NewBuffer(body))
	s.Nil(err)
	s.Equal(http.StatusBadRequest, resp.StatusCode)
}

func (s *AuthTestSuite) TestRegisterWithInvalidFields() {
	payload := map[string]string{
		"name":     "",
		"email":    "invalid-email",
		"password": "123",
	}
	body, _ := json.Marshal(payload)

	resp, err := http.Post(s.baseURL+"/auth/register", "application/json", bytes.NewBuffer(body))
	s.Nil(err)
	s.Equal(http.StatusBadRequest, resp.StatusCode)
}

func (s *AuthTestSuite) TestLogin() {
	email := fmt.Sprintf("test_login_%d@example.com", rand.New(rand.NewSource(time.Now().UnixNano())).Int())

	// Register first
	payload := map[string]string{
		"name":                  "Test User",
		"email":                 email,
		"password":              "Password123",
		"password_confirmation": "Password123",
	}
	body, _ := json.Marshal(payload)
	resp, err := http.Post(s.baseURL+"/auth/register", "application/json", bytes.NewBuffer(body))
	s.Nil(err)
	resp.Body.Close()

	// Login
	loginPayload := map[string]string{
		"email":    email,
		"password": "Password123",
	}
	loginBody, _ := json.Marshal(loginPayload)
	resp, err = http.Post(s.baseURL+"/auth/login", "application/json", bytes.NewBuffer(loginBody))
	s.Nil(err)
	if err == nil {
		defer resp.Body.Close()

		responseBody, _ := io.ReadAll(resp.Body)
		if resp.StatusCode != http.StatusOK {
			fmt.Printf("Login Failed: %s\n", string(responseBody))
		}
		s.Equal(http.StatusOK, resp.StatusCode)

		var data map[string]any
		err = json.Unmarshal(responseBody, &data)
		s.Nil(err)

		var token string
		if t, ok := data["token"].(string); ok {
			token = t
		} else if d, ok := data["data"].(map[string]any); ok {
			if t, ok := d["access_token"].(string); ok {
				token = t
			}
		}
		s.NotEmpty(token, "Token should not be empty")
	}
}

func (s *AuthTestSuite) TestLoginWithInvalidCredentials() {
	loginPayload := map[string]string{
		"email":    "nonexistent@example.com",
		"password": "WrongPassword123", // Must meet strong_password requirement
	}
	loginBody, _ := json.Marshal(loginPayload)
	resp, err := http.Post(s.baseURL+"/auth/login", "application/json", bytes.NewBuffer(loginBody))
	s.Nil(err)
	s.Equal(http.StatusUnauthorized, resp.StatusCode)
}

func (s *AuthTestSuite) TestLoginWithMissingFields() {
	loginPayload := map[string]string{
		"email": "",
	}
	loginBody, _ := json.Marshal(loginPayload)
	resp, err := http.Post(s.baseURL+"/auth/login", "application/json", bytes.NewBuffer(loginBody))
	s.Nil(err)
	s.Equal(http.StatusBadRequest, resp.StatusCode)
}

func (s *AuthTestSuite) TestMe() {
	email := fmt.Sprintf("test_me_%d@example.com", rand.New(rand.NewSource(time.Now().UnixNano())).Int())

	// Register first
	payload := map[string]string{
		"name":                  "Test User",
		"email":                 email,
		"password":              "Password123",
		"password_confirmation": "Password123",
	}
	body, _ := json.Marshal(payload)
	resp, err := http.Post(s.baseURL+"/auth/register", "application/json", bytes.NewBuffer(body))
	s.Nil(err)

	responseBody, _ := io.ReadAll(resp.Body)
	resp.Body.Close()

	// Explicit Login to get token (workaround for potential issue with Register token or server structure)
	loginPayload := map[string]string{
		"email":    email,
		"password": "Password123",
	}
	loginBody, _ := json.Marshal(loginPayload)
	resp, err = http.Post(s.baseURL+"/auth/login", "application/json", bytes.NewBuffer(loginBody))
	s.Nil(err)
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		s.FailNow("Login failed in TestMe", string(body))
	}

	responseBody, _ = io.ReadAll(resp.Body)
	var loginData map[string]any
	_ = json.Unmarshal(responseBody, &loginData)

	var token string
	// Handle both flat (potential legacy) and nested (new) token structure
	if t, ok := loginData["token"].(string); ok {
		token = t
	} else if data, ok := loginData["data"].(map[string]any); ok {
		if t, ok := data["access_token"].(string); ok {
			token = t
		}
	}

	if token == "" {
		s.FailNow("Could not extract token from Login response", string(responseBody))
	}

	// Me
	req, _ := http.NewRequest("GET", s.baseURL+"/auth/me", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	client := &http.Client{}
	resp, err = client.Do(req)

	s.Nil(err)
	if err == nil {
		defer resp.Body.Close()

		responseBody, _ := io.ReadAll(resp.Body)
		if resp.StatusCode != http.StatusOK {
			fmt.Printf("Me Failed: %s\n", string(responseBody))
			s.Fail("Me request failed with status", resp.StatusCode)
			return
		}
		s.Equal(http.StatusOK, resp.StatusCode)

		var data map[string]any
		err = json.Unmarshal(responseBody, &data)
		s.Nil(err)

		// The data IS the user object in the response structure
		if userData, ok := data["data"].(map[string]any); ok {
			s.Equal(email, userData["email"])
		} else {
			s.Fail("User data not found in response", data)
		}
	}
}

func (s *AuthTestSuite) TestMeUnauthorized() {
	req, _ := http.NewRequest("GET", s.baseURL+"/auth/me", nil)
	// No token
	client := &http.Client{}
	resp, err := client.Do(req)
	s.Nil(err)
	s.Equal(http.StatusUnauthorized, resp.StatusCode)
}
