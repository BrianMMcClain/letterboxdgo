package letterboxdgo

import (
	"archive/zip"
	"bytes"
	"encoding/csv"
	"io"
	"log/slog"
	"os"
	"strconv"
	"time"
)

type Like struct {
	Date time.Time
	Name string
	Year int
	URI  string
}

func ReadArchive(path string) []*DiaryEntry {
	r, err := zip.OpenReader(path)
	if err != nil {
		slog.Error("Error opening archive", "path", path, "error", err)
		os.Exit(1)
	}
	defer r.Close()

	var entries []*DiaryEntry
	var likes []*Like

	for _, f := range r.File {
		// Only read the diary
		if f.Name == "diary.csv" {
			entries = parseDiary(f)
		} else if f.Name == "likes/films.csv" {
			slog.Debug("Found likes file")
			likes = parseLikes(f)
		}
	}

	layerLikes(entries, likes)

	return entries
}

func parseDiary(f *zip.File) []*DiaryEntry {
	rc, err := f.Open()
	if err != nil {
		slog.Error("Error opening file in archive", "file", f.Name, "error", err)
		os.Exit(1)
	}

	data, err := io.ReadAll(rc)
	if err != nil {
		slog.Error("Error reading file in archive", "file", f.Name, "error", err)
	}

	// Parse CSV
	csvReader := csv.NewReader(bytes.NewReader(data))
	var entries []*DiaryEntry
	csvReader.Read()
	for {
		record, err := csvReader.Read()
		if err == io.EOF {
			// Reached the end of the CSV file
			break
		} else if err != nil {
			slog.Error("Error parsing CSV", "error", err)
			os.Exit(1)
		}

		var entry DiaryEntry
		entry.Date, _ = time.Parse("2006-01-2", record[0])
		entry.Title = record[1]
		entry.ReleaseYear, _ = strconv.Atoi(record[2])
		entry.URI = record[3]
		dRating, _ := strconv.ParseFloat(record[4], 64)
		entry.Rating = int(dRating * 2)
		entry.Rewatch = record[5] == "Yes"
		//entry.Tags = record[6]
		entry.WatchedDate, _ = time.Parse("2006-01-02", record[7])
		entries = append(entries, &entry)
	}

	return entries
}

func parseLikes(f *zip.File) []*Like {
	rc, err := f.Open()
	if err != nil {
		slog.Error("Error opening file in archive", "file", f.Name, "error", err)
		os.Exit(1)
	}

	data, err := io.ReadAll(rc)
	if err != nil {
		slog.Error("Error reading file in archive", "file", f.Name, "error", err)
	}

	// Parse CSV
	csvReader := csv.NewReader(bytes.NewReader(data))
	var likes []*Like
	csvReader.Read()
	for {
		record, err := csvReader.Read()
		if err == io.EOF {
			// Reached the end of the CSV file
			break
		} else if err != nil {
			slog.Error("Error parsing CSV", "error", err)
			os.Exit(1)
		}

		var like Like
		like.Date, _ = time.Parse("2006-01-02", record[0])
		like.Name = record[1]
		like.Year, _ = strconv.Atoi(record[2])
		like.URI = record[3]
		likes = append(likes, &like)
	}
	return likes
}

func layerLikes(entries []*DiaryEntry, likes []*Like) {
	for _, like := range likes {
		for _, entry := range entries {
			// Films only appear once in the liked CSV even if they're logged
			// multiple times
			if like.Name == entry.Title {
				entry.Liked = true
			}
		}
	}
}
