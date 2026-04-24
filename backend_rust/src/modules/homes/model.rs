use chrono::{DateTime, Utc};
use serde::{Deserialize, Deserializer, Serialize};
use sqlx::FromRow;

#[derive(Debug, FromRow, Serialize)]
pub struct Home {
    pub id: u32,
    pub title: String,
    pub description: Option<String>,
    pub address: Option<String>,
    pub user_id: u32,
    pub created_at: Option<DateTime<Utc>>,
    pub updated_at: Option<DateTime<Utc>>,
    pub deleted_at: Option<DateTime<Utc>>,
}

#[derive(Debug, Serialize)]
pub struct HomeResponse {
    pub id: u32,
    pub title: String,
    pub description: Option<String>,
    pub address: Option<String>,
    pub user_id: u32,
    pub created_at: Option<DateTime<Utc>>,
    pub updated_at: Option<DateTime<Utc>>,
}

impl From<Home> for HomeResponse {
    fn from(home: Home) -> Self {
        Self {
            id: home.id,
            title: home.title,
            description: home.description,
            address: home.address,
            user_id: home.user_id,
            created_at: home.created_at,
            updated_at: home.updated_at,
        }
    }
}

#[derive(Debug, Deserialize)]
pub struct CreateHomeRequest {
    pub title: String,
    pub description: Option<String>,
    pub address: Option<String>,
    pub user_id: u32,
}

#[derive(Debug, Deserialize)]
pub struct UpdateHomeRequest {
    pub title: Option<String>,
    pub description: Option<String>,
    pub address: Option<String>,
}

#[derive(Debug, Deserialize)]
pub struct HomeListQuery {
    #[serde(flatten)]
    pub list: crate::common::pagination::ListQuery,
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
