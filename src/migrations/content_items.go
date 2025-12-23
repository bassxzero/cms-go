package migrations

import (
	"database/sql"
	"fmt"
)

var createDB = `CREATE DATABASE IF NOT EXISTS cms /*!40100 DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci / /!80016 DEFAULT ENCRYPTION='N' */;`

var createContentItemsTable = `
CREATE TABLE IF NOT EXISTS content_items (
  id bigint unsigned NOT NULL AUTO_INCREMENT,
  tenant_id int unsigned NOT NULL,
  title varchar(255) COLLATE utf8mb4_unicode_ci DEFAULT NULL,
  body text COLLATE utf8mb4_unicode_ci,
  url_slug varchar(255) COLLATE utf8mb4_unicode_ci NOT NULL,
  published_datetime datetime DEFAULT NULL,
  seo_title varchar(255) COLLATE utf8mb4_unicode_ci NOT NULL,
  seo_description varchar(255) COLLATE utf8mb4_unicode_ci DEFAULT NULL,
  display_status enum('draft','published','archived') COLLATE utf8mb4_unicode_ci NOT NULL DEFAULT 'draft',
  display_start_datetime datetime DEFAULT NULL,
  display_end_datetime datetime DEFAULT NULL,
  metadata json DEFAULT NULL,
  created_at timestamp NULL DEFAULT NULL,
  updated_at timestamp NULL DEFAULT NULL,
  deleted_at timestamp NULL DEFAULT NULL,
  PRIMARY KEY (id),
  KEY content_items_tenant_id_index (tenant_id),
  KEY content_items_url_slug_index (url_slug),
  KEY content_items_display_start_datetime_index (display_start_datetime),
  KEY content_items_display_end_datetime_index (display_end_datetime)
) ENGINE=InnoDB AUTO_INCREMENT=0 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
`

func Up(db *sql.DB) {
	_, err := db.Exec(createContentItemsTable)

	if err != nil {
		panic(fmt.Errorf("Failed to create table: %v", err))
	}
}
