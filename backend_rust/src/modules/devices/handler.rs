use axum::{
    extract::{Path, Query, State},
    Json,
};
use sqlx::MySqlPool;

use crate::auth::AuthenticatedUser;
use crate::common::{pagination::PaginatedResponse, response::ApiResponse};
use crate::error::{AppError, AppResult};

use super::model::{CreateDeviceRequest, Device, DeviceListQuery, DeviceResponse, UpdateDeviceRequest};

#[derive(sqlx::FromRow)]
struct RoomOwner {
    home_id: u32,
    user_id: u32,
}

async fn get_room_owner(pool: &MySqlPool, room_id: u32) -> AppResult<RoomOwner> {
    sqlx::query_as::<_, RoomOwner>(
        "SELECT r.home_id, COALESCE(NULLIF(h.user_id, 0), (SELECT uh.user_id FROM iot_user_home uh WHERE uh.home_id = h.id AND uh.deleted_at IS NULL ORDER BY CASE uh.role WHEN 'owner' THEN 0 WHEN 'admin' THEN 1 ELSE 2 END, uh.created_at ASC LIMIT 1)) AS user_id FROM iot_room r INNER JOIN iot_home h ON h.id = r.home_id WHERE r.id = ? AND r.deleted_at IS NULL AND h.deleted_at IS NULL",
    )
    .bind(room_id)
    .fetch_optional(pool)
    .await?
    .ok_or_else(|| AppError::BadRequest("room does not exist".to_string()))
}

async fn ensure_device_access(pool: &MySqlPool, device_id: u32, user_id: u32) -> AppResult<Device> {
    let device = sqlx::query_as::<_, Device>(
        "SELECT d.* FROM iot_device d INNER JOIN iot_home h ON h.id = d.home_id WHERE d.id = ? AND d.deleted_at IS NULL AND h.deleted_at IS NULL AND (h.user_id = ? OR EXISTS (SELECT 1 FROM iot_user_home uh WHERE uh.home_id = h.id AND uh.user_id = ? AND uh.deleted_at IS NULL))",
    )
    .bind(device_id)
    .bind(user_id)
    .bind(user_id)
    .fetch_optional(pool)
    .await?;

    device.ok_or(AppError::NotFound)
}

pub async fn create_device(
    auth: AuthenticatedUser,
    State(pool): State<MySqlPool>,
    Json(payload): Json<CreateDeviceRequest>,
) -> AppResult<Json<ApiResponse<DeviceResponse>>> {
    if payload.title.trim().is_empty() || payload.device_type.trim().is_empty() {
        return Err(AppError::BadRequest("title and device_type are required".to_string()));
    }

    let owner = get_room_owner(&pool, payload.room_id).await?;
    if owner.user_id != auth.user_id {
        return Err(AppError::Forbidden("cannot create device in another user's room".to_string()));
    }
    let is_on = if payload.is_on.unwrap_or(false) { 1 } else { 0 };

    let result = sqlx::query(
        "INSERT INTO iot_device (home_id, room_id, user_id, title, device_type, description, is_on) VALUES (?, ?, ?, ?, ?, ?, ?)",
    )
    .bind(owner.home_id)
    .bind(payload.room_id)
    .bind(owner.user_id)
    .bind(&payload.title)
    .bind(&payload.device_type)
    .bind(&payload.description)
    .bind(is_on)
    .execute(&pool)
    .await?;

    let device = sqlx::query_as::<_, Device>("SELECT * FROM iot_device WHERE id = ? AND deleted_at IS NULL")
        .bind(result.last_insert_id() as u32)
        .fetch_one(&pool)
        .await?;

    Ok(Json(ApiResponse::success_with_message(
        DeviceResponse::from(device),
        "device created",
    )))
}

pub async fn get_device(
    auth: AuthenticatedUser,
    State(pool): State<MySqlPool>,
    Path(id): Path<u32>,
) -> AppResult<Json<ApiResponse<DeviceResponse>>> {
    let device = ensure_device_access(&pool, id, auth.user_id).await?;

    Ok(Json(ApiResponse::success(DeviceResponse::from(device))))
}

pub async fn list_devices(
    auth: AuthenticatedUser,
    State(pool): State<MySqlPool>,
    Query(params): Query<DeviceListQuery>,
) -> AppResult<Json<ApiResponse<PaginatedResponse<DeviceResponse>>>> {
    let valid_columns = ["id", "home_id", "room_id", "title", "device_type", "created_at", "updated_at"];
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
        "SELECT COUNT(*) as count FROM iot_device d INNER JOIN iot_home h ON h.id = d.home_id WHERE d.deleted_at IS NULL AND h.deleted_at IS NULL AND (? IS NULL OR h.user_id = ? OR EXISTS (SELECT 1 FROM iot_user_home uh WHERE uh.home_id = h.id AND uh.user_id = ? AND uh.deleted_at IS NULL)) AND (? IS NULL OR d.home_id = ?) AND (? IS NULL OR d.room_id = ?) AND (? = '' OR d.title LIKE ? OR d.description LIKE ? OR d.device_type LIKE ?)",
    )
    .bind(Some(auth.user_id))
    .bind(auth.user_id)
    .bind(auth.user_id)
    .bind(params.home_id)
    .bind(params.home_id)
    .bind(params.room_id)
    .bind(params.room_id)
    .bind(&params.list.search)
    .bind(&search)
    .bind(&search)
    .bind(&search)
    .fetch_one(&pool)
    .await?;

    let query = format!(
        "SELECT d.* FROM iot_device d INNER JOIN iot_home h ON h.id = d.home_id WHERE d.deleted_at IS NULL AND h.deleted_at IS NULL AND (? IS NULL OR h.user_id = ? OR EXISTS (SELECT 1 FROM iot_user_home uh WHERE uh.home_id = h.id AND uh.user_id = ? AND uh.deleted_at IS NULL)) AND (? IS NULL OR d.home_id = ?) AND (? IS NULL OR d.room_id = ?) AND (? = '' OR d.title LIKE ? OR d.description LIKE ? OR d.device_type LIKE ?) ORDER BY d.{} {} LIMIT ? OFFSET ?",
        order_column, order_direction
    );

    let devices = sqlx::query_as::<_, Device>(&query)
        .bind(Some(auth.user_id))
        .bind(auth.user_id)
        .bind(auth.user_id)
        .bind(params.home_id)
        .bind(params.home_id)
        .bind(params.room_id)
        .bind(params.room_id)
        .bind(&params.list.search)
        .bind(&search)
        .bind(&search)
        .bind(&search)
        .bind(per_page)
        .bind(offset)
        .fetch_all(&pool)
        .await?;

    let data = devices.into_iter().map(DeviceResponse::from).collect();
    Ok(Json(ApiResponse::success(PaginatedResponse::new(
        data,
        total.0,
        page,
        per_page,
    ))))
}

pub async fn update_device(
    auth: AuthenticatedUser,
    State(pool): State<MySqlPool>,
    Path(id): Path<u32>,
    Json(payload): Json<UpdateDeviceRequest>,
) -> AppResult<Json<ApiResponse<DeviceResponse>>> {
    let existing = ensure_device_access(&pool, id, auth.user_id).await?;

    let owner = if let Some(room_id) = payload.room_id {
        Some(get_room_owner(&pool, room_id).await?)
    } else {
        None
    };

    if let Some(owner) = owner.as_ref() {
        if owner.user_id != auth.user_id {
            return Err(AppError::Forbidden("cannot move device to another user's room".to_string()));
        }
    }

    let mut has_updates = false;
    let mut query_builder = sqlx::QueryBuilder::new("UPDATE iot_device SET ");

    if let Some(room_id) = payload.room_id {
        let owner = owner.as_ref().expect("owner exists when room_id exists");
        if has_updates { query_builder.push(", "); }
        query_builder.push("room_id = ");
        query_builder.push_bind(room_id);
        has_updates = true;

        query_builder.push(", home_id = ");
        query_builder.push_bind(owner.home_id);
        query_builder.push(", user_id = ");
        query_builder.push_bind(owner.user_id);
    }

    if let Some(title) = &payload.title {
        if has_updates { query_builder.push(", "); }
        query_builder.push("title = ");
        query_builder.push_bind(title);
        has_updates = true;
    }

    if let Some(device_type) = &payload.device_type {
        if has_updates { query_builder.push(", "); }
        query_builder.push("device_type = ");
        query_builder.push_bind(device_type);
        has_updates = true;
    }

    if let Some(description) = &payload.description {
        if has_updates { query_builder.push(", "); }
        query_builder.push("description = ");
        query_builder.push_bind(description);
        has_updates = true;
    }

    if let Some(is_on) = payload.is_on {
        if has_updates { query_builder.push(", "); }
        query_builder.push("is_on = ");
        query_builder.push_bind(if is_on { 1 } else { 0 });
        has_updates = true;
    }

    if !has_updates {
        return Err(AppError::BadRequest("no fields to update".to_string()));
    }

    query_builder.push(" WHERE id = ");
    query_builder.push_bind(id);
    query_builder.push(" AND deleted_at IS NULL");
    query_builder.build().execute(&pool).await?;

    let device = ensure_device_access(&pool, existing.id, auth.user_id).await?;

    Ok(Json(ApiResponse::success_with_message(
        DeviceResponse::from(device),
        "device updated",
    )))
}

pub async fn delete_device(
    auth: AuthenticatedUser,
    State(pool): State<MySqlPool>,
    Path(id): Path<u32>,
) -> AppResult<Json<ApiResponse<()>>> {
    let _existing = ensure_device_access(&pool, id, auth.user_id).await?;

    let result = sqlx::query("UPDATE iot_device SET deleted_at = NOW() WHERE id = ? AND deleted_at IS NULL")
        .bind(id)
        .execute(&pool)
        .await?;

    if result.rows_affected() == 0 {
        return Err(AppError::NotFound);
    }

    Ok(Json(ApiResponse::success_with_message((), "device deleted")))
}
