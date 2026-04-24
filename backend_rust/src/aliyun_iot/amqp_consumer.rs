//! AMQP Consumer for Aliyun IoT Platform
//! 
//! This module provides AMQP subscription functionality for consuming messages
//! forwarded from Aliyun IoT Platform.

use lapin::{
    options::*, types::FieldTable, Connection, ConnectionProperties, Consumer, Message,
};
use serde::{Deserialize, Serialize};
use tokio::sync::mpsc;
use tracing::{info, error, warn};
use crate::aliyun_iot::config::AliyunIotConfig;
use crate::aliyun_iot::signature::SignatureGenerator;

/// Message structure received from Aliyun IoT via AMQP
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct IotMessage {
    /// Message ID
    #[serde(rename = "messageId")]
    pub message_id: String,
    
    /// Message type (e.g., "device_event", "device_status")
    #[serde(rename = "messageType")]
    pub message_type: String,
    
    /// Message timestamp
    pub timestamp: i64,
    
    /// Product key
    #[serde(rename = "productKey")]
    pub product_key: String,
    
    /// Device name
    #[serde(rename = "deviceName")]
    pub device_name: String,
    
    /// Message payload
    pub data: serde_json::Value,
}

/// AMQP consumer wrapper for Aliyun IoT
pub struct AmqpConsumer {
    connection: Connection,
    config: AliyunIotConfig,
}

impl AmqpConsumer {
    /// Create a new AMQP consumer
    /// 
    /// # Arguments
    /// * `config` - Aliyun IoT configuration
    /// 
    /// # Returns
    /// Result containing the AMQP consumer or an error
    pub async fn new(config: AliyunIotConfig) -> Result<Self, Box<dyn std::error::Error + Send + Sync>> {
        let amqp_url = config.get_amqp_url();
        
        // Generate AMQP authentication
        let timestamp = chrono::Utc::now().timestamp_millis();
        let sign_content = SignatureGenerator::build_amqp_sign_content(&config.amqp_group_id, timestamp);
        let password = SignatureGenerator::generate_amqp_password(&config.amqp_access_key_secret, &sign_content);
        
        info!("Connecting to Aliyun IoT AMQP broker: {}", amqp_url);
        info!("Username: {}", config.amqp_access_key);

        // Build connection URL with credentials
        let conn_url = format!(
            "amqps://{}:{}@{}",
            urlencoding::encode(&config.amqp_access_key),
            urlencoding::encode(&password),
            &amqp_url[7..] // Remove "amqps://" prefix
        );

        let conn_options = ConnectionProperties::default()
            .with_connection_name("aliyun_iot_backend".to_string());

        let connection = Connection::connect(&conn_url, conn_options).await?;

        info!("AMQP connection established");

        Ok(AmqpConsumer {
            connection,
            config,
        })
    }

    /// Create and start consuming from a queue
    /// 
    /// # Arguments
    /// * `queue_name` - Name of the queue to consume from
    /// * `sender` - Channel sender to forward messages
    /// 
    /// # Returns
    /// Result containing the consumer handle or an error
    pub async fn create_consumer(
        &self,
        queue_name: &str,
    ) -> Result<Consumer, Box<dyn std::error::Error + Send + Sync>> {
        let channel = self.connection.create_channel().await?;
        
        info!("Creating/consuming from queue: {}", queue_name);

        // Declare queue (idempotent operation)
        // In Aliyun IoT, the queue is typically pre-created in the console
        let _queue_declare = channel
            .queue_declare(
                queue_name,
                QueueDeclareOptions {
                    passive: true, // Don't create, just check if exists
                    ..Default::default()
                },
                FieldTable::default(),
            )
            .await?;

        // Start consuming
        let consumer = channel
            .basic_consume(
                queue_name,
                "aliyun_iot_consumer",
                BasicConsumeOptions::default(),
                FieldTable::default(),
            )
            .await?;

        info!("Successfully started consuming from queue: {}", queue_name);

        Ok(consumer)
    }

    /// Start consuming messages and forward them to a channel
    /// 
    /// # Arguments
    /// * `queue_name` - Name of the queue to consume from
    /// * `sender` - Channel sender to forward parsed messages
    /// 
    /// This method runs indefinitely and should be spawned as a task
    pub async fn start_consuming(
        &self,
        queue_name: &str,
        sender: mpsc::Sender<IotMessage>,
    ) -> Result<(), Box<dyn std::error::Error + Send + Sync>> {
        let mut consumer = self.create_consumer(queue_name).await?;

        info!("Starting message consumption loop");

        while let Some(message) = consumer.next().await {
            match message {
                Ok(msg) => {
                    // Acknowledge the message
                    msg.ack(BasicAckOptions::default()).await?;
                    
                    // Parse message payload
                    if let Ok(payload_str) = String::from_utf8(msg.data.clone()) {
                        info!("Received AMQP message: {}", payload_str);
                        
                        // Try to parse as IotMessage
                        match serde_json::from_str::<IotMessage>(&payload_str) {
                            Ok(iot_msg) => {
                                if let Err(e) = sender.send(iot_msg).await {
                                    error!("Failed to send message to channel: {}", e);
                                }
                            }
                            Err(e) => {
                                warn!("Failed to parse message as IotMessage: {}. Raw: {}", e, payload_str);
                                
                                // Try to send as raw message
                                let raw_msg = IotMessage {
                                    message_id: format!("{}", chrono::Utc::now().timestamp_millis()),
                                    message_type: "unknown".to_string(),
                                    timestamp: chrono::Utc::now().timestamp(),
                                    product_key: self.config.product_key.clone(),
                                    device_name: self.config.device_name.clone(),
                                    data: serde_json::Value::String(payload_str),
                                };
                                
                                if let Err(e) = sender.send(raw_msg).await {
                                    error!("Failed to send raw message to channel: {}", e);
                                }
                            }
                        }
                    } else {
                        warn!("Received non-UTF8 message");
                    }
                }
                Err(e) => {
                    error!("Error receiving message: {:?}", e);
                    // Wait before retrying
                    tokio::time::sleep(std::time::Duration::from_secs(1)).await;
                }
            }
        }

        Ok(())
    }

    /// Get the AMQP connection
    pub fn connection(&self) -> &Connection {
        &self.connection
    }

    /// Get the configuration
    pub fn config(&self) -> &AliyunIotConfig {
        &self.config
    }

    /// Check if connection is still alive
    pub fn is_connected(&self) -> bool {
        self.connection.status().connected()
    }
}

/// Example message handler trait
#[async_trait::async_trait]
pub trait IotMessageHandler: Send + Sync {
    /// Handle incoming IoT message
    async fn handle_message(&self, message: &IotMessage) -> Result<(), Box<dyn std::error::Error + Send + Sync>>;
}

/// Simple message processor that forwards to a channel
pub struct ChannelMessageProcessor {
    sender: mpsc::Sender<IotMessage>,
}

impl ChannelMessageProcessor {
    pub fn new(sender: mpsc::Sender<IotMessage>) -> Self {
        Self { sender }
    }
}

#[async_trait::async_trait]
impl IotMessageHandler for ChannelMessageProcessor {
    async fn handle_message(&self, message: &IotMessage) -> Result<(), Box<dyn std::error::Error + Send + Sync>> {
        self.sender.send(message.clone()).await
            .map_err(|e| Box::new(e) as Box<dyn std::error::Error + Send + Sync>)
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_iot_message_deserialization() {
        let json = r#"{
            "messageId": "msg123",
            "messageType": "device_event",
            "timestamp": 1234567890,
            "productKey": "pk123",
            "deviceName": "device001",
            "data": {"temperature": 25.5, "humidity": 60}
        }"#;

        let msg: IotMessage = serde_json::from_str(json).unwrap();
        
        assert_eq!(msg.message_id, "msg123");
        assert_eq!(msg.message_type, "device_event");
        assert_eq!(msg.product_key, "pk123");
        assert_eq!(msg.device_name, "device001");
        assert_eq!(msg.timestamp, 1234567890);
    }
}
