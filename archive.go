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

func ReadArchive(path string) []*DiaryEntry {
	r, err := zip.OpenReader(path)
	if err != nil {
		slog.Error("Error opening archive", "path", path, "error", err)
		os.Exit(1)
	}
	defer r.Close()

	var data []byte

	for _, f := range r.File {
		// Only read the diary
		if f.Name != "diary.csv" {
			continue
		}

		rc, err := f.Open()
		if err != nil {
			slog.Error("Error opening file in archive", "path", path, "file", f.Name, "error", err)
			os.Exit(1)
		}

		data, err = io.ReadAll(rc)
		if err != nil {
			slog.Error("Error reading file in archive", "path", path, "file", f.Name, "error", err)
		}
		rc.Close()
		break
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
		entry.Title = record[1]
		entry.ReleaseYear, _ = strconv.Atoi(record[2])
		entry.URI = record[3]
		dRating, _ := strconv.ParseFloat(record[4], 64)
		entry.Rating = int(dRating * 2)
		//entry.Rewatch = record[5]
		//entry.Tags = record[6]
		entry.Date, _ = time.Parse("2006-01-02", record[7])
		entries = append(entries, &entry)
	}

	return entries
}
