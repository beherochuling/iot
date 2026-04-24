//! Aliyun IoT Platform Integration Module
//! 
//! This module provides integration with Aliyun IoT Platform including:
//! - MQTT connection for device communication
//! - AMQP subscription for server-side message consumption
//! 
//! # Overview
//! 
//! ## Device to Cloud (D2C)
//! Devices connect to Aliyun IoT Platform via MQTT protocol and publish messages.
//! 
//! ## Cloud to Application (C2A)
//! Aliyun IoT Platform forwards messages to AMQP queue, which this backend subscribes to.
//! 
//! # Architecture
//! 
//! ```text
//! Device --(MQTT)--> Aliyun IoT Platform --(AMQP)--> This Backend
//! ```

pub mod config;
pub mod mqtt_client;
pub mod amqp_consumer;
pub mod signature;

pub use config::AliyunIotConfig;
pub use mqtt_client::MqttClientWrapper;
pub use amqp_consumer::AmqpConsumer;
pub use signature::SignatureGenerator;
