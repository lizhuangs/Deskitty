package app

// 路径和内容摘要共同标识素材。旧客户端重建扫描索引时也能保留标题。
type libraryTitle struct {
	md5, text string
}

const createLibraryTitles = `CREATE TABLE IF NOT EXISTS wallpaper_titles (
	path TEXT PRIMARY KEY NOT NULL, md5 TEXT NOT NULL,
	content_id TEXT NOT NULL, title TEXT NOT NULL
) WITHOUT ROWID`

func loadLibraryTitles(dir string) (map[string]libraryTitle, error) {
	db, err := openLibraryIndex(dir)
	if err != nil {
		return nil, err
	}
	defer db.Close()
	rows, err := db.Query("SELECT path, md5, title FROM wallpaper_titles")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	titles := make(map[string]libraryTitle)
	for rows.Next() {
		var path string
		var title libraryTitle
		if err := rows.Scan(&path, &title.md5, &title.text); err != nil {
			return nil, err
		}
		titles[path] = title
	}
	return titles, rows.Err()
}

func storeLibraryTitle(dir string, entry libraryEntry, item OnlineItem) error {
	db, err := openLibraryIndex(dir)
	if err != nil {
		return err
	}
	defer db.Close()
	_, err = db.Exec(`INSERT INTO wallpaper_titles (path, md5, content_id, title)
		VALUES (?, ?, ?, ?) ON CONFLICT(path) DO UPDATE SET
		md5=excluded.md5, content_id=excluded.content_id, title=excluded.title`,
		entry.Path, entry.MD5, item.ID, item.Title)
	return err
}
