use axum::{
    routing::{delete, get, post, put},
    Router,
};

use crate::auth::AppState;
use super::handler::{create_device, delete_device, get_device, list_devices, update_device};

pub fn create_routes(state: AppState) -> Router {
    Router::new()
        .route("/api/devices", post(create_device))
        .route("/api/devices", get(list_devices))
        .route("/api/devices/:id", get(get_device))
        .route("/api/devices/:id", put(update_device))
        .route("/api/devices/:id", delete(delete_device))
        .with_state(state)
}
