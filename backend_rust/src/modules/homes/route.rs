use axum::{
    routing::{delete, get, post, put},
    Router,
};

use crate::auth::AppState;
use super::handler::{create_home, delete_home, get_home, list_homes, update_home};

pub fn create_routes(state: AppState) -> Router {
    Router::new()
        .route("/api/homes", post(create_home))
        .route("/api/homes", get(list_homes))
        .route("/api/homes/:id", get(get_home))
        .route("/api/homes/:id", put(update_home))
        .route("/api/homes/:id", delete(delete_home))
        .with_state(state)
}

