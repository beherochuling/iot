//! MQTT Client for Aliyun IoT Platform
//! 
//! This module provides MQTT client functionality for connecting devices to Aliyun IoT Platform.

use rumqttc::{AsyncClient, MqttOptions, Packet, QoS, Transport};
use tokio::sync::mpsc;
use tracing::{info, warn, error};
use crate::aliyun_iot::config::AliyunIotConfig;
use crate::aliyun_iot::signature::SignatureGenerator;

/// MQTT topic format for device publishing
/// Format: /sys/${productKey}/${deviceName}/thing/event/post
pub fn get_device_publish_topic(product_key: &str, device_name: &str) -> String {
    format!("/sys/{}/{}/thing/event/post", product_key, device_name)
}

/// MQTT topic format for device subscription (receiving commands from cloud)
/// Format: /sys/${productKey}/${deviceName}/thing/service/invoke
pub fn get_device_subscribe_topic(product_key: &str, device_name: &str) -> String {
    format!("/sys/{}/{}/thing/service/invoke", product_key, device_name)
}

/// Wrapper for MQTT client with Aliyun IoT specific functionality
pub struct MqttClientWrapper {
    client: AsyncClient,
    config: AliyunIotConfig,
}

impl MqttClientWrapper {
    /// Create a new MQTT client wrapper
    /// 
    /// # Arguments
    /// * `config` - Aliyun IoT configuration
    /// 
    /// # Returns
    /// Result containing the MQTT client wrapper or an error
    pub async fn new(config: AliyunIotConfig) -> Result<Self, Box<dyn std::error::Error + Send + Sync>> {
        let client_id = config.get_mqtt_client_id();
        let broker_url = config.get_mqtt_broker_url();
        let username = config.get_mqtt_username();
        
        // Generate password using HMAC-SHA1 signature
        let password = SignatureGenerator::generate_mqtt_password(
            &config.device_secret,
            &client_id,
        );

        info!("Connecting to Aliyun IoT MQTT broker: {}", broker_url);
        info!("Client ID: {}", client_id);
        info!("Username: {}", username);

        let mut mqtt_options = MqttOptions::new(&client_id, &broker_url, 1883);
        mqtt_options.set_username(username);
        mqtt_options.set_password(password);
        mqtt_options.set_keep_alive(std::time::Duration::from_secs(60));
        mqtt_options.set_clean_session(true);
        mqtt_options.set_qos(QoS::AtLeastOnce);

        // Set up TLS if using SSL
        // Note: For production, you may need to configure CA certificates
        let transport = Transport::tcp();
        mqtt_options.set_transport(transport);

        let (client, eventloop) = AsyncClient::new(mqtt_options, 10);

        // Spawn event loop handler
        tokio::spawn(async move {
            Self::event_loop_handler(eventloop).await;
        });

        Ok(MqttClientWrapper {
            client,
            config,
        })
    }

    /// Handle MQTT event loop
    async fn event_loop_handler(mut eventloop: rumqttc::EventLoop) {
        loop {
            match eventloop.poll().await {
                Ok(Packet::ConnAck(_)) => {
                    info!("MQTT connection acknowledged");
                }
                Ok(Packet::SubAck(_)) => {
                    info!("MQTT subscription acknowledged");
                }
                Ok(Packet::PubAck(_)) => {
                    info!("MQTT publish acknowledged");
                }
                Ok(Packet::Publish(packet)) => {
                    info!("Received message on topic: {}", packet.topic);
                    if let Ok(payload) = String::from_utf8(packet.payload.to_vec()) {
                        info!("Payload: {}", payload);
                    }
                }
                Ok(_) => {}
                Err(e) => {
                    error!("MQTT event loop error: {:?}", e);
                    // Wait before reconnecting
                    tokio::time::sleep(std::time::Duration::from_secs(5)).await;
                }
            }
        }
    }

    /// Subscribe to device command topic
    /// 
    /// This allows the device to receive commands from the cloud
    pub async fn subscribe_to_commands(&self) -> Result<(), Box<dyn std::error::Error + Send + Sync>> {
        let topic = get_device_subscribe_topic(&self.config.product_key, &self.config.device_name);
        info!("Subscribing to topic: {}", topic);
        
        self.client.subscribe(&topic, QoS::AtLeastOnce).await?;
        Ok(())
    }

    /// Publish device data to Aliyun IoT Platform
    /// 
    /// # Arguments
    /// * `payload` - JSON payload to publish
    /// 
    /// # Returns
    /// Result indicating success or failure
    pub async fn publish_device_data(
        &self,
        payload: &str,
    ) -> Result<(), Box<dyn std::error::Error + Send + Sync>> {
        let topic = get_device_publish_topic(&self.config.product_key, &self.config.device_name);
        info!("Publishing to topic: {}", topic);
        info!("Payload: {}", payload);
        
        self.client.publish(&topic, QoS::AtLeastOnce, false, payload.as_bytes()).await?;
        Ok(())
    }

    /// Publish property update
    /// 
    /// Standard format for updating device properties
    /// 
    /// # Arguments
    /// * `properties` - JSON object containing property updates
    pub async fn publish_property_update(
        &self,
        properties: &serde_json::Value,
    ) -> Result<(), Box<dyn std::error::Error + Send + Sync>> {
        let payload = serde_json::json!({
            "id": chrono::Utc::now().timestamp_millis().to_string(),
            "version": "1.0",
            "params": properties,
            "method": "thing.event.property.post"
        });

        self.publish_device_data(&payload.to_string()).await
    }

    /// Publish event
    /// 
    /// # Arguments
    /// * `event_id` - Event identifier (e.g., "alarm", "error")
    /// * `params` - Event parameters
    pub async fn publish_event(
        &self,
        event_id: &str,
        params: &serde_json::Value,
    ) -> Result<(), Box<dyn std::error::Error + Send + Sync>> {
        let payload = serde_json::json!({
            "id": chrono::Utc::now().timestamp_millis().to_string(),
            "version": "1.0",
            "params": params,
            "method": "thing.event.".to_owned() + event_id + ".post"
        });

        self.publish_device_data(&payload.to_string()).await
    }

    /// Get the underlying MQTT client
    pub fn client(&self) -> &AsyncClient {
        &self.client
    }

    /// Get the configuration
    pub fn config(&self) -> &AliyunIotConfig {
        &self.config
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_topic_generation() {
        let product_key = "pk123";
        let device_name = "device001";
        
        let pub_topic = get_device_publish_topic(product_key, device_name);
        assert_eq!(pub_topic, "/sys/pk123/device001/thing/event/post");
        
        let sub_topic = get_device_subscribe_topic(product_key, device_name);
        assert_eq!(sub_topic, "/sys/pk123/device001/thing/service/invoke");
    }
}
