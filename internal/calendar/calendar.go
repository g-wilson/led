package calendar

import (
	"bytes"
	_ "embed"
	"fmt"
	"image"
	_ "image/png"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/g-wilson/led/calendars"
	"gopkg.in/yaml.v3"
)

//go:embed images/xmastree.png
var xmasImageSource []byte

//go:embed images/f1.png
var f1ImageSource []byte

var builtinImages map[string]image.Image

type Event struct {
	Name      string
	Timestamp string
	StartsAt  time.Time
	Image     image.Image
}

// Until returns how long remains before the event starts.
func (e Event) Until(now time.Time) time.Duration {
	return e.StartsAt.Sub(now)
}

// Events is a list of events sorted by start time.
type Events []Event

// Next returns the first event that has not started yet.
func (es Events) Next(now time.Time) (Event, bool) {
	for _, e := range es {
		if e.Until(now) >= 0 {
			return e, true
		}
	}
	return Event{}, false
}

// Load parses the embedded default event files and any additional YAML files
// provided in the files slice, returning all events sorted by start time.
func Load(files []string) (Events, error) {
	f1Img, _, err := image.Decode(bytes.NewReader(f1ImageSource))
	if err != nil {
		return nil, fmt.Errorf("calendar: failed to decode builtin f1 image: %w", err)
	}

	xmasImg, _, err := image.Decode(bytes.NewReader(xmasImageSource))
	if err != nil {
		return nil, fmt.Errorf("calendar: failed to decode builtin xmastree image: %w", err)
	}

	builtinImages = map[string]image.Image{
		"f1":       f1Img,
		"xmastree": xmasImg,
	}

	defaults, err := loadYAMLBytes(calendars.EventsYAML, "")
	if err != nil {
		return nil, fmt.Errorf("calendar: failed to parse embedded events.yaml: %w", err)
	}

	all := defaults

	for _, path := range files {
		data, err := os.ReadFile(path)
		if err != nil {
			log.Printf("calendar: skipping file %q: %v", path, err)
			continue
		}

		events, err := loadYAMLBytes(data, filepath.Dir(path))
		if err != nil {
			log.Printf("calendar: skipping file %q: invalid YAML: %v", path, err)
			continue
		}

		all = append(all, events...)
	}

	sort.SliceStable(all, func(i, j int) bool {
		return all[i].StartsAt.Before(all[j].StartsAt)
	})

	return all, nil
}

type yamlFile struct {
	Events []yamlEvent `yaml:"events"`
}

type yamlEvent struct {
	Name  string `yaml:"name"`
	Time  string `yaml:"time"`
	Image string `yaml:"image"`
}

func loadYAMLBytes(data []byte, dir string) (Events, error) {
	var f yamlFile
	if err := yaml.Unmarshal(data, &f); err != nil {
		return nil, err
	}

	result := make(Events, 0, len(f.Events))
	for _, ye := range f.Events {
		startsAt, err := time.Parse(time.RFC3339, ye.Time)
		if err != nil {
			log.Printf("calendar: skipping event %q: invalid time %q: %v", ye.Name, ye.Time, err)
			continue
		}

		result = append(result, Event{
			Name:      ye.Name,
			Timestamp: ye.Time,
			StartsAt:  startsAt,
			Image:     resolveImage(ye.Image, dir),
		})
	}

	return result, nil
}

func resolveImage(ref string, dir string) image.Image {
	if ref == "" {
		return nil
	}

	if strings.HasPrefix(ref, "builtin:") {
		alias := strings.TrimPrefix(ref, "builtin:")
		img, ok := builtinImages[alias]
		if !ok {
			log.Printf("calendar: unknown builtin image %q", alias)
			return nil
		}
		return img
	}

	if !filepath.IsAbs(ref) && dir != "" {
		ref = filepath.Join(dir, ref)
	}

	f, err := os.Open(ref)
	if err != nil {
		log.Printf("calendar: cannot open image %q: %v", ref, err)
		return nil
	}
	defer f.Close()

	img, _, err := image.Decode(f)
	if err != nil {
		log.Printf("calendar: cannot decode image %q: %v", ref, err)
		return nil
	}

	return img
}
