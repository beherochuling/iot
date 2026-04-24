use axum::{
    extract::{Path, Query, State},
    Json,
};
use sha2::{Digest, Sha256};
use sqlx::MySqlPool;

use crate::auth::{create_session, AuthenticatedUser};
use crate::common::{
    pagination::{ListQuery, PaginatedResponse},
    response::ApiResponse,
};
use crate::error::{AppError, AppResult};

use super::model::{AuthResponse, LoginRequest, RegisterRequest, UpdateUserRequest, User, UserResponse};

fn hash_password(password: &str) -> String {
    let mut hasher = Sha256::new();
    hasher.update(password.as_bytes());
    format!("{:x}", hasher.finalize())
}

pub async fn register(
    State(pool): State<MySqlPool>,
    Json(payload): Json<RegisterRequest>,
) -> AppResult<Json<ApiResponse<AuthResponse>>> {
    if payload.title.trim().is_empty() || payload.password.trim().is_empty() {
        return Err(AppError::BadRequest("title and password are required".to_string()));
    }

    let existing = sqlx::query_as::<_, User>(
        "SELECT * FROM iot_user WHERE deleted_at IS NULL AND (title = ? OR (? IS NOT NULL AND email = ?) OR (? IS NOT NULL AND phone = ?)) LIMIT 1",
    )
    .bind(&payload.title)
    .bind(&payload.email)
    .bind(&payload.email)
    .bind(&payload.phone)
    .bind(&payload.phone)
    .fetch_optional(&pool)
    .await?;

    if existing.is_some() {
        return Err(AppError::BadRequest("user already exists".to_string()));
    }

    let password_hash = hash_password(&payload.password);

    let result = sqlx::query(
        "INSERT INTO iot_user (email, phone, title, avatar_url, password_hash) VALUES (?, ?, ?, ?, ?)",
    )
    .bind(&payload.email)
    .bind(&payload.phone)
    .bind(&payload.title)
    .bind(&payload.avatar_url)
    .bind(&password_hash)
    .execute(&pool)
    .await?;

    let user_id = result.last_insert_id() as u32;
    let user = sqlx::query_as::<_, User>("SELECT * FROM iot_user WHERE id = ? AND deleted_at IS NULL")
        .bind(user_id)
        .fetch_one(&pool)
        .await?;
    let session = create_session(&pool, user.id).await?;

    Ok(Json(ApiResponse::success_with_message(
        AuthResponse {
            user: UserResponse::from(user),
            token: session.token,
        },
        "register success",
    )))
}

pub async fn login(
    State(pool): State<MySqlPool>,
    Json(payload): Json<LoginRequest>,
) -> AppResult<Json<ApiResponse<AuthResponse>>> {
    if payload.account.trim().is_empty() || payload.password.trim().is_empty() {
        return Err(AppError::BadRequest("account and password are required".to_string()));
    }

    let user = sqlx::query_as::<_, User>(
        "SELECT * FROM iot_user WHERE deleted_at IS NULL AND (title = ? OR email = ? OR phone = ?) LIMIT 1",
    )
    .bind(&payload.account)
    .bind(&payload.account)
    .bind(&payload.account)
    .fetch_optional(&pool)
    .await?
    .ok_or_else(|| AppError::BadRequest("invalid account or password".to_string()))?;

    if user.password_hash != hash_password(&payload.password) {
        return Err(AppError::BadRequest("invalid account or password".to_string()));
    }
    let session = create_session(&pool, user.id).await?;

    Ok(Json(ApiResponse::success_with_message(
        AuthResponse {
            user: UserResponse::from(user),
            token: session.token,
        },
        "login success",
    )))
}

pub async fn get_user(
    auth: AuthenticatedUser,
    State(pool): State<MySqlPool>,
    Path(id): Path<u32>,
) -> AppResult<Json<ApiResponse<UserResponse>>> {
    if auth.user_id != id {
        return Err(AppError::Forbidden("cannot access other users".to_string()));
    }

    let user = sqlx::query_as::<_, User>("SELECT * FROM iot_user WHERE id = ? AND deleted_at IS NULL")
        .bind(id)
        .fetch_optional(&pool)
        .await?
        .ok_or(AppError::NotFound)?;

    Ok(Json(ApiResponse::success(UserResponse::from(user))))
}

pub async fn list_users(
    auth: AuthenticatedUser,
    State(pool): State<MySqlPool>,
    Query(params): Query<ListQuery>,
) -> AppResult<Json<ApiResponse<PaginatedResponse<UserResponse>>>> {
    let page = params.normalized_page();
    let per_page = params.normalized_per_page();
    let offset = params.offset();

    let total: (i64,) = sqlx::query_as(
        "SELECT COUNT(*) as count FROM iot_user WHERE id = ? AND deleted_at IS NULL",
    )
    .bind(auth.user_id)
    .fetch_one(&pool)
    .await?;

    let users = sqlx::query_as::<_, User>(
        "SELECT * FROM iot_user WHERE id = ? AND deleted_at IS NULL ORDER BY id DESC LIMIT ? OFFSET ?",
    )
        .bind(auth.user_id)
        .bind(per_page)
        .bind(offset)
        .fetch_all(&pool)
        .await?;

    let data = users.into_iter().map(UserResponse::from).collect();
    Ok(Json(ApiResponse::success(PaginatedResponse::new(
        data,
        total.0,
        page,
        per_page,
    ))))
}

pub async fn update_user(
    auth: AuthenticatedUser,
    State(pool): State<MySqlPool>,
    Path(id): Path<u32>,
    Json(payload): Json<UpdateUserRequest>,
) -> AppResult<Json<ApiResponse<UserResponse>>> {
    if auth.user_id != id {
        return Err(AppError::Forbidden("cannot update other users".to_string()));
    }

    let _existing = sqlx::query_as::<_, User>("SELECT * FROM iot_user WHERE id = ? AND deleted_at IS NULL")
        .bind(id)
        .fetch_optional(&pool)
        .await?
        .ok_or(AppError::NotFound)?;

    let mut has_updates = false;
    let mut query_builder = sqlx::QueryBuilder::new("UPDATE iot_user SET ");

    if let Some(email) = &payload.email {
        if has_updates { query_builder.push(", "); }
        query_builder.push("email = ");
        query_builder.push_bind(email);
        has_updates = true;
    }

    if let Some(phone) = &payload.phone {
        if has_updates { query_builder.push(", "); }
        query_builder.push("phone = ");
        query_builder.push_bind(phone);
        has_updates = true;
    }

    if let Some(title) = &payload.title {
        if has_updates { query_builder.push(", "); }
        query_builder.push("title = ");
        query_builder.push_bind(title);
        has_updates = true;
    }

    if let Some(avatar_url) = &payload.avatar_url {
        if has_updates { query_builder.push(", "); }
        query_builder.push("avatar_url = ");
        query_builder.push_bind(avatar_url);
        has_updates = true;
    }

    if let Some(password) = &payload.password {
        if has_updates { query_builder.push(", "); }
        query_builder.push("password_hash = ");
        query_builder.push_bind(hash_password(password));
        has_updates = true;
    }

    if !has_updates {
        return Err(AppError::BadRequest("no fields to update".to_string()));
    }

    query_builder.push(" WHERE id = ");
    query_builder.push_bind(id);
    query_builder.push(" AND deleted_at IS NULL");
    query_builder.build().execute(&pool).await?;

    let user = sqlx::query_as::<_, User>("SELECT * FROM iot_user WHERE id = ? AND deleted_at IS NULL")
        .bind(id)
        .fetch_one(&pool)
        .await?;

    Ok(Json(ApiResponse::success_with_message(
        UserResponse::from(user),
        "user updated",
    )))
}

pub async fn delete_user(
    auth: AuthenticatedUser,
    State(pool): State<MySqlPool>,
    Path(id): Path<u32>,
) -> AppResult<Json<ApiResponse<()>>> {
    if auth.user_id != id {
        return Err(AppError::Forbidden("cannot delete other users".to_string()));
    }

    let result = sqlx::query("UPDATE iot_user SET deleted_at = NOW() WHERE id = ? AND deleted_at IS NULL")
        .bind(id)
        .execute(&pool)
        .await?;

    if result.rows_affected() == 0 {
        return Err(AppError::NotFound);
    }

    Ok(Json(ApiResponse::success_with_message((), "user deleted")))
}
