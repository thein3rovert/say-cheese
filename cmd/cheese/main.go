package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/thein3rovert/gallery/internal/model"
)

type client struct {
	baseURL string
	token   string
	http    *http.Client
	out     io.Writer
	errOut  io.Writer
}

func main() {
	c := &client{
		baseURL: envOrDefault("SAY_CHEESE_URL", "http://localhost:7070"),
		token:   firstNonEmpty(os.Getenv("SAY_CHEESE_TOKEN"), os.Getenv("ADMIN_API_TOKEN")),
		http:    &http.Client{Timeout: 60 * time.Second},
		out:     os.Stdout,
		errOut:  os.Stderr,
	}
	if err := c.run(os.Args[1:]); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func envOrDefault(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

func (c *client) usage() {
	fmt.Fprintf(c.errOut, `cheese — CLI for managing say_cheese photos

Usage:
  cheese [--url URL] [--token TOKEN] <command> [flags] [args]

Commands:
  list    [--query Q]                       List or search photos
  upload  [metadata flags] <file> [files..] Upload one or more photos
  update  <id> [metadata flags]             Update photo metadata and/or tags
  delete  <id>                              Delete a photo

Environment:
  SAY_CHEESE_URL    Base server URL (default: http://localhost:7070)
  SAY_CHEESE_TOKEN  Admin Bearer token (fallback: ADMIN_API_TOKEN)
`)
}

func (c *client) run(args []string) error {
	global := flag.NewFlagSet("cheese", flag.ContinueOnError)
	global.SetOutput(c.errOut)
	global.StringVar(&c.baseURL, "url", c.baseURL, "say_cheese server URL")
	global.StringVar(&c.token, "token", c.token, "Admin Bearer API token")
	if err := global.Parse(args); err != nil {
		return err
	}
	c.baseURL = strings.TrimRight(c.baseURL, "/")

	rest := global.Args()
	if len(rest) == 0 {
		c.usage()
		return errors.New("missing command")
	}

	switch rest[0] {
	case "list":
		return c.cmdList(rest[1:])
	case "upload":
		return c.cmdUpload(rest[1:])
	case "update":
		return c.cmdUpdate(rest[1:])
	case "delete":
		return c.cmdDelete(rest[1:])
	case "help", "-h", "--help":
		c.usage()
		return nil
	default:
		c.usage()
		return fmt.Errorf("unknown command %q", rest[0])
	}
}

func (c *client) doRequest(method, path string, body io.Reader, contentType string) (*http.Response, error) {
	req, err := http.NewRequest(method, c.baseURL+path, body)
	if err != nil {
		return nil, err
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	return c.http.Do(req)
}

func decodeAPIError(resp *http.Response) error {
	data, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	var payload struct {
		Error string `json:"error"`
	}
	if json.Unmarshal(data, &payload) == nil && payload.Error != "" {
		return fmt.Errorf("HTTP %d: %s", resp.StatusCode, payload.Error)
	}
	return fmt.Errorf("HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(data)))
}

func (c *client) cmdList(args []string) error {
	fs := flag.NewFlagSet("list", flag.ContinueOnError)
	fs.SetOutput(c.errOut)
	query := fs.String("query", "", "Optional search query (supports tags:<name>)")
	if err := fs.Parse(args); err != nil {
		return err
	}

	var photos []model.Photo
	if *query != "" {
		resp, err := c.doRequest(http.MethodGet, "/api/photos/search?q="+url.QueryEscape(*query), nil, "")
		if err != nil {
			return err
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			return decodeAPIError(resp)
		}
		var result struct {
			Photos []model.Photo `json:"photos"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
			return err
		}
		photos = result.Photos
	} else {
		resp, err := c.doRequest(http.MethodGet, "/api/photos", nil, "")
		if err != nil {
			return err
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			return decodeAPIError(resp)
		}
		if err := json.NewDecoder(resp.Body).Decode(&photos); err != nil {
			return err
		}
	}

	tw := tabwriter.NewWriter(c.out, 0, 2, 2, ' ', 0)
	fmt.Fprintln(tw, "ID\tCAPTION\tCAMERA\tDATE\tLOCATION\tTAGS")
	for _, p := range photos {
		tagNames := make([]string, 0, len(p.Tags))
		for _, t := range p.Tags {
			tagNames = append(tagNames, t.Name)
		}
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\t%s\n",
			p.ID, p.Caption, p.Camera, p.DateTaken, p.Location, strings.Join(tagNames, ","))
	}
	return tw.Flush()
}

func (c *client) cmdUpload(args []string) error {
	fs := flag.NewFlagSet("upload", flag.ContinueOnError)
	fs.SetOutput(c.errOut)
	caption := fs.String("caption", "", "Caption/title override")
	description := fs.String("description", "", "Description override")
	camera := fs.String("camera", "", "Camera override")
	lens := fs.String("lens", "", "Lens override")
	aperture := fs.String("aperture", "", "Aperture override")
	shutter := fs.String("shutter", "", "Shutter speed override")
	iso := fs.String("iso", "", "ISO override")
	location := fs.String("location", "", "Location override")
	dateTaken := fs.String("date", "", "Date taken override (YYYY-MM-DD)")
	tags := fs.String("tags", "", "Comma-separated tags to attach")
	if err := fs.Parse(args); err != nil {
		return err
	}

	files := fs.Args()
	if len(files) == 0 {
		return errors.New("upload requires at least one image file path")
	}

	fields := map[string]string{
		"caption":       *caption,
		"description":   *description,
		"camera":        *camera,
		"lens":          *lens,
		"aperture":      *aperture,
		"shutter_speed": *shutter,
		"iso":           *iso,
		"location":      *location,
		"date_taken":    *dateTaken,
		"tags":          *tags,
	}

	for _, path := range files {
		photo, err := c.uploadSingle(path, fields)
		if err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		fmt.Fprintf(c.out, "uploaded %s -> id=%s (%dx%d)\n", filepath.Base(path), photo.ID, photo.Width, photo.Height)
	}
	return nil
}

func (c *client) uploadSingle(path string, fields map[string]string) (*model.Photo, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	part, err := mw.CreateFormFile("photo", filepath.Base(path))
	if err != nil {
		return nil, err
	}
	if _, err := io.Copy(part, f); err != nil {
		return nil, err
	}
	for k, v := range fields {
		if v != "" {
			if err := mw.WriteField(k, v); err != nil {
				return nil, err
			}
		}
	}
	if err := mw.Close(); err != nil {
		return nil, err
	}

	resp, err := c.doRequest(http.MethodPost, "/api/photos/upload", &body, mw.FormDataContentType())
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		return nil, decodeAPIError(resp)
	}

	var photo model.Photo
	if err := json.NewDecoder(resp.Body).Decode(&photo); err != nil {
		return nil, err
	}
	return &photo, nil
}

func (c *client) cmdUpdate(args []string) error {
	if len(args) == 0 {
		return errors.New("update requires a photo ID: cheese update <id> [flags]")
	}
	id := args[0]

	fs := flag.NewFlagSet("update", flag.ContinueOnError)
	fs.SetOutput(c.errOut)
	caption := fs.String("caption", "", "Caption/title")
	description := fs.String("description", "", "Description")
	camera := fs.String("camera", "", "Camera")
	lens := fs.String("lens", "", "Lens")
	aperture := fs.String("aperture", "", "Aperture")
	shutter := fs.String("shutter", "", "Shutter speed")
	iso := fs.String("iso", "", "ISO")
	location := fs.String("location", "", "Location")
	dateTaken := fs.String("date", "", "Date taken (YYYY-MM-DD)")
	tagsFlag := fs.String("tags", "", "Comma-separated tags (replaces photo tags)")
	if err := fs.Parse(args[1:]); err != nil {
		return err
	}

	// Fetch current photo so unset flags preserve existing values
	getResp, err := c.doRequest(http.MethodGet, "/api/photos/"+url.PathEscape(id), nil, "")
	if err != nil {
		return err
	}
	defer getResp.Body.Close()
	if getResp.StatusCode != http.StatusOK {
		return decodeAPIError(getResp)
	}

	var current model.Photo
	if err := json.NewDecoder(getResp.Body).Decode(&current); err != nil {
		return err
	}

	setFlags := make(map[string]bool)
	fs.Visit(func(f *flag.Flag) {
		setFlags[f.Name] = true
	})

	payload := struct {
		Caption      string    `json:"caption"`
		Description  string    `json:"description"`
		Camera       string    `json:"camera"`
		Lens         string    `json:"lens"`
		Aperture     string    `json:"aperture"`
		ShutterSpeed string    `json:"shutter_speed"`
		ISO          string    `json:"iso"`
		Location     string    `json:"location"`
		DateTaken    string    `json:"date_taken"`
		TagNames     *[]string `json:"tag_names,omitempty"`
	}{
		Caption:      current.Caption,
		Description:  current.Description,
		Camera:       current.Camera,
		Lens:         current.Lens,
		Aperture:     current.Aperture,
		ShutterSpeed: current.ShutterSpeed,
		ISO:          current.ISO,
		Location:     current.Location,
		DateTaken:    current.DateTaken,
	}

	if setFlags["caption"] {
		payload.Caption = *caption
	}
	if setFlags["description"] {
		payload.Description = *description
	}
	if setFlags["camera"] {
		payload.Camera = *camera
	}
	if setFlags["lens"] {
		payload.Lens = *lens
	}
	if setFlags["aperture"] {
		payload.Aperture = *aperture
	}
	if setFlags["shutter"] {
		payload.ShutterSpeed = *shutter
	}
	if setFlags["iso"] {
		payload.ISO = *iso
	}
	if setFlags["location"] {
		payload.Location = *location
	}
	if setFlags["date"] {
		payload.DateTaken = *dateTaken
	}
	if setFlags["tags"] {
		var list []string
		for _, part := range strings.Split(*tagsFlag, ",") {
			if trimmed := strings.TrimSpace(part); trimmed != "" {
				list = append(list, trimmed)
			}
		}
		if list == nil {
			list = []string{}
		}
		payload.TagNames = &list
	}

	encoded, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	putResp, err := c.doRequest(http.MethodPut, "/api/photos/"+url.PathEscape(id), bytes.NewReader(encoded), "application/json")
	if err != nil {
		return err
	}
	defer putResp.Body.Close()
	if putResp.StatusCode != http.StatusOK {
		return decodeAPIError(putResp)
	}

	var updated model.Photo
	if err := json.NewDecoder(putResp.Body).Decode(&updated); err != nil {
		return err
	}
	fmt.Fprintf(c.out, "updated %s (%s)\n", updated.ID, updated.Caption)
	return nil
}

func (c *client) cmdDelete(args []string) error {
	if len(args) == 0 {
		return errors.New("delete requires a photo ID: cheese delete <id>")
	}
	id := args[0]
	resp, err := c.doRequest(http.MethodDelete, "/api/photos/"+url.PathEscape(id), nil, "")
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return decodeAPIError(resp)
	}
	fmt.Fprintf(c.out, "deleted %s\n", id)
	return nil
}
