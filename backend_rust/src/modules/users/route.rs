use axum::{
    routing::{delete, get, post, put},
    Router,
};

use crate::auth::AppState;
use super::handler::{delete_user, get_user, list_users, login, register, update_user};

pub fn create_routes(state: AppState) -> Router {
    Router::new()
        .route("/api/auth/register", post(register))
        .route("/api/auth/login", post(login))
        .route("/api/users", get(list_users))
        .route("/api/users/:id", get(get_user))
        .route("/api/users/:id", put(update_user))
        .route("/api/users/:id", delete(delete_user))
        .with_state(state)
}
