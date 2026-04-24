use axum::{
    http::StatusCode,
    response::{IntoResponse, Response},
    Json,
};
use serde_json::json;

#[derive(Debug)]
pub enum AppError {
    DatabaseError(sqlx::Error),
    NotFound,
    BadRequest(String),
    Unauthorized(String),
    Forbidden(String),
    InternalError(String),
}

impl From<sqlx::Error> for AppError {
    fn from(err: sqlx::Error) -> Self {
        AppError::DatabaseError(err)
    }
}

impl IntoResponse for AppError {
    fn into_response(self) -> Response {
        let (status, message) = match self {
            AppError::DatabaseError(err) => {
                tracing::error!("database error: {:?}", err);
                (StatusCode::INTERNAL_SERVER_ERROR, "database error")
            }
            AppError::NotFound => (StatusCode::NOT_FOUND, "resource not found"),
            AppError::BadRequest(msg) => {
                return (
                    StatusCode::BAD_REQUEST,
                    Json(json!({
                        "success": false,
                        "message": msg
                    })),
                )
                    .into_response();
            }
            AppError::Unauthorized(msg) => {
                return (
                    StatusCode::UNAUTHORIZED,
                    Json(json!({
                        "success": false,
                        "message": msg
                    })),
                )
                    .into_response();
            }
            AppError::Forbidden(msg) => {
                return (
                    StatusCode::FORBIDDEN,
                    Json(json!({
                        "success": false,
                        "message": msg
                    })),
                )
                    .into_response();
            }
            AppError::InternalError(msg) => {
                tracing::error!("internal error: {}", msg);
                return (
                    StatusCode::INTERNAL_SERVER_ERROR,
                    Json(json!({
                        "success": false,
                        "message": msg
                    })),
                )
                    .into_response();
            }
        };

        (
            status,
            Json(json!({
                "success": false,
                "message": message
            })),
        )
            .into_response()
    }
}

pub type AppResult<T> = Result<T, AppError>;
