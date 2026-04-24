use axum::{
    extract::{Path, Query, State},
    Json,
};
use sqlx::MySqlPool;

use crate::auth::AuthenticatedUser;
use crate::common::{pagination::PaginatedResponse, response::ApiResponse};
use crate::error::{AppError, AppResult};

use super::model::{CreateHomeRequest, Home, HomeListQuery, HomeResponse, UpdateHomeRequest};

async fn ensure_home_access(pool: &MySqlPool, home_id: u32, user_id: u32) -> AppResult<Home> {
    let home = sqlx::query_as::<_, Home>(
        "SELECT * FROM iot_home h WHERE h.id = ? AND h.deleted_at IS NULL AND (h.user_id = ? OR EXISTS (SELECT 1 FROM iot_user_home uh WHERE uh.home_id = h.id AND uh.user_id = ? AND uh.deleted_at IS NULL))",
    )
    .bind(home_id)
    .bind(user_id)
    .bind(user_id)
    .fetch_optional(pool)
    .await?;

    home.ok_or(AppError::NotFound)
}

pub async fn create_home(
    auth: AuthenticatedUser,
    State(pool): State<MySqlPool>,
    Json(payload): Json<CreateHomeRequest>,
) -> AppResult<Json<ApiResponse<HomeResponse>>> {
    if payload.title.trim().is_empty() {
        return Err(AppError::BadRequest("title is required".to_string()));
    }

    let mut tx = pool.begin().await?;

    let result = sqlx::query(
        "INSERT INTO iot_home (title, description, address, user_id) VALUES (?, ?, ?, ?)",
    )
    .bind(&payload.title)
    .bind(&payload.description)
    .bind(&payload.address)
    .bind(auth.user_id)
    .execute(&mut *tx)
    .await?;

    let home_id = result.last_insert_id() as u32;
    sqlx::query(
        "INSERT INTO iot_user_home (user_id, home_id, role) VALUES (?, ?, 'owner') ON DUPLICATE KEY UPDATE deleted_at = NULL, role = VALUES(role)",
    )
    .bind(auth.user_id)
    .bind(home_id)
    .execute(&mut *tx)
    .await?;

    tx.commit().await?;

    let home = sqlx::query_as::<_, Home>("SELECT * FROM iot_home WHERE id = ? AND deleted_at IS NULL")
        .bind(home_id)
        .fetch_one(&pool)
        .await?;

    Ok(Json(ApiResponse::success_with_message(
        HomeResponse::from(home),
        "home created",
    )))
}

pub async fn get_home(
    auth: AuthenticatedUser,
    State(pool): State<MySqlPool>,
    Path(id): Path<u32>,
) -> AppResult<Json<ApiResponse<HomeResponse>>> {
    let home = ensure_home_access(&pool, id, auth.user_id).await?;

    Ok(Json(ApiResponse::success(HomeResponse::from(home))))
}

pub async fn list_homes(
    auth: AuthenticatedUser,
    State(pool): State<MySqlPool>,
    Query(params): Query<HomeListQuery>,
) -> AppResult<Json<ApiResponse<PaginatedResponse<HomeResponse>>>> {
    let valid_columns = ["id", "title", "address", "user_id", "created_at", "updated_at"];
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
        "SELECT COUNT(*) as count FROM iot_home h WHERE h.deleted_at IS NULL AND (? IS NULL OR h.user_id = ? OR EXISTS (SELECT 1 FROM iot_user_home uh WHERE uh.home_id = h.id AND uh.user_id = ? AND uh.deleted_at IS NULL)) AND (? = '' OR h.title LIKE ? OR h.description LIKE ? OR h.address LIKE ?)",
    )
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
        "SELECT * FROM iot_home h WHERE h.deleted_at IS NULL AND (? IS NULL OR h.user_id = ? OR EXISTS (SELECT 1 FROM iot_user_home uh WHERE uh.home_id = h.id AND uh.user_id = ? AND uh.deleted_at IS NULL)) AND (? = '' OR h.title LIKE ? OR h.description LIKE ? OR h.address LIKE ?) ORDER BY h.{} {} LIMIT ? OFFSET ?",
        order_column, order_direction
    );

    let homes = sqlx::query_as::<_, Home>(&query)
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

    let data = homes.into_iter().map(HomeResponse::from).collect();
    Ok(Json(ApiResponse::success(PaginatedResponse::new(
        data,
        total.0,
        page,
        per_page,
    ))))
}

pub async fn update_home(
    auth: AuthenticatedUser,
    State(pool): State<MySqlPool>,
    Path(id): Path<u32>,
    Json(payload): Json<UpdateHomeRequest>,
) -> AppResult<Json<ApiResponse<HomeResponse>>> {
    let _existing = ensure_home_access(&pool, id, auth.user_id).await?;

    let mut has_updates = false;
    let mut query_builder = sqlx::QueryBuilder::new("UPDATE iot_home SET ");

    if let Some(title) = &payload.title {
        if has_updates { query_builder.push(", "); }
        query_builder.push("title = ");
        query_builder.push_bind(title);
        has_updates = true;
    }

    if let Some(description) = &payload.description {
        if has_updates { query_builder.push(", "); }
        query_builder.push("description = ");
        query_builder.push_bind(description);
        has_updates = true;
    }

    if let Some(address) = &payload.address {
        if has_updates { query_builder.push(", "); }
        query_builder.push("address = ");
        query_builder.push_bind(address);
        has_updates = true;
    }

    if !has_updates {
        return Err(AppError::BadRequest("no fields to update".to_string()));
    }

    query_builder.push(" WHERE id = ");
    query_builder.push_bind(id);
    query_builder.push(" AND deleted_at IS NULL");
    query_builder.build().execute(&pool).await?;

    let home = ensure_home_access(&pool, id, auth.user_id).await?;

    Ok(Json(ApiResponse::success_with_message(
        HomeResponse::from(home),
        "home updated",
    )))
}

pub async fn delete_home(
    auth: AuthenticatedUser,
    State(pool): State<MySqlPool>,
    Path(id): Path<u32>,
) -> AppResult<Json<ApiResponse<()>>> {
    let _existing = ensure_home_access(&pool, id, auth.user_id).await?;

    sqlx::query("UPDATE iot_user_home SET deleted_at = NOW() WHERE home_id = ? AND deleted_at IS NULL")
        .bind(id)
        .execute(&pool)
        .await?;
    sqlx::query("UPDATE iot_room SET deleted_at = NOW() WHERE home_id = ? AND deleted_at IS NULL")
        .bind(id)
        .execute(&pool)
        .await?;
    sqlx::query("UPDATE iot_device SET deleted_at = NOW() WHERE home_id = ? AND deleted_at IS NULL")
        .bind(id)
        .execute(&pool)
        .await?;

    let result = sqlx::query("UPDATE iot_home SET deleted_at = NOW() WHERE id = ? AND deleted_at IS NULL")
        .bind(id)
        .execute(&pool)
        .await?;

    if result.rows_affected() == 0 {
        return Err(AppError::NotFound);
    }

    Ok(Json(ApiResponse::success_with_message((), "home deleted")))
}
