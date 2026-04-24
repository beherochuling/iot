use axum::{
    routing::{delete, get, post, put},
    Router,
};

use crate::auth::AppState;
use super::handler::{create_room, delete_room, get_room, list_rooms, update_room};

pub fn create_routes(state: AppState) -> Router {
    Router::new()
        .route("/api/rooms", post(create_room))
        .route("/api/rooms", get(list_rooms))
        .route("/api/rooms/:id", get(get_room))
        .route("/api/rooms/:id", put(update_room))
        .route("/api/rooms/:id", delete(delete_room))
        .with_state(state)
}

