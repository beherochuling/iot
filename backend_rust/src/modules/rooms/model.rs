use chrono::{DateTime, Utc};
use serde::{Deserialize, Deserializer, Serialize};
use sqlx::FromRow;

#[derive(Debug, FromRow, Serialize)]
pub struct Room {
    pub id: u32,
    pub home_id: u32,
    pub title: String,
    pub room_type: Option<String>,
    pub created_at: Option<DateTime<Utc>>,
    pub updated_at: Option<DateTime<Utc>>,
    pub deleted_at: Option<DateTime<Utc>>,
    pub area: Option<f64>,
    pub description: Option<String>,
    #[sqlx(rename = "type")]
    pub type_field: Option<String>,
}

#[derive(Debug, Serialize)]
pub struct RoomResponse {
    pub id: u32,
    pub home_id: u32,
    pub title: String,
    pub room_type: Option<String>,
    pub area: Option<f64>,
    pub description: Option<String>,
    #[serde(rename = "type")]
    pub type_field: Option<String>,
    pub created_at: Option<DateTime<Utc>>,
    pub updated_at: Option<DateTime<Utc>>,
}

impl From<Room> for RoomResponse {
    fn from(room: Room) -> Self {
        Self {
            id: room.id,
            home_id: room.home_id,
            title: room.title,
            room_type: room.room_type,
            area: room.area,
            description: room.description,
            type_field: room.type_field,
            created_at: room.created_at,
            updated_at: room.updated_at,
        }
    }
}

#[derive(Debug, Deserialize)]
pub struct CreateRoomRequest {
    pub home_id: u32,
    pub title: String,
    pub room_type: Option<String>,
    pub area: Option<f64>,
    pub description: Option<String>,
    #[serde(rename = "type")]
    pub type_field: Option<String>,
}

#[derive(Debug, Deserialize)]
pub struct UpdateRoomRequest {
    pub home_id: Option<u32>,
    pub title: Option<String>,
    pub room_type: Option<String>,
    pub area: Option<f64>,
    pub description: Option<String>,
    #[serde(rename = "type")]
    pub type_field: Option<String>,
}

#[derive(Debug, Deserialize)]
pub struct RoomListQuery {
    #[serde(flatten)]
    pub list: crate::common::pagination::ListQuery,
    #[serde(default, deserialize_with = "deserialize_optional_u32")]
    pub home_id: Option<u32>,
    #[serde(default, deserialize_with = "deserialize_optional_u32")]
    pub user_id: Option<u32>,
}

fn deserialize_optional_u32<'de, D>(deserializer: D) -> Result<Option<u32>, D::Error>
where
    D: Deserializer<'de>,
{
    #[derive(Deserialize)]
    #[serde(untagged)]
    enum UintValue {
        Int(u32),
        String(String),
    }

    let value = Option::<UintValue>::deserialize(deserializer)?;
    match value {
        None => Ok(None),
        Some(UintValue::Int(value)) => Ok(Some(value)),
        Some(UintValue::String(value)) => {
            let trimmed = value.trim();
            if trimmed.is_empty() {
                Ok(None)
            } else {
                trimmed
                    .parse::<u32>()
                    .map(Some)
                    .map_err(serde::de::Error::custom)
            }
        }
    }
}
