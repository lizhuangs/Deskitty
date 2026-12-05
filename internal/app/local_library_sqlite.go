package app

import (
	"context"
	"crypto/md5"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"deskitty/internal/jsonfile"

	_ "modernc.org/sqlite"
)

func openLibraryIndex(dir string) (*sql.DB, error) {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", filepath.Join(dir, "library.sqlite"))
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if _, err := db.Exec("PRAGMA busy_timeout = 5000; PRAGMA foreign_keys = ON"); err != nil {
		db.Close()
		return nil, err
	}
	if _, err := db.Exec(createLibraryTitles); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

func loadLibraryIndex(dir string) (map[string][]libraryEntry, error) {
	db, err := openLibraryIndex(dir)
	if err != nil {
		return nil, err
	}
	defer db.Close()
	tx, err := db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	var version int
	if err := tx.QueryRow("PRAGMA user_version").Scan(&version); err != nil {
		return nil, err
	}
	entries := make(map[string][]libraryEntry)
	switch version {
	case 0:
		if _, err := tx.Exec(`
			CREATE TABLE media (
				md5 TEXT PRIMARY KEY NOT NULL,
				size INTEGER NOT NULL
			) WITHOUT ROWID;
			CREATE TABLE media_paths (
				owner TEXT NOT NULL,
				path TEXT NOT NULL,
				md5 TEXT NOT NULL REFERENCES media(md5),
				modified INTEGER NOT NULL,
				video INTEGER NOT NULL,
				PRIMARY KEY (owner, path)
			) WITHOUT ROWID;
		`); err != nil {
			return nil, err
		}
		legacy := make(map[string][]libraryEntry)
		if err := jsonfile.Read(filepath.Join(dir, "library.json"), &legacy); err != nil {
			return nil, err
		}
		for owner, paths := range legacy {
			for _, old := range paths {
				path, err := canonicalLibraryPath(old.Path)
				if err != nil {
					return nil, err
				}
				entry, err := hashLibraryEntry(context.Background(), path, old.Video)
				if errors.Is(err, os.ErrNotExist) {
					continue
				}
				if err != nil {
					return nil, err
				}
				entries[owner] = append(entries[owner], entry)
			}
		}
		if err := replaceLibraryIndex(tx, entries); err != nil {
			return nil, err
		}
		if _, err := tx.Exec("PRAGMA user_version = 1"); err != nil {
			return nil, err
		}
	case 1:
		rows, err := tx.Query(`
			SELECT p.owner, p.path, p.md5, m.size, p.modified, p.video
			FROM media_paths p JOIN media m ON m.md5 = p.md5
			ORDER BY p.owner, m.size DESC, p.path
		`)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		for rows.Next() {
			var owner string
			var entry libraryEntry
			if err := rows.Scan(&owner, &entry.Path, &entry.MD5, &entry.Size, &entry.Modified, &entry.Video); err != nil {
				return nil, err
			}
			entries[owner] = append(entries[owner], entry)
		}
		if err := rows.Err(); err != nil {
			return nil, err
		}
	default:
		return nil, fmt.Errorf("unsupported library database version %d", version)
	}
	return entries, tx.Commit()
}

func writeLibraryIndex(dir string, entries map[string][]libraryEntry) error {
	db, err := openLibraryIndex(dir)
	if err != nil {
		return err
	}
	defer db.Close()
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := replaceLibraryIndex(tx, entries); err != nil {
		return err
	}
	return tx.Commit()
}

func replaceLibraryIndex(tx *sql.Tx, entries map[string][]libraryEntry) error {
	if _, err := tx.Exec("DELETE FROM media_paths; DELETE FROM media"); err != nil {
		return err
	}
	media, err := tx.Prepare("INSERT INTO media (md5, size) VALUES (?, ?) ON CONFLICT (md5) DO NOTHING")
	if err != nil {
		return err
	}
	defer media.Close()
	paths, err := tx.Prepare("INSERT INTO media_paths (owner, path, md5, modified, video) VALUES (?, ?, ?, ?, ?)")
	if err != nil {
		return err
	}
	defer paths.Close()
	for owner, items := range entries {
		for _, item := range items {
			if _, err := media.Exec(item.MD5, item.Size); err != nil {
				return err
			}
			if _, err := paths.Exec(owner, item.Path, item.MD5, item.Modified, item.Video); err != nil {
				return err
			}
		}
	}
	_, err = tx.Exec(`DELETE FROM wallpaper_titles WHERE NOT EXISTS (
		SELECT 1 FROM media_paths p WHERE p.path = wallpaper_titles.path AND p.md5 = wallpaper_titles.md5
	)`)
	return err
}

func hashLibraryEntry(ctx context.Context, path string, video bool) (libraryEntry, error) {
	file, err := os.Open(path)
	if err != nil {
		return libraryEntry{}, err
	}
	defer file.Close()
	before, err := file.Stat()
	if err != nil {
		return libraryEntry{}, err
	}
	if !before.Mode().IsRegular() {
		return libraryEntry{}, errors.New("media is not a regular file")
	}
	hash := md5.New()
	buffer := make([]byte, 128<<10)
	for {
		if err := ctx.Err(); err != nil {
			return libraryEntry{}, err
		}
		n, err := file.Read(buffer)
		_, _ = hash.Write(buffer[:n])
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return libraryEntry{}, err
		}
	}
	after, err := os.Stat(path)
	if err != nil {
		return libraryEntry{}, err
	}
	if !os.SameFile(before, after) || before.Size() != after.Size() || !before.ModTime().Equal(after.ModTime()) {
		return libraryEntry{}, errors.New("media changed while calculating MD5")
	}
	return libraryEntry{
		Path: path, MD5: hex.EncodeToString(hash.Sum(nil)), Size: after.Size(),
		Modified: after.ModTime().UnixNano(), Video: video,
	}, nil
}
