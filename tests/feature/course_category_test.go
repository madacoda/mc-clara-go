package feature

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"testing"

	"github.com/goravel/framework/facades"
	"github.com/stretchr/testify/suite"

	"clara/tests"
)

type CourseCategoryTestSuite struct {
	suite.Suite
	tests.TestCase
	baseURL string
}

func TestCourseCategoryTestSuite(t *testing.T) {
	suite.Run(t, new(CourseCategoryTestSuite))
}

func (s *CourseCategoryTestSuite) SetupSuite() {
	config := facades.Config()
	url := config.GetString("http.url")
	if url == "" {
		url = "http://localhost"
	}
	port := config.GetString("http.port")
	if port == "" {
		port = "3002" // Default for testing as per user setup
	}
	s.baseURL = fmt.Sprintf("%s:%s", url, port)
}

func (s *CourseCategoryTestSuite) SetupTest() {
}

func (s *CourseCategoryTestSuite) TearDownTest() {
}

func (s *CourseCategoryTestSuite) TestCourseCategoryCRUD() {
	// 1. Create
	name := fmt.Sprintf("Category %d", rand.Intn(1000))
	description := "This is a test category description"
	payload := map[string]any{
		"name":         name,
		"description":  description,
		"order_weight": 10,
	}
	body, _ := json.Marshal(payload)

	resp, err := http.Post(s.baseURL+"/course-categories", "application/json", bytes.NewBuffer(body))
	s.Nil(err)
	if err != nil {
		return
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		fmt.Printf("DEBUG: Response Status: %d, Body: %s\n", resp.StatusCode, string(respBody))
	}
	s.Equal(http.StatusOK, resp.StatusCode)

	var createData struct {
		Message string `json:"message"`
		Data    struct {
			ID          uint   `json:"id"`
			Uuid        string `json:"uuid"`
			OrderWeight int    `json:"order_weight"`
			Contents    []struct {
				Key   string `json:"key"`
				Value string `json:"value"`
			} `json:"contents"`
		} `json:"data"`
	}
	respBody, _ = io.ReadAll(resp.Body)
	json.Unmarshal(respBody, &createData)

	s.Equal("Category created successfully", createData.Message)

	categoryID := createData.Data.ID
	categoryUuid := createData.Data.Uuid

	resp, err = http.Get(fmt.Sprintf("%s/course-categories/%d", s.baseURL, categoryID))
	s.Nil(err)
	defer resp.Body.Close()
	s.Equal(http.StatusOK, resp.StatusCode)

	var showData struct {
		Data struct {
			Uuid     string `json:"uuid"`
			Contents []struct {
				Key   string `json:"key"`
				Value string `json:"value"`
			} `json:"contents"`
		} `json:"data"`
	}
	respBody, _ = io.ReadAll(resp.Body)
	json.Unmarshal(respBody, &showData)
	s.Equal(categoryUuid, showData.Data.Uuid)

	// 3. Update
	newName := name + " Updated"
	updatePayload := map[string]any{
		"name": newName,
	}
	updateBody, _ := json.Marshal(updatePayload)
	req, _ := http.NewRequest(http.MethodPut, fmt.Sprintf("%s/course-categories/%s", s.baseURL, categoryUuid), bytes.NewBuffer(updateBody))
	req.Header.Set("Content-Type", "application/json")
	resp, err = http.DefaultClient.Do(req)
	s.Nil(err)
	defer resp.Body.Close()
	s.Equal(http.StatusOK, resp.StatusCode)

	// Verify update
	resp, err = http.Get(fmt.Sprintf("%s/course-categories/%d", s.baseURL, categoryID))
	s.Nil(err)
	defer resp.Body.Close()
	var verifyData struct {
		Data struct {
			Contents []struct {
				Key   string `json:"key"`
				Value string `json:"value"`
			} `json:"contents"`
		} `json:"data"`
	}
	respBody, _ = io.ReadAll(resp.Body)
	json.Unmarshal(respBody, &verifyData)
	found := false
	for _, content := range verifyData.Data.Contents {
		if content.Key == "name" && content.Value == newName {
			found = true
			break
		}
	}
	s.True(found, "Updated name not found in contents")

	// 4. Delete
	req, _ = http.NewRequest(http.MethodDelete, fmt.Sprintf("%s/course-categories/%d", s.baseURL, categoryID), nil)
	resp, err = http.DefaultClient.Do(req)
	s.Nil(err)
	defer resp.Body.Close()
	s.Equal(http.StatusOK, resp.StatusCode)

	// Verify delete
	resp, err = http.Get(fmt.Sprintf("%s/course-categories/%d", s.baseURL, categoryID))
	s.Nil(err)
	defer resp.Body.Close()
	s.Equal(http.StatusNotFound, resp.StatusCode)
}
