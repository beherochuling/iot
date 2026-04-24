//! Configuration for Aliyun IoT Platform
//! 
//! This module contains configuration structures for connecting to Aliyun IoT Platform.

use serde::Deserialize;

/// Aliyun IoT Platform configuration
/// 
/// # Fields
/// 
/// * `product_key` - Product key from Aliyun IoT console
/// * `product_secret` - Product secret for device authentication
/// * `device_name` - Unique device name under the product
/// * `device_secret` - Device secret for authentication
/// * `region_id` - Aliyun region (e.g., "cn-shanghai", "cn-hangzhou")
/// * `amqp_access_key` - RAM Access Key for AMQP subscription
/// * `amqp_access_key_secret` - RAM Access Key Secret for AMQP
/// * `amqp_group_id` - Consumer group ID in Aliyun IoT console
/// * `mqtt_client_id` - MQTT client ID (auto-generated if not provided)
#[derive(Debug, Clone, Deserialize)]
pub struct AliyunIotConfig {
    pub product_key: String,
    pub product_secret: String,
    pub device_name: String,
    pub device_secret: String,
    pub region_id: String,
    pub amqp_access_key: String,
    pub amqp_access_key_secret: String,
    pub amqp_group_id: String,
    #[serde(default)]
    pub mqtt_client_id: Option<String>,
}

impl AliyunIotConfig {
    /// Load configuration from environment variables
    pub fn from_env() -> Result<Self, Box<dyn std::error::Error>> {
        Ok(Self {
            product_key: std::env::var("ALIYUN_IOT_PRODUCT_KEY")?,
            product_secret: std::env::var("ALIYUN_IOT_PRODUCT_SECRET")?,
            device_name: std::env::var("ALIYUN_IOT_DEVICE_NAME")?,
            device_secret: std::env::var("ALIYUN_IOT_DEVICE_SECRET")?,
            region_id: std::env::var("ALIYUN_IOT_REGION_ID")?,
            amqp_access_key: std::env::var("ALIYUN_AMQP_ACCESS_KEY")?,
            amqp_access_key_secret: std::env::var("ALIYUN_AMQP_ACCESS_KEY_SECRET")?,
            amqp_group_id: std::env::var("ALIYUN_AMQP_GROUP_ID")?,
            mqtt_client_id: std::env::var("ALIYUN_IOT_MQTT_CLIENT_ID").ok(),
        })
    }

    /// Generate MQTT client ID if not provided
    /// Format: ${clientId}|securemode=2,signmethod=hmacsha1,timestamp=xxx|
    pub fn get_mqtt_client_id(&self) -> String {
        if let Some(ref id) = self.mqtt_client_id {
            return id.clone();
        }

        let timestamp = chrono::Utc::now().timestamp_millis();
        format!(
            "{}|securemode=2,signmethod=hmacsha1,timestamp={}|",
            self.device_name, timestamp
        )
    }

    /// Get MQTT broker URL
    /// Format: ssl://${productKey}.iot-as-mqtt.${regionId}.aliyuncs.com:1883
    pub fn get_mqtt_broker_url(&self) -> String {
        format!(
            "ssl://{}.iot-as-mqtt.{}.aliyuncs.com:1883",
            self.product_key, self.region_id
        )
    }

    /// Get AMQP endpoint URL
    /// Format: amqps://${groupId}.${regionId}.mqtt.aliyuncs.com:5672
    pub fn get_amqp_url(&self) -> String {
        format!(
            "amqps://{}.{}.mqtt.aliyuncs.com:5672",
            self.amqp_group_id, self.region_id
        )
    }

    /// Get MQTT username
    /// Format: ${deviceName}&${productKey}
    pub fn get_mqtt_username(&self) -> String {
        format!("{}&{}", self.device_name, self.product_key)
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_mqtt_username_format() {
        let config = AliyunIotConfig {
            product_key: "pk123".to_string(),
            product_secret: "ps123".to_string(),
            device_name: "device001".to_string(),
            device_secret: "ds123".to_string(),
            region_id: "cn-shanghai".to_string(),
            amqp_access_key: "ak123".to_string(),
            amqp_access_key_secret: "aks123".to_string(),
            amqp_group_id: "group001".to_string(),
            mqtt_client_id: None,
        };

        assert_eq!(config.get_mqtt_username(), "device001&pk123");
    }

    #[test]
    fn test_mqtt_broker_url_format() {
        let config = AliyunIotConfig {
            product_key: "pk123".to_string(),
            product_secret: "ps123".to_string(),
            device_name: "device001".to_string(),
            device_secret: "ds123".to_string(),
            region_id: "cn-shanghai".to_string(),
            amqp_access_key: "ak123".to_string(),
            amqp_access_key_secret: "aks123".to_string(),
            amqp_group_id: "group001".to_string(),
            mqtt_client_id: None,
        };

        assert!(config.get_mqtt_broker_url().contains("pk123.iot-as-mqtt.cn-shanghai.aliyuncs.com"));
    }
}
