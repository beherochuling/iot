mod auth;
mod common;
mod config;
mod db;
mod error;
mod modules;
mod aliyun_iot;

use auth::AppState;
use config::Config;
use tower_http::cors::{Any, CorsLayer};

#[tokio::main]
async fn main() {
    dotenv::dotenv().ok();

    tracing_subscriber::fmt().with_target(false).compact().init();

    let config = Config::from_env().expect("failed to load config");

    let pool = db::create_pool()
        .await
        .expect("failed to connect database");

    db::init_db(&pool)
        .await
        .expect("failed to initialize database schema");

    let cors = CorsLayer::new()
        .allow_origin(Any)
        .allow_methods(Any)
        .allow_headers(Any);

    let app_state = AppState { pool: pool.clone() };

    let users_routes = modules::users::create_routes(app_state.clone());
    let homes_routes = modules::homes::create_routes(app_state.clone());
    let rooms_routes = modules::rooms::create_routes(app_state.clone());
    let devices_routes = modules::devices::create_routes(app_state.clone());

    let app = users_routes
        .merge(homes_routes)
        .merge(rooms_routes)
        .merge(devices_routes)
        .layer(cors);

    let addr = config.server_addr();
    let listener = tokio::net::TcpListener::bind(&addr)
        .await
        .expect("failed to bind port");

    tracing::info!("server listening on http://{}", addr);

    axum::serve(listener, app)
        .await
        .expect("server exited with error");
}
