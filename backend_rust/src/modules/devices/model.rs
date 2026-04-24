use chrono::{DateTime, Utc};
use serde::{Deserialize, Deserializer, Serialize};
use sqlx::FromRow;

#[derive(Debug, FromRow, Serialize)]
pub struct Device {
    pub id: u32,
    pub home_id: u32,
    pub room_id: u32,
    pub user_id: u32,
    pub title: String,
    pub device_type: String,
    pub description: Option<String>,
    pub is_on: i8,
    pub created_at: Option<DateTime<Utc>>,
    pub updated_at: Option<DateTime<Utc>>,
    pub deleted_at: Option<DateTime<Utc>>,
}

#[derive(Debug, Serialize)]
pub struct DeviceResponse {
    pub id: u32,
    pub home_id: u32,
    pub room_id: u32,
    pub user_id: u32,
    pub title: String,
    pub device_type: String,
    pub description: Option<String>,
    pub is_on: bool,
    pub created_at: Option<DateTime<Utc>>,
    pub updated_at: Option<DateTime<Utc>>,
}

impl From<Device> for DeviceResponse {
    fn from(device: Device) -> Self {
        Self {
            id: device.id,
            home_id: device.home_id,
            room_id: device.room_id,
            user_id: device.user_id,
            title: device.title,
            device_type: device.device_type,
            description: device.description,
            is_on: device.is_on != 0,
            created_at: device.created_at,
            updated_at: device.updated_at,
        }
    }
}

#[derive(Debug, Deserialize)]
pub struct CreateDeviceRequest {
    pub room_id: u32,
    pub title: String,
    pub device_type: String,
    pub description: Option<String>,
    pub is_on: Option<bool>,
}

#[derive(Debug, Deserialize)]
pub struct UpdateDeviceRequest {
    pub room_id: Option<u32>,
    pub title: Option<String>,
    pub device_type: Option<String>,
    pub description: Option<String>,
    pub is_on: Option<bool>,
}

#[derive(Debug, Deserialize)]
pub struct DeviceListQuery {
    #[serde(flatten)]
    pub list: crate::common::pagination::ListQuery,
    #[serde(default, deserialize_with = "deserialize_optional_u32")]
    pub user_id: Option<u32>,
    #[serde(default, deserialize_with = "deserialize_optional_u32")]
    pub home_id: Option<u32>,
    #[serde(default, deserialize_with = "deserialize_optional_u32")]
    pub room_id: Option<u32>,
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
