package response

// UploadResponse represents the response for file upload operations
type UploadResponse struct {
	URL      string `json:"url"`
	Path     string `json:"path"`
	Filename string `json:"filename"`
}
