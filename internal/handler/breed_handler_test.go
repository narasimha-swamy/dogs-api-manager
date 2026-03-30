package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/imart/dogs-api-manager/internal/repository"
	"github.com/imart/dogs-api-manager/internal/service"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var testSeed = []byte(`{"labrador":[],"poodle":["miniature","standard","toy"],"terrier":["yorkshire"]}`)

func setupRouter(t *testing.T) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)

	dir := t.TempDir()
	repo, err := repository.NewJSONRepository(filepath.Join(dir, "dogs.json"), testSeed)
	require.NoError(t, err)

	svc := service.NewBreedService(repo)
	h := NewBreedHandler(svc)

	r := gin.New()
	h.RegisterRoutes(r)
	return r
}

func TestHealthCheck(t *testing.T) {
	r := setupRouter(t)
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/health", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, 200, w.Code)
	assert.Contains(t, w.Body.String(), `"status":"ok"`)
}

func TestListBreeds(t *testing.T) {
	r := setupRouter(t)
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/v1/breeds", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, 200, w.Code)

	var body map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	assert.Equal(t, float64(3), body["count"])
}

func TestListBreeds_Sorted(t *testing.T) {
	r := setupRouter(t)
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/v1/breeds?sort=desc", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, 200, w.Code)

	var body struct {
		Breeds []struct {
			Name string `json:"name"`
		} `json:"breeds"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	assert.Equal(t, "terrier", body.Breeds[0].Name)
}

func TestGetBreed_Exists(t *testing.T) {
	r := setupRouter(t)
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/v1/breeds/poodle", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, 200, w.Code)

	var entry map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &entry))
	assert.Equal(t, "poodle", entry["name"])
}

func TestGetBreed_NotFound(t *testing.T) {
	r := setupRouter(t)
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/v1/breeds/nonexistent", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, 404, w.Code)
	assert.Contains(t, w.Body.String(), "BREED_NOT_FOUND")
}

func TestCreateBreed_Success(t *testing.T) {
	r := setupRouter(t)
	body := `{"name":"husky","subBreeds":["siberian"]}`
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/v1/breeds", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, 201, w.Code)

	var entry map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &entry))
	assert.Equal(t, "husky", entry["name"])
}

func TestCreateBreed_Duplicate(t *testing.T) {
	r := setupRouter(t)
	body := `{"name":"labrador","subBreeds":[]}`
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/v1/breeds", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, 409, w.Code)
	assert.Contains(t, w.Body.String(), "BREED_EXISTS")
}

func TestCreateBreed_InvalidBody(t *testing.T) {
	r := setupRouter(t)
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/v1/breeds", bytes.NewBufferString("not json"))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, 400, w.Code)
}

func TestCreateBreed_InvalidName(t *testing.T) {
	r := setupRouter(t)
	body := `{"name":"123invalid","subBreeds":[]}`
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/v1/breeds", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, 400, w.Code)
	assert.Contains(t, w.Body.String(), "INVALID_NAME")
}

func TestUpdateBreed_Success(t *testing.T) {
	r := setupRouter(t)
	body := `{"subBreeds":["giant","teacup"]}`
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("PUT", "/api/v1/breeds/poodle", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, 200, w.Code)

	var entry map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &entry))
	subs := entry["subBreeds"].([]interface{})
	assert.Len(t, subs, 2)
}

func TestDeleteBreed_Success(t *testing.T) {
	r := setupRouter(t)
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("DELETE", "/api/v1/breeds/labrador", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, 204, w.Code)

	// Verify deleted
	w2 := httptest.NewRecorder()
	req2, _ := http.NewRequest("GET", "/api/v1/breeds/labrador", nil)
	r.ServeHTTP(w2, req2)
	assert.Equal(t, 404, w2.Code)
}

func TestDeleteBreed_NotFound(t *testing.T) {
	r := setupRouter(t)
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("DELETE", "/api/v1/breeds/nonexistent", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, 404, w.Code)
}

func TestAddSubBreed_Success(t *testing.T) {
	r := setupRouter(t)
	body := `{"subBreed":"chocolate"}`
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/v1/breeds/labrador/sub-breeds", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, 201, w.Code)
}

func TestAddSubBreed_Duplicate(t *testing.T) {
	r := setupRouter(t)
	body := `{"subBreed":"miniature"}`
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/v1/breeds/poodle/sub-breeds", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, 409, w.Code)
}

func TestDeleteSubBreed_Success(t *testing.T) {
	r := setupRouter(t)
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("DELETE", "/api/v1/breeds/poodle/sub-breeds/toy", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, 204, w.Code)
}

func TestDeleteSubBreed_NotFound(t *testing.T) {
	r := setupRouter(t)
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("DELETE", "/api/v1/breeds/poodle/sub-breeds/nonexistent", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, 404, w.Code)
}

func TestSearchBreeds(t *testing.T) {
	r := setupRouter(t)
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/v1/breeds/search?q=terr", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, 200, w.Code)

	var body struct {
		Count int `json:"count"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	assert.Equal(t, 1, body.Count)
}

func TestGetStats(t *testing.T) {
	r := setupRouter(t)
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/v1/stats", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, 200, w.Code)

	var stats map[string]int
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &stats))
	assert.Equal(t, 3, stats["breeds"])
	assert.Equal(t, 4, stats["subBreeds"])
}

func TestRandomBreed(t *testing.T) {
	r := setupRouter(t)
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/v1/breeds/random", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, 200, w.Code)

	var entry map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &entry))
	assert.NotEmpty(t, entry["name"])
}

// TestFullCRUDCycle tests the complete lifecycle: create, read, update, read, delete, read(404).
func TestFullCRUDCycle(t *testing.T) {
	r := setupRouter(t)

	// Create
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/v1/breeds", bytes.NewBufferString(`{"name":"akita","subBreeds":[]}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	assert.Equal(t, 201, w.Code)

	// Read
	w = httptest.NewRecorder()
	req, _ = http.NewRequest("GET", "/api/v1/breeds/akita", nil)
	r.ServeHTTP(w, req)
	assert.Equal(t, 200, w.Code)

	// Update
	w = httptest.NewRecorder()
	req, _ = http.NewRequest("PUT", "/api/v1/breeds/akita", bytes.NewBufferString(`{"subBreeds":["japanese","american"]}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	assert.Equal(t, 200, w.Code)

	// Read updated
	w = httptest.NewRecorder()
	req, _ = http.NewRequest("GET", "/api/v1/breeds/akita", nil)
	r.ServeHTTP(w, req)
	assert.Equal(t, 200, w.Code)
	var entry map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &entry)
	subs := entry["subBreeds"].([]interface{})
	assert.Len(t, subs, 2)

	// Delete
	w = httptest.NewRecorder()
	req, _ = http.NewRequest("DELETE", "/api/v1/breeds/akita", nil)
	r.ServeHTTP(w, req)
	assert.Equal(t, 204, w.Code)

	// Read after delete (should 404)
	w = httptest.NewRecorder()
	req, _ = http.NewRequest("GET", "/api/v1/breeds/akita", nil)
	r.ServeHTTP(w, req)
	assert.Equal(t, 404, w.Code)
}
