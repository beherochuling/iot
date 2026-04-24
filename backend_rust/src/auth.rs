use async_trait::async_trait;
use axum::{
    extract::{FromRef, FromRequestParts},
    http::{header, request::Parts},
};
use chrono::{DateTime, Duration, Utc};
use rand::RngCore;
use serde::Serialize;
use sqlx::{FromRow, MySqlPool};

use crate::error::{AppError, AppResult};

#[derive(Clone)]
pub struct AppState {
    pub pool: MySqlPool,
}

impl FromRef<AppState> for MySqlPool {
    fn from_ref(state: &AppState) -> Self {
        state.pool.clone()
    }
}

#[derive(Debug, Clone, FromRow, Serialize)]
pub struct UserSession {
    pub token: String,
    pub user_id: u32,
    pub expires_at: DateTime<Utc>,
}

#[derive(Debug, Clone)]
pub struct AuthenticatedUser {
    pub user_id: u32,
    pub token: String,
}

fn generate_token() -> String {
    let mut bytes = [0u8; 32];
    rand::thread_rng().fill_bytes(&mut bytes);
    bytes.iter().map(|byte| format!("{:02x}", byte)).collect()
}

pub async fn create_session(pool: &MySqlPool, user_id: u32) -> AppResult<UserSession> {
    let token = generate_token();
    let expires_at = Utc::now() + Duration::days(30);

    sqlx::query(
        "INSERT INTO iot_user_session (token, user_id, expires_at) VALUES (?, ?, ?)",
    )
    .bind(&token)
    .bind(user_id)
    .bind(expires_at)
    .execute(pool)
    .await?;

    Ok(UserSession {
        token,
        user_id,
        expires_at,
    })
}

pub async fn get_session(pool: &MySqlPool, token: &str) -> AppResult<Option<UserSession>> {
    let session = sqlx::query_as::<_, UserSession>(
        "SELECT token, user_id, expires_at FROM iot_user_session WHERE token = ? AND deleted_at IS NULL AND expires_at > UTC_TIMESTAMP() LIMIT 1",
    )
    .bind(token)
    .fetch_optional(pool)
    .await?;

    Ok(session)
}

fn bearer_token(parts: &Parts) -> Option<String> {
    let header_value = parts.headers.get(header::AUTHORIZATION)?.to_str().ok()?;
    let token = header_value.strip_prefix("Bearer ")?;
    let trimmed = token.trim();
    if trimmed.is_empty() {
        None
    } else {
        Some(trimmed.to_string())
    }
}

#[async_trait]
impl FromRequestParts<AppState> for AuthenticatedUser {
    type Rejection = AppError;

    async fn from_request_parts(parts: &mut Parts, state: &AppState) -> Result<Self, Self::Rejection> {
        let token = bearer_token(parts)
            .ok_or_else(|| AppError::Unauthorized("authorization token is required".to_string()))?;

        let session = get_session(&state.pool, &token)
            .await?
            .ok_or_else(|| AppError::Unauthorized("invalid or expired token".to_string()))?;

        Ok(Self {
            user_id: session.user_id,
            token,
        })
    }
}
