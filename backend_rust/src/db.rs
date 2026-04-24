use sqlx::{MySql, Pool};
use std::env;

pub type DbPool = Pool<MySql>;

pub async fn create_pool() -> Result<DbPool, sqlx::Error> {
    let database_url = env::var("DATABASE_URL").expect("DATABASE_URL must be set");

    sqlx::mysql::MySqlPoolOptions::new()
        .max_connections(5)
        .connect(&database_url)
        .await
}

pub async fn init_db(pool: &DbPool) -> Result<(), sqlx::Error> {
    let statements = [
        r#"
        CREATE TABLE IF NOT EXISTS iot_user (
            id INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
            email VARCHAR(255) NULL UNIQUE,
            phone VARCHAR(64) NULL UNIQUE,
            title VARCHAR(255) NOT NULL,
            avatar_url VARCHAR(512) NULL,
            password_hash VARCHAR(255) NOT NULL,
            created_at TIMESTAMP NULL DEFAULT CURRENT_TIMESTAMP,
            updated_at TIMESTAMP NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
            deleted_at TIMESTAMP NULL DEFAULT NULL
        ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4
        "#,
        r#"
        CREATE TABLE IF NOT EXISTS iot_home (
            id INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
            title VARCHAR(255) NOT NULL,
            description TEXT NULL,
            address VARCHAR(255) NULL,
            user_id INT UNSIGNED NOT NULL,
            created_at TIMESTAMP NULL DEFAULT CURRENT_TIMESTAMP,
            updated_at TIMESTAMP NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
            deleted_at TIMESTAMP NULL DEFAULT NULL,
            INDEX idx_iot_home_user_id (user_id)
        ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4
        "#,
        r#"
        CREATE TABLE IF NOT EXISTS iot_user_home (
            user_id INT UNSIGNED NOT NULL,
            home_id INT UNSIGNED NOT NULL,
            role ENUM('owner', 'admin', 'member') NOT NULL DEFAULT 'owner',
            created_at TIMESTAMP NULL DEFAULT CURRENT_TIMESTAMP,
            deleted_at TIMESTAMP NULL DEFAULT NULL,
            PRIMARY KEY (user_id, home_id),
            INDEX idx_iot_user_home_home_id (home_id)
        ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4
        "#,
        r#"
        CREATE TABLE IF NOT EXISTS iot_user_session (
            token VARCHAR(128) PRIMARY KEY,
            user_id INT UNSIGNED NOT NULL,
            expires_at TIMESTAMP NOT NULL,
            created_at TIMESTAMP NULL DEFAULT CURRENT_TIMESTAMP,
            deleted_at TIMESTAMP NULL DEFAULT NULL,
            INDEX idx_iot_user_session_user_id (user_id),
            INDEX idx_iot_user_session_expires_at (expires_at)
        ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4
        "#,
        r#"
        CREATE TABLE IF NOT EXISTS iot_room (
            id INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
            home_id INT UNSIGNED NOT NULL,
            title VARCHAR(255) NOT NULL,
            room_type VARCHAR(100) NULL,
            area DOUBLE NULL,
            description TEXT NULL,
            type VARCHAR(100) NULL,
            created_at TIMESTAMP NULL DEFAULT CURRENT_TIMESTAMP,
            updated_at TIMESTAMP NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
            deleted_at TIMESTAMP NULL DEFAULT NULL,
            INDEX idx_iot_room_home_id (home_id)
        ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4
        "#,
        r#"
        CREATE TABLE IF NOT EXISTS iot_device (
            id INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
            home_id INT UNSIGNED NOT NULL,
            room_id INT UNSIGNED NOT NULL,
            user_id INT UNSIGNED NOT NULL,
            title VARCHAR(255) NOT NULL,
            device_type VARCHAR(100) NOT NULL,
            description TEXT NULL,
            is_on TINYINT(1) NOT NULL DEFAULT 0,
            created_at TIMESTAMP NULL DEFAULT CURRENT_TIMESTAMP,
            updated_at TIMESTAMP NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
            deleted_at TIMESTAMP NULL DEFAULT NULL,
            INDEX idx_iot_device_home_id (home_id),
            INDEX idx_iot_device_room_id (room_id),
            INDEX idx_iot_device_user_id (user_id)
        ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4
        "#,
    ];

    for statement in statements {
        sqlx::query(statement).execute(pool).await?;
    }

    let avatar_column_exists: Option<(i32,)> = sqlx::query_as(
        r#"
        SELECT 1
        FROM information_schema.COLUMNS
        WHERE TABLE_SCHEMA = DATABASE()
          AND TABLE_NAME = 'iot_user'
          AND COLUMN_NAME = 'avatar_url'
        LIMIT 1
        "#,
    )
    .fetch_optional(pool)
    .await?;

    if avatar_column_exists.is_none() {
        sqlx::query("ALTER TABLE iot_user ADD COLUMN avatar_url VARCHAR(512) NULL AFTER title")
            .execute(pool)
            .await?;
    }

    sqlx::query(
        r#"
        INSERT INTO iot_user_home (user_id, home_id, role)
        SELECT h.user_id, h.id, 'owner'
        FROM iot_home h
        WHERE h.deleted_at IS NULL
          AND h.user_id <> 0
          AND NOT EXISTS (
              SELECT 1
              FROM iot_user_home uh
              WHERE uh.user_id = h.user_id
                AND uh.home_id = h.id
          )
        "#,
    )
    .execute(pool)
    .await?;

    sqlx::query(
        r#"
        UPDATE iot_home h
        JOIN (
            SELECT home_id, MIN(user_id) AS user_id
            FROM iot_user_home
            WHERE deleted_at IS NULL
            GROUP BY home_id
        ) uh ON uh.home_id = h.id
        SET h.user_id = uh.user_id
        WHERE h.user_id = 0
        "#,
    )
    .execute(pool)
    .await?;

    Ok(())
}
