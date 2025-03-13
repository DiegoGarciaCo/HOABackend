package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"

	"golang.org/x/oauth2/google"
	"google.golang.org/api/drive/v3"
	"google.golang.org/api/option"
)

func Authenticate() *drive.Service {
	ctx := context.Background()

	var b []byte
	var err error
	// Read the service account JSON key file
	if _, err = os.Stat("serviceAccountKey.json"); err == nil {
		b, err = os.ReadFile("serviceAccountKey.json")
		if err != nil {
			log.Printf("Unable to read service account file: %v", err)
		}
	} else {
		// Fallback to environment variable
		saKey := os.Getenv("SERVICE_ACCOUNT_KEY")
		if saKey == "" {
			log.Fatal("No service account key found in file 'serviceAccountKey.json' or environment variable 'SERVICE_ACCOUNT_KEY'")
		}
		b = []byte(saKey)
	}

	// If we still don’t have valid data, exit
	if len(b) == 0 {
		log.Fatal("Service account key is empty or invalid")
	}

	// Parse the JSON key and authenticate with Drive scope
	config, err := google.JWTConfigFromJSON(b, drive.DriveReadonlyScope)
	if err != nil {
		log.Print("Could not parse service account")
		log.Fatalf("Unable to parse service account JSON: %v", err)
	}

	client := config.Client(ctx)

	// Create Drive v3 service
	service, err := drive.NewService(ctx, option.WithHTTPClient(client))
	if err != nil {
		log.Print("Unable to create Drive")
		log.Fatalf("Unable to create Drive client: %v", err)
	}

	return service
}

// ReqImages fetches image file URLs from a Google Drive folder using Drive v3
func ReqImages(service *drive.Service) ([]string, error) {
	folderID := "10i4JA9Y76QdhVKk7_Yr6wzczsC0givTR"
	query := fmt.Sprintf("'%s' in parents", folderID)

	// Include 'id' in Fields to get file IDs
	call := service.Files.List().Q(query).Fields("files(id, name, mimeType)")
	files, err := call.Do()
	if err != nil {
		return nil, fmt.Errorf("unable to retrieve files: %v", err)
	}

	var images []string
	for _, file := range files.Files {
		if strings.HasPrefix(file.MimeType, "image/") {
			// Construct direct image URL using file.Id
			directURL := fmt.Sprintf("https://drive.google.com/uc?export=view&id=%s", file.Id)
			images = append(images, directURL)
			log.Printf("Found image: %s (%s, MimeType: %s)", file.Name, directURL, file.MimeType)
		}
	}
	log.Printf("Found %d images", len(images))
	return images, nil
}

// getImages is the HTTP handler to serve image URLs
func (cfg *apiCfg) getImages(w http.ResponseWriter, req *http.Request) {
	images, err := ReqImages(cfg.driveService)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to fetch images: %v", err), http.StatusInternalServerError)
		return
	}
	respondWithJSON(w, http.StatusOK, images)
}
