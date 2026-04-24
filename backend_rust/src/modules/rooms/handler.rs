use axum::{
    extract::{Path, Query, State},
    Json,
};
use sqlx::MySqlPool;

use crate::auth::AuthenticatedUser;
use crate::common::{pagination::PaginatedResponse, response::ApiResponse};
use crate::error::{AppError, AppResult};

use super::model::{CreateRoomRequest, Room, RoomListQuery, RoomResponse, UpdateRoomRequest};

async fn ensure_home_access(pool: &MySqlPool, home_id: u32, user_id: u32) -> AppResult<()> {
    let exists: Option<(u32,)> = sqlx::query_as(
        "SELECT h.id FROM iot_home h WHERE h.id = ? AND h.deleted_at IS NULL AND (h.user_id = ? OR EXISTS (SELECT 1 FROM iot_user_home uh WHERE uh.home_id = h.id AND uh.user_id = ? AND uh.deleted_at IS NULL))",
    )
    .bind(home_id)
    .bind(user_id)
    .bind(user_id)
    .fetch_optional(pool)
    .await?;

    exists.map(|_| ()).ok_or(AppError::NotFound)
}

async fn ensure_room_access(pool: &MySqlPool, room_id: u32, user_id: u32) -> AppResult<Room> {
    let room = sqlx::query_as::<_, Room>(
        "SELECT r.* FROM iot_room r INNER JOIN iot_home h ON h.id = r.home_id WHERE r.id = ? AND r.deleted_at IS NULL AND h.deleted_at IS NULL AND (h.user_id = ? OR EXISTS (SELECT 1 FROM iot_user_home uh WHERE uh.home_id = h.id AND uh.user_id = ? AND uh.deleted_at IS NULL))",
    )
    .bind(room_id)
    .bind(user_id)
    .bind(user_id)
    .fetch_optional(pool)
    .await?;

    room.ok_or(AppError::NotFound)
}

pub async fn create_room(
    auth: AuthenticatedUser,
    State(pool): State<MySqlPool>,
    Json(payload): Json<CreateRoomRequest>,
) -> AppResult<Json<ApiResponse<RoomResponse>>> {
    if payload.title.trim().is_empty() {
        return Err(AppError::BadRequest("title is required".to_string()));
    }

    ensure_home_access(&pool, payload.home_id, auth.user_id)
        .await
        .map_err(|_| AppError::BadRequest("home does not exist".to_string()))?;

    let result = sqlx::query(
        "INSERT INTO iot_room (home_id, title, room_type, area, description, type) VALUES (?, ?, ?, ?, ?, ?)",
    )
    .bind(payload.home_id)
    .bind(&payload.title)
    .bind(&payload.room_type)
    .bind(payload.area)
    .bind(&payload.description)
    .bind(&payload.type_field)
    .execute(&pool)
    .await?;

    let room_id = result.last_insert_id() as u32;
    let room = sqlx::query_as::<_, Room>("SELECT * FROM iot_room WHERE id = ? AND deleted_at IS NULL")
        .bind(room_id)
        .fetch_one(&pool)
        .await?;

    Ok(Json(ApiResponse::success_with_message(
        RoomResponse::from(room),
        "room created",
    )))
}

pub async fn get_room(
    auth: AuthenticatedUser,
    State(pool): State<MySqlPool>,
    Path(id): Path<u32>,
) -> AppResult<Json<ApiResponse<RoomResponse>>> {
    let room = ensure_room_access(&pool, id, auth.user_id).await?;

    Ok(Json(ApiResponse::success(RoomResponse::from(room))))
}

pub async fn list_rooms(
    auth: AuthenticatedUser,
    State(pool): State<MySqlPool>,
    Query(params): Query<RoomListQuery>,
) -> AppResult<Json<ApiResponse<PaginatedResponse<RoomResponse>>>> {
    let valid_columns = ["id", "home_id", "title", "room_type", "area", "created_at", "updated_at"];
    let order_column = if valid_columns.contains(&params.list.order_column.as_str()) {
        params.list.order_column.clone()
    } else {
        "id".to_string()
    };

    let order_direction = if params.list.order_direction.eq_ignore_ascii_case("desc") {
        "DESC"
    } else {
        "ASC"
    };

    let page = params.list.normalized_page();
    let per_page = params.list.normalized_per_page();
    let offset = params.list.offset();
    let search = format!("%{}%", params.list.search);

    let total: (i64,) = sqlx::query_as(
        "SELECT COUNT(*) as count FROM iot_room r INNER JOIN iot_home h ON h.id = r.home_id WHERE r.deleted_at IS NULL AND h.deleted_at IS NULL AND (? IS NULL OR r.home_id = ?) AND (? IS NULL OR h.user_id = ? OR EXISTS (SELECT 1 FROM iot_user_home uh WHERE uh.home_id = h.id AND uh.user_id = ? AND uh.deleted_at IS NULL)) AND (? = '' OR r.title LIKE ? OR r.description LIKE ? OR r.room_type LIKE ?)",
    )
    .bind(params.home_id)
    .bind(params.home_id)
    .bind(Some(auth.user_id))
    .bind(auth.user_id)
    .bind(auth.user_id)
    .bind(&params.list.search)
    .bind(&search)
    .bind(&search)
    .bind(&search)
    .fetch_one(&pool)
    .await?;

    let query = format!(
        "SELECT r.* FROM iot_room r INNER JOIN iot_home h ON h.id = r.home_id WHERE r.deleted_at IS NULL AND h.deleted_at IS NULL AND (? IS NULL OR r.home_id = ?) AND (? IS NULL OR h.user_id = ? OR EXISTS (SELECT 1 FROM iot_user_home uh WHERE uh.home_id = h.id AND uh.user_id = ? AND uh.deleted_at IS NULL)) AND (? = '' OR r.title LIKE ? OR r.description LIKE ? OR r.room_type LIKE ?) ORDER BY r.{} {} LIMIT ? OFFSET ?",
        order_column, order_direction
    );

    let rooms = sqlx::query_as::<_, Room>(&query)
        .bind(params.home_id)
        .bind(params.home_id)
        .bind(Some(auth.user_id))
        .bind(auth.user_id)
        .bind(auth.user_id)
        .bind(&params.list.search)
        .bind(&search)
        .bind(&search)
        .bind(&search)
        .bind(per_page)
        .bind(offset)
        .fetch_all(&pool)
        .await?;

    let data = rooms.into_iter().map(RoomResponse::from).collect();
    Ok(Json(ApiResponse::success(PaginatedResponse::new(
        data,
        total.0,
        page,
        per_page,
    ))))
}

pub async fn update_room(
    auth: AuthenticatedUser,
    State(pool): State<MySqlPool>,
    Path(id): Path<u32>,
    Json(payload): Json<UpdateRoomRequest>,
) -> AppResult<Json<ApiResponse<RoomResponse>>> {
    let _existing = ensure_room_access(&pool, id, auth.user_id).await?;

    if let Some(home_id) = payload.home_id {
        ensure_home_access(&pool, home_id, auth.user_id)
            .await
            .map_err(|_| AppError::BadRequest("home does not exist".to_string()))?;
    }

    let mut has_updates = false;
    let mut query_builder = sqlx::QueryBuilder::new("UPDATE iot_room SET ");

    if let Some(home_id) = payload.home_id {
        if has_updates { query_builder.push(", "); }
        query_builder.push("home_id = ");
        query_builder.push_bind(home_id);
        has_updates = true;
    }

    if let Some(title) = &payload.title {
        if has_updates { query_builder.push(", "); }
        query_builder.push("title = ");
        query_builder.push_bind(title);
        has_updates = true;
    }

    if let Some(room_type) = &payload.room_type {
        if has_updates { query_builder.push(", "); }
        query_builder.push("room_type = ");
        query_builder.push_bind(room_type);
        has_updates = true;
    }

    if let Some(area) = payload.area {
        if has_updates { query_builder.push(", "); }
        query_builder.push("area = ");
        query_builder.push_bind(area);
        has_updates = true;
    }

    if let Some(description) = &payload.description {
        if has_updates { query_builder.push(", "); }
        query_builder.push("description = ");
        query_builder.push_bind(description);
        has_updates = true;
    }

    if let Some(type_field) = &payload.type_field {
        if has_updates { query_builder.push(", "); }
        query_builder.push("type = ");
        query_builder.push_bind(type_field);
        has_updates = true;
    }

    if !has_updates {
        return Err(AppError::BadRequest("no fields to update".to_string()));
    }

    query_builder.push(" WHERE id = ");
    query_builder.push_bind(id);
    query_builder.push(" AND deleted_at IS NULL");
    query_builder.build().execute(&pool).await?;

    let room = ensure_room_access(&pool, id, auth.user_id).await?;

    Ok(Json(ApiResponse::success_with_message(
        RoomResponse::from(room),
        "room updated",
    )))
}

pub async fn delete_room(
    auth: AuthenticatedUser,
    State(pool): State<MySqlPool>,
    Path(id): Path<u32>,
) -> AppResult<Json<ApiResponse<()>>> {
    let _existing = ensure_room_access(&pool, id, auth.user_id).await?;

    sqlx::query("UPDATE iot_device SET deleted_at = NOW() WHERE room_id = ? AND deleted_at IS NULL")
        .bind(id)
        .execute(&pool)
        .await?;

    let result = sqlx::query("UPDATE iot_room SET deleted_at = NOW() WHERE id = ? AND deleted_at IS NULL")
        .bind(id)
        .execute(&pool)
        .await?;

    if result.rows_affected() == 0 {
        return Err(AppError::NotFound);
    }

    Ok(Json(ApiResponse::success_with_message((), "room deleted")))
}
